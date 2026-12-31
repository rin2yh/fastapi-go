//go:build !arm64 && !amd64

package p147

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p146"
	"unsafe"
)

func Fn345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if F == 0 {
		goto p
	}
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	if G != 0 {
		b = G
		goto a
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if H == 0 {
		goto q
	}
	I = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if I != 0 {
		b = I
		goto a
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if J == 0 {
		goto r
	}
	K = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, J, l2)
	a = m.M
	if K != 0 {
		b = K
		goto a
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if L == 0 {
		goto s
	}
	N = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, L, l2)
	a = m.M
	if N != 0 {
		b = N
		goto a
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if O == 0 {
		goto t
	}
	P = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, O, l2)
	a = m.M
	if P != 0 {
		b = P
		goto a
	}
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if Q == 0 {
		goto u
	}
	R = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Q, l2)
	a = m.M
	if R != 0 {
		b = R
		goto a
	}
u:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if S == 0 {
		goto v
	}
	T = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, S, l2)
	a = m.M
	if T != 0 {
		b = T
		goto a
	}
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if U == 0 {
		goto w
	}
	V = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, U, l2)
	a = m.M
	if V != 0 {
		b = V
		goto a
	}
w:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if W == 0 {
		goto x
	}
	X = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, W, l2)
	a = m.M
	if X != 0 {
		b = X
		goto a
	}
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if Y == 0 {
		goto y
	}
	Z = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Y, l2)
	a = m.M
	if Z != 0 {
		b = Z
		goto a
	}
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aa == 0 {
		goto z
	}
	ab = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aa, l2)
	a = m.M
	if ab != 0 {
		b = ab
		goto a
	}
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if ac == 0 {
		goto A
	}
	ad = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ac, l2)
	a = m.M
	if ad != 0 {
		b = ad
		goto a
	}
A:
	b = 0
a:
	return b
}
func Fn1300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, l, n, p, I, J, e, g, K, L, N, h, q int32
	var c, O, r, P, s, Q, i, R, S, T, t, u, U, d, V, v int32
	var W, w, X, Y, x, Z, aa, ab, ac, y, z, j, A, B, C, f int32
	var D, E, F, k int32
	var ad int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	H = m.G1
	ad = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	if l3 == o {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 63053
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 107542
	R = m.G16
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, i+106922, b)
	a = m.M
a:
	F = m.G1
	Fn1193(m, F+63022, 463, F+2429)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
h:
	if d == 0 {
		goto b
	}
	V = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(W)+64))
	if w == 0 {
		goto l
	}
	X = m.G1
	Y = m.Env.Py_EnterRecursiveCall(m, X+14230)
	a = m.M
	if Y != 0 {
		goto b
	}
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, d, v, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if x != 0 {
		j = x
		goto i
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto b
	}
	aa = m.G1
	ab = m.G24
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+53211)
	a = m.M
b:
	Fn1179(m, d)
	a = m.M
	C = m.G1
	Fn1193(m, C+63022, 465, C+2429)
	a = m.M
	f = 0
e:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		k = f
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto d
m:
	U = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	d = U
	goto h
n:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[1])))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto m
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	d = Q
	goto h
f:
	if l2 != 1 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	c = h
	goto c
g:
	I = m.G1
	J = Fn1234(m, l3, l1+l2<<2, b+64, b+76, l2, l, I+63053)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J < 0 {
		goto n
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 63053
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 107542
	K = m.G16
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, g+106922, b+32)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto g
i:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		f = j
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		f = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = j
	goto e
l:
	y = 0
	z = m.Env.PyObject_Call(m, d, v, y)
	a = m.M
	if z == y {
		goto b
	}
	j = z
	goto i
}
func Fn1301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, l, n, p, I, J, e, g, K, L, N, h, q int32
	var c, O, r, P, s, Q, i, R, S, T, t, u, U, d, V, v int32
	var W, w, X, Y, x, Z, aa, ab, ac, y, z, j, A, B, C, f int32
	var D, E, F, k int32
	var ad int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	H = m.G1
	ad = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	if l3 == o {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 10841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 107542
	R = m.G16
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, i+106922, b)
	a = m.M
a:
	F = m.G1
	Fn1193(m, F+10810, 467, F+2429)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
h:
	if d == 0 {
		goto b
	}
	V = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(W)+64))
	if w == 0 {
		goto l
	}
	X = m.G1
	Y = m.Env.Py_EnterRecursiveCall(m, X+14230)
	a = m.M
	if Y != 0 {
		goto b
	}
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, d, v, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if x != 0 {
		j = x
		goto i
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto b
	}
	aa = m.G1
	ab = m.G24
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+53211)
	a = m.M
b:
	Fn1179(m, d)
	a = m.M
	C = m.G1
	Fn1193(m, C+10810, 469, C+2429)
	a = m.M
	f = 0
e:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		k = f
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto d
m:
	U = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	d = U
	goto h
n:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[1])))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto m
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	d = Q
	goto h
f:
	if l2 != 1 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	c = h
	goto c
g:
	I = m.G1
	J = Fn1234(m, l3, l1+l2<<2, b+64, b+76, l2, l, I+10841)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J < 0 {
		goto n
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 10841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 107542
	K = m.G16
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, g+106922, b+32)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto g
i:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		f = j
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		f = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = j
	goto e
l:
	y = 0
	z = m.Env.PyObject_Call(m, d, v, y)
	a = m.M
	if z == y {
		goto b
	}
	j = z
	goto i
}
func Fn1360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, am, an, ao, ap, aq, c, B, ar, d, as, at, au, av, C int32
	var aw, D, p, E, q, r, F, G, s, H, ax, g, I, t, u, J int32
	var ay, K, v, f, az, aA, aB, k, w, L, x, N, aC, O, y, P int32
	var aD, Q, h, z, aE, A, aF, R, S, T, l, U, V, aG, aH, aI int32
	var W, aJ, aK, aL, i, X, Y, aM, Z, aa, ab, n, ac, ad, j, ae int32
	var af, aN, ag, ah, ai, o, aj, ak, e int32
	_ = aL
	al = m.G0
	b = al - 32
	m.G0 = b
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	if am == 0 {
		goto o
	}
	ao = m.G1
	ap = m.G34
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+58378)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	ar = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	if l1 == d {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if au&64 == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if -1 < C {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aw&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aF = Fn1363(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aF {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aj = Fn1347(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj != 1 {
		goto w
	}
	e = ak
	goto a
e:
	Fn1364(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[4])))
	if aH != aI {
		goto x
	}
	W = Fn1360(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aN)
	e = j
	goto a
f:
	aE = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aE
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	ax = m.G23
	g = base.B2i32(d == ax)
	goto b
z:
	u = d + 16
	J = t
D:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ay {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aB&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aD = m.G23
	if f == aD {
		h = k
		goto d
	}
	goto c
L:
	Fn1352(m, l0)
	a = m.M
	goto e
x:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[5])))
	aL = m.Env.PyObject_GetOptionalAttr(m, c, aK, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	ab = 0
	n = Fn1326(m, i, b|4, aa+base.B2i32(l3 != ab)|-2147483648, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		j = n
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	ag = 0
	ah = Fn1346(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah == 1 {
		e = ai
		goto a
	}
	Fn1348(m, ah, ai, 0)
	a = m.M
	e = ag
	goto a
w:
	Fn1348(m, aj, ak, 0)
	a = m.M
	e = o
	goto a
}
func Fn1648(m *base.Module) int32 {
	a := m.M
	var K, b, k, L, l, g, N, O, n, o, P, p, q, Q, r, h int32
	var R, S, s, t, T, u, i, U, V, v, w, W, x, y, z, X int32
	var A, B, Y, C, f, Z, aa, ab, D, c, j, ac, ad, E, d, F int32
	var ae, G, e, H, af, I, J int32
	K = m.G0
	b = K - 32
	m.G0 = b
	k = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[7]))) = l
	if l == 0 {
		goto a
	}
	g = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	n = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	r = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[19]))) = u
	if u == 0 {
		goto a
	}
	i = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	v = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	x = m.G5
	y = m.Env.PySlice_New(m, x, W, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[24]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[26]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[27]))) = C
	if C == 0 {
		goto a
	}
	f = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	D = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))) = D
	if D == 0 {
		goto a
	}
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	j = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	E = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33]))) = E
	if E == 0 {
		goto a
	}
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	F = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	G = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[35]))) = G
	if G == 0 {
		goto a
	}
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	H = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	I = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[37]))) = I
	if I != 0 {
		J = 0
		goto b
	}
a:
	J = -1
b:
	m.G0 = b + 32
	return J
}
func Fn1730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, H, b, I, k, l, r, n, J, K, d, f, L, N, O, g int32
	var s, c, o, t, p, P, Q, e, u, R, S, v, w, x, y, z int32
	var h, T, U, V, A, B, C, D, i, E, F, G, j int32
	var W int64
	_, _ = O, V
	q = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	I = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	if l3 == q {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 9909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 107542
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, h+106922, b)
	a = m.M
