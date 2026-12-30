//go:build !arm64 && !amd64

package p138

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p137"
	"unsafe"
)

func Fn306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, t, f, b, n, u, K, v, o, w, L, x, p, y, N, z int32
	var A, B, q, O, r, g, C, d, h, D, s, E, i, F, j, k int32
	var l, G, H, e, I, J int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = 3
	f = int32(uint32(c)>>(uint(t)%32)) & t
	b = m.Env.PyTuple_New(m, f)
	a = m.M
	if b == 0 {
		return 0
	}
	if f == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		v = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = K
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	if f == 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		x = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = L
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	if f == 2 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		z = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = N
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
b:
	A = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if A != 0 {
		goto h
	}
	e = 0
a:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
h:
	B = 0
	if l4 == B {
		d = B
		goto c
	}
	q = 0
	O = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	r = O<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, q, r)
	a = m.M
	if g == q {
		e = q
		goto a
	}
	C = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if C != 0 {
		goto i
	}
	k = g
	l = 0
j:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		e = l
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		e = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = l
	goto a
c:
	h = 1
	D = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
	if d != 0 {
		goto k
	}
	E = s
l:
	i = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[1])))
	if l4 != 0 {
		goto m
	}
	F = s
n:
	j = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&h, int32(uint32(c)>>(uint(h)%32))&h, int32(uint32(c)>>2)&h, f, int32(0), int32(uint32(c)>>5)&1023, E, i, i, A, i, i, l2, l3, l3, int32(uint32(c)>>15)&255, F, s)
	a = m.M
	if j == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j)+120)) = 0
o:
	if d == 0 {
		e = j
		goto a
	}
	k = d
	l = j
	goto j
i:
	if r == 0 {
		d = g
		goto c
	}
	base.MemoryFill(m, C, int32(0), r)
	d = g
	goto c
k:
	E = d
	goto l