a:
	G = m.G1
	Fn1659(m, G+9888, 72, G+2352)
	a = m.M
	j = 0
d:
	m.G0 = b + 64
	return j
g:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		j = i
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		j = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
	goto d
b:
	D = m.G1
	Fn1659(m, D+9888, 73, D+2352)
	a = m.M
	i = 0
	goto g
l:
	if 1073741823 < p {
		goto b
	}
	C = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
m:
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
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		p = o
		goto n
	}
	t = o + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	p = t
n:
	P = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	if e == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
o:
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[39])))
	v = m.Env.PyObject_VectorcallMethod(m, S, b+56, int32(-2147483647), e)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if v == 0 {
		goto b
	}
	i = v
	goto g
e:
	if l2 != 1 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	c = g
	goto c
f:
	n = 0
	J = m.G1
	K = Fn1705(m, l3, l1+l2<<2, b+56, n, b+52, l2, k, J+9909, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K < n {
		goto m
	}
	if l2 != 0 {
		c = d
		goto c
	}
	if d != 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 9909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 107542
	L = m.G16
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+106922, b+32)
	a = m.M
	goto a
j:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn1944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G34
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+58378)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn1947(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn1930(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn1948(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[40])))
	if aG != aH {
		goto x
	}
	W = Fn1944(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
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
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G23
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G23
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn1935(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[41])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn1906(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn1929(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn1931(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn1931(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn2100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G34
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+58378)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn2103(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn2087(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn2104(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[42])))
	if aG != aH {
		goto x
	}
	W = Fn2100(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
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
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G23
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G23
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn2092(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[43])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn2063(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn2086(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn2088(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn2088(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn2295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, am, an, ao, ap, aq, c, B, ar, d, as, at, au, av, C int32
	var aw, D, p, E, q, r, F, G, s, H, ax, g, I, t, u, J int32
	var ay, K, v, f, az, aA, aB, k, w, L, x, N, aC, O, y, P int32
	var aD, Q, h, z, aE, A, aF, R, S, T, l, U, V, aG, aH, aI int32
	var W, aJ, aK, aL, i, X, Y, aM, Z, aa, ab, n, ac, ad, j, ae int32
	var af, aN, ag, ah, ai, o, aj, ak, e int32
	_ = aL
	al = m.G0
	b = al - 32
	m.G0 = b
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	if am == 0 {
		goto o
	}
	ao = m.G1
	ap = m.G34
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+58378)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	ar = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	if l1 == d {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if au&64 == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if -1 < C {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aw&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aF = Fn2298(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aF {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aj = Fn2282(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj != 1 {
		goto w
	}
	e = ak
	goto a
e:
	Fn2299(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[44])))
	if aH != aI {
		goto x
	}
	W = Fn2295(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aN)
	e = j
	goto a
f:
	aE = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aE
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	ax = m.G23
	g = base.B2i32(d == ax)
	goto b
z:
	u = d + 16
	J = t
D:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ay {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aB&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aD = m.G23
	if f == aD {
		h = k
		goto d
	}
	goto c
L:
	Fn2287(m, l0)
	a = m.M
	goto e
x:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[45])))
	aL = m.Env.PyObject_GetOptionalAttr(m, c, aK, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	ab = 0
	n = Fn2257(m, i, b|4, aa+base.B2i32(l3 != ab)|-2147483648, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		j = n
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	ag = 0
	ah = Fn2281(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah == 1 {
		e = ai
		goto a
	}
	Fn2283(m, ah, ai, 0)
	a = m.M
	e = ag
	goto a
w:
	Fn2283(m, aj, ak, 0)
	a = m.M
	e = o
	goto a
}
func Fn2770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var D, d, E, F, G, H, I, e, o, J, p, f, q, K, r, s int32
	var L, g, N, O, h, P, Q, i, t, u, R, j, v, k, w, b int32
	var S, T, x, l, y, n, z, A, B, C, U, c int32
	D = m.G0
	d = D - 16
	m.G0 = d
	if l5 == 0 {
		goto f
	}
	E = m.Env.PyDict_Size(m, l0)
	a = m.M
	if l1 == E {
		goto g
	}
	F = m.G1
	G = m.G6
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+49217)
	a = m.M
h:
	c = -1
a:
	m.G0 = d + 16
	return c
c:
	c = 1
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = m.G13
	if s != L {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g < N {
		goto j
	}
	c = 0
	goto a
g:
	I = m.Env.PyDict_Next(m, l0, l2, d+12, d+8)
	a = m.M
	if I == 0 {
		c = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		p = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = J
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		r = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = K
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	c = 1
	goto a
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if T&4 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 2 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
o:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	b = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0+g<<2+16)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= v {
		b = j
		goto b
	}
	k = j
	w = v
	goto e
i:
	O = m.G11
	if s != O {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < P {
		goto r
	}
	c = 0
	goto a
q:
	u = m.Env.PyIter_Next(m, l0)
	a = m.M
	if u != 0 {
		b = u
		goto b
	}
	R = Fn2729(m)
	a = m.M
	c = R
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(Q+h<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t < 1073741824 {
		k = i
		w = t
		goto e
	}
	b = i
	goto b
m:
	U = Fn2772(m, b, l3, l4)
	a = m.M
	if U == 0 {
		goto c
	}
	goto h
n:
	C = -1
	if x < 0 {
		c = C
		goto a
	}
	Fn2771(m, b)
	a = m.M
	c = C
	goto a
}
func Fn2806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, P, b, l, Q, R, n, S, T, U, e, o, p, V, W, c int32
	var q, r, h, X, Y, Z, aa, s, t, u, v, f, w, x, ab, ac int32
	var g, y, z, A, B, C, D, j, E, F, i, G, H, I, J, d int32
	var ad, K, L, N, ae, af, O int32
	k = 0
	P = m.G0
	b = P - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch Q {
	case 0:
		goto k
	case 1:
		goto l
	default:
		O = k
	}
m:
	m.G0 = b + 16
	return O
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = af
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2602(m, l0)
	a = m.M
	goto e
b:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		goto c
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = N + 1
	goto c
a:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ad == 0 {
		goto c
	}
	K = m.G1
	Fn2761(m)
	a = m.M
	Fn2591(m, K+16156, d, K+2886)
	a = m.M
	goto c
n:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		d = h
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		d = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = h
	goto a
l:
	if l2 != 0 {
		goto b
	}
	d = 1135
	goto a
k:
	R = m.G5
	if l2 == R {
		goto o
	}
	n = 1129
	if l2 == 0 {
		d = n
		goto a
	}
	S = m.G1
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+38944)
	a = m.M
	d = n
	goto a
o:
	e = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
p:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	c = m.Env.PyObject_VectorcallMethod(m, W, b+4, int32(-2147483647), p)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	h = 1134
	if c == 0 {
		d = h
		goto a
	}
	X = m.G26
	if c == X {
		goto g
	}
	Y = m.G14
	if c == Y {
		goto g
	}
	Z = m.G5
	if c != Z {
		goto q
	}
g:
	aa = m.G26
	t = base.B2i32(c == aa)
r:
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
	if t == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)+8))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
s:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	g = m.Env.PyObject_VectorcallMethod(m, ac, b+4, int32(-2147483647), x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	A = 1135
	if g == 0 {
		d = A
		goto a
	}
	B = Fn2798(m, l0, g, b+12)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto j
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if B == 1 {
		goto t
	}
	if B != 0 {
		d = A
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
q:
	s = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if s < 0 {
		goto n
	}
	t = s
	goto r
t:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
}
func Fn2954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G34
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+58378)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn2957(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn2941(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn2958(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[48])))
	if aG != aH {
		goto x
	}
	W = Fn2954(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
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
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G23
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G23
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn2946(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[49])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn2918(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn2940(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn2942(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn2942(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn3090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G34
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+58378)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn3093(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn3077(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn3094(m, l1, l2, l3, 0)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[50])))
	if aG != aH {
		goto x
	}
	W = Fn3090(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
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
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G23
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G23
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn3082(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[51])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn3059(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn3076(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn3078(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn3078(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn3583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, am, an, ao, ap, aq, c, B, ar, d, as, at, au, av, C int32
	var aw, D, p, E, q, r, F, G, s, H, ax, g, I, t, u, J int32
	var ay, K, v, f, az, aA, aB, k, w, L, x, N, aC, O, y, P int32
	var aD, Q, h, z, aE, A, aF, R, S, T, l, U, V, aG, aH, aI int32
	var W, aJ, aK, aL, i, X, Y, aM, Z, aa, ab, n, ac, ad, j, ae int32
	var af, aN, ag, ah, ai, o, aj, ak, e int32
	_ = aL
	al = m.G0
	b = al - 32
	m.G0 = b
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	if am == 0 {
		goto o
	}
	ao = m.G1
	ap = m.G34
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+58378)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	ar = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	if l1 == d {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if au&64 == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if -1 < C {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aw&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aF = Fn3586(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aF {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aj = Fn3570(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj != 1 {
		goto w
	}
	e = ak
	goto a
e:
	Fn3587(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[52])))
	if aH != aI {
		goto x
	}
	W = Fn3583(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aN)
	e = j
	goto a
f:
	aE = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aE
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	ax = m.G23
	g = base.B2i32(d == ax)
	goto b
z:
	u = d + 16
	J = t
D:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ay {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aB&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aD = m.G23
	if f == aD {
		h = k
		goto d
	}
	goto c
L:
	Fn3575(m, l0)
	a = m.M
	goto e
x:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[53])))
	aL = m.Env.PyObject_GetOptionalAttr(m, c, aK, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	ab = 0
	n = Fn3548(m, i, b|4, aa+base.B2i32(l3 != ab)|-2147483648, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		j = n
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	ag = 0
	ah = Fn3569(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah == 1 {
		e = ai
		goto a
	}
	Fn3571(m, ah, ai, 0)
	a = m.M
	e = ag
	goto a
w:
	Fn3571(m, aj, ak, 0)
	a = m.M
	e = o
	goto a
}
func Fn3912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if F == 0 {
		goto p
	}
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	if G != 0 {
		b = G
		goto a
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if H == 0 {
		goto q
	}
	I = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if I != 0 {
		b = I
		goto a
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if J == 0 {
		goto r
	}
	K = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, J, l2)
	a = m.M
	if K != 0 {
		b = K
		goto a
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if L == 0 {
		goto s
	}
	N = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, L, l2)
	a = m.M
	if N != 0 {
		b = N
		goto a
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if O == 0 {
		goto t
	}
	P = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, O, l2)
	a = m.M
	if P != 0 {
		b = P
		goto a
	}
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if Q == 0 {
		goto u
	}
	R = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Q, l2)
	a = m.M
	if R != 0 {
		b = R
		goto a
	}
u:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if S == 0 {
		goto v
	}
	T = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, S, l2)
	a = m.M
	if T != 0 {
		b = T
		goto a
	}
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if U == 0 {
		goto w
	}
	V = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, U, l2)
	a = m.M
	if V != 0 {
		b = V
		goto a
	}
w:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if W == 0 {
		goto x
	}
	X = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, W, l2)
	a = m.M
	if X != 0 {
		b = X
		goto a
	}
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if Y == 0 {
		goto y
	}
	Z = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Y, l2)
	a = m.M
	if Z != 0 {
		b = Z
		goto a
	}
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aa == 0 {
		goto z
	}
	ab = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aa, l2)
	a = m.M
	if ab != 0 {
		b = ab
		goto a
	}
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if ac == 0 {
		goto A
	}
	ad = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ac, l2)
	a = m.M
	if ad != 0 {
		b = ad
		goto a
	}
A:
	b = 0
a:
	return b
}
func Fn4450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, N, b, n, O, P, Q, R, o, S, d, T, p, U, q, r int32
	var g, i, V, W, X, s, t, Y, Z, c, u, v, j, w, aa, ab int32
	var ac, f, x, k, y, z, A, B, C, D, h, E, F, G, H, I int32
	var J, ad, e, ae, K, af, L int32
	l = 0
	N = m.G0
	b = N - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch O {
	case 0:
		goto j
	case 1:
		goto k
	default:
		L = l
	}
l:
	m.G0 = b + 16
	return L
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = af
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4354(m, l0)
	a = m.M
	goto e
a:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ae == 0 {
		goto b
	}
	K = m.G1
	Fn4457(m)
	a = m.M
	Fn4343(m, K+63271, e, K+2051)
	a = m.M
	goto b
f:
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	m.Env.PyErr_SetString(m, ad, H)
	a = m.M
	e = I
	goto a
k:
	if l2 != 0 {
		goto m
	}
	e = 84
	goto a
j:
	P = m.G5
	if l2 == P {
		goto n
	}
	Q = m.G1
	R = m.G16
	o = 66
	if l2 == 0 {
		e = o
		goto a
	}
	H = Q + 68508
	I = o
	J = R
	goto f
n:
	S = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = m.G6
	if d == 0 {
		H = S + 53058
		I = 84
		J = T
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	q = b + 4
	r = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54])))
	i = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55])))
	if i != V {
		goto p
	}
	s = 24
q:
	t = *(*int32)(unsafe.Add(a, uint32(g+s)))
	if t == 0 {
		goto g
	}
	Y = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, q, -2147483646, 0)
	a = m.M
	c = Y
r:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto h
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	j = 84
	if c == 0 {
		e = j
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
s:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	f = m.Env.PyObject_VectorcallMethod(m, ac, b, int32(-2147483646), int32(0))
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto c
	}
	k = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		z = k
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto c
	}
	z = y
t:
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if f == 0 {
		e = j
		goto a
	}
	B = Fn4456(m, l0, f, b+12)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if B == 1 {
		goto u
	}
	if B == 0 {
		goto b
	}
	e = j
	goto a
g:
	Z = m.Env.PyObject_VectorcallDict(m, g, q, int32(-2147483646), int32(0))
	a = m.M
	c = Z
	goto r
p:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+85)))
	if W&8 == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+28))
	s = X
	goto q
u:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
m:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < G {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = G + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
}
func Fn4461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, N, b, n, O, P, Q, R, o, S, d, T, p, U, q, r int32
	var g, i, V, W, X, s, t, Y, Z, c, u, v, j, w, aa, ab int32
	var ac, f, x, k, y, z, A, B, C, D, h, E, F, G, H, I int32
	var J, ad, e, ae, K, af, L int32
	l = 0
	N = m.G0
	b = N - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch O {
	case 0:
		goto j
	case 1:
		goto k
	default:
		L = l
	}
l:
	m.G0 = b + 16
	return L
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = af
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4354(m, l0)
	a = m.M
	goto e
a:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ae == 0 {
		goto b
	}
	K = m.G1
	Fn4457(m)
	a = m.M
	Fn4343(m, K+79606, e, K+2051)
	a = m.M
	goto b
f:
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	m.Env.PyErr_SetString(m, ad, H)
	a = m.M
	e = I
	goto a
k:
	if l2 != 0 {
		goto m
	}
	e = 102
	goto a
j:
	P = m.G5
	if l2 == P {
		goto n
	}
	Q = m.G1
	R = m.G16
	o = 86
	if l2 == 0 {
		e = o
		goto a
	}
	H = Q + 68508
	I = o
	J = R
	goto f
n:
	S = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = m.G6
	if d == 0 {
		H = S + 53058
		I = 102
		J = T
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	q = b + 4
	r = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54])))
	i = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55])))
	if i != V {
		goto p
	}
	s = 24
q:
	t = *(*int32)(unsafe.Add(a, uint32(g+s)))
	if t == 0 {
		goto g
	}
	Y = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, q, -2147483646, 0)
	a = m.M
	c = Y
r:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto h
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	j = 102
	if c == 0 {
		e = j
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
s:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	f = m.Env.PyObject_VectorcallMethod(m, ac, b, int32(-2147483646), int32(0))
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto c
	}
	k = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		z = k
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto c
	}
	z = y
t:
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if f == 0 {
		e = j
		goto a
	}
	B = Fn4456(m, l0, f, b+12)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if B == 1 {
		goto u
	}
	if B == 0 {
		goto b
	}
	e = j
	goto a
g:
	Z = m.Env.PyObject_VectorcallDict(m, g, q, int32(-2147483646), int32(0))
	a = m.M
	c = Z
	goto r
p:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+85)))
	if W&8 == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+28))
	s = X
	goto q
u:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
m:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < G {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = G + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
}
func Fn4463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, N, b, n, O, P, Q, R, o, S, d, T, p, U, q, r int32
	var g, i, V, W, X, s, t, Y, Z, c, u, v, j, w, aa, ab int32
	var ac, f, x, k, y, z, A, B, C, D, h, E, F, G, H, I int32
	var J, ad, e, ae, K, af, L int32
	l = 0
	N = m.G0
	b = N - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch O {
	case 0:
		goto j
	case 1:
		goto k
	default:
		L = l
	}
l:
	m.G0 = b + 16
	return L
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = af
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4354(m, l0)
	a = m.M
	goto e
a:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ae == 0 {
		goto b
	}
	K = m.G1
	Fn4457(m)
	a = m.M
	Fn4343(m, K+55390, e, K+2051)
	a = m.M
	goto b
f:
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	m.Env.PyErr_SetString(m, ad, H)
	a = m.M
	e = I
	goto a
k:
	if l2 != 0 {
		goto m
	}
	e = 122
	goto a
j:
	P = m.G5
	if l2 == P {
		goto n
	}
	Q = m.G1
	R = m.G16
	o = 104
	if l2 == 0 {
		e = o
		goto a
	}
	H = Q + 68508
	I = o
	J = R
	goto f