m:
	F = l4
	goto n
}
func Fn1671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1667(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn1673(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn1667(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1613(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn1917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1913(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn1919(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn1913(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1866(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn2061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2058(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn2063(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn2058(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2009(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn2212(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2214(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn2213(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn2214(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2172(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn2416(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2412(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn2418(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn2412(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2287(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn3112(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn3110(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn3150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3146(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn3152(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn3146(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3098(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn3287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3283(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn3288(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn3283(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3249(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn3445(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn3439(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn3483(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3479(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn3485(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn3479(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3405(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn3741(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn3739(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn3856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3852(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn3858(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn3852(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3802(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn4006(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[5])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn4001(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn4041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4037(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn4043(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn4037(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3965(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn4388(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[6])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn4386(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn4428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4424(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn4430(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn4424(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4369(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn4625(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[7])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn4629(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn4667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4663(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn4668(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn4663(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4580(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn5035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5031(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn5036(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn5031(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4992(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn5285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5281(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn5286(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn5281(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5209(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn5605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5601(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn5606(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn5601(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5557(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn5720(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[8])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn5717(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn5759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5755(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn5761(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn5755(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5690(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn6017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6013(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn6019(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn6013(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5956(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn6175(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[9])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn6179(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn6549(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[10])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn6546(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn6587(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6583(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn6589(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn6583(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6522(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn6815(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[11])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn6812(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn6854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6850(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn6856(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn6850(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6794(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn7062(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn7060(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn7103(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7099(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn7105(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn7099(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7023(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn7440(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[13])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn7436(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn7478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7474(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn7480(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn7474(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7422(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn7606(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[14])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn7610(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn7644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7640(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn7646(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn7640(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7588(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn7788(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[15])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn7787(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn7827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7823(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn7829(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn7823(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7773(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn7973(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[16])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn7972(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn8013(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8009(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn8015(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn8009(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7952(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn8192(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[17])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn8190(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn8232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8228(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn8234(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn8228(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8164(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn8471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8467(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn8473(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn8467(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8421(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn8627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8623(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn8629(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn8623(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8579(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn8781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8777(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn8782(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn8777(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8738(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn9241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9238(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn9243(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn9238(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9145(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn9663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, e, P, g, h, b, q, Q, R, S, r, s, o, t, u, T int32
	var U, p, v, j, w, x, f, V, W, y, z, A, B, C, D, E int32
	var c, X, i, F, Y, Z, aa, ab, ac, ad, ae, k, G, H, af, I int32
	var ag, J, ah, K, ai, aj, l, n, ak, L, d, N int32
	_, _ = S, aa
	O = m.G0
	e = O - 32
	m.G0 = e
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if P != 0 {
		N = 0
		goto i
	}
	g = 0
	if l2 == g {
		l = g
		n = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if b != 0 {
		goto j
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 117654
	Q = m.G27
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, q+11197, e)
	a = m.M
	r = 0
	l = r
	n = r
b:
	Fn9145(m, n)
	a = m.M
	Fn9145(m, l)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ak == 0 {
		d = g
		goto a
	}
	L = m.G1
	Fn9526(m)
	a = m.M
	Fn9193(m, L+33882, 1177, L+967)
	a = m.M
	d = g
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9221(m, l0)
	a = m.M
	N = d
i:
	m.G0 = e + 32
	return N
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 1
k:
	o = 0
	t = -1
l:
	u = t + 1
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T <= u {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(U+o)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
n:
	j = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	if j == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	if x != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	f = *(*int32)(unsafe.Add(a, uint32(h)+16))
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = m.G17
	if V != W {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		c = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	c = f
e:
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = *(*int32)(unsafe.Add(a, uint32(X)+60))
	if i != 0 {
		goto p
	}
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F + 56611
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, F+77819, e+16)
	a = m.M
	l = c
	n = b
	goto b
q:
	af = m.G30
	I = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < I {
		goto r
	}
	ag = m.G30
	*(*int32)(unsafe.Add(a, uint32(ag))) = I + 1
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = m.G30
	if 1073741823 < J {
		d = ah
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	ai = m.G30
	if K != 0 {
		d = ai
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aj = m.G30
	d = aj
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
	C = m.G31
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < D {
		d = C
		goto a
	}
	E = m.G31
	*(*int32)(unsafe.Add(a, uint32(E))) = D + 1
	d = E
	goto a
o:
	z = m.Env.PyObject_Str(m, f)
	a = m.M
	if z != 0 {
		c = z
		goto e
	}
	l = 0
	n = b
	goto b
p:
	ab = m.G5
	if c != ab {
		goto s
	}
	ac = m.G5
	if i != ac {
		goto g
	}
	k = 0
d:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if k == 0 {
		o = o + 4
		t = u
		goto l
	}
	goto q
g:
	k = 1
	goto d
s:
	ad = m.G5
	if i == ad {
		goto g
	}
	if c == i {
		k = 0
		goto d
	}
	ae = m.Env.PyUnicode_Equal(m, c, i)
	a = m.M
	k = base.B2i32(ae == 0)
	goto d
}
func Fn9673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, e, Q, R, r, S, T, U, s, V, l, W, g, t, u, X int32
	var Y, Z, v, c, aa, w, ab, x, ac, ad, d, j, y, ae, af, n int32
	var o, z, A, B, C, f, h, D, E, ag, ah, F, i, G, H, I int32
	var J, k, p, K, L, q, N, b, ai, O int32
	P = m.G0
	e = P - 16
	m.G0 = e
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if Q != 0 {
		goto h
	}
	R = m.G5
	if l2 == R {
		goto i
	}
	r = 1297
	if l2 == 0 {
		b = r
		goto a
	}
	S = m.G1
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+79133)
	a = m.M
	b = r
a:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ai == 0 {
		goto j
	}
	O = m.G1
	Fn9526(m)
	a = m.M
	Fn9193(m, O+69333, b, O+967)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9221(m, l0)
	a = m.M
h:
	m.G0 = e + 16
	return 0
i:
	s = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18])))
	l = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19])))
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, V, l, W)
	a = m.M
	if g == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = t + 1
	c = g
c:
	aa = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[20])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if x == 0 {
		goto l
	}
	ac = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	d = ac
m:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto n
	}
	if 1073741823 < j {
		goto d
	}
	y = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = m.G43
	if ae == af {
		goto o
	}
	f = 0
	h = d
	D = e + 12
	E = -2147483647
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah
	F = 0
	i = Fn9203(m, h, D, E, F)
	a = m.M
	if f == F {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	k = 1298
	if i == 0 {
		b = k
		goto a
	}
	p = 0
	Fn9242(m, i, p, p, p)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		b = k
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = k
	goto a
k:
	u = m.Env.PyErr_Occurred(m)
	a = m.M
	if u == 0 {
		goto f
	}
	X = m.G11
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_GivenExceptionMatches(m, u, Y)
	a = m.M
	if Z != 0 {
		goto q
	}
	b = 1298
	goto a
f:
	v = Fn9213(m, l)
	a = m.M
	if v != 0 {
		c = v
		goto c
	}
	b = 1298
	goto a
q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
l:
	ad = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	d = ad
	goto m
n:
	q = 1298
	if 1073741823 < j {
		b = q
		goto a
	}
	N = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = q
	goto a
o:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
r:
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
s:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	f = o
	h = n
	D = e + 8
	E = 2
	goto p
}
func Fn9814(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[22])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn9826(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn9855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9850(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn9857(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn9850(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9800(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn10085(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[23])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn10088(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn10176(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[24])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn10185(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn10266(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[25])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn10269(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn10302(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10298(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn10304(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn10298(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10236(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn10620(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[26])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn10629(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn10698(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[27])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn10705(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn10739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10735(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn10741(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn10735(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10685(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn10865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, D, b, E, l, n, p, F, G, e, h, H, I, J, i, q int32
	var d, K, r, L, s, N, j, O, P, Q, t, u, R, c, S, T int32
	var v, U, w, V, W, X, Y, f, x, y, z, g, A, B, C, k int32
	var Z int64
	_, _ = J, Q
	o = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	E = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	if l3 == o {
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
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 18264
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 125401
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+124823, b)
	a = m.M
a:
	C = m.G1
	Fn10708(m, C+18213, 308, C+1833)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if c == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = m.G20
	if S != T {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v <= U>>1 {
		goto m
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V+w<<2)))
	f = W
i:
	if f == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		g = f
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		g = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		k = g
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = g
	goto c
n:
	R = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = R
	goto g
o:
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
b:
	K = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[29])))
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if s == 0 {
		goto n
	}
	N = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = N
	goto g
e:
	if l2 != 1 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		d = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	d = i
	goto b
f:
	F = m.G1
	G = Fn10815(m, l3, l1+l2<<2, b+64, b+76, l2, l, F+18264)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < 0 {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 18264
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 125401
	H = m.G10
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+124823, b+32)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn10685(m, c)
	a = m.M
	z = m.G1
	Fn10708(m, z+18213, 309, z+1833)
	a = m.M
	g = 0
	goto d
l:
	Y = Fn10867(m, c)
	a = m.M
	f = Y
	goto i
m:
	X = Fn10866(m, c)
	a = m.M
	f = X
	goto i
}
func Fn10883(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[30])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn10891(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn10919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10915(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn10921(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn10915(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10873(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn11039(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[31])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn11037(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn11081(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11078(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn11083(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn11078(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11010(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn11363(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[32])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn11369(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn11617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11613(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn11619(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn11613(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11558(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn11759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, c, q, l, S, n, T, j, r, s, U, V, W, t, b, X int32
	var u, Y, Z, aa, ab, v, ac, ad, ae, af, ag, o, p, w, x, y int32
	var z, e, d, A, B, ah, h, C, D, E, F, G, H, I, J, k int32
	var K, L, f, g, N, O, i, P, Q int32
	var ai int64
	_, _ = aa, ae
	R = m.G0
	c = R - 32
	m.G0 = c
	q = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	S = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[33])))
	n = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[34])))
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, S, n, T)
	a = m.M
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		b = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
	b = j
d:
	X = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if X != 0 {
		goto j
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 12293
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, u+77819, c)
	a = m.M
	f = b
	g = 209
a:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		i = g
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		i = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
b:
	P = m.G1
	Fn11585(m, P+94799, i, P+1119)
	a = m.M
	Q = 0
k:
	m.G0 = c + 32
	return Q
i:
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s == 0 {
		goto e
	}
	U = m.G11
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_GivenExceptionMatches(m, s, V)
	a = m.M
	if W != 0 {
		goto l
	}
	i = 209
	goto b
e:
	t = Fn11588(m, n)
	a = m.M
	if t != 0 {
		b = t
		goto d
	}
	i = 209
	goto b
l:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ab == 0 {
		v = m.G1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = v + 43780
		ac = m.G15
		ad = *(*int32)(unsafe.Add(a, uint32(ac)))
		ae = m.Env.PyErr_Format(m, ad, v+77819, c+16)
		a = m.M
		f = b
		g = 210
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = m.G43
	if af == ag {
		goto m
	}
	e = b
	d = 0
	A = c + 24
	B = -2147483648
n:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	ai = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	ah = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[35])))
	if h == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
p:
	D = m.Env.PyObject_Vectorcall(m, e, A, B, h)
	a = m.M
	if d == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if D != 0 {
		Q = D
		goto k
	}
	i = 209
	goto b
m:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
q:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
r:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto h
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	e = o
	d = p
	A = c + 20
	B = 1
	goto n
o:
	k = 209
	if d == 0 {
		f = e
		g = k
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		f = e
		g = k
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		f = e
		g = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = e
	g = k
	goto a
}
func Fn11764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, c, q, l, S, n, T, j, r, s, U, V, W, t, b, X int32
	var u, Y, Z, aa, ab, v, ac, ad, ae, af, ag, o, p, w, x, y int32
	var z, e, d, A, B, ah, h, C, D, E, F, G, H, I, J, k int32
	var K, L, f, g, N, O, i, P, Q int32
	var ai int64
	_, _ = aa, ae
	R = m.G0
	c = R - 32
	m.G0 = c
	q = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	S = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[33])))
	n = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[34])))
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, S, n, T)
	a = m.M
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		b = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
	b = j
d:
	X = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if X != 0 {
		goto j
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 12293
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, u+77819, c)
	a = m.M
	f = b
	g = 222
a:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		i = g
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		i = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
b:
	P = m.G1
	Fn11585(m, P+117405, i, P+1119)
	a = m.M
	Q = 0
k:
	m.G0 = c + 32
	return Q
i:
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s == 0 {
		goto e
	}
	U = m.G11
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_GivenExceptionMatches(m, s, V)
	a = m.M
	if W != 0 {
		goto l
	}
	i = 222
	goto b
e:
	t = Fn11588(m, n)
	a = m.M
	if t != 0 {
		b = t
		goto d
	}
	i = 222
	goto b
l:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ab == 0 {
		v = m.G1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = v + 43780
		ac = m.G15
		ad = *(*int32)(unsafe.Add(a, uint32(ac)))
		ae = m.Env.PyErr_Format(m, ad, v+77819, c+16)
		a = m.M
		f = b
		g = 223
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = m.G43
	if af == ag {
		goto m
	}
	e = b
	d = 0
	A = c + 24
	B = -2147483648
n:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	ai = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	ah = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[35])))
	if h == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
p:
	D = m.Env.PyObject_Vectorcall(m, e, A, B, h)
	a = m.M
	if d == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if D != 0 {
		Q = D
		goto k
	}
	i = 222
	goto b
m:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
q:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
r:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto h
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	e = o
	d = p
	A = c + 20
	B = 1
	goto n
o:
	k = 222
	if d == 0 {
		f = e
		g = k
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		f = e
		g = k
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		f = e
		g = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = e
	g = k
	goto a
}
func Fn11811(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G22
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11807(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn11813(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn11807(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G14
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11767(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn12345(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[36])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn12350(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn12490(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[37])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn12500(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn12581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, H, b, I, p, q, t, J, K, d, f, L, N, O, g, u int32
	var c, P, v, Q, w, R, h, S, T, U, x, y, V, i, j, W int32
	var z, X, A, Y, Z, k, B, l, r, C, D, n, o, E, F, G int32
	var e int32
	var aa int64
	_, _ = O, U
	s = 0
	H = m.G0
	b = H - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	I = m.G1
	aa = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	if l3 == s {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 22979
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 125401
	S = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+124823, b)
	a = m.M
a:
	G = m.G1
	Fn12493(m, G+22942, 313, G+874)
	a = m.M
	e = 0
b:
	m.G0 = b + 80
	return e
f:
	j = 0
	if i == j {
		r = j
		goto g
	}
	W = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[40])))
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if A == 0 {
		goto j
	}
	Y = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	k = Y
k:
	B = 0
	if k == B {
		r = B
		goto g
	}
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l != 0 {
		goto l
	}
	r = k
g:
	Fn12479(m, i)
	a = m.M
	Fn12479(m, r)
	a = m.M
	C = m.G1
	Fn12493(m, C+22942, 314, C+874)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		e = j
		goto b
	}
	n = j
	o = D
m:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		e = n
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	if F != 0 {
		e = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = n
	goto b
n:
	V = m.Env.PyObject_GetAttr(m, c, v)
	a = m.M
	i = V
	goto f
o:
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
c:
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[39])))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if w == 0 {
		goto n
	}
	R = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	i = R
	goto f
d:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	c = g
	goto c
e:
	J = m.G1
	K = Fn12534(m, l3, l1+l2<<2, b+64, b+76, l2, p, J+22979)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K < 0 {
		goto o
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 22979
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 125401
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+124823, b+32)
	a = m.M
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < t {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = i
	n = l
	o = c
	goto m
j:
	Z = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	k = Z
	goto k
}
func Fn13337(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[41])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn13347(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn13452(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[42])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn13451(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn13792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, J, b, K, p, q, w, r, L, N, d, g, O, P, Q, h int32
	var x, c, R, y, S, z, T, i, U, V, W, A, B, X, j, e int32
	var k, l, s, t, C, D, u, E, Y, F, n, o, G, H, I, f int32
	var Z int64
	_, _ = Q, W
	v = 0
	J = m.G0
	b = J - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	K = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	if l3 == v {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 115055
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 125401
	U = m.G10
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, i+124823, b)
	a = m.M
a:
	I = m.G1
	Fn13705(m, I+114940, 155, I+2899)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
f:
	e = 0
	if j == e {
		s = e
		t = e
		goto g
	}
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k != 0 {
		goto k
	}
	s = 0
	t = j
g:
	Fn13684(m, t)
	a = m.M
	Fn13684(m, s)
	a = m.M
	C = m.G1
	Fn13705(m, C+114940, 156, C+2899)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		n = D
		o = e
		goto h
	}
	f = e
	goto b
l:
	X = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	j = X
	goto f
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
	R = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[44])))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(S)+72))
	if z == 0 {
		goto l
	}
	T = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	j = T
	goto f
d:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	c = h
	goto c
e:
	r = 0
	L = m.G1
	N = Fn13751(m, l3, l1+l2<<2, b+64, r, b+76, l2, p, L+115055, r)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N < r {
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 115055
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 125401
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+124823, b+32)
	a = m.M
	goto a
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto e
h:
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		f = o
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		f = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = o
	goto b
p:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		F = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = Y
q:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = F
	n = c
	o = l
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = j
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l != 0 {
		goto p
	}
	s = k
	t = 0
	goto g
}
func Fn13811(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[45])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn13817(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn13905(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[46])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn13911(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn13999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, I, b, J, p, q, v, K, L, d, g, N, O, P, h, w int32
	var c, Q, x, R, y, S, i, T, U, V, z, A, W, j, e, k int32
	var l, r, s, B, C, t, D, X, E, n, o, F, G, H, f int32
	var Y int64
	_, _ = P, V
	u = 0
	I = m.G0
	b = I - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	J = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	if l3 == u {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 115055
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 125401
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, i+124823, b)
	a = m.M
a:
	H = m.G1
	Fn13916(m, H+115017, 132, H+1791)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
f:
	e = 0
	if j == e {
		r = e
		s = e
		goto g
	}
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k != 0 {
		goto k
	}
	r = 0
	s = j
g:
	Fn13893(m, s)
	a = m.M
	Fn13893(m, r)
	a = m.M
	B = m.G1
	Fn13916(m, B+115017, 133, B+1791)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C != 0 {
		n = C
		o = e
		goto h
	}
	f = e
	goto b
l:
	W = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	j = W
	goto f
m:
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
c:
	Q = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[48])))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if y == 0 {
		goto l
	}
	S = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	j = S
	goto f
d:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	c = h
	goto c
e:
	K = m.G1
	L = Fn13962(m, l3, l1+l2<<2, b+64, b+76, l2, p, K+115055)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L < 0 {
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 115055
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 125401
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, g+124823, b+32)
	a = m.M
	goto a
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto e
h:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		f = o
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		f = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = o
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		E = t
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = X
q:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = E
	n = c
	o = l
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = j
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l != 0 {
		goto p
	}
	r = k
	s = 0
	goto g
}
func Fn14058(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[49])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn14063(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+80606)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