n:
	S = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = m.G6
	if d == 0 {
		H = S + 53058
		I = 122
		J = T
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	q = b + 4
	r = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54])))
	i = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55])))
	if i != V {
		goto p
	}
	s = 24
q:
	t = *(*int32)(unsafe.Add(a, uint32(g+s)))
	if t == 0 {
		goto g
	}
	Y = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, q, -2147483646, 0)
	a = m.M
	c = Y
r:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto h
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	j = 122
	if c == 0 {
		e = j
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
s:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	f = m.Env.PyObject_VectorcallMethod(m, ac, b, int32(-2147483646), int32(0))
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto c
	}
	k = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		z = k
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto c
	}
	z = y
t:
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if f == 0 {
		e = j
		goto a
	}
	B = Fn4456(m, l0, f, b+12)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if B == 1 {
		goto u
	}
	if B == 0 {
		goto b
	}
	e = j
	goto a
g:
	Z = m.Env.PyObject_VectorcallDict(m, g, q, int32(-2147483646), int32(0))
	a = m.M
	c = Z
	goto r
p:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+85)))
	if W&8 == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+28))
	s = X
	goto q
u:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
m:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < G {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = G + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
}
func Fn4465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, N, b, O, P, Q, R, S, n, T, d, U, o, V, p, q int32
	var g, i, W, X, Y, r, s, Z, aa, c, t, u, j, v, w, ab int32
	var ac, f, x, k, y, z, A, B, C, D, h, E, F, G, H, I int32
	var J, ad, e, ae, K, af, L int32
	l = 0
	N = m.G0
	b = N - 16
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch P {
	case 0:
		goto j
	case 1:
		goto k
	default:
		L = l
	}
l:
	m.G0 = b + 16
	return L
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = af
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4354(m, l0)
	a = m.M
	goto e
a:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ae == 0 {
		goto b
	}
	K = m.G1
	Fn4457(m)
	a = m.M
	Fn4343(m, K+65480, e, K+2051)
	a = m.M
	goto b
f:
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	m.Env.PyErr_SetString(m, ad, H)
	a = m.M
	e = I
	goto a
k:
	if l2 != 0 {
		goto m
	}
	e = 130
	goto a
j:
	Q = m.G5
	if l2 == Q {
		goto n
	}
	R = m.G1
	S = m.G16
	n = 124
	if l2 == 0 {
		e = n
		goto a
	}
	H = R + 68508
	I = n
	J = S
	goto f
n:
	T = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	U = m.G6
	if d == 0 {
		H = T + 53058
		I = 130
		J = U
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	V = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	p = b + 4
	q = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[54])))
	i = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[55])))
	if i != W {
		goto p
	}
	r = 24
q:
	s = *(*int32)(unsafe.Add(a, uint32(g+r)))
	if s == 0 {
		goto g
	}
	Z = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, p, -2147483646, 0)
	a = m.M
	c = Z
r:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto h
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	j = 130
	if c == 0 {
		e = j
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
s:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	f = m.Env.PyObject_VectorcallMethod(m, ac, b, int32(-2147483647), w)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto c
	}
	k = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		z = k
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto c
	}
	z = y
t:
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if f == 0 {
		e = j
		goto a
	}
	B = Fn4456(m, l0, f, b+12)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if B == 1 {
		goto u
	}
	if B == 0 {
		goto b
	}
	e = j
	goto a
g:
	aa = m.Env.PyObject_VectorcallDict(m, g, p, int32(-2147483646), int32(0))
	a = m.M
	c = aa
	goto r
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+85)))
	if X&8 == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+28))
	r = Y
	goto q
u:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
m:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < G {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = G + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
}
func Fn4528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G34
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+58378)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn4531(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn4515(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn4532(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[60])))
	if aG != aH {
		goto x
	}
	W = Fn4528(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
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
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G23
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G23
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn4520(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[61])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn4495(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn4514(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn4516(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn4516(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn4673(m *base.Module, l0 int32) {
	a := m.M
	var K, e, L, f, c, o, g, p, h, q, d, b, N, n, r, s int32
	var O, t, i, u, v, P, Q, j, w, x, y, z, A, B, R, S int32
	var T, U, V, W, X, Y, Z, k, C, D, aa, ab, l, E, F, G int32
	var H, I, J int32
	_, _ = Q, ab
	K = m.G0
	e = K - 16
	m.G0 = e
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if L < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = 0
	if c != 0 {
		goto n
	}
	o = 0
	d = o
	b = o
d:
	N = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[62])))
	if n != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if s == 0 {
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if O != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	t = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	i = Fn4655(m, s, e+12, -2147483647, t)
	a = m.M
	if i != 0 {
		goto o
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
f:
	if c == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if P == b {
		goto k
	}
	Q = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
k:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if d == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto h
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if b == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B == 0 {
		goto l
	}
a:
	m.G0 = e + 16
	return
n:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
p:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h == 0 {
		d = g
		b = 0
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		d = g
		b = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	d = g
	b = h
	goto d
l:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
e:
	if c != 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if R != 0 {
		goto m
	}
	S = m.G1
	if n == r {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[63])))
	if n == T {
		goto b
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	V = m.G1
	W = m.G36
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_WarnFormat(m, X, int32(1), V+77234, e)
	a = m.M
	if -1 < Y {
		goto q
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
q:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if l == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if b == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto a
	}
	goto l
o:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto f
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	Z = Fn4674(m, l0, e+8)
	a = m.M
	if Z != -1 {
		goto r
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
c:
	if c == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aa == b {
		goto b
	}
	ab = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
	goto b
r:
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
}
func Fn5749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G34
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+58378)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn5752(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn5736(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn5753(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[64])))
	if aG != aH {
		goto x
	}
	W = Fn5749(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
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
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G23
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G23
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn5741(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[65])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn5718(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn5735(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn5737(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn5737(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn6243(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, c, aP, e, aQ, aR, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(20))
	a = m.M
	if b == 0 {
		goto b
	}
	d = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	k = m.Env.PyDict_SetItem(m, b, i, j)
	a = m.M
	if k < 0 {
		goto a
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	o = m.G5
	p = m.Env.PyDict_SetItem(m, b, n, o)
	a = m.M
	if p < 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[69])))
	s = m.G5
	t = m.Env.PyDict_SetItem(m, b, r, s)
	a = m.M
	if t < 0 {
		goto a
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[70])))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	y = m.Env.PyDict_SetItem(m, b, v, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[71])))
	B = m.G5
	C = m.Env.PyDict_SetItem(m, b, A, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[72])))
	F = m.G5
	G = m.Env.PyDict_SetItem(m, b, E, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[73])))
	J = m.G5
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[74])))
	O = m.G26
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[75])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[76])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[77])))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ac = m.Env.PyDict_SetItem(m, b, Z, ab)
	a = m.M
	if ac < 0 {
		goto a
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[78])))
	af = m.G5
	ag = m.Env.PyDict_SetItem(m, b, ae, af)
	a = m.M
	if ag < 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[79])))
	aj = m.G5
	ak = m.Env.PyDict_SetItem(m, b, ai, aj)
	a = m.M
	if ak < 0 {
		goto a
	}
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[80])))
	an = m.G5
	ao = m.Env.PyDict_SetItem(m, b, am, an)
	a = m.M
	if ao < 0 {
		goto a
	}
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[81])))
	ar = m.G5
	as = m.Env.PyDict_SetItem(m, b, aq, ar)
	a = m.M
	if as < 0 {
		goto a
	}
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[82])))
	av = m.G26
	aw = m.Env.PyDict_SetItem(m, b, au, av)
	a = m.M
	if aw < 0 {
		goto a
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[83])))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+16))
	aB = m.Env.PyDict_SetItem(m, b, ay, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[84])))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	aG = m.Env.PyDict_SetItem(m, b, aD, aF)
	a = m.M
	if aG < 0 {
		goto a
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[85])))
	aJ = m.G5
	aK = m.Env.PyDict_SetItem(m, b, aI, aJ)
	a = m.M
	if aK < 0 {
		goto a
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[86])))
	aN = m.G5
	aO = m.Env.PyDict_SetItem(m, b, aM, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	aP = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e {
		goto c
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aR
	return c
b:
	h = m.G1
	Fn6255(m, h+88302, 2662, h+2714)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn6271(m *base.Module, l0 int32) {
	a := m.M
	var K, e, L, f, c, o, g, p, h, q, d, b, N, n, r, s int32
	var O, t, i, u, v, P, Q, j, w, x, y, z, A, B, R, S int32
	var T, U, V, W, X, Y, Z, k, C, D, aa, ab, l, E, F, G int32
	var H, I, J int32
	_, _ = Q, ab
	K = m.G0
	e = K - 16
	m.G0 = e
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if L < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = 0
	if c != 0 {
		goto n
	}
	o = 0
	d = o
	b = o
d:
	N = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[87])))
	if n != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if s == 0 {
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if O != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	t = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	i = Fn6235(m, s, e+12, -2147483647, t)
	a = m.M
	if i != 0 {
		goto o
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
f:
	if c == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if P == b {
		goto k
	}
	Q = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
k:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if d == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto h
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if b == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B == 0 {
		goto l
	}
a:
	m.G0 = e + 16
	return
n:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
p:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h == 0 {
		d = g
		b = 0
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		d = g
		b = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	d = g
	b = h
	goto d
l:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
e:
	if c != 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if R != 0 {
		goto m
	}
	S = m.G1
	if n == r {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[88])))
	if n == T {
		goto b
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	V = m.G1
	W = m.G36
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_WarnFormat(m, X, int32(1), V+77234, e)
	a = m.M
	if -1 < Y {
		goto q
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
q:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if l == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if b == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto a
	}
	goto l
o:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto f
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	Z = Fn6272(m, l0, e+8)
	a = m.M
	if Z != -1 {
		goto r
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
c:
	if c == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aa == b {
		goto b
	}
	ab = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
	goto b
r:
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
}
func Fn7731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, am, an, ao, ap, aq, c, B, ar, d, as, at, au, av, C int32
	var aw, D, p, E, q, r, F, G, s, H, ax, g, I, t, u, J int32
	var ay, K, v, f, az, aA, aB, k, w, L, x, N, aC, O, y, P int32
	var aD, Q, h, z, aE, A, aF, R, S, T, l, U, V, aG, aH, aI int32
	var W, aJ, aK, aL, i, X, Y, aM, Z, aa, ab, n, ac, ad, j, ae int32
	var af, aN, ag, ah, ai, o, aj, ak, e int32
	_ = aL
	al = m.G0
	b = al - 32
	m.G0 = b
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	if am == 0 {
		goto o
	}
	ao = m.G1
	ap = m.G34
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+58378)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	ar = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	if l1 == d {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if au&64 == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if -1 < C {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aw&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aF = Fn7734(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aF {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aj = Fn7718(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj != 1 {
		goto w
	}
	e = ak
	goto a
e:
	Fn7735(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[89])))
	if aH != aI {
		goto x
	}
	W = Fn7731(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aN)
	e = j
	goto a
f:
	aE = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aE
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	ax = m.G23
	g = base.B2i32(d == ax)
	goto b
z:
	u = d + 16
	J = t
D:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ay {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aB&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aD = m.G23
	if f == aD {
		h = k
		goto d
	}
	goto c
L:
	Fn7723(m, l0)
	a = m.M
	goto e
x:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[90])))
	aL = m.Env.PyObject_GetOptionalAttr(m, c, aK, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	ab = 0
	n = Fn7697(m, i, b|4, aa+base.B2i32(l3 != ab)|-2147483648, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		j = n
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	ag = 0
	ah = Fn7717(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah == 1 {
		e = ai
		goto a
	}
	Fn7719(m, ah, ai, 0)
	a = m.M
	e = ag
	goto a
w:
	Fn7719(m, aj, ak, 0)
	a = m.M
	e = o
	goto a
}
func Fn8126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[91])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[91]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[92])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn8127(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn8466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[93])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[93]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[94])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn8467(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn8507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G34
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+58378)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn8510(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn8494(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn8511(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[95])))
	if aG != aH {
		goto x
	}
	W = Fn8507(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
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
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G23
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G23
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn8499(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[96])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn8478(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn8493(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn8495(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn8495(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn8588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[97])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[97]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[98])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn8589(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn8646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G34
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+58378)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn8649(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn8634(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn8650(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[99])))
	if aG != aH {
		goto x
	}
	W = Fn8646(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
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
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G23
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G23
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn8639(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[100])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn8604(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn8633(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn8635(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn8635(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn8735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, c, f, C, d, D, E, F, g, G, H, I, J, h, i, K int32
	var j, k, L, l, N, n, O, o, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa, ab, p, ac, q, r, s, ad, t, u, ae, af, v int32
	var ag, w, x, ah, ai, aj, ak, y, al, b int32
	var am, an, z, e, A float64
	_ = Y
	B = m.G0
	c = B - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = m.G25
	if f != C {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = m.G25
	if d != D {
		goto h
	}
	am = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	E = m.Env.PyFloat_FromDouble(m, base.F64_mul(am, an))
	a = m.M
	b = E
a:
	m.G0 = c + 16
	return b
c:
	A = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_ne(A, float64(0)) != 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto j
	}
	b = l0
	goto a
g:
	Z = m.G27
	if f != Z {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G27
	if aa != ab {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = ac * (1 - p&3)
	if q != 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r <= 1073741823 {
		goto n
	}
	b = l0
	goto a
h:
	F = m.G27
	if d != F {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(g) {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = base.F64_convert_i32_s(G * (1 - g&3))
	goto c
o:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if I&1 == 0 {
		goto e
	}
	J = m.G25
	h = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if h == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i == 0 {
		goto e
	}
	K = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = K
	goto a
p:
	z = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(z, float64(-1)) != 0 {
		e = z
		goto c
	}
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		e = float64(-1)
		goto c
	}
	b = 0
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k == 0 {
		goto b
	}
	L = m.G39
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if L != l {
		b = l
		goto a
	}
	N = m.G39
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < n {
		goto b
	}
	O = m.G39
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = o
	if o != 0 {
		goto b
	}
	P = m.G39
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 42
	if l2 == 0 {
		goto q
	}
	Q = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(Q)
q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, V+107322, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto r
	}
	aj = m.Env.PyNumber_InPlaceMultiply(m, l0, l1)
	a = m.M
	b = aj
	goto a
d:
	ai = Fn8724(m, l0, l1, l2)
	a = m.M
	b = ai
	goto a
f:
	ag = m.G27
	w = *(*int32)(unsafe.Add(a, uint32(ag)+48))
	if w == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x == 0 {
		goto d
	}
	ah = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ah
	goto a
l:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if af&1 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto s
	}
	b = l1
	goto a
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(s) {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = ad * (1 - s&3)
	if t != 0 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u <= 1073741823 {
		goto u
	}
	b = l1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
	b = l0
	goto a
t:
	ae = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(t)*base.I64_extend_i32_s(q))
	a = m.M
	b = ae
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
r:
	ak = m.Env.PyNumber_Multiply(m, l0, l1)
	a = m.M
	b = ak
	goto a
i:
	al = m.Env.PyFloat_FromDouble(m, base.F64_mul(e, A))
	a = m.M
	b = al
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
}
func Fn8852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[101])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[101]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[102])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn8853(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn8923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G34
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+58378)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn8926(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn8912(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn8927(m, l1, l2, l3, 0)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[103])))
	if aG != aH {
		goto x
	}
	W = Fn8923(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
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
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G23
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G23
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn8917(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[104])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn8882(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn8911(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn8913(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn8913(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn9205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[105])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[105]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[106])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn9206(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn9210(m *base.Module) int32 {
	a := m.M
	var J, b, c, K, L, N, O, g, h, P, i, j, k, Q, l, n int32
	var R, o, p, q, S, r, f, T, s, d, U, V, W, t, u, X int32
	var v, Y, Z, w, x, aa, y, z, ab, A, e, ac, ad, ae, B, C int32
	var af, D, ag, ah, E, F, G, ai, aj, H, I int32
	var ak, al int64
	J = m.G0
	b = J - 16
	m.G0 = b
	c = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	g = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	i = m.G5
	j = m.Env.PySlice_New(m, i, P, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	o = m.G5
	p = m.Env.PySlice_New(m, o, R, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	r = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[117]))) = r
	if r == 0 {
		goto a
	}
	f = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	ak = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	s = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	t = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[124]))) = v
	if v == 0 {
		goto a
	}
	Y = m.G14
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	Z = m.G1
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[125]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[127]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[129]))) = A
	if A == 0 {
		goto a
	}
	e = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	B = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[135]))) = D
	if D == 0 {
		goto a
	}
	ag = m.G26
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	ah = m.G1
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[136]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	al = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[138]))) = G
	if G == 0 {
		goto a
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aj = m.G1
	H = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[139]))) = H
	if H != 0 {
		I = 0
		goto b
	}
a:
	I = -1
b:
	m.G0 = b + 16
	return I
}
func Fn9474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[140])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[140]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[141])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn9475(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn9559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[142])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[142]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[143])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn9560(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn9719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[144])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[144]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[145])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn9720(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn9776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G34
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+58378)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn9779(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn9764(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn9780(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[146])))
	if aG != aH {
		goto x
	}
	W = Fn9776(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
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
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G23
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G23
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn9769(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[147])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn9739(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn9763(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn9765(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn9765(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn9865(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[148])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[148]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[149])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn9866(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn9937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[150])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[150]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[151])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn9938(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn9955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[152])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[152]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[153])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn9956(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn10028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[154])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[154]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[155])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn10029(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn10095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, am, an, ao, ap, aq, c, B, ar, d, as, at, au, av, C int32
	var aw, D, p, E, q, r, F, G, s, H, ax, g, I, t, u, J int32
	var ay, K, v, f, az, aA, aB, k, w, L, x, N, aC, O, y, P int32
	var aD, Q, h, z, aE, A, aF, R, S, T, l, U, V, aG, aH, aI int32
	var W, aJ, aK, aL, i, X, Y, aM, Z, aa, ab, n, ac, ad, j, ae int32
	var af, aN, ag, ah, ai, o, aj, ak, e int32
	_ = aL
	al = m.G0
	b = al - 32
	m.G0 = b
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	if am == 0 {
		goto o
	}
	ao = m.G1
	ap = m.G34
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+58378)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	ar = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	if l1 == d {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if au&64 == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if -1 < C {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aw&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aF = Fn10098(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aF {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aj = Fn10084(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj != 1 {
		goto w
	}
	e = ak
	goto a
e:
	Fn10099(m, l1, l2, l3, 0)
	a = m.M
	goto v
u:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[156])))
	if aH != aI {
		goto x
	}
	W = Fn10095(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aN)
	e = j
	goto a
f:
	aE = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aE
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	ax = m.G23
	g = base.B2i32(d == ax)
	goto b
z:
	u = d + 16
	J = t
D:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ay {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aB&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aD = m.G23
	if f == aD {
		h = k
		goto d
	}
	goto c
L:
	Fn10089(m, l0)
	a = m.M
	goto e
x:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[157])))
	aL = m.Env.PyObject_GetOptionalAttr(m, c, aK, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	ab = 0
	n = Fn10046(m, i, b|4, aa+base.B2i32(l3 != ab)|-2147483648, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		j = n
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	ag = 0
	ah = Fn10083(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah == 1 {
		e = ai
		goto a
	}
	Fn10085(m, ah, ai, 0)
	a = m.M
	e = ag
	goto a
w:
	Fn10085(m, aj, ak, 0)
	a = m.M
	e = o
	goto a
}
func Fn10316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[158])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[158]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[159])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn10317(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn10370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G34
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+58378)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn10373(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn10360(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn10374(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[160])))
	if aG != aH {
		goto x
	}
	W = Fn10370(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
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
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G23
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G23
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn10365(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[161])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn10335(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn10359(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn10361(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn10361(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn10500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[162])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[162]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[163])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn10501(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn10583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[164])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[164]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[165])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn10584(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn10640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[166])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[166]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[167])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn10641(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn10730(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[168])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[168]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[169])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn10731(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn10804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, am, an, ao, ap, aq, c, B, ar, d, as, at, au, av, C int32
	var aw, D, p, E, q, r, F, G, s, H, ax, g, I, t, u, J int32
	var ay, K, v, f, az, aA, aB, k, w, L, x, N, aC, O, y, P int32
	var aD, Q, h, z, aE, A, aF, R, S, T, l, U, V, aG, aH, aI int32
	var W, aJ, aK, aL, i, X, Y, aM, Z, aa, ab, n, ac, ad, j, ae int32
	var af, aN, ag, ah, ai, o, aj, ak, e int32
	_ = aL
	al = m.G0
	b = al - 32
	m.G0 = b
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	if am == 0 {
		goto o
	}
	ao = m.G1
	ap = m.G34
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+58378)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	ar = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	if l1 == d {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if au&64 == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if -1 < C {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aw&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aF = Fn10807(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aF {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aj = Fn10790(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj != 1 {
		goto w
	}
	e = ak
	goto a
e:
	Fn10808(m, l1, l2, l3, 0)
	a = m.M
	goto v
u:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[170])))
	if aH != aI {
		goto x
	}
	W = Fn10804(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aN)
	e = j
	goto a
f:
	aE = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aE
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	ax = m.G23
	g = base.B2i32(d == ax)
	goto b
z:
	u = d + 16
	J = t
D:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ay {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aB&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aD = m.G23
	if f == aD {
		h = k
		goto d
	}
	goto c
L:
	Fn10795(m, l0)
	a = m.M
	goto e
x:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[171])))
	aL = m.Env.PyObject_GetOptionalAttr(m, c, aK, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	ab = 0
	n = Fn10766(m, i, b|4, aa+base.B2i32(l3 != ab)|-2147483648, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		j = n
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	ag = 0
	ah = Fn10789(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah == 1 {
		e = ai
		goto a
	}
	Fn10791(m, ah, ai, 0)
	a = m.M
	e = ag
	goto a
w:
	Fn10791(m, aj, ak, 0)
	a = m.M
	e = o
	goto a
}
func Fn11121(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[172])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[172]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[173])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn11122(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn11216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[174])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[174]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[175])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn11217(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn11287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, D, b, E, f, o, k, p, F, G, H, I, J, g, K, L int32
	var N, l, q, O, c, r, P, Q, R, h, S, T, U, s, t, V int32
	var W, u, v, w, x, d, i, y, z, j, A, B, C, e int32
	var X int64
	_, _, _ = N, R, U
	n = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	E = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	if l3 == n {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	o = l1 + l2<<2
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + 81627
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 107542
	S = m.G16
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+106922, b+16)
	a = m.M
a:
	C = m.G1
	Fn11234(m, C+81463, 25, C+1572)
	a = m.M
	e = 0
b:
	m.G0 = b + 80
	return e
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if j == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if i == 0 {
		e = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		e = d
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		e = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = d
	goto b
g:
	x = m.G1
	Fn11234(m, x+81463, 25, x+1572)
	a = m.M
	d = 0
	goto f
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
m:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	u = m.Env.PyObject_VectorcallMethod(m, W, b+72, int32(-2147483647), t)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto h
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if u != 0 {
		d = u
		goto f
	}
	goto g
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if c != 0 {
		goto l
	}
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 59616
	P = m.G17
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, r+67918, b)
	a = m.M
	goto g
e:
	if l2 != 1 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	goto d
i:
	H = m.G1
	I = Fn11281(m, l3, o, b+72, b+68, l2, f, H+81627)
	a = m.M
	if I < 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g + 81627
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g + 107542
	K = m.G16
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, g+106922, b+48)
	a = m.M
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	F = m.G1
	G = Fn11281(m, l3, o, b+72, b+68, l2, f, F+81627)
	a = m.M
	if 0 <= G {
		goto d
	}
	goto c
	goto c
}
func Fn11290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[178])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[178]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[179])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn11291(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn11384(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[180])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[180]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[181])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn11385(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn11473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[182])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[182]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[183])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn11474(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn11615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[184])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[184]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[185])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn11616(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn11691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[186])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[186]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[187])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn11692(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn11780(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[188])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[188]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[189])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn11781(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn11789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[190])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[190]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[191])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn11790(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn11861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G34
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+58378)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn11864(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn11847(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn11865(m, l1, l2, l3, 0)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[192])))
	if aG != aH {
		goto x
	}
	W = Fn11861(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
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
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G23
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G23
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn11852(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[193])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn11824(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn11846(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn11848(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn11848(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn12116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, J, b, K, s, t, w, L, N, d, g, O, P, Q, h, x int32
	var c, R, y, S, z, T, i, U, V, W, A, B, X, j, e, Y int32
	var Z, C, u, D, k, l, n, o, p, E, F, q, r, G, H, I int32
	var f int32
	var aa int64
	_, _ = Q, W
	v = 0
	J = m.G0
	b = J - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	K = m.G1
	aa = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	if l3 == v {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 96287
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 107542
	U = m.G16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, i+106922, b)
	a = m.M
a:
	I = m.G1
	Fn11831(m, I+96224, 549, I+1278)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
g:
	e = 0
	if j == e {
		o = e
		p = e
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = m.G33
	if Y != Z {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		k = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
	k = c
h:
	l = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if l != 0 {
		goto l
	}
	o = 0
	p = k
c:
	Fn11790(m, j)
	a = m.M
	Fn11790(m, p)
	a = m.M
	Fn11790(m, o)
	a = m.M
	E = m.G1
	Fn11831(m, E+96224, 550, E+1278)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		f = e
		goto b
	}
	q = F
	r = e
m:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		f = r
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	if H != 0 {
		f = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = r
	goto b
n:
	X = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	j = X
	goto g
o:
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
	R = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[195])))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(S)+72))
	if z == 0 {
		goto n
	}
	T = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	j = T
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	c = h
	goto d
f:
	L = m.G1
	N = Fn12017(m, l3, l1+l2<<2, b+64, b+76, l2, s, L+96287)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N < 0 {
		goto o
	}
	if l2 != 0 {
		c = d
		goto d
	}
	if d != 0 {
		c = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 96287
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 107542
	O = m.G16
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+106922, b+32)
	a = m.M
	goto a
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = j
	q = c
	r = n
	goto m
k:
	u = 0
	D = m.Env.PyObject_Str(m, c)
	a = m.M
	if D == u {
		o = u
		p = u
		goto c
	}
	k = D
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = k
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n != 0 {
		goto r
	}
	o = l
	p = 0
	goto c
}
func Fn12205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, f, Y, i, g, c, s, Z, aa, ab, t, ac, ad, u, v, w int32
	var j, ae, x, n, b, k, d, af, ag, y, ah, o, z, p, A, B int32
	var q, r, C, D, ai, aj, ak, E, F, G, H, I, J, K, l, L int32
	var N, al, O, P, am, an, ao, ap, Q, aq, R, ar, S, as, T, at int32
	var au, h, U, av, V, e, W int32
	_, _ = ab, ao
	X = m.G0
	f = X - 32
	m.G0 = f
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if Y != 0 {
		W = 0
		goto k
	}
	i = 0
	if l2 == i {
		h = i
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c != 0 {
		goto l
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 98732
	Z = m.G43
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, s+10711, f)
	a = m.M
	h = 0
b:
	Fn11790(m, h)
	a = m.M
	U = 0
	Fn11790(m, U)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if av == U {
		e = i
		goto a
	}
	V = m.G1
	Fn12039(m)
	a = m.M
	Fn11831(m, V+37302, 1338, V+1278)
	a = m.M
	e = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11842(m, l0)
	a = m.M
	W = e
k:
	m.G0 = f + 32
	return W
l:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = m.G11
	if t == ac {
		goto m
	}
	ad = m.G13
	if t != ad {
		goto n
	}
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u <= 1073741823 {
		goto o
	}
	n = 0
	b = c
	k = 0
e:
	d = n
p:
	if k != 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = m.G11
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if af != ag {
		goto r
	}
	if y <= d {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(ah+d<<2)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if z < 1073741824 {
		B = z
		q = o
		goto f
	}
	r = o
g:
	J = d + 1
	K = r
s:
	l = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = K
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
d:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if O != 0 {
		goto t
	}
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P + 59616
	am = m.G17
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, P+67918, f+16)
	a = m.M
h:
	h = b
	goto b
n:
	w = 0
	j = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if j == w {
		h = w
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	if x == 0 {
		h = j
		goto b
	}
	n = -1
	b = j
	k = x
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	v = 0
	n = v
	b = c
	k = v
	goto e
i:
	aq = m.G26
	R = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < R {
		goto u
	}
	ar = m.G26
	*(*int32)(unsafe.Add(a, uint32(ar))) = R + 1
u:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	as = m.G26
	if 1073741823 < S {
		e = as
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	at = m.G26
	if T != 0 {
		e = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	au = m.G26
	e = au
	goto a
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	G = m.G14
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		e = G
		goto a
	}
	I = m.G14
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	e = I
	goto a
q:
	C = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if C != 0 {
		J = d
		K = C
		goto s
	}
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto c
	}
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = Fn11854(m, D, aj)
	a = m.M
	if ak == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
	r = q
	goto g
r:
	if y <= d {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		r = p
		goto g
	}
	B = A
	q = p
	goto f
t:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = m.Env.PySequence_Contains(m, ap, O)
	a = m.M
	if Q < 0 {
		goto h
	}
	if Q != 1 {
		d = J
		goto p
	}
	goto i
	goto i
}
func Fn12206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, f, Y, i, g, c, s, Z, aa, ab, t, ac, ad, u, v, w int32
	var j, ae, x, n, b, k, d, af, ag, y, ah, o, z, p, A, B int32
	var q, r, C, D, ai, aj, ak, E, F, G, H, I, J, K, l, L int32
	var N, al, O, P, am, an, ao, ap, Q, aq, R, ar, S, as, T, at int32
	var au, h, U, av, V, e, W int32
	_, _ = ab, ao
	X = m.G0
	f = X - 32
	m.G0 = f
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if Y != 0 {
		W = 0
		goto k
	}
	i = 0
	if l2 == i {
		h = i
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c != 0 {
		goto l
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 98732
	Z = m.G43
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, s+10711, f)
	a = m.M
	h = 0
b:
	Fn11790(m, h)
	a = m.M
	U = 0
	Fn11790(m, U)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if av == U {
		e = i
		goto a
	}
	V = m.G1
	Fn12039(m)
	a = m.M
	Fn11831(m, V+37302, 1339, V+1278)
	a = m.M
	e = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11842(m, l0)
	a = m.M
	W = e
k:
	m.G0 = f + 32
	return W
l:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = m.G11
	if t == ac {
		goto m
	}
	ad = m.G13
	if t != ad {
		goto n
	}
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u <= 1073741823 {
		goto o
	}
	n = 0
	b = c
	k = 0
e:
	d = n
p:
	if k != 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = m.G11
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if af != ag {
		goto r
	}
	if y <= d {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(ah+d<<2)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if z < 1073741824 {
		B = z
		q = o
		goto f
	}
	r = o
g:
	J = d + 1
	K = r
s:
	l = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = K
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
d:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if O != 0 {
		goto t
	}
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P + 59616
	am = m.G17
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, P+67918, f+16)
	a = m.M
h:
	h = b
	goto b
n:
	w = 0
	j = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if j == w {
		h = w
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	if x == 0 {
		h = j
		goto b
	}
	n = -1
	b = j
	k = x
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	v = 0
	n = v
	b = c
	k = v
	goto e
i:
	aq = m.G14
	R = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < R {
		goto u
	}
	ar = m.G14
	*(*int32)(unsafe.Add(a, uint32(ar))) = R + 1
u:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	as = m.G14
	if 1073741823 < S {
		e = as
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	at = m.G14
	if T != 0 {
		e = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	au = m.G14
	e = au
	goto a
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	G = m.G26
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		e = G
		goto a
	}
	I = m.G26
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	e = I
	goto a
q:
	C = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if C != 0 {
		J = d
		K = C
		goto s
	}
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto c
	}
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = Fn11854(m, D, aj)
	a = m.M
	if ak == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
	r = q
	goto g
r:
	if y <= d {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		r = p
		goto g
	}
	B = A
	q = p
	goto f
t:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = m.Env.PySequence_Contains(m, ap, O)
	a = m.M
	if Q < 0 {
		goto h
	}
	if Q == 0 {
		d = J
		goto p
	}
	goto i
	goto i
}
func Fn12249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, J, b, K, s, t, w, L, N, d, g, O, P, Q, h, x int32
	var c, R, y, S, z, T, i, U, V, W, A, B, X, j, e, Y int32
	var Z, C, u, D, k, l, n, o, p, E, F, q, r, G, H, I int32
	var f int32
	var aa int64
	_, _ = Q, W
	v = 0
	J = m.G0
	b = J - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	K = m.G1
	aa = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	if l3 == v {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 96287
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 107542
	U = m.G16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, i+106922, b)
	a = m.M
a:
	I = m.G1
	Fn11831(m, I+96049, 2017, I+1278)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
g:
	e = 0
	if j == e {
		o = e
		p = e
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = m.G33
	if Y != Z {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		k = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
	k = c
h:
	l = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if l != 0 {
		goto l
	}
	o = 0
	p = k
c:
	Fn11790(m, j)
	a = m.M
	Fn11790(m, p)
	a = m.M
	Fn11790(m, o)
	a = m.M
	E = m.G1
	Fn11831(m, E+96049, 2018, E+1278)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		f = e
		goto b
	}
	q = F
	r = e
m:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		f = r
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	if H != 0 {
		f = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = r
	goto b
n:
	X = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	j = X
	goto g
o:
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
	R = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[195])))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(S)+72))
	if z == 0 {
		goto n
	}
	T = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	j = T
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	c = h
	goto d
f:
	L = m.G1
	N = Fn12017(m, l3, l1+l2<<2, b+64, b+76, l2, s, L+96287)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N < 0 {
		goto o
	}
	if l2 != 0 {
		c = d
		goto d
	}
	if d != 0 {
		c = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 96287
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 107542
	O = m.G16
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+106922, b+32)
	a = m.M
	goto a
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = j
	q = c
	r = n
	goto m
k:
	u = 0
	D = m.Env.PyObject_Str(m, c)
	a = m.M
	if D == u {
		o = u
		p = u
		goto c
	}
	k = D
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = k
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n != 0 {
		goto r
	}
	o = l
	p = 0
	goto c
}
func Fn12254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, f, Y, i, g, c, s, Z, aa, ab, t, ac, ad, u, v, w int32
	var j, ae, x, n, b, k, d, af, ag, y, ah, o, z, p, A, B int32
	var q, r, C, D, ai, aj, ak, E, F, G, H, I, J, K, l, L int32
	var N, al, O, P, am, an, ao, ap, Q, aq, R, ar, S, as, T, at int32
	var au, h, U, av, V, e, W int32
	_, _ = ab, ao
	X = m.G0
	f = X - 32
	m.G0 = f
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if Y != 0 {
		W = 0
		goto k
	}
	i = 0
	if l2 == i {
		h = i
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c != 0 {
		goto l
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 98732
	Z = m.G43
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, s+10711, f)
	a = m.M
	h = 0
b:
	Fn11790(m, h)
	a = m.M
	U = 0
	Fn11790(m, U)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if av == U {
		e = i
		goto a
	}
	V = m.G1
	Fn12039(m)
	a = m.M
	Fn11831(m, V+37302, 2063, V+1278)
	a = m.M
	e = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11842(m, l0)
	a = m.M
	W = e
k:
	m.G0 = f + 32
	return W
l:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = m.G11
	if t == ac {
		goto m
	}
	ad = m.G13
	if t != ad {
		goto n
	}
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u <= 1073741823 {
		goto o
	}
	n = 0
	b = c
	k = 0
e:
	d = n
p:
	if k != 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = m.G11
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if af != ag {
		goto r
	}
	if y <= d {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(ah+d<<2)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if z < 1073741824 {
		B = z
		q = o
		goto f
	}
	r = o
g:
	J = d + 1
	K = r
s:
	l = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = K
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
d:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if O != 0 {
		goto t
	}
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P + 59616
	am = m.G17
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, P+67918, f+16)
	a = m.M
h:
	h = b
	goto b
n:
	w = 0
	j = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if j == w {
		h = w
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	if x == 0 {
		h = j
		goto b
	}
	n = -1
	b = j
	k = x
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	v = 0
	n = v
	b = c
	k = v
	goto e
i:
	aq = m.G26
	R = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < R {
		goto u
	}
	ar = m.G26
	*(*int32)(unsafe.Add(a, uint32(ar))) = R + 1
u:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	as = m.G26
	if 1073741823 < S {
		e = as
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	at = m.G26
	if T != 0 {
		e = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	au = m.G26
	e = au
	goto a
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	G = m.G14
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		e = G
		goto a
	}
	I = m.G14
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	e = I
	goto a
q:
	C = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if C != 0 {
		J = d
		K = C
		goto s
	}
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto c
	}
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = Fn11854(m, D, aj)
	a = m.M
	if ak == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
	r = q
	goto g
r:
	if y <= d {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		r = p
		goto g
	}
	B = A
	q = p
	goto f
t:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = m.Env.PySequence_Contains(m, ap, O)
	a = m.M
	if Q < 0 {
		goto h
	}
	if Q != 1 {
		d = J
		goto p
	}
	goto i
	goto i
}
func Fn12258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, f, Y, i, g, c, s, Z, aa, ab, t, ac, ad, u, v, w int32
	var j, ae, x, n, b, k, d, af, ag, y, ah, o, z, p, A, B int32
	var q, r, C, D, ai, aj, ak, E, F, G, H, I, J, K, l, L int32
	var N, al, O, P, am, an, ao, ap, Q, aq, R, ar, S, as, T, at int32
	var au, h, U, av, V, e, W int32
	_, _ = ab, ao
	X = m.G0
	f = X - 32
	m.G0 = f
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if Y != 0 {
		W = 0
		goto k
	}
	i = 0
	if l2 == i {
		h = i
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c != 0 {
		goto l
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 98732
	Z = m.G43
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, s+10711, f)
	a = m.M
	h = 0
b:
	Fn11790(m, h)
	a = m.M
	U = 0
	Fn11790(m, U)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if av == U {
		e = i
		goto a
	}
	V = m.G1
	Fn12039(m)
	a = m.M
	Fn11831(m, V+37302, 2113, V+1278)
	a = m.M
	e = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11842(m, l0)
	a = m.M
	W = e
k:
	m.G0 = f + 32
	return W
l:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = m.G11
	if t == ac {
		goto m
	}
	ad = m.G13
	if t != ad {
		goto n
	}
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u <= 1073741823 {
		goto o
	}
	n = 0
	b = c
	k = 0
e:
	d = n
p:
	if k != 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = m.G11
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if af != ag {
		goto r
	}
	if y <= d {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(ah+d<<2)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if z < 1073741824 {
		B = z
		q = o
		goto f
	}
	r = o
g:
	J = d + 1
	K = r
s:
	l = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = K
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
d:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if O != 0 {
		goto t
	}
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P + 59616
	am = m.G17
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, P+67918, f+16)
	a = m.M
h:
	h = b
	goto b
n:
	w = 0
	j = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if j == w {
		h = w
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	if x == 0 {
		h = j
		goto b
	}
	n = -1
	b = j
	k = x
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	v = 0
	n = v
	b = c
	k = v
	goto e
i:
	aq = m.G26
	R = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < R {
		goto u
	}
	ar = m.G26
	*(*int32)(unsafe.Add(a, uint32(ar))) = R + 1
u:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	as = m.G26
	if 1073741823 < S {
		e = as
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	at = m.G26
	if T != 0 {
		e = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	au = m.G26
	e = au
	goto a
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	G = m.G14
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		e = G
		goto a
	}
	I = m.G14
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	e = I
	goto a
q:
	C = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if C != 0 {
		J = d
		K = C
		goto s
	}
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto c
	}
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = Fn11854(m, D, aj)
	a = m.M
	if ak == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
	r = q
	goto g
r:
	if y <= d {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		r = p
		goto g
	}
	B = A
	q = p
	goto f
t:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = m.Env.PySequence_Contains(m, ap, O)
	a = m.M
	if Q < 0 {
		goto h
	}
	if Q != 1 {
		d = J
		goto p
	}
	goto i
	goto i
}
func Fn12259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, f, Y, i, g, c, s, Z, aa, ab, t, ac, ad, u, v, w int32
	var j, ae, x, n, b, k, d, af, ag, y, ah, o, z, p, A, B int32
	var q, r, C, D, ai, aj, ak, E, F, G, H, I, J, K, l, L int32
	var N, al, O, P, am, an, ao, ap, Q, aq, R, ar, S, as, T, at int32
	var au, h, U, av, V, e, W int32
	_, _ = ab, ao
	X = m.G0
	f = X - 32
	m.G0 = f
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if Y != 0 {
		W = 0
		goto k
	}
	i = 0
	if l2 == i {
		h = i
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c != 0 {
		goto l
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 98732
	Z = m.G43
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, s+10711, f)
	a = m.M
	h = 0
b:
	Fn11790(m, h)
	a = m.M
	U = 0
	Fn11790(m, U)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if av == U {
		e = i
		goto a
	}
	V = m.G1
	Fn12039(m)
	a = m.M
	Fn11831(m, V+37302, 2114, V+1278)
	a = m.M
	e = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11842(m, l0)
	a = m.M
	W = e
k:
	m.G0 = f + 32
	return W
l:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = m.G11
	if t == ac {
		goto m
	}
	ad = m.G13
	if t != ad {
		goto n
	}
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u <= 1073741823 {
		goto o
	}
	n = 0
	b = c
	k = 0
e:
	d = n
p:
	if k != 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = m.G11
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if af != ag {
		goto r
	}
	if y <= d {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(ah+d<<2)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if z < 1073741824 {
		B = z
		q = o
		goto f
	}
	r = o
g:
	J = d + 1
	K = r
s:
	l = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = K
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
d:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if O != 0 {
		goto t
	}
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P + 59616
	am = m.G17
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, P+67918, f+16)
	a = m.M
h:
	h = b
	goto b
n:
	w = 0
	j = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if j == w {
		h = w
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	if x == 0 {
		h = j
		goto b
	}
	n = -1
	b = j
	k = x
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	v = 0
	n = v
	b = c
	k = v
	goto e
i:
	aq = m.G14
	R = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < R {
		goto u
	}
	ar = m.G14
	*(*int32)(unsafe.Add(a, uint32(ar))) = R + 1
u:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	as = m.G14
	if 1073741823 < S {
		e = as
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	at = m.G14
	if T != 0 {
		e = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	au = m.G14
	e = au
	goto a
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	G = m.G26
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		e = G
		goto a
	}
	I = m.G26
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	e = I
	goto a
q:
	C = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if C != 0 {
		J = d
		K = C
		goto s
	}
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto c
	}
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = Fn11854(m, D, aj)
	a = m.M
	if ak == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
	r = q
	goto g
r:
	if y <= d {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		r = p
		goto g
	}
	B = A
	q = p
	goto f
t:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = m.Env.PySequence_Contains(m, ap, O)
	a = m.M
	if Q < 0 {
		goto h
	}
	if Q == 0 {
		d = J
		goto p
	}
	goto i
	goto i
}
func Fn12286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[196])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[196]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[197])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn12287(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn12365(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[198])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[198]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[199])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn12366(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn12491(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[200])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[200]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[201])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn12492(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn12583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[202])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[202]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[203])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn12584(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+98735)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+70416)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+43789)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+91644, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49967)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+95873, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+10555)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+95938, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+21088)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+95119, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
