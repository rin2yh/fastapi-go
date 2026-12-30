//go:build !arm64 && !amd64

package p132

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p131"
	"unsafe"
)

func Fn731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, D, am, i, E, r, F, s, G, t, an, ao, u, H, v int32
	var I, j, ap, aq, ar, w, as, at, J, x, y, K, au, L, N, z int32
	var e, f, av, aw, ax, ay, O, c, A, P, B, C, az, aA, d, Q int32
	var aB, aC, k, R, S, T, U, V, W, X, Y, Z, aa, ab, g, l int32
	var ac, ad, ae, af, h, n, aD, aE, aF, o, ag, ah, p, ai, aj, ak int32
	var q int32
	var aG int64
	_, _ = ar, aF
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto i
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21920
	ap = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+104287, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ak = m.G1
	Fn543(m, ak+95456, 584, ak+1637)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21920
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+104287, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto u
	}
	P = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	B = P
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	d = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if d == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
w:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[5])))
	k = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483647), d)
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
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		g = X
		goto n
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	g = Z
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		q = g
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	J = (2 - l2) & 3
	if J == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 56 + l2<<2
	K = J
y:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		h = x
		goto a
	}
	L = x + 1
	N = K + -1
	if N != 0 {
		x = L
		y = y + 4
		K = N
		goto y
	}
	z = L
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = z
	f = b + 56 + z<<2
z:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		h = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	w = 0
	as = m.G1
	at = Fn672(m, l3, E, b+64, w, b+56, l2, i, as+96072, w)
	a = m.M
	if at < w {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	an = m.G1
	ao = Fn672(m, l3, E, b+64, t, b+56, l2, i, an+96072, t)
	a = m.M
	if ao < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	O = e + 4
	if O != 2 {
		e = O
		f = f + 16
		goto z
	}
	goto d
e:
	ab = m.G1
	Fn543(m, ab+95456, 586, ab+1637)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < B {
		goto e
	}
	aa = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, D, am, i, E, r, F, s, G, t, an, ao, u, H, v int32
	var I, j, ap, aq, ar, w, as, at, J, x, y, K, au, L, N, z int32
	var e, f, av, aw, ax, ay, O, c, A, P, B, C, az, aA, d, Q int32
	var aB, aC, k, R, S, T, U, V, W, X, Y, Z, aa, ab, g, l int32
	var ac, ad, ae, af, h, n, aD, aE, aF, o, ag, ah, p, ai, aj, ak int32
	var q int32
	var aG int64
	_, _ = ar, aF
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto i
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21920
	ap = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+104287, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ak = m.G1
	Fn543(m, ak+95689, 611, ak+1637)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21920
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+104287, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto u
	}
	P = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	B = P
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	d = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if d == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
w:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[5])))
	k = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483647), d)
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
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		g = X
		goto n
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	g = Z
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		q = g
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	J = (2 - l2) & 3
	if J == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 56 + l2<<2
	K = J
y:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		h = x
		goto a
	}
	L = x + 1
	N = K + -1
	if N != 0 {
		x = L
		y = y + 4
		K = N
		goto y
	}
	z = L
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = z
	f = b + 56 + z<<2
z:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		h = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	w = 0
	as = m.G1
	at = Fn672(m, l3, E, b+64, w, b+56, l2, i, as+96072, w)
	a = m.M
	if at < w {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	an = m.G1
	ao = Fn672(m, l3, E, b+64, t, b+56, l2, i, an+96072, t)
	a = m.M
	if ao < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	O = e + 4
	if O != 2 {
		e = O
		f = f + 16
		goto z
	}
	goto d
e:
	ab = m.G1
	Fn543(m, ab+95689, 613, ab+1637)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < B {
		goto e
	}
	aa = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, D, am, i, E, r, F, s, G, t, an, ao, u, H, v int32
	var I, j, ap, aq, ar, w, as, at, J, x, y, K, au, L, N, z int32
	var e, f, av, aw, ax, ay, O, c, A, P, B, C, az, aA, d, Q int32
	var aB, aC, k, R, S, T, U, V, W, X, Y, Z, aa, ab, g, l int32
	var ac, ad, ae, af, h, n, aD, aE, aF, o, ag, ah, p, ai, aj, ak int32
	var q int32
	var aG int64
	_, _ = ar, aF
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto i
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21920
	ap = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+104287, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ak = m.G1
	Fn543(m, ak+95256, 635, ak+1637)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21920
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+104287, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto u
	}
	P = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	B = P
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	d = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if d == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
w:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[5])))
	k = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483647), d)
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
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		g = X
		goto n
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	g = Z
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		q = g
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	J = (2 - l2) & 3
	if J == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 56 + l2<<2
	K = J
y:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		h = x
		goto a
	}
	L = x + 1
	N = K + -1
	if N != 0 {
		x = L
		y = y + 4
		K = N
		goto y
	}
	z = L
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = z
	f = b + 56 + z<<2
z:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		h = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	w = 0
	as = m.G1
	at = Fn672(m, l3, E, b+64, w, b+56, l2, i, as+96072, w)
	a = m.M
	if at < w {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	an = m.G1
	ao = Fn672(m, l3, E, b+64, t, b+56, l2, i, an+96072, t)
	a = m.M
	if ao < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	O = e + 4
	if O != 2 {
		e = O
		f = f + 16
		goto z
	}
	goto d
e:
	ab = m.G1
	Fn543(m, ab+95256, 637, ab+1637)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < B {
		goto e
	}
	aa = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, D, am, i, E, r, F, s, G, t, an, ao, u, H, v int32
	var I, j, ap, aq, ar, w, as, at, J, x, y, K, au, L, N, z int32
	var e, f, av, aw, ax, ay, O, c, A, P, B, C, az, aA, d, Q int32
	var aB, aC, k, R, S, T, U, V, W, X, Y, Z, aa, ab, g, l int32
	var ac, ad, ae, af, h, n, aD, aE, aF, o, ag, ah, p, ai, aj, ak int32
	var q int32
	var aG int64
	_, _ = ar, aF
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto i
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21920
	ap = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+104287, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ak = m.G1
	Fn543(m, ak+95993, 659, ak+1637)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21920
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+104287, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto u
	}
	P = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	B = P
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	d = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if d == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
w:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[5])))
	k = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483647), d)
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
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		g = X
		goto n
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	g = Z
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		q = g
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	J = (2 - l2) & 3
	if J == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 56 + l2<<2
	K = J
y:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		h = x
		goto a
	}
	L = x + 1
	N = K + -1
	if N != 0 {
		x = L
		y = y + 4
		K = N
		goto y
	}
	z = L
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = z
	f = b + 56 + z<<2
z:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		h = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	w = 0
	as = m.G1
	at = Fn672(m, l3, E, b+64, w, b+56, l2, i, as+96072, w)
	a = m.M
	if at < w {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	an = m.G1
	ao = Fn672(m, l3, E, b+64, t, b+56, l2, i, an+96072, t)
	a = m.M
	if ao < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	O = e + 4
	if O != 2 {
		e = O
		f = f + 16
		goto z
	}
	goto d
e:
	ab = m.G1
	Fn543(m, ab+95993, 661, ab+1637)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < B {
		goto e
	}
	aa = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, D, am, i, E, r, F, s, G, t, an, ao, u, H, v int32
	var I, j, ap, aq, ar, w, as, at, J, x, y, K, au, L, N, z int32
	var e, f, av, aw, ax, ay, O, c, A, P, B, C, az, aA, d, Q int32
	var aB, aC, k, R, S, T, U, V, W, X, Y, Z, aa, ab, g, l int32
	var ac, ad, ae, af, h, n, aD, aE, aF, o, ag, ah, p, ai, aj, ak int32
	var q int32
	var aG int64
	_, _ = ar, aF
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto i
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21920
	ap = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+104287, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ak = m.G1
	Fn543(m, ak+95793, 681, ak+1637)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21920
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+104287, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto u
	}
	P = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	B = P
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	d = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if d == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
w:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[5])))
	k = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483647), d)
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
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		g = X
		goto n
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	g = Z
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		q = g
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	J = (2 - l2) & 3
	if J == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 56 + l2<<2
	K = J
y:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		h = x
		goto a
	}
	L = x + 1
	N = K + -1
	if N != 0 {
		x = L
		y = y + 4
		K = N
		goto y
	}
	z = L
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = z
	f = b + 56 + z<<2
z:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		h = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	w = 0
	as = m.G1
	at = Fn672(m, l3, E, b+64, w, b+56, l2, i, as+96072, w)
	a = m.M
	if at < w {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	an = m.G1
	ao = Fn672(m, l3, E, b+64, t, b+56, l2, i, an+96072, t)
	a = m.M
	if ao < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	O = e + 4
	if O != 2 {
		e = O
		f = f + 16
		goto z
	}
	goto d
e:
	ab = m.G1
	Fn543(m, ab+95793, 683, ab+1637)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < B {
		goto e
	}
	aa = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn1065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, az, b, c, aA, aB, I, aC, aD, aE, J, e, K, aF, aG, aH int32
	var aI, L, aJ, aK, aL, N, aM, aN, O, aO, P, Q, R, S, j, w int32
	var T, aP, aQ, x, y, U, V, aR, o, p, l, z, A, W, X, B int32
	var aS, aT, aU, Y, Z, aa, d, C, D, q, aV, r, aW, ab, ac, ad int32
	var aX, E, aY, n, ae, af, aZ, a0, a1, ag, F, i, k, a2, a3, ah int32
	var ai, h, aj, ak, al, am, a4, a5, a6, a7, s, an, ao, ap, aq, a8 int32
	var t, ar, as, at, au, av, aw, ax, f, g, a9, u, ba, ay, v, G int32
	_, _ = aH, aL
	H = 0
	az = m.G0
	b = az - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aA {
	case 0:
		goto r
	case 1:
		goto s
	default:
		G = H
	}
f:
	m.G0 = b + 32
	return G
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn882(m, l0)
	a = m.M
	G = v
	goto f
a:
	Fn836(m, g)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn836(m, a9)
	a = m.M
	Fn836(m, f)
	a = m.M
	u = 0
	Fn836(m, u)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ba == u {
		v = u
		goto b
	}
	ay = m.G1
	Fn1063(m)
	a = m.M
	Fn868(m, ay+26603, 962, ay+2649)
	a = m.M
	v = u
	goto b
g:
	q = 0
	aV = Fn1027(m, d, D, b+24, q, b+20, C)
	a = m.M
	switch aV + 1 {
	case 0:
		f = q
		g = d
		goto a
	case 1:
		goto t
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW
	if r == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	ad = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[10])))
	E = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[11])))
	aY = *(*int32)(unsafe.Add(a, uint32(E)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aX, E, aY)
	a = m.M
	if n == 0 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	i = n
w:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = m.G31
	if a2 != a3 {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		h = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 1
	h = k
h:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+52))
	al = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	if al == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if am == 0 {
		goto i
	}
	a4 = m.T0[am].(func(*base.Module, int32, int32) int32)(m, i, h)
	a = m.M
	s = a4
j:
	if s != 0 {
		goto y
	}
	f = h
	g = d
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = Y
	C = Z
	D = aa
	goto g
l:
	Y = j
	Z = S
	aa = 0
	goto k
s:
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aS
	if l2 == B {
		f = B
		g = X
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = X
	C = aT
	D = aU
	goto g
r:
	aB = m.G5
	if l2 == aB {
		goto z
	}
	I = 0
	if l2 == I {
		goto A
	}
	aC = m.G1
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+27013)
	a = m.M
A:
	f = 0
	g = I
	goto a
z:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = K + 97487
		aF = m.G38
		aG = *(*int32)(unsafe.Add(a, uint32(aF)))
		aH = m.Env.PyErr_Format(m, aG, K+7505, b)
		a = m.M
		f = 0
		g = J
		goto a
	}
	aI = m.G5
	if e != aI {
		goto B
	}
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L + 18896
	aJ = m.G4
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, L+104538, b+16)
	a = m.M
C:
	W = 0
	f = W
	g = W
	goto a
B:
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = m.G11
	aN = m.G1
	if N == aM {
		goto D
	}
	O = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[12])))
	aO = m.G33
	if N != aO {
		goto E
	}
D:
	P = m.Env.PyDict_Size(m, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q <= 1073741823 {
		goto F
	}
	l = e
	z = 1
	A = P
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l != 0 {
		Y = l
		Z = z
		aa = A
		goto k
	}
	goto C
E:
	if O == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	S = 0
	j = m.Env.PyObject_VectorcallMethod(m, O, b+28, int32(-2147483647), S)
	a = m.M
	if j != 0 {
		goto H
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	f = w
	g = w
	goto a
F:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + R
	l = e
	z = R
	A = P
	goto m
c:
	l = o
	z = 0
	A = p
	goto m
G:
	aR = m.Env.PyObject_GetIter(m, e)
	a = m.M
	o = aR
	p = 0
	goto c
H:
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = m.G31
	if T == aP {
		goto l
	}
	aQ = m.G32
	if T == aQ {
		goto l
	}
	x = m.Env.PyObject_GetIter(m, j)
	a = m.M
	y = 0
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		o = x
		p = y
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		o = x
		p = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = x
	p = y
	goto c
t:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		v = av
		goto b
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	v = ax
	goto b
u:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto o
	}
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, af, a0)
	a = m.M
	if a1 != 0 {
		goto I
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	f = ag
	g = d
	goto a
o:
	F = Fn871(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	if F == 0 {
		f = q
		g = d
		goto a
	}
	i = F
	goto w
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
x:
	ai = m.Env.PySequence_Tuple(m, k)
	a = m.M
	if ai == 0 {
		f = q
		g = d
		goto a
	}
	h = ai
	goto h
i:
	if ak == 0 {
		goto J
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if a5 != 0 {
		a6 = Fn872(m, i, h)
		a = m.M
		s = a6
		goto j
	}
J:
	a7 = Fn873(m, i, h)
	a = m.M
	s = a7
	goto j
y:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a8
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = s
	goto f
}
func Fn1461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, ax, ay, H, t, az, aA, aB, aC, I, u, aD, J, aE, aF, d int32
	var e, f, aG, aH, aI, aJ, K, v, L, aK, w, aL, g, N, O, aM int32
	var aN, aO, P, x, Q, aP, y, aQ, h, R, S, aR, aS, aT, T, z int32
	var U, aU, A, aV, i, V, W, aW, aX, aY, X, Y, Z, aa, B, k int32
	var ab, ac, C, l, ad, ae, D, n, af, ag, ah, ai, aj, aZ, ak, a0 int32
	var E, a1, o, al, am, a2, a3, a4, an, a5, F, a6, p, ao, ap, a7 int32
	var a8, a9, aq, G, ar, j, q, as, at, b, c, r, ba, au, s, av int32
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aw {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	default:
		av = 0
	}
v:
	return av
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1241(m, l0)
	a = m.M
	av = s
	goto v
a:
	r = 0
	Fn1174(m, r)
	a = m.M
	Fn1174(m, c)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ba == r {
		s = r
		goto b
	}
	au = m.G1
	Fn1446(m)
	a = m.M
	Fn1222(m, au+84134, b, au+1806)
	a = m.M
	s = r
	goto b
k:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto l
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aZ = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[14])))
	if ah == 0 {
		goto w
	}
	a0 = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[16])))
	a1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, ak, E, a1)
	a = m.M
	if o == 0 {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= al {
		j = o
		goto c
	}
	G = o
	ar = al
y:
	*(*int32)(unsafe.Add(a, uint32(G))) = ar + 1
	j = G
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return j
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	return D
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	return C
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	return B
u:
	if l2 != 0 {
		goto z
	}
	b = 303
	c = 0
	goto a
t:
	z = 0
	if l2 != 0 {
		goto A
	}
	b = 302
	c = z
	goto a
s:
	x = 0
	if l2 != 0 {
		goto B
	}
	b = 301
	c = x
	goto a
r:
	v = 0
	if l2 != 0 {
		goto C
	}
	b = 300
	c = v
	goto a
q:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = m.G5
	if l2 == ay {
		goto D
	}
	H = 298
	t = 0
	if l2 == t {
		b = H
		c = t
		goto a
	}
	az = m.G1
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.Env.PyErr_SetString(m, aB, az+27013)
	a = m.M
	b = H
	c = t
	goto a
D:
	aC = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[13])))
	u = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if J == 0 {
		goto E
	}
	aE = m.T0[J].(func(*base.Module, int32, int32) int32)(m, u, I)
	a = m.M
	d = aE
F:
	e = 300
	f = 0
	if d == f {
		b = e
		c = f
		goto a
	}
	aG = m.G9
	if d == aG {
		goto m
	}
	aH = m.G10
	if d == aH {
		goto m
	}
	aI = m.G5
	if d != aI {
		goto G
	}
m:
	aJ = m.G9
	ah = base.B2i32(d == aJ)
	goto k
E:
	aF = m.Env.PyObject_GetAttr(m, u, I)
	a = m.M
	d = aF
	goto F
G:
	K = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= K {
		ah = K
		goto k
	}
	b = e
	c = d
	goto a
C:
	L = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[14])))
	w = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[17])))
	aL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aK, w, aL)
	a = m.M
	if g == 0 {
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		D = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	D = g
	goto e
H:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto n
	}
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, O, aN)
	a = m.M
	if aO != 0 {
		goto I
	}
	b = 301
	c = v
	goto a
n:
	P = Fn1225(m, w)
	a = m.M
	if P != 0 {
		D = P
		goto e
	}
	b = 301
	c = v
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
B:
	Q = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[14])))
	y = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[18])))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aP, y, aQ)
	a = m.M
	if h == 0 {
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		C = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
	C = h
	goto g
J:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto o
	}
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, S, aS)
	a = m.M
	if aT != 0 {
		goto K
	}
	b = 302
	c = x
	goto a
o:
	T = Fn1225(m, y)
	a = m.M
	if T != 0 {
		C = T
		goto g
	}
	b = 302
	c = x
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
A:
	U = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[14])))
	A = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[19])))
	aV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aU, A, aV)
	a = m.M
	if i == 0 {
		goto L
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		B = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	B = i
	goto i
L:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto p
	}
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, W, aX)
	a = m.M
	if aY != 0 {
		goto M
	}
	b = 303
	c = z
	goto a
p:
	X = Fn1225(m, A)
	a = m.M
	if X != 0 {
		B = X
		goto i
	}
	b = 303
	c = z
	goto a
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
z:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		s = Y
		goto b
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	s = aa
	goto b
w:
	a5 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[15])))
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, ak, F, a6)
	a = m.M
	if p == 0 {
		goto N
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if ao < 1073741824 {
		G = p
		ar = ao
		goto y
	}
	j = p
	goto c
x:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto O
	}
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, am, a3)
	a = m.M
	if a4 == 0 {
		b = e
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	an = Fn1225(m, E)
	a = m.M
	if an == 0 {
		b = e
		c = f
		goto a
	}
	j = an
	goto c
N:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto P
	}
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ap, a8)
	a = m.M
	if a9 == 0 {
		b = e
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aq = Fn1225(m, F)
	a = m.M
	if aq == 0 {
		b = e
		c = f
		goto a
	}
	j = aq
	goto c
}
func Fn1543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, D, E, l, F, G, H, I, n, h, J, o, K, L, i, d int32
	var p, q, r, N, j, O, c, s, t, P, Q, R, u, v, w, x int32
	var k, e, y, z, b, f, S, A, g, B int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch C {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
		B = 0
	}
j:
	return B
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1241(m, l0)
	a = m.M
	B = g
	goto j
a:
	f = 0
	Fn1174(m, f)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if S == f {
		g = f
		goto b
	}
	A = m.G1
	Fn1446(m)
	a = m.M
	Fn1222(m, A+84134, b, A+1806)
	a = m.M
	g = f
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	return k
i:
	if l2 != 0 {
		goto k
	}
	b = 901
	goto a
h:
	if l2 != 0 {
		goto l
	}
	b = 900
	goto a
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = m.G5
	if l2 == E {
		goto m
	}
	l = 898
	if l2 == 0 {
		b = l
		goto a
	}
	F = m.G1
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+27013)
	a = m.M
	b = l
	goto a
m:
	I = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[20])))
	h = *(*int32)(unsafe.Add(a, uint32(D)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = *(*int32)(unsafe.Add(a, uint32(J)+72))
	if o == 0 {
		goto n
	}
	K = m.T0[o].(func(*base.Module, int32, int32) int32)(m, h, n)
	a = m.M
	i = K
o:
	if i != 0 {
		goto p
	}
	b = 900
	goto a
n:
	L = m.Env.PyObject_GetAttr(m, h, n)
	a = m.M
	i = L
	goto o
p:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return i
l:
	r = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[21])))
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = m.Env.X_PyDict_GetItem_KnownHash(m, N, j, O)
	a = m.M
	if c == 0 {
		goto q
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	k = c
	goto c
q:
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t == 0 {
		goto f
	}
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_GivenExceptionMatches(m, t, Q)
	a = m.M
	if R != 0 {
		goto r
	}
	b = 901
	goto a
f:
	u = Fn1225(m, j)
	a = m.M
	if u != 0 {
		k = u
		goto c
	}
	b = 901
	goto a
r:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
k:
	v = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		g = v
		goto b
	}
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(x))) = w + 1
	g = x
	goto b
}
func Fn2029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aI, k, c, aJ, aK, Q, aL, aM, aN, aO, R, E, aP, S, aQ, aR int32
	var f, d, T, U, V, aS, aT, W, X, Y, v, aU, Z, aV, F, w int32
	var x, y, aa, ab, G, aW, aX, l, b, g, h, aY, aZ, ac, a0, H int32
	var ad, I, ae, J, af, K, ag, ah, a1, a2, a3, ai, aj, ak, al, am int32
	var an, L, z, ao, ap, j, aq, ar, a4, a5, e, as, at, au, a6, a7 int32
	var a8, a9, av, aw, ax, ay, N, az, ba, aA, A, aB, aC, n, o, p int32
	var q, r, s, aD, aE, t, u, B, C, aF, aG, i, O, bb, aH, D int32
	var P int32
	aI = m.G0
	k = aI - 16
	m.G0 = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aJ {
	case 0:
		goto t
	case 1:
		goto u
	default:
		P = 0
	}
j:
	m.G0 = k + 16
	return P
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1830(m, l0)
	a = m.M
	P = D
	goto j
a:
	O = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bb == O {
		D = O
		goto c
	}
	aH = m.G1
	Fn2002(m)
	a = m.M
	Fn1817(m, aH+89470, i, aH+1609)
	a = m.M
	D = O
	goto c
k:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		i = C
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		i = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	i = C
	goto a
d:
	if t == 0 {
		i = u
		goto a
	}
	B = t
	C = u
	goto k
g:
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		t = q
		u = r
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		t = q
		u = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	t = q
	u = r
	goto d
e:
	if p == 0 {
		t = n
		u = o
		goto d
	}
	q = n
	r = o
	s = p
	goto g
b:
	h = l
v:
	if g != 0 {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = m.G32
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aY != aZ {
		goto x
	}
	if ac <= h {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(a0+h<<2)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if ad < 1073741824 {
		J = H
		af = ad
		goto l
	}
	K = H
m:
	an = K
	L = h + 1
y:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	if z == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aq + 1
z:
	ar = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	e = m.Env.PyObject_VectorcallMethod(m, a5, k+8, int32(-2147483646), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	au = 464
	if e != 0 {
		goto A
	}
	n = 0
	o = au
	p = b
	goto e
u:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	if l2 == G {
		goto B
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = aX
	b = ab
	g = aW
	goto b
t:
	aK = m.G5
	if l2 == aK {
		goto C
	}
	Q = 462
	if l2 == 0 {
		i = Q
		goto a
	}
	aL = m.G1
	aM = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+27013)
	a = m.M
	i = Q
	goto a
C:
	aO = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[24])))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if S == 0 {
		goto D
	}
	aQ = m.T0[S].(func(*base.Module, int32, int32) int32)(m, E, R)
	a = m.M
	f = aQ
E:
	if f != 0 {
		goto F
	}
	i = 463
	goto a
D:
	aR = m.Env.PyObject_GetAttr(m, E, R)
	a = m.M
	f = aR
	goto E
F:
	d = m.Env.PyObject_Dir(m, f)
	a = m.M
	if d == 0 {
		q = 0
		r = 463
		s = f
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = m.G32
	if V == aS {
		goto G
	}
	aT = m.G31
	if V != aT {
		goto H
	}
G:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if W <= 1073741823 {
		goto I
	}
	l = 0
	b = d
	g = 0
	goto b
p:
	if 1073741823 < F {
		l = w
		b = x
		g = y
		goto b
	}
	aa = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		l = w
		b = x
		g = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = w
	b = x
	g = y
	goto b
H:
	v = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if v != 0 {
		goto J
	}
	B = d
	C = 463
	goto k
I:
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	Y = 0
	F = X
	w = Y
	x = d
	y = Y
	goto p
J:
	aU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+112))
	if Z == 0 {
		q = d
		r = 463
		s = v
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	F = aV
	w = -1
	x = v
	y = Z
	goto p
B:
	n = G
	o = 465
	p = ab
	goto e
K:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < az {
		aA = N
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = az + 1
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = ba
L:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	P = aA
	goto j
f:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		D = ak
		goto c
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	D = am
	goto c
w:
	ag = m.T0[g].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ag != 0 {
		an = ag
		L = h
		goto y
	}
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto f
	}
	a1 = m.G23
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = Fn1842(m, ah, a2)
	a = m.M
	if a3 != 0 {
		goto M
	}
	n = 0
	o = 463
	p = b
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
	K = J
	goto m
x:
	if ac <= h {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+16+h<<2)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		K = I
		goto m
	}
	J = I
	af = ae
	goto l
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
A:
	a6 = m.G9
	if e == a6 {
		goto r
	}
	a7 = m.G10
	if e == a7 {
		goto r
	}
	a8 = m.G5
	if e != a8 {
		goto N
	}
r:
	a9 = m.G9
	aw = base.B2i32(e == a9)
O:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if aw != 0 {
		h = L
		goto v
	}
	goto K
N:
	av = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if av < 0 {
		n = e
		o = au
		p = b
		goto e
	}
	aw = av
	goto O
}
func Fn2055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ar, b, as, u, v, C, w, at, au, f, o, av, aw, ax, p int32
	var D, q, E, ay, x, az, i, F, r, aA, aB, aC, G, H, I, aD int32
	var aE, aF, J, d, aG, aH, y, z, K, L, N, O, h, j, P, Q int32
	var R, c, S, T, U, V, aI, aJ, aK, aL, W, X, Y, Z, aa, ab int32
	var ac, ad, aM, A, aN, k, ae, af, aO, aP, aQ, ag, g, ah, ai, aj int32
	var aR, aS, l, ak, s, al, am, an, e, t, ao, ap, aq, n int32
	var aT int64
	_, _ = ax, aC
	B = 0
	ar = m.G0
	b = ar - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	as = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	if l3 == B {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 58636
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 104833
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, r+104287, b)
	a = m.M
b:
	aq = m.G1
	Fn1817(m, aq+58618, 717, aq+1609)
	a = m.M
	n = 0
d:
	m.G0 = b + 64
	return n
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		n = e
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		n = e
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		n = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = e
	goto d
a:
	an = m.G1
	Fn1817(m, an+58618, 718, an+1609)
	a = m.M
	e = 0
	goto c
e:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = m.G21
	if aG == aH {
		goto s
	}
	h = 0
	j = d
	P = b + 60
	Q = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	R = 0
	c = Fn1810(m, j, P, Q, R)
	a = m.M
	if h == R {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if c == 0 {
		goto a
	}
	aI = m.G9
	if c == aI {
		goto k
	}
	aJ = m.G10
	if c == aJ {
		goto k
	}
	aK = m.G5
	if c != aK {
		goto u
	}
k:
	aL = m.G9
	X = base.B2i32(c == aL)
v:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if X == 0 {
		goto w
	}
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		e = aa
		goto c
	}
	ac = m.G10
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	e = ac
	goto c
x:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto y
	}
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, I, aE)
	a = m.M
	if aF == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	J = Fn1820(m, x)
	a = m.M
	if J == 0 {
		goto a
	}
	d = J
	goto e
z:
	if f == 0 {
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
	goto b
g:
	E = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[26])))
	x = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[27])))
	az = *(*int32)(unsafe.Add(a, uint32(x)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ay, x, az)
	a = m.M
	if i == 0 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		d = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
	d = i
	goto e
h:
	if l2 != 1 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	q = p
	goto g
i:
	w = 0
	at = m.G1
	au = Fn1956(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, at+58636, w)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au < w {
		goto z
	}
	if l2 != 0 {
		q = f
		goto g
	}
	if f != 0 {
		q = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 58636
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 104833
	av = m.G12
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+104287, b+32)
	a = m.M
	goto b
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto i
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
C:
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
D:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	h = z
	j = y
	P = b + 56
	Q = 2
	goto t
n:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
u:
	W = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if W < 0 {
		s = c
		goto n
	}
	X = W
	goto v
w:
	ad = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[26])))
	A = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[28])))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aM, A, aN)
	a = m.M
	if k == 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		g = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ae + 1
	g = k
o:
	ah = m.Env.PySequence_Contains(m, g, q)
	a = m.M
	if ah < 0 {
		s = g
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	aR = m.G9
	aS = m.G10
	if ah != 0 {
		goto F
	}
	l = aR
G:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		e = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
	e = l
	goto c
E:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto H
	}
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, af, aP)
	a = m.M
	if aQ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	ag = Fn1820(m, A)
	a = m.M
	if ag == 0 {
		goto a
	}
	g = ag
	goto o
F:
	l = aS
	goto G
}
func Fn2061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, aT, n, b, aU, aV, z, aW, aX, aY, h, ac, aZ, a0, a1, ad int32
	var ae, a2, a3, af, ag, o, p, a4, ah, A, B, C, D, E, F, q int32
	var ai, aj, ak, G, a5, H, I, J, c, k, K, L, N, e, r, d int32
	var f, O, P, a6, a7, al, a8, Q, am, R, an, S, ao, T, ap, U int32
	var aq, s, ar, as, l, t, a9, ba, at, au, bb, bc, bd, u, be, av int32
	var aw, ax, bf, bg, bh, bi, ay, bj, V, az, aA, aB, W, aC, aD, X int32
	var Y, aE, aF, aG, v, aH, aI, Z, aJ, bk, aK, w, aL, aM, aN, aO int32
	var aP, aQ, aR, aa, i, j, x, bl, aS, y, ab int32
	_ = a1
	g = 0
	aT = m.G0
	n = aT - 16
	m.G0 = n
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aU {
	case 0:
		goto u
	case 1:
		goto v
	default:
		ab = g
	}
l:
	m.G0 = n + 16
	return ab
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1830(m, l0)
	a = m.M
	ab = y
	goto l
a:
	Fn1787(m, j)
	a = m.M
	Fn1787(m, i)
	a = m.M
	x = 0
	Fn1787(m, x)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bl == x {
		y = x
		goto c
	}
	aS = m.G1
	Fn2002(m)
	a = m.M
	Fn1817(m, aS+26603, 775, aS+1609)
	a = m.M
	y = x
	goto c
e:
	i = aa
	j = 0
	goto a
f:
	e = H
	r = I
	d = J
	f = K
	O = L
	P = N
g:
	switch r {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	bi = m.G32
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P != bi {
		goto y
	}
	if ay <= f {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(bj+f<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	if az < 1073741824 {
		aD = az
		X = V
		goto m
	}
	Y = V
n:
	aE = f + 1
	aF = 0
	aG = Y
z:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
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
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aJ {
		aK = Z
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aJ + 1
	bk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aK = bk
A:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ab = aK
	goto l
v:
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if l2 == F {
		i = q
		j = E
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if G != 0 {
		goto B
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	H = aj
	I = 2
	J = q
	c = E
	k = ai
	K = ak
	L = G
	N = a5
	goto f
u:
	aV = m.G5
	if l2 == aV {
		goto C
	}
	z = 0
	if l2 == z {
		aa = z
		goto e
	}
	aW = m.G1
	aX = m.G12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.Env.PyErr_SetString(m, aY, aW+27013)
	a = m.M
	aa = z
	goto e
C:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == 0 {
		ac = m.G1
		*(*int32)(unsafe.Add(a, uint32(n))) = ac + 97487
		aZ = m.G38
		a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
		a1 = m.Env.PyErr_Format(m, a0, ac+7505, n)
		a = m.M
		ad = 0
		i = ad
		j = ad
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = m.G32
	if ae == a2 {
		goto D
	}
	a3 = m.G31
	if ae != a3 {
		goto E
	}
D:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if af <= 1073741823 {
		goto F
	}
	A = 0
	B = g
	C = h
	D = 0
o:
	H = A
	I = 0
	J = B
	c = C
	k = D
	K = g
	L = g
	N = g
	goto f
E:
	o = 0
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if p == o {
		aa = o
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a4)+112))
	if ah == 0 {
		i = o
		j = p
		goto a
	}
	A = -1
	B = o
	C = p
	D = ah
	goto o
F:
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
	ag = 0
	A = ag
	B = g
	C = h
	D = ag
	goto o
B:
	H = aj
	I = 1
	J = q
	c = E
	k = ai
	K = ak
	L = G
	N = g
	goto f
p:
	i = 0
	j = c
	goto a
q:
	e = U
	r = 2
	d = l
	f = 0
	P = t
	goto g
j:
	r = 0
	goto g
d:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto r
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		y = aP
		goto c
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	y = aR
	goto c
G:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(X))) = aD + 1
	Y = X
	goto n
H:
	W = *(*int32)(unsafe.Add(a, uint32(d+f<<2+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aC {
		Y = W
		goto n
	}
	aD = aC
	X = W
	goto m
b:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto j
x:
	aw = m.T0[O].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aw != 0 {
		aE = f
		aF = O
		aG = aw
		goto z
	}
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto b
	}
	bf = m.G23
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = Fn1842(m, ax, bg)
	a = m.M
	if bh == 0 {
		i = d
		j = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
w:
	if k != 0 {
		goto I
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G32
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a6 != a7 {
		goto J
	}
	if al <= e {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(a8+e<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if am < 1073741824 {
		S = Q
		ao = am
		goto s
	}
	T = Q
t:
	U = e + 1
	aq = T
K:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	if s == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = m.G32
	if t == a9 {
		goto L
	}
	ba = m.G31
	if t != ba {
		goto M
	}
L:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at + 1
	goto q
M:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if u == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(u)+4))
	av = *(*int32)(unsafe.Add(a, uint32(be)+112))
	if av == 0 {
		i = u
		j = c
		goto a
	}
	e = U
	r = 1
	d = u
	f = -1
	O = av
	P = t
	goto g
N:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto d
	}
	bb = m.G23
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = Fn1842(m, au, bc)
	a = m.M
	if bd != 0 {
		goto G
	}
	goto p
I:
	ap = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ap == 0 {
		goto N
	}
	U = e
	aq = ap
	goto K
s:
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
	T = S
	goto t
J:
	if al <= e {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+e<<2+16)))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		T = R
		goto t
	}
	S = R
	ao = an
	goto s
y:
	if f < ay {
		goto H
	}
	goto b
	goto b
}
func Fn2317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, k, ay, l, n, z, az, aA, aB, A, aC, aD, B, C, p, aE int32
	var D, b, s, E, d, aF, aG, F, aH, t, G, u, H, v, I, w int32
	var J, K, aI, aJ, aK, L, N, O, P, Q, R, o, q, S, T, aL int32
	var aM, e, U, x, aN, aO, aP, V, aQ, aR, c, W, X, aS, Y, Z int32
	var aa, aT, aU, r, aV, ab, aW, ac, aX, aY, i, ad, ae, af, ag, ah int32
	var aZ, ai, a0, aj, a1, ak, a2, a3, al, am, a4, a5, a6, a7, an, ao int32
	var f, h, g, ap, aq, ar, as, at, au, y, a8, av, j, aw int32
	_, _ = aB, a7
	ax = m.G0
	k = ax - 32
	m.G0 = k
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ay != 0 {
		aw = 0
		goto r
	}
	if l2 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n != 0 {
		goto s
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 97487
	az = m.G38
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, z+7505, k)
	a = m.M
a:
	y = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a8 == y {
		j = y
		goto b
	}
	av = m.G1
	Fn2319(m)
	a = m.M
	Fn2089(m, av+26603, 645, av+1200)
	a = m.M
	j = y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2102(m, l0)
	a = m.M
	aw = j
r:
	m.G0 = k + 32
	return aw
s:
	A = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aC = m.G32
	if A == aC {
		goto t
	}
	aD = m.G31
	if A != aD {
		goto u
	}
t:
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		C = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
	C = 0
v:
	b = n
	s = C
	E = 0
w:
	d = E
d:
	if s != 0 {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aG = m.G32
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aF != aG {
		goto y
	}
	if F <= d {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(aH+d<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if G < 1073741824 {
		v = t
		I = G
		goto h
	}
	w = t
i:
	R = w
	o = d + 1
z:
	q = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = R
	if q == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if e != 0 {
		goto A
	}
	al = 0
	am = aL + 47722
B:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = am
	a4 = m.G1
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, a4+57119, k+16)
	a = m.M
	f = al
	h = b
	g = 0
c:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if g == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if f == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
k:
	ao = 0
	f = ao
	h = an
	g = ao
	goto c
u:
	p = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if p == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	if D == 0 {
		an = p
		goto k
	}
	b = p
	s = D
	E = -1
	goto w
l:
	aZ = m.G9
	ai = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ai {
		goto C
	}
	a0 = m.G9
	*(*int32)(unsafe.Add(a, uint32(a0))) = ai + 1
C:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = m.G9
	if 1073741823 < aj {
		j = a1
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	a2 = m.G9
	if ak != 0 {
		j = a2
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a3 = m.G9
	j = a3
	goto b
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
m:
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		j = O
		goto b
	}
	Q = m.G10
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	j = Q
	goto b
x:
	J = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if J != 0 {
		R = J
		o = d
		goto z
	}
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto e
	}
	aI = m.G23
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = Fn2115(m, K, aJ)
	a = m.M
	if aK == 0 {
		an = b
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
	w = v
	goto i
y:
	if F <= d {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		w = u
		goto i
	}
	v = u
	I = H
	goto h
A:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
D:
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if aO&16 == 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if V == 0 {
		goto n
	}
	aQ = m.T0[V].(func(*base.Module, int32, int32) int32)(m, e, x)
	a = m.M
	c = aQ
E:
	if c != 0 {
		goto F
	}
	f = 0
	h = b
	g = e
	goto c
n:
	aR = m.Env.PyObject_GetAttr(m, e, x)
	a = m.M
	c = aR
	goto E
F:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aS = m.G5
	Y = Fn2265(m, c, aS)
	a = m.M
	if !(0 <= Y) {
		f = c
		h = b
		g = 0
		goto c
	}
	if Y != 0 {
		goto G
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		d = o
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		d = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = o
	goto d
G:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	r = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if r == 0 {
		al = c
		am = aT + 47858
		goto B
	}
	aV = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[29])))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if ac == 0 {
		goto H
	}
	aX = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, r, ab)
	a = m.M
	i = aX
I:
	if i != 0 {
		goto J
	}
	f = c
	h = b
	g = 0
	goto c
H:
	aY = m.Env.PyObject_GetAttr(m, r, ab)
	a = m.M
	i = aY
	goto I
J:
	ad = Fn2265(m, c, i)
	a = m.M
	if ad < 0 {
		f = c
		h = b
		g = i
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if ad == 0 {
		d = o
		goto d
	}
	goto l
	goto l
}
func Fn2320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, j, F, v, G, w, H, au, av, x, I, y, J int32
	var k, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, l, C, D, R, aG, S, T, n, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, o, aK, aL, aa, aM, p, ab, ac int32
	var g, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, h, s int32
	var aN, aO, aP, t, an, ao, u, ap, aq, ar, i int32
	var aQ int64
	_, _, _ = ay, aH, aP
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aQ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 14590
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21920
	aw = m.G12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, k+104287, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn2089(m, ar+14567, 699, ar+1200)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 14590
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21920
	aN = m.G12
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+104287, b+32)
	a = m.M
	goto b
r:
	h = e + 2
	goto a
s:
	h = e + 3
	goto a
e:
	Q = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[32])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[33])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aG != 80 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[33]))) = T
	n = *(*int32)(unsafe.Add(a, uint32(S+890596+T<<2)+2452))
	base.MemoryFill(m, n, int32(0), int32(80))
	aH = m.Env.PyObject_Init(m, n, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	o = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	p = Fn2318(m, aK, aJ+1123, aL, c, aa, aa, aM)
	a = m.M
	if p == 0 {
		g = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		i = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		h = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		h = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	h = e + 1
	goto a
o:
	az = m.G1
	aA = Fn2217(m, l3, F, b+56, b+72, l2, j, az+14590)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn2217(m, l3, F, b+56, b+72, l2, j, au+14590)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn2089(m, ad+14567, 699, ad+1200)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = g
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
	goto h
}
func Fn2971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, C, al, l, D, t, E, u, F, am, an, v, G, w, H int32
	var n, ao, ap, aq, ar, as, I, x, y, J, at, K, L, z, f, g int32
	var au, av, aw, ax, N, h, c, ay, d, az, O, aA, P, aB, aC, Q int32
	var o, R, aD, S, aE, T, aF, aG, U, V, W, X, A, Y, p, Z int32
	var aa, B, i, ab, ac, e, ad, ae, j, q, aH, aI, aJ, r, af, ag int32
	var s, ah, ai, aj, k int32
	var aK int64
	_, _ = aq, aJ
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	aK = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	ao = m.G12
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+104287, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	aj = m.G1
	Fn2920(m, aj+76685, 50, aj+1339)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21920
	aH = m.G12
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, q+104287, b+32)
	a = m.M
	goto b
q:
	j = f + 2
	goto a
r:
	j = f + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ay = m.G36
	d = Fn2925(m, ay, b+60, -2147483648)
	a = m.M
	if d == 0 {
		goto s
	}
	az = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[40])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aA)+76))
	if P == 0 {
		goto t
	}
	aB = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, d)
	a = m.M
	Q = aB
u:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q < 0 {
		goto v
	}
	if 1073741823 < o {
		goto l
	}
	R = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aD = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[41])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	if T == 0 {
		goto w
	}
	aF = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, h)
	a = m.M
	U = aF
x:
	if 0 <= U {
		goto y
	}
	p = 52
g:
	Z = m.G1
	Fn2920(m, Z+76685, p, Z+1339)
	a = m.M
	i = 0
h:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		e = i
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		e = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
i:
	if h == 0 {
		k = e
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		k = e
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = e
	goto d
m:
	I = (2 - l2) & 3
	if I == 0 {
		z = l2
		goto z
	}
	x = l2
	y = b + 72 + l2<<2
	J = I
A:
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if at == 0 {
		j = x
		goto a
	}
	K = x + 1
	L = J + -1
	if L != 0 {
		x = K
		y = y + 4
		J = L
		goto A
	}
	z = K
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = z
	g = b + 72 + z<<2
B:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if au == 0 {
		j = f
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if av != 0 {
		goto C
	}
	j = f + 1
	goto a
n:
	ar = m.G1
	as = Fn2966(m, l3, D, b+56, b+72, l2, l, ar+80351)
	a = m.M
	if as < 0 {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	am = m.G1
	an = Fn2966(m, l3, D, b+56, b+72, l2, l, am+80351)
	a = m.M
	if an < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto k
C:
	aw = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aw == 0 {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ax == 0 {
		goto r
	}
	N = f + 4
	if N != 2 {
		f = N
		g = g + 16
		goto B
	}
	goto e
s:
	aa = m.G1
	Fn2920(m, aa+76685, 51, aa+1339)
	a = m.M
	B = 0
	if c == B {
		e = B
		goto i
	}
	i = B
	goto h
t:
	aC = m.Env.PyObject_SetAttr(m, c, O, d)
	a = m.M
	Q = aC
	goto u
v:
	A = 51
	if 1073741823 < o {
		p = A
		goto g
	}
	Y = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		p = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = A
	goto g
w:
	aG = m.Env.PyObject_SetAttr(m, c, S, h)
	a = m.M
	U = aG
	goto x
y:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn3217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ao, b, ap, u, v, z, aq, ar, f, o, as, at, au, p, A int32
	var c, av, B, aw, C, ax, q, ay, az, aA, D, E, aB, g, F, aC int32
	var w, aD, j, G, H, aE, aF, aG, I, i, J, K, L, N, aH, O int32
	var aI, P, aJ, aK, d, Q, aL, aM, h, r, R, aN, S, aO, T, aP int32
	var aQ, U, V, W, aR, X, aS, Y, aT, aU, Z, aa, ab, ac, ad, ae int32
	var s, t, af, ag, ah, ai, e, aj, x, ak, k, l, al, am, an, n int32
	var aV int64
	_, _ = au, aA
	y = 0
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ap = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == y {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 54610
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 104833
	ay = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, q+104287, b)
	a = m.M
b:
	an = m.G1
	Fn3081(m, an+54515, 342, an+843)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
h:
	if g != 0 {
		goto p
	}
	e = 345
a:
	aj = m.G1
	Fn3081(m, aj+54515, e, aj+843)
	a = m.M
	x = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak == x {
		n = x
		goto c
	}
	k = x
	l = ak
i:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		n = k
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = k
	goto c
q:
	aB = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	g = aB
	goto h
r:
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
e:
	av = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[43])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if C == 0 {
		goto q
	}
	ax = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	g = ax
	goto h
f:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	c = p
	goto e
g:
	aq = m.G1
	ar = Fn3189(m, l3, l1+l2<<2, b+64, b+76, l2, u, aq+54610)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar < 0 {
		goto r
	}
	if l2 != 0 {
		c = f
		goto e
	}
	if f != 0 {
		c = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 54610
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 104833
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+104287, b+32)
	a = m.M
	goto b
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = z + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto g
p:
	F = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[44])))
	w = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[45])))
	aD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aC, w, aD)
	a = m.M
	if j == 0 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		i = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	i = j
j:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if g != i {
		goto d
	}
	aH = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[46])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if P == 0 {
		goto v
	}
	aJ = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	d = aJ
w:
	Q = 346
	if d == 0 {
		e = Q
		goto a
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[47])))
	h = m.Env.PyBytes_Join(m, aM, d)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto x
	}
	if 1073741823 < r {
		goto m
	}
	R = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aN = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[43])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if T == 0 {
		goto y
	}
	aP = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, h)
	a = m.M
	U = aP
z:
	if 0 <= U {
		goto A
	}
	s = h
	t = 346
B:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		e = t
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		e = t
		goto a
	}
	ah = s
	ai = t
C:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	e = ai
	goto a
u:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto D
	}
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, H, aF)
	a = m.M
	if aG == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	I = Fn3084(m, w)
	a = m.M
	if I != 0 {
		i = I
		goto j
	}
E:
	s = g
	t = 345
	goto B
x:
	if 1073741823 < r {
		e = Q
		goto a
	}
	ad = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	ae = 346
	if ad != 0 {
		e = ae
		goto a
	}
	ah = d
	ai = ae
	goto C
d:
	aR = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[46])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	if Y == 0 {
		goto F
	}
	aT = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, X, 0)
	a = m.M
	Z = aT
G:
	if 0 <= Z {
		goto H
	}
	e = 348
	goto a
v:
	aK = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	d = aK
	goto w
y:
	aQ = m.Env.PyObject_SetAttr(m, c, S, h)
	a = m.M
	U = aQ
	goto z
A:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto d
F:
	aU = m.Env.PyObject_SetAttr(m, c, X, int32(0))
	a = m.M
	Z = aU
	goto G
H:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		k = aa
		l = c
		goto i
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	k = ac
	l = c
	goto i
}
func Fn3459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, s, B, t, C, aj, ak, u, D, v, E int32
	var l, al, am, an, ao, ap, F, w, x, G, aq, H, I, y, e, f int32
	var ar, as, at, au, J, av, K, d, g, aw, L, ax, ay, c, az, aA int32
	var N, n, O, aB, aC, aD, P, o, Q, R, aE, S, T, U, V, W int32
	var X, h, Y, Z, aa, ab, i, p, aF, aG, aH, q, ac, ad, r, ae int32
	var af, ag, j int32
	var aI int64
	_, _ = an, aH
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aI = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 5059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21920
	al = m.G12
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104287, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn3370(m, ag+5047, 270, ag+2398)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 5059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21920
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, p+104287, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
e:
	av = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[50])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if L == 0 {
		goto u
	}
	ax = m.T0[L].(func(*base.Module, int32, int32) int32)(m, g, K)
	a = m.M
	c = ax
v:
	if c == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = m.G32
	if az != aA {
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N <= n {
		goto k
	}
	if n <= N>>1 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aB+n<<2))) = d
f:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto m
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
m:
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
	if d == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = h
	goto d
o:
	F = (2 - l2) & 3
	if F == 0 {
		y = l2
		goto y
	}
	w = l2
	x = b + 72 + l2<<2
	G = F
z:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if aq == 0 {
		i = w
		goto a
	}
	H = w + 1
	I = G + -1
	if I != 0 {
		w = H
		x = x + 4
		G = I
		goto z
	}
	y = H
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
A:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if ar == 0 {
		i = e
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if as != 0 {
		goto B
	}
	i = e + 1
	goto a
p:
	ao = m.G1
	ap = Fn3425(m, l3, A, b+56, b+72, l2, k, ao+5059)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	aj = m.G1
	ak = Fn3425(m, l3, A, b+56, b+72, l2, k, aj+5059)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
B:
	at = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if au == 0 {
		goto t
	}
	J = e + 4
	if J != 2 {
		e = J
		f = f + 16
		goto A
	}
	goto e
u:
	ay = m.Env.PyObject_GetAttr(m, g, K)
	a = m.M
	c = ay
	goto v
h:
	Fn3360(m, c)
	a = m.M
	S = m.G1
	Fn3370(m, S+5047, 271, S+2398)
	a = m.M
	h = 0
	goto m
k:
	aE = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aE {
		goto f
	}
	goto h
w:
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = 0
	o = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483646), P)
	a = m.M
	if o == P {
		goto h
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
	goto f
}
func Fn3467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, s, B, t, C, aj, ak, u, D, v, E int32
	var l, al, am, an, ao, ap, F, w, x, G, aq, H, I, y, e, f int32
	var ar, as, at, au, J, av, K, d, g, aw, L, ax, ay, c, az, aA int32
	var N, n, O, aB, aC, aD, P, o, Q, R, aE, S, T, U, V, W int32
	var X, h, Y, Z, aa, ab, i, p, aF, aG, aH, q, ac, ad, r, ae int32
	var af, ag, j int32
	var aI int64
	_, _ = an, aH
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aI = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 5059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21920
	al = m.G12
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104287, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn3370(m, ag+5026, 308, ag+2398)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 5059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21920
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, p+104287, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
e:
	av = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[50])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if L == 0 {
		goto u
	}
	ax = m.T0[L].(func(*base.Module, int32, int32) int32)(m, g, K)
	a = m.M
	c = ax
v:
	if c == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = m.G32
	if az != aA {
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N <= n {
		goto k
	}
	if n <= N>>1 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aB+n<<2))) = d
f:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto m
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
m:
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
	if d == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = h
	goto d
o:
	F = (2 - l2) & 3
	if F == 0 {
		y = l2
		goto y
	}
	w = l2
	x = b + 72 + l2<<2
	G = F
z:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if aq == 0 {
		i = w
		goto a
	}
	H = w + 1
	I = G + -1
	if I != 0 {
		w = H
		x = x + 4
		G = I
		goto z
	}
	y = H
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
A:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if ar == 0 {
		i = e
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if as != 0 {
		goto B
	}
	i = e + 1
	goto a
p:
	ao = m.G1
	ap = Fn3425(m, l3, A, b+56, b+72, l2, k, ao+5059)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	aj = m.G1
	ak = Fn3425(m, l3, A, b+56, b+72, l2, k, aj+5059)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
B:
	at = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if au == 0 {
		goto t
	}
	J = e + 4
	if J != 2 {
		e = J
		f = f + 16
		goto A
	}
	goto e
u:
	ay = m.Env.PyObject_GetAttr(m, g, K)
	a = m.M
	c = ay
	goto v
h:
	Fn3360(m, c)
	a = m.M
	S = m.G1
	Fn3370(m, S+5026, 309, S+2398)
	a = m.M
	h = 0
	goto m
k:
	aE = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aE {
		goto f
	}
	goto h
w:
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = 0
	o = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483646), P)
	a = m.M
	if o == P {
		goto h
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
	goto f
}
func Fn3728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aj, b, ak, v, w, B, al, C, am, e, l, an, ao, ap, n int32
	var D, d, aq, E, ar, F, as, o, at, au, av, G, H, aw, i, f int32
	var ax, ay, az, I, J, K, p, x, aA, aB, aC, L, N, aD, aE, c int32
	var O, P, Q, R, q, aF, aG, r, S, y, T, U, V, aH, W, aI int32
	var X, aJ, aK, s, j, g, h, Y, Z, aa, ab, ac, ad, ae, z, af int32
	var t, u, ag, ah, ai, k int32
	var aL int64
	_, _ = ap, av
	A = 0
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	ak = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	if l3 == A {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 51605
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104833
	at = m.G12
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, o+104287, b)
	a = m.M
a:
	ai = m.G1
	Fn3622(m, ai+51591, 176, ai+2194)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
j:
	if i == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto p
	}
	ax = m.G1
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+43478)
	a = m.M
q:
	Q = 0
	g = Q
	h = Q
d:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if g == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	if h == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	ae = m.G1
	Fn3622(m, ae+51591, 178, ae+2194)
	a = m.M
	z = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af == z {
		k = z
		goto b
	}
	t = z
	u = af
r:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		k = t
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	if ah != 0 {
		k = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = t
	goto b
s:
	aw = m.Env.PyObject_GetAttr(m, d, E)
	a = m.M
	i = aw
	goto j
t:
	if e == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
f:
	aq = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[53])))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if F == 0 {
		goto s
	}
	as = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, E)
	a = m.M
	i = as
	goto j
h:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	d = n
	goto f
i:
	al = m.G1
	C = 0
	am = Fn3708(m, l3, l1+l2<<2, b+64, b+60, l2, v, al+51605, C)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am < C {
		goto t
	}
	if l2 != 0 {
		d = e
		goto f
	}
	if e != 0 {
		d = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 51605
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104833
	an = m.G12
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+104287, b+32)
	a = m.M
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto i
w:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = i
	t = j
	u = d
	goto r
x:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
y:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, aG, b+64, int32(-2147483647), q)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto g
	}
	y = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		U = y
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto g
	}
	U = T
z:
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if r != 0 {
		goto A
	}
	g = 0
	h = q
	goto d
p:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	J = b + 68
	K = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[54])))
	x = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[55])))
	if x != aA {
		goto C
	}
	L = 24
D:
	N = *(*int32)(unsafe.Add(a, uint32(p+L)))
	if N == 0 {
		goto l
	}
	aD = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, J, -2147483646, 0)
	a = m.M
	c = aD
E:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if c != 0 {
		goto x
	}
	goto q
l:
	aE = m.Env.PyObject_VectorcallDict(m, p, J, int32(-2147483646), int32(0))
	a = m.M
	c = aE
	goto E
C:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aB&8 == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)+28))
	L = aC
	goto D
A:
	aH = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[57])))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if X == 0 {
		goto F
	}
	aJ = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	s = aJ
G:
	if s == 0 {
		g = r
		h = q
		goto d
	}
	j = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if j != 0 {
		goto w
	}
	g = r
	h = s
	goto d
F:
	aK = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	s = aK
	goto G
}
func Fn4112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, r, ao, s, t, D, u, E, v, F, w, G, ap, aq, H int32
	var ar, I, as, J, c, at, x, au, y, av, g, K, z, A, L, B int32
	var N, h, O, aw, P, ax, Q, d, ay, R, S, az, aA, aB, e, aC int32
	var f, i, aD, aE, T, U, V, W, j, X, Y, k, Z, aa, ab, ac int32
	var C, l, aF, aG, aH, n, ad, ae, o, af, ag, p, ah, ai, q, aj int32
	var ak, al int32
	var am, aI, aJ int64
	_, _, _ = ay, aB, aH
	an = m.G0
	b = an - 112
	m.G0 = b
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	r = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	aI = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 31589
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 21920
	ay = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto u
	}
	R = d + 5130
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 3 {
		goto w
	}
	S = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, d+104287, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	al = m.G1
	Fn4053(m, al+31492, 99, al+1180)
	a = m.M
g:
	m.G0 = b + 112
	return 0
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 31589
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21920
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, l+104287, b+32)
	a = m.M
	goto c
q:
	aD = m.G60
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	T = 0
	Fn4097(m, aE, T)
	a = m.M
	U = m.G1
	Fn4053(m, U+31492, 120, U+1180)
	a = m.M
	if f == T {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto g
a:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = aC
	i = e
	goto q
l:
	switch l2 + -3 {
	case 0:
		z = 0
		goto r
	case 1:
		goto y
	default:
		goto t
	}
m:
	ap = m.G1
	aq = Fn4093(m, l3, l1+l2<<2, b+64, b+96, l2, s, ap+31589)
	a = m.M
	if aq < 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H != 0 {
		c = H
		goto z
	}
	ar = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < I {
		goto A
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = I + 1
A:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	c = J
z:
	if 2 < uint32(l2) {
		e = c
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if at != 0 {
		goto B
	}
	C = l2
	goto h
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	goto n
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	goto o
s:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	goto p
B:
	x = l2 + 1
	if x == 3 {
		e = c
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+96+x<<2)))
	if au == 0 {
		C = x
		goto h
	}
	y = l2 + 2
	if y == 3 {
		e = c
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+96+y<<2)))
	if av == 0 {
		C = y
		goto h
	}
	e = c
	goto a
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	if z != 0 {
		f = h
		i = z
		goto q
	}
	aw = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < P {
		goto J
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = P + 1
J:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	e = Q
	goto a
y:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	z = g
	goto r
u:
	R = d + 5883
	goto v
w:
	S = 3
	goto x
}
func Fn4126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, an, b, ao, u, v, A, ap, aq, e, o, ar, as, at, p, B int32
	var c, f, q, au, av, aw, C, D, ax, E, ay, F, az, aA, G, H int32
	var I, J, aB, w, aC, k, K, L, aD, aE, aF, N, d, aG, aH, x int32
	var y, O, P, Q, R, l, S, i, T, U, g, V, W, X, Y, aI int32
	var Z, aJ, aa, aK, aL, ab, ac, ad, ae, af, ag, r, s, ah, ai, h int32
	var aj, j, t, ak, al, am, n int32
	var aM int64
	_, _ = at, aw
	z = 0
	an = m.G0
	b = an - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ao = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	if l3 == z {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 104833
	au = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, q+104287, b)
	a = m.M
b:
	am = m.G1
	Fn4053(m, am+77423, 213, am+1180)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		n = j
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		n = j
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		n = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = j
	goto c
a:
	aj = m.G1
	Fn4053(m, aj+77423, h, aj+1180)
	a = m.M
	j = 0
	goto d
q:
	ax = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[62])))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ay)+76))
	if F == 0 {
		goto r
	}
	az = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, c, E, f)
	a = m.M
	G = az
s:
	if 0 <= G {
		goto t
	}
	r = f
	s = 215
u:
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		h = s
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = s
	goto a
v:
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
e:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto q
	}
	h = 215
	goto a
g:
	if l2 != 1 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	c = p
	goto e
h:
	ap = m.G1
	aq = Fn4093(m, l3, l1+l2<<2, b+56, b+52, l2, u, ap+80351)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aq < 0 {
		goto v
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 104833
	ar = m.G12
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, o+104287, b+32)
	a = m.M
	goto b
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto h
r:
	aA = m.Env.PyObject_SetAttr(m, c, E, f)
	a = m.M
	G = aA
	goto s
t:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	J = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[63])))
	w = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[64])))
	aC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aB, w, aC)
	a = m.M
	if k == 0 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		d = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 1
	d = k
j:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = m.G21
	if aG == aH {
		goto z
	}
	l = d
	S = b + 60
	i = 0
	T = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	U = 0
	g = Fn4046(m, l, S, T, U)
	a = m.M
	if i == U {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if g != 0 {
		goto B
	}
	h = 217
	goto a
y:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto l
	}
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, L, aE)
	a = m.M
	if aF != 0 {
		goto C
	}
	h = 217
	goto a
l:
	N = Fn4059(m, w)
	a = m.M
	if N != 0 {
		d = N
		goto j
	}
	h = 217
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
z:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
D:
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
E:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	l = x
	S = b + 56
	i = y
	T = 2
	goto A
B:
	aI = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[65])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)+76))
	if aa == 0 {
		goto F
	}
	aK = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, g)
	a = m.M
	ab = aK
G:
	if 0 <= ab {
		goto H
	}
	r = g
	s = 217
	goto u
F:
	aL = m.Env.PyObject_SetAttr(m, c, Z, g)
	a = m.M
	ab = aL
	goto G
H:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		j = ae
		goto d
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	j = ag
	goto d
}
func Fn4162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ak, b, al, r, s, x, am, an, f, j, ao, ap, aq, k, y int32
	var e, ar, z, as, A, at, l, au, av, aw, B, C, ax, c, D, E int32
	var F, ay, az, n, G, t, H, I, J, K, L, g, aA, aB, aC, N int32
	var O, P, o, u, aD, aE, aF, Q, R, aG, aH, d, S, T, U, V int32
	var W, aI, aJ, p, X, v, Y, Z, aa, ab, ac, ad, ae, af, h, ag int32
	var i, ah, ai, aj, q int32
	var aK int64
	_, _ = aq, aw
	w = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	al = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == w {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 54610
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104833
	au = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+104287, b)
	a = m.M
a:
	aj = m.G1
	Fn4053(m, aj+53811, 465, aj+1180)
	a = m.M
	q = 0
d:
	m.G0 = b + 80
	return q
i:
	D = 466
	if c == 0 {
		h = D
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
q:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	n = m.Env.PyObject_VectorcallMethod(m, az, b+64, int32(-2147483647), F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto e
	}
	t = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		I = t
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto e
	}
	I = H
r:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if n == 0 {
		h = D
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto s
	}
	aA = m.G1
	aB = m.G6
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+43478)
	a = m.M
	h = 467
b:
	ag = m.G1
	Fn4053(m, ag+53811, h, ag+1180)
	a = m.M
	i = 0
k:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		q = i
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		q = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = i
	goto d
t:
	ax = m.Env.PyObject_GetAttr(m, e, z)
	a = m.M
	c = ax
	goto i
u:
	if f == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
c:
	ar = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[66])))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if A == 0 {
		goto t
	}
	at = m.T0[A].(func(*base.Module, int32, int32) int32)(m, e, z)
	a = m.M
	c = at
	goto i
g:
	if l2 != 1 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		e = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
	e = k
	goto c
h:
	am = m.G1
	an = Fn4093(m, l3, l1+l2<<2, b+64, b+60, l2, r, am+54610)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an < 0 {
		goto u
	}
	if l2 != 0 {
		e = f
		goto c
	}
	if f != 0 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 54610
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	ao = m.G12
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, j+104287, b+32)
	a = m.M
	goto a
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	goto h
s:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	O = b + 68
	P = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[68])))
	u = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[69])))
	if u != aD {
		goto x
	}
	Q = 24
y:
	R = *(*int32)(unsafe.Add(a, uint32(o+Q)))
	if R == 0 {
		goto l
	}
	aG = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, O, -2147483646, 0)
	a = m.M
	d = aG
z:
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
	U = 467
	if d == 0 {
		h = U
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
A:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	p = m.Env.PyObject_VectorcallMethod(m, aJ, b+64, int32(-2147483647), W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto f
	}
	v = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		Z = v
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y
B:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if p == 0 {
		h = U
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto k
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto k
l:
	aH = m.Env.PyObject_VectorcallDict(m, o, O, int32(-2147483646), int32(0))
	a = m.M
	d = aH
	goto z
x:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(u)+85)))
	if aE&8 == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)+28))
	Q = aF
	goto y
}
func Fn4164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ak, b, al, r, s, x, am, an, f, j, ao, ap, aq, k, y int32
	var e, ar, z, as, A, at, l, au, av, aw, B, C, ax, c, D, E int32
	var F, ay, az, n, G, t, H, I, J, K, L, g, aA, aB, aC, N int32
	var O, P, o, u, aD, aE, aF, Q, R, aG, aH, d, S, T, U, V int32
	var W, aI, aJ, p, X, v, Y, Z, aa, ab, ac, ad, ae, af, h, ag int32
	var i, ah, ai, aj, q int32
	var aK int64
	_, _ = aq, aw
	w = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	al = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == w {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 54610
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104833
	au = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+104287, b)
	a = m.M
a:
	aj = m.G1
	Fn4053(m, aj+53779, 481, aj+1180)
	a = m.M
	q = 0
d:
	m.G0 = b + 80
	return q
i:
	D = 482
	if c == 0 {
		h = D
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
q:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	n = m.Env.PyObject_VectorcallMethod(m, az, b+64, int32(-2147483647), F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto e
	}
	t = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		I = t
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto e
	}
	I = H
r:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if n == 0 {
		h = D
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto s
	}
	aA = m.G1
	aB = m.G6
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+43478)
	a = m.M
	h = 483
b:
	ag = m.G1
	Fn4053(m, ag+53779, h, ag+1180)
	a = m.M
	i = 0
k:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		q = i
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		q = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = i
	goto d
t:
	ax = m.Env.PyObject_GetAttr(m, e, z)
	a = m.M
	c = ax
	goto i
u:
	if f == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
c:
	ar = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[66])))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if A == 0 {
		goto t
	}
	at = m.T0[A].(func(*base.Module, int32, int32) int32)(m, e, z)
	a = m.M
	c = at
	goto i
g:
	if l2 != 1 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		e = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
	e = k
	goto c
h:
	am = m.G1
	an = Fn4093(m, l3, l1+l2<<2, b+64, b+60, l2, r, am+54610)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an < 0 {
		goto u
	}
	if l2 != 0 {
		e = f
		goto c
	}
	if f != 0 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 54610
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	ao = m.G12
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, j+104287, b+32)
	a = m.M
	goto a
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	goto h
s:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	O = b + 68
	P = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[68])))
	u = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[69])))
	if u != aD {
		goto x
	}
	Q = 24
y:
	R = *(*int32)(unsafe.Add(a, uint32(o+Q)))
	if R == 0 {
		goto l
	}
	aG = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, O, -2147483646, 0)
	a = m.M
	d = aG
z:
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
	U = 483
	if d == 0 {
		h = U
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
A:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	p = m.Env.PyObject_VectorcallMethod(m, aJ, b+64, int32(-2147483647), W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto f
	}
	v = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		Z = v
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y
B:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if p == 0 {
		h = U
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto k
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto k
l:
	aH = m.Env.PyObject_VectorcallDict(m, o, O, int32(-2147483646), int32(0))
	a = m.M
	d = aH
	goto z
x:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(u)+85)))
	if aE&8 == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)+28))
	Q = aF
	goto y
}
func Fn4175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ak, b, al, r, s, x, am, an, f, j, ao, ap, aq, k, y int32
	var e, ar, z, as, A, at, l, au, av, aw, B, C, ax, c, D, E int32
	var F, ay, az, n, G, t, H, I, J, K, L, g, aA, aB, aC, N int32
	var O, P, o, u, aD, aE, aF, Q, R, aG, aH, d, S, T, U, V int32
	var W, aI, aJ, p, X, v, Y, Z, aa, ab, ac, ad, ae, af, h, ag int32
	var i, ah, ai, aj, q int32
	var aK int64
	_, _ = aq, aw
	w = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	al = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == w {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 54610
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104833
	au = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+104287, b)
	a = m.M
a:
	aj = m.G1
	Fn4053(m, aj+53841, 563, aj+1180)
	a = m.M
	q = 0
d:
	m.G0 = b + 80
	return q
i:
	D = 564
	if c == 0 {
		h = D
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
q:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	n = m.Env.PyObject_VectorcallMethod(m, az, b+64, int32(-2147483647), F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto e
	}
	t = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		I = t
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto e
	}
	I = H
r:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if n == 0 {
		h = D
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto s
	}
	aA = m.G1
	aB = m.G6
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+43478)
	a = m.M
	h = 565
b:
	ag = m.G1
	Fn4053(m, ag+53841, h, ag+1180)
	a = m.M
	i = 0
k:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		q = i
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		q = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = i
	goto d
t:
	ax = m.Env.PyObject_GetAttr(m, e, z)
	a = m.M
	c = ax
	goto i
u:
	if f == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
c:
	ar = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[66])))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if A == 0 {
		goto t
	}
	at = m.T0[A].(func(*base.Module, int32, int32) int32)(m, e, z)
	a = m.M
	c = at
	goto i
g:
	if l2 != 1 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		e = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
	e = k
	goto c
h:
	am = m.G1
	an = Fn4093(m, l3, l1+l2<<2, b+64, b+60, l2, r, am+54610)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an < 0 {
		goto u
	}
	if l2 != 0 {
		e = f
		goto c
	}
	if f != 0 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 54610
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	ao = m.G12
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, j+104287, b+32)
	a = m.M
	goto a
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	goto h
s:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	O = b + 68
	P = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[68])))
	u = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[69])))
	if u != aD {
		goto x
	}
	Q = 24
y:
	R = *(*int32)(unsafe.Add(a, uint32(o+Q)))
	if R == 0 {
		goto l
	}
	aG = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, O, -2147483646, 0)
	a = m.M
	d = aG
z:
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
	U = 565
	if d == 0 {
		h = U
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
A:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	p = m.Env.PyObject_VectorcallMethod(m, aJ, b+64, int32(-2147483647), W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto f
	}
	v = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		Z = v
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y
B:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if p == 0 {
		h = U
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto k
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto k
l:
	aH = m.Env.PyObject_VectorcallDict(m, o, O, int32(-2147483646), int32(0))
	a = m.M
	d = aH
	goto z
x:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(u)+85)))
	if aE&8 == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)+28))
	Q = aF
	goto y
}
func Fn4576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var as, b, s, x, at, au, av, y, j, aw, ax, ay, az, z, A, aA int32
	var aB, aC, B, C, f, D, g, E, c, F, aD, aE, t, G, aF, aG int32
	var aH, H, aI, I, aJ, aK, h, k, u, J, aL, K, L, l, r, N int32
	var aM, aN, aO, O, aP, d, aQ, aR, v, w, P, Q, R, S, n, T int32
	var i, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, o int32
	var p, ai, aj, ak, al, am, an, ao, ap, e, aq, ar, q int32
	_, _, _ = az, aC, aO
	as = m.G0
	b = as - 64
	m.G0 = b
	if l2 == 0 {
		goto c
	}
	s = 0
	x = m.Env.PyDict_Size(m, l2)
	a = m.M
	if x < s {
		q = s
		goto a
	}
	if x == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if au&4 != 0 {
		goto c
	}
	av = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if av == 0 {
		q = s
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < y {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + 1
m:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 3 {
		goto n
	}
	if j < 4 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	aw = m.G1
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, aw+104371, b+16)
	a = m.M
e:
	B = m.G1
	Fn4346(m, B+68470, 847, B+2225)
	a = m.M
	e = 0
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aq {
		q = e
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	if ar != 0 {
		q = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	q = e
a:
	m.G0 = b + 64
	return q
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = D + 1
p:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 1
q:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
r:
	aD = m.G5
	if c != aD {
		goto s
	}
	aE = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[71])))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		l = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[71])))
	l = aG
f:
	r = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if r != 0 {
		goto t
	}
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 30257
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, N+57119, b)
	a = m.M
u:
	ae = 852
	af = l
v:
	ag = m.G1
	Fn4346(m, ag+68470, ae, ag+2225)
	a = m.M
	ah = af
w:
	o = 0
	p = ah
x:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if p == 0 {
		e = o
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		e = o
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = o
	goto b
o:
	if j < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	z = m.G1
	if j == 1 {
		goto y
	}
	A = 21920
z:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + A
	aA = m.G22
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, z+45284, b+32)
	a = m.M
	goto e
y:
	A = 104833
	goto z
A:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	ad = m.G1
	Fn4346(m, ad+68470, 851, ad+2225)
	a = m.M
	ah = 0
	goto w
s:
	aH = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[70])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if I == 0 {
		goto B
	}
	aJ = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	h = aJ
C:
	if h != 0 {
		goto D
	}
	ae = 851
	af = 0
	goto v
B:
	aK = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	h = aK
	goto C
D:
	k = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if k == 0 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		K = u
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = aL
E:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = c
	l = k
	goto f
t:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		d = r
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = O + 1
	aP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d = aP
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = m.G21
	if aQ == aR {
		goto H
	}
	n = d
	T = b + 48 | 4
	i = 0
	U = -2147483645
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	V = 0
	W = Fn4371(m, n, T, U, V)
	a = m.M
	if i == V {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if W == 0 {
		goto u
	}
	o = W
	p = l
	goto x
H:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
K:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	n = v
	T = b + 48
	i = w
	U = 4
	goto I
}
func Fn4928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ag, b, ah, s, t, x, ai, aj, g, j, ak, al, am, k, y int32
	var f, an, z, ao, A, ap, l, aq, ar, as, B, C, at, c, n, au int32
	var av, aw, ax, D, E, F, G, H, ay, az, o, aA, aB, i, I, J int32
	var h, aC, aD, aE, K, L, N, p, u, aF, aG, aH, O, P, aI, aJ int32
	var d, Q, R, S, T, U, aK, aL, V, W, v, X, Y, Z, aa, ab int32
	var e, ac, q, ad, ae, af, r int32
	var aM int64
	_, _ = am, as
	w = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	ah = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == w {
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 61484
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104833
	aq = m.G12
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+104287, b)
	a = m.M
b:
	af = m.G1
	Fn4766(m, af+61468, 777, af+922)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
h:
	n = 780
	if c == 0 {
		e = n
		goto a
	}
	au = m.G9
	if c == au {
		goto i
	}
	av = m.G10
	if c == av {
		goto i
	}
	aw = m.G5
	if c != aw {
		goto o
	}
i:
	ax = m.G9
	E = base.B2i32(c == ax)
p:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if E == 0 {
		goto q
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	o = 781
	aA = m.G22
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	i = Fn4772(m, aB, b+68, -2147483647)
	a = m.M
	if i == H {
		e = o
		goto a
	}
	Fn4865(m, i, 0)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		e = o
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		e = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = o
a:
	ac = m.G1
	Fn4766(m, ac+61468, e, ac+922)
	a = m.M
	q = 0
r:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		r = q
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = q
	goto d
s:
	at = m.Env.PyObject_GetAttr(m, f, z)
	a = m.M
	c = at
	goto h
t:
	if g == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
c:
	an = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[73])))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if A == 0 {
		goto s
	}
	ap = m.T0[A].(func(*base.Module, int32, int32) int32)(m, f, z)
	a = m.M
	c = ap
	goto h
f:
	if l2 != 1 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		f = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
	f = k
	goto c
g:
	ai = m.G1
	aj = Fn4845(m, l3, l1+l2<<2, b+64, b+60, l2, s, ai+61484)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj < 0 {
		goto t
	}
	if l2 != 0 {
		f = g
		goto c
	}
	if g != 0 {
		f = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 61484
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	ak = m.G12
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, j+104287, b+32)
	a = m.M
	goto b
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto g
v:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		e = n
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = n
	goto a
o:
	D = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if D < 0 {
		goto v
	}
	E = D
	goto p
q:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		aC = m.G1
		aD = m.G6
		aE = *(*int32)(unsafe.Add(a, uint32(aD)))
		m.Env.PyErr_SetString(m, aE, aC+43478)
		a = m.M
		e = 782
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	L = b + 68
	N = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[74])))
	u = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[75])))
	if u != aF {
		goto x
	}
	O = 24
y:
	P = *(*int32)(unsafe.Add(a, uint32(p+O)))
	if P == 0 {
		goto k
	}
	aI = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, L, -2147483646, 0)
	a = m.M
	d = aI
z:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	S = 782
	if d == 0 {
		e = S
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
A:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	V = m.Env.PyObject_VectorcallMethod(m, aL, b+64, int32(-2147483647), U)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto e
	}
	v = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		Y = v
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto e
	}
	Y = X
B:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if V == 0 {
		e = S
		goto a
	}
	q = V
	goto r
k:
	aJ = m.Env.PyObject_VectorcallDict(m, p, L, int32(-2147483646), int32(0))
	a = m.M
	d = aJ
	goto z
x:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+85)))
	if aG&8 == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)+28))
	O = aH
	goto y
}
func Fn5156(m *base.Module) int32 {
	a := m.M
	var O, b, u, c, j, P, Q, R, S, T, v, k, U, V, W, X int32
	var Y, w, g, Z, aa, ab, ac, ad, ae, x, d, af, ag, ah, ai, aj int32
	var ak, al, am, y, l, an, ao, ap, aq, ar, z, h, as, at, au, av int32
	var aw, ax, A, n, ay, az, aA, aB, aC, B, o, aD, aE, aF, aG, aH int32
	var C, p, aI, aJ, aK, aL, aM, D, i, aN, aO, aP, aQ, aR, aS, E int32
	var q, aT, aU, aV, aW, aX, F, e, aY, aZ, a0, a1, a2, a3, a4, G int32
	var f, a5, a6, a7, a8, a9, ba, bb, H, I, J, s, K, t, L, N int32
	var r int32
	O = m.G0
	b = O - 80
	m.G0 = b
	u = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		r = u
		goto b
	}
	j = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	v = Fn5174(m, b+60, b+64, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83]))) = v
	if v == 0 {
		goto a
	}
	k = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	X = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	w = Fn5174(m, b+56, b+64, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87]))) = w
	if w == 0 {
		goto a
	}
	g = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	x = Fn5174(m, b+52, b+64, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92]))) = x
	if x == 0 {
		goto a
	}
	d = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	y = Fn5174(m, b+48, b+64, ak, al, am, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100]))) = y
	if y == 0 {
		goto a
	}
	l = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102])))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[103])))
	z = Fn5174(m, b+44, b+64, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104]))) = z
	if z == 0 {
		goto a
	}
	h = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108])))
	A = Fn5174(m, b+40, b+64, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112])))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113])))
	B = Fn5174(m, b+36, b+64, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114]))) = B
	if B == 0 {
		goto a
	}
	o = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[112])))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116])))
	C = Fn5174(m, b+32, b+64, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117]))) = C
	if C == 0 {
		goto a
	}
	p = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[80])))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[112])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[119])))
	D = Fn5174(m, b+28, b+64, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[120]))) = D
	if D == 0 {
		goto a
	}
	i = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	E = Fn5174(m, b+24, b+64, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125]))) = E
	if E == 0 {
		goto a
	}
	q = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[80])))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[127])))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[128])))
	F = Fn5174(m, b+20, b+64, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[129]))) = F
	if F == 0 {
		goto a
	}
	e = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	G = Fn5174(m, b+16, b+64, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136]))) = G
	if G == 0 {
		goto a
	}
	f = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	H = Fn5174(m, b+12, b+64, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143]))) = H
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		r = 0
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	s = 0
	if J == s {
		N = s
		goto c
	}
	r = s
b:
	m.G0 = b + 80
	return r
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = N
	goto b
a:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		r = u
		goto b
	}
	t = -1
	L = K + t
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		r = t
		goto b
	}
	N = t
	goto c
}
func Fn5464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, e, z, u, v, A, w, B, C, as, at, g, au, k, D int32
	var l, E, n, F, av, G, aw, H, ax, o, ay, az, aA, I, J, p int32
	var K, L, N, aB, d, aC, O, aD, P, aE, aF, c, q, Q, h, aG int32
	var aH, x, y, R, S, T, U, f, i, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, r, s, aj, ak, t, al, am, an, ao int32
	var ap, aq, j int32
	_ = aA
	ar = m.G0
	b = ar - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto p
	}
	j = 0
c:
	m.G0 = b + 48
	return j
p:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	if l3 == z {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u <= -1 {
		goto b
	}
	if u == 0 {
		goto i
	}
	if l2 != 2 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < A {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	C = 0
	as = m.G1
	at = Fn5454(m, l3, l1+l2<<2, b+40, e, b+32, C, u, as+30743, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if at < C {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	n = g
	F = au
t:
	av = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[144])))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if H == 0 {
		goto u
	}
	ax = m.T0[H].(func(*base.Module, int32, int32) int32)(m, n, G)
	a = m.M
	d = ax
v:
	if d == 0 {
		goto a
	}
	aC = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[145])))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if P == 0 {
		goto w
	}
	aE = m.T0[P].(func(*base.Module, int32, int32) int32)(m, d, O)
	a = m.M
	c = aE
x:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto y
	}
	if 1073741823 < q {
		goto k
	}
	Q = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	h = m.Env.PyDict_Copy(m, e)
	a = m.M
	if h == 0 {
		goto z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G21
	if aG == aH {
		goto A
	}
	f = 0
	i = c
	V = b + 44
	W = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	X = m.Env.PyObject_VectorcallDict(m, i, V, W, h)
	a = m.M
	if f == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if X == 0 {
		goto a
	}
	r = X
C:
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if s == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if t == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= an {
		j = r
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		j = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = r
	goto c
g:
	aq = m.G1
	Fn5366(m, aq+30710, 89, aq+1486)
	a = m.M
	j = 0
	goto c
D:
	ap = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto g
u:
	aB = m.Env.PyObject_GetAttr(m, n, G)
	a = m.M
	d = aB
	goto v
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		goto h
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	if L != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if N < 1073741824 {
		goto D
	}
	goto g
s:
	if g == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 30743
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	ay = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+104287, b)
	a = m.M
	goto b
i:
	if l2 != 2 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	n = k
	F = l
	goto t
a:
	ai = m.G1
	Fn5366(m, ai+30710, 90, ai+1486)
	a = m.M
	r = 0
	goto C
w:
	aF = m.Env.PyObject_GetAttr(m, d, O)
	a = m.M
	c = aF
	goto x
n:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto a
z:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto a
	}
	ah = c
	goto n
y:
	if 1073741823 < q {
		goto a
	}
	ae = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae == 0 {
		ah = d
		goto n
	}
	goto a
A:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
G:
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
H:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	f = y
	i = x
	V = b + 40
	W = 2
	goto B
}
func Fn5471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, am, b, F, l, G, s, H, t, I, u, J, v, an, ao, w int32
	var K, x, L, y, N, n, ap, aq, ar, z, as, at, O, P, A, B int32
	var au, C, D, d, e, av, aw, ax, ay, Q, az, R, h, i, f, aA int32
	var S, aB, aC, c, aD, T, U, V, W, X, Y, g, Z, aa, ab, ac int32
	var ad, ae, j, o, aE, aF, aG, p, af, ag, q, ah, ai, r, aj, ak int32
	var al, k int32
	var aH, aI int64
	_, _ = ar, aG
	E = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == E {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto i
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 32909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	ap = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+104287, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	al = m.G1
	Fn5366(m, al+32802, 109, al+1486)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 32909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21920
	aE = m.G12
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+104287, b+32)
	a = m.M
	goto b
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
v:
	j = l2 + B
	goto a
e:
	az = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[148])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if S == 0 {
		goto w
	}
	aB = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	c = aB
x:
	if c == 0 {
		goto l
	}
	aD = m.Env.PyObject_SetItem(m, c, i, h)
	a = m.M
	if aD < 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto n
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
n:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if i == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if h == 0 {
		k = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		k = g
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
p:
	O = 3
	P = l2 & O
	if P == O {
		D = l2
		goto y
	}
	A = b + 80 + l2<<2
	B = 0
z:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		goto v
	}
	C = B + 1
	if P^C != 3 {
		A = A + 4
		B = C
		goto z
	}
	D = l2 + C
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + D<<2
	e = D
A:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av == 0 {
		j = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aw != 0 {
		goto B
	}
	j = e + 1
	goto a
q:
	z = 0
	as = m.G1
	at = Fn5454(m, l3, G, b+64, z, b+80, l2, l, as+32909, z)
	a = m.M
	if at < z {
		goto b
	}
	goto p
i:
	if l2 != 3 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = 0
	an = m.G1
	ao = Fn5454(m, l3, G, b+64, v, b+80, l2, l, an+32909, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto j
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto k
B:
	ax = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ax == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ay == 0 {
		goto u
	}
	Q = e + 4
	if Q != 3 {
		d = d + 16
		e = Q
		goto A
	}
	goto e
w:
	aC = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	c = aC
	goto x
l:
	Fn5351(m, c)
	a = m.M
	Y = m.G1
	Fn5366(m, Y+32802, 114, Y+1486)
	a = m.M
	g = 0
	goto n
}
func Fn5855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, H, ar, j, I, t, J, u, K, as, at, v, L, w, N int32
	var k, au, av, aw, ax, ay, O, x, y, P, az, Q, R, z, f, g int32
	var aA, aB, aC, aD, S, d, A, T, B, aE, aF, U, V, aG, l, C int32
	var W, c, aH, aI, X, aJ, aK, Y, aL, aM, aN, aO, aP, aQ, Z, aa int32
	var ab, D, ac, ad, ae, E, af, aR, F, G, n, ag, e, o, ah, ai int32
	var p, aj, ak, h, q, aS, aT, aU, r, al, am, s, an, ao, ap, i int32
	var aV int64
	_, _ = aw, aU
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aV = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	if l3 == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto k
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 47106
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21920
	au = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, k+104287, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ap = m.G1
	Fn5798(m, ap+46890, 49, ap+1149)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 47106
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21920
	aS = m.G12
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, q+104287, b+32)
	a = m.M
	goto b
s:
	h = f + 2
	goto a
t:
	h = f + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		B = A
		goto u
	}
	T = A + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	B = T
u:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = m.G28
	if aE != aF {
		goto v
	}
	if B <= 1073741823 {
		goto w
	}
	c = d
g:
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[151])))
	if aI == 0 {
		goto l
	}
	X = 51
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[152])))
	Y = Fn5856(m, c, aK)
	a = m.M
	if Y < 0 {
		D = X
		goto m
	}
	if Y != 0 {
		goto l
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[153])))
	aN = m.G40
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	Fn5844(m, aO, aM)
	a = m.M
	D = X
m:
	ac = c
	ad = D
x:
	ae = m.G1
	Fn5798(m, ae+46890, ad, ae+1149)
	a = m.M
	E = ac
	af = 0
y:
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aR
	G = E
	n = af
z:
	if 1073741823 < F {
		e = n
		goto h
	}
	ag = F + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ag
	if ag != 0 {
		e = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	e = n
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		i = e
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		i = e
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		i = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = e
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		z = l2
		goto A
	}
	x = l2
	y = b + 72 + l2<<2
	P = O
B:
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if az == 0 {
		h = x
		goto a
	}
	Q = x + 1
	R = P + -1
	if R != 0 {
		x = Q
		y = y + 4
		P = R
		goto B
	}
	z = Q
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = z
	g = b + 72 + z<<2
C:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if aA == 0 {
		h = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aB != 0 {
		goto D
	}
	h = f + 1
	goto a
p:
	ax = m.G1
	ay = Fn5843(m, l3, I, b+56, b+72, l2, j, ax+47106)
	a = m.M
	if ay < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	as = m.G1
	at = Fn5843(m, l3, I, b+56, b+72, l2, j, as+47106)
	a = m.M
	if at < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto k
D:
	aC = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aC == 0 {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aD == 0 {
		goto t
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto C
	}
	goto e
o:
	if 1073741823 < C {
		c = l
		goto g
	}
	W = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		c = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto g
v:
	V = m.Env.PyNumber_Long(m, d)
	a = m.M
	if V != 0 {
		goto I
	}
	ac = d
	ad = 50
	goto x
w:
	U = B + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	l = d
	C = U
	goto o
I:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	l = V
	C = aG
	goto o
l:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G27
	if aP != aQ {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z <= 1073741823 {
		goto K
	}
	e = c
	goto h
J:
	ab = m.Env.PyObject_Str(m, c)
	a = m.M
	if ab == 0 {
		goto L
	}
	E = c
	af = ab
	goto y
K:
	aa = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	F = aa
	G = c
	n = c
	goto z
L:
	D = 52
	goto m
}
func Fn6165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, am, b, F, l, G, s, H, t, I, u, J, v, an, ao, w int32
	var K, x, L, y, N, n, ap, aq, ar, z, as, at, O, P, A, B int32
	var au, C, D, d, e, av, aw, ax, ay, Q, az, R, h, i, f, aA int32
	var S, aB, aC, c, aD, T, U, V, W, X, Y, g, Z, aa, ab, ac int32
	var ad, ae, j, o, aE, aF, aG, p, af, ag, q, ah, ai, r, aj, ak int32
	var al, k int32
	var aH, aI int64
	_, _ = ar, aG
	E = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == E {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto i
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 84808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	ap = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+104287, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	al = m.G1
	Fn5898(m, al+84755, 699, al+1745)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 84808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21920
	aE = m.G12
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+104287, b+32)
	a = m.M
	goto b
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
v:
	j = l2 + B
	goto a
e:
	az = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[156])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if S == 0 {
		goto w
	}
	aB = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	c = aB
x:
	if c == 0 {
		goto l
	}
	aD = m.Env.PyObject_SetItem(m, c, i, h)
	a = m.M
	if aD < 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto n
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
n:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if i == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if h == 0 {
		k = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		k = g
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
p:
	O = 3
	P = l2 & O
	if P == O {
		D = l2
		goto y
	}
	A = b + 80 + l2<<2
	B = 0
z:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		goto v
	}
	C = B + 1
	if P^C != 3 {
		A = A + 4
		B = C
		goto z
	}
	D = l2 + C
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + D<<2
	e = D
A:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av == 0 {
		j = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aw != 0 {
		goto B
	}
	j = e + 1
	goto a
q:
	z = 0
	as = m.G1
	at = Fn6017(m, l3, G, b+64, z, b+80, l2, l, as+84808, z)
	a = m.M
	if at < z {
		goto b
	}
	goto p
i:
	if l2 != 3 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = 0
	an = m.G1
	ao = Fn6017(m, l3, G, b+64, v, b+80, l2, l, an+84808, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto j
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto k
B:
	ax = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ax == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ay == 0 {
		goto u
	}
	Q = e + 4
	if Q != 3 {
		d = d + 16
		e = Q
		goto A
	}
	goto e
w:
	aC = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	c = aC
	goto x
l:
	Fn5873(m, c)
	a = m.M
	Y = m.G1
	Fn5898(m, Y+84755, 700, Y+1745)
	a = m.M
	g = 0
	goto n
}
func Fn6172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, am, b, F, l, G, s, H, t, I, u, J, v, an, ao, w int32
	var K, x, L, y, N, n, ap, aq, ar, z, as, at, O, P, A, B int32
	var au, C, D, d, e, av, aw, ax, ay, Q, az, R, h, i, f, aA int32
	var S, aB, aC, c, aD, T, U, V, W, X, Y, g, Z, aa, ab, ac int32
	var ad, ae, j, o, aE, aF, aG, p, af, ag, q, ah, ai, r, aj, ak int32
	var al, k int32
	var aH, aI int64
	_, _ = ar, aG
	E = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == E {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto i
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 90708
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	ap = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+104287, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	al = m.G1
	Fn5898(m, al+90677, 715, al+1745)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 90708
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21920
	aE = m.G12
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+104287, b+32)
	a = m.M
	goto b
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
v:
	j = l2 + B
	goto a
e:
	az = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[156])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if S == 0 {
		goto w
	}
	aB = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	c = aB
x:
	if c == 0 {
		goto l
	}
	aD = m.Env.PyObject_SetItem(m, c, i, h)
	a = m.M
	if aD < 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto n
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
n:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if i == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if h == 0 {
		k = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		k = g
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
p:
	O = 3
	P = l2 & O
	if P == O {
		D = l2
		goto y
	}
	A = b + 80 + l2<<2
	B = 0
z:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		goto v
	}
	C = B + 1
	if P^C != 3 {
		A = A + 4
		B = C
		goto z
	}
	D = l2 + C
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + D<<2
	e = D
A:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av == 0 {
		j = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aw != 0 {
		goto B
	}
	j = e + 1
	goto a
q:
	z = 0
	as = m.G1
	at = Fn6017(m, l3, G, b+64, z, b+80, l2, l, as+90708, z)
	a = m.M
	if at < z {
		goto b
	}
	goto p
i:
	if l2 != 3 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = 0
	an = m.G1
	ao = Fn6017(m, l3, G, b+64, v, b+80, l2, l, an+90708, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto j
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto k
B:
	ax = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ax == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ay == 0 {
		goto u
	}
	Q = e + 4
	if Q != 3 {
		d = d + 16
		e = Q
		goto A
	}
	goto e
w:
	aC = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	c = aC
	goto x
l:
	Fn5873(m, c)
	a = m.M
	Y = m.G1
	Fn5898(m, Y+90677, 716, Y+1745)
	a = m.M
	g = 0
	goto n
}
func Fn7053(m *base.Module) int32 {
	a := m.M
	var J, b, r, c, e, K, L, N, O, P, s, Q, R, S, T, U int32
	var t, n, V, W, X, Y, Z, u, k, aa, ab, ac, ad, ae, af, v int32
	var i, ag, ah, ai, aj, ak, al, am, an, w, f, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, x, g, ay, az, aA, aB, aC, y, aD, aE, aF int32
	var aG, z, d, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, A, l, aW, aX, aY, aZ, a0, a1, B, h, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, C, j, bb, bc, bd, be, bf, bg, bh, D, E int32
	var F, p, G, q, H, I, o int32
	var bi int64
	J = m.G0
	b = J - 96
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	e = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	bi = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	t = Fn7065(m, b+44, b+48, S, T, U, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169]))) = t
	if t == 0 {
		goto a
	}
	n = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[166])))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[162])))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[172])))
	u = Fn7065(m, b+40, b+48, X, Y, Z, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[173]))) = u
	if u == 0 {
		goto a
	}
	k = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[177])))
	af = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[178])))
	v = Fn7065(m, b+36, b+48, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[179]))) = v
	if v == 0 {
		goto a
	}
	i = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
	w = Fn7065(m, b+32, b+48, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[186]))) = w
	if w == 0 {
		goto a
	}
	f = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191])))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[192])))
	x = Fn7065(m, b+28, b+48, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[193]))) = x
	if x == 0 {
		goto a
	}
	g = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	z = Fn7065(m, b+24, b+48, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200]))) = z
	if z == 0 {
		goto a
	}
	d = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	A = Fn7065(m, b+20, b+48, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211]))) = A
	if A == 0 {
		goto a
	}
	l = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166])))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[213])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[214])))
	B = Fn7065(m, b+16, b+48, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[215]))) = B
	if B == 0 {
		goto a
	}
	h = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
	C = Fn7065(m, b+12, b+48, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221]))) = C
	if C == 0 {
		goto a
	}
	j = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[166])))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[223])))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[224])))
	D = Fn7065(m, b+8, b+48, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[225]))) = D
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		o = 0
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	p = 0
	if F == p {
		I = p
		goto c
	}
	o = p
b:
	m.G0 = b + 96
	return o
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = I
	goto b
a:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		o = r
		goto b
	}
	q = -1
	H = G + q
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		o = q
		goto b
	}
	I = q
	goto c
}
func Fn7554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, b, c, aK, aL, aM, aN, aO, g, N, aP, aQ, aR, r, aS, aT int32
	var O, P, s, aU, Q, t, z, R, S, aV, h, A, f, aW, T, aX int32
	var B, U, C, V, W, D, E, X, j, F, Y, Z, aY, aZ, a0, k int32
	var aa, ab, ac, ad, ae, af, l, ag, ah, u, ai, aj, n, ak, al, a1 int32
	var a2, o, am, an, d, ao, ap, aq, G, a3, a4, e, ar, H, as, at int32
	var au, av, I, a5, a6, aw, ax, J, ay, az, aA, v, aB, aC, aD, p int32
	var q, w, x, aE, aF, i, aG, aH, K, a7, aI, y, L int32
	_ = aR
	aJ = m.G0
	b = aJ - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aK {
	case 0:
		goto u
	case 1:
		goto v
	default:
		L = 0
	}
k:
	m.G0 = b + 16
	return L
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7387(m, l0)
	a = m.M
	L = y
	goto k
a:
	K = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a7 == K {
		y = K
		goto c
	}
	aI = m.G1
	Fn7519(m)
	a = m.M
	Fn7376(m, aI+26603, 230, aI+1905)
	a = m.M
	y = K
	goto c
d:
	if i == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
l:
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		i = x
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		i = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = x
	goto d
b:
	if p == 0 {
		i = q
		goto d
	}
	w = p
	x = q
	goto l
m:
	p = aD
	q = 0
	goto b
n:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	if u == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
w:
	al = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = m.Env.PyObject_VectorcallMethod(m, a2, b+8, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if o == 0 {
		aD = l
		goto m
	}
	d = Fn7528(m, o)
	a = m.M
	if d == 0 {
		p = l
		q = o
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
x:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	e = m.Env.PyObject_VectorcallMethod(m, a4, b+8, int32(-2147483647), G)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto g
	}
	H = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		at = H
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto g
	}
	at = as
y:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if e == 0 {
		p = l
		q = G
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
z:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	aw = m.Env.PyObject_VectorcallMethod(m, a6, b+8, int32(-2147483647), I)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto h
	}
	J = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		az = J
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto h
	}
	az = ay
A:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if aw == 0 {
		p = l
		q = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	L = aw
	goto k
e:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		y = ac
		goto c
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	y = ae
	goto c
r:
	Y = m.T0[F].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Y != 0 {
		af = X
		l = j
		ag = Y
		ah = F
		goto n
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		k = j
		goto e
	}
	aY = m.G23
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = Fn7410(m, Z, aZ)
	a = m.M
	if a0 == 0 {
		aD = j
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	k = j
	goto e
j:
	aW = m.G32
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if A != aW {
		goto B
	}
	if T <= h {
		k = f
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = *(*int32)(unsafe.Add(a, uint32(aX+h<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if U < 1073741824 {
		W = U
		D = B
		goto s
	}
	E = B
t:
	af = h + 1
	l = f
	ag = E
	ah = 0
	goto n
v:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	if l2 == z {
		p = t
		q = z
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if S != 0 {
		X = R
		j = t
		F = S
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = R
	A = aV
	f = t
	goto j
u:
	aL = m.G5
	if l2 == aL {
		goto C
	}
	if l2 == 0 {
		goto a
	}
	aM = m.G1
	aN = m.G12
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	m.Env.PyErr_SetString(m, aO, aM+27013)
	a = m.M
	goto a
C:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = N + 97487
		aP = m.G38
		aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
		aR = m.Env.PyErr_Format(m, aQ, N+7505, b)
		a = m.M
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = m.G32
	if r == aS {
		goto D
	}
	aT = m.G31
	if r != aT {
		goto E
	}
D:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		h = O
		A = r
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 1
	h = O
	A = r
	f = g
	goto j
E:
	s = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if s == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aU)+112))
	if Q != 0 {
		X = -1
		j = s
		F = Q
		goto r
	}
	w = s
	x = 0
	goto l
s:
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
	E = D
	goto t
B:
	if T <= h {
		k = f
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(f+h<<2+16)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		E = C
		goto t
	}
	W = V
	D = C
	goto s
}
func Fn7946(m *base.Module, l0 int32) {
	a := m.M
	var au, av, aw, ax, ay, az, aA, b, z, A, c, B, C, d, D, E int32
	var e, F, G, f, H, I, g, J, K, h, L, N, i, O, P, j int32
	var Q, R, k, S, T, l, U, V, n, W, X, o, Y, Z, p, aa int32
	var ab, q, ac, ad, r, ae, af, s, ag, ah, t, ai, aj, u, ak, al int32
	var v, am, an, w, ao, ap, x, aq, ar, aB, as, y, aC, at, aD int32
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+196))
	if av == 0 {
		goto a
	}
	aw = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aw != 0 {
		goto a
	}
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if az != ax+4305 {
		goto a
	}
	aA = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aA != 0 {
		goto x
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto e
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto h
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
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
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	aB = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[230])))
	if 7 < y {
		goto y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if aC != 96 {
		goto y
	}
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[230]))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(at+939252+y<<2+1816))) = l0
	return
x:
	return
y:
	aD = *(*int32)(unsafe.Add(a, uint32(as)+160))
	m.T0[aD].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto x
}
func Fn9556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var au, j, s, y, av, z, A, aw, t, ax, k, B, C, ay, az, aA int32
	var D, d, aB, E, aC, F, aD, aE, b, G, H, I, J, aF, u, aG int32
	var l, K, L, aH, aI, aJ, N, e, aK, O, aL, P, aM, aN, f, Q int32
	var R, aO, S, aP, T, aQ, aR, c, U, V, aS, W, aT, aU, v, X int32
	var aV, aW, aX, aY, w, Y, n, Z, aa, aZ, a0, ab, ac, ad, ae, af int32
	var ag, ah, ai, g, h, aj, ak, p, x, al, am, q, an, ao, i, ap int32
	var aq, ar, r, as, at, o int32
	au = m.G0
	j = au - 16
	m.G0 = j
	if l2 == 0 {
		goto e
	}
	s = 0
	y = m.Env.PyDict_Size(m, l2)
	a = m.M
	if y < s {
		o = s
		goto c
	}
	if y == 0 {
		goto e
	}
	av = m.G1
	Fn9557(m, av+32083, l2)
	a = m.M
	o = s
c:
	m.G0 = j + 16
	return o
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < z {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
s:
	A = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[231])))
	t = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[232])))
	ax = *(*int32)(unsafe.Add(a, uint32(t)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aw, t, ax)
	a = m.M
	if k == 0 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		d = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
	d = k
f:
	aB = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[233])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if F == 0 {
		goto u
	}
	aD = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, E)
	a = m.M
	b = aD
v:
	if b != 0 {
		goto w
	}
	p = d
	x = 0
x:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	if b == 0 {
		i = x
		goto d
	}
	q = x
y:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		i = q
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		i = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	i = q
d:
	if i == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a:
	ar = m.G1
	Fn9503(m, ar+32060, 126, ar+2801)
	a = m.M
	r = 0
z:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < as {
		o = r
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = at
	if at != 0 {
		o = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	o = r
	goto c
t:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto A
	}
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, C, az)
	a = m.M
	if aA == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	D = Fn9505(m, t)
	a = m.M
	if D == 0 {
		goto a
	}
	d = D
	goto f
u:
	aE = m.Env.PyObject_GetAttr(m, d, E)
	a = m.M
	b = aE
	goto v
w:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 1
B:
	J = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[231])))
	u = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[232])))
	aG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aF, u, aG)
	a = m.M
	if l == 0 {
		goto C
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		e = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 1
	e = l
i:
	aK = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[233])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if P == 0 {
		goto D
	}
	aM = m.T0[P].(func(*base.Module, int32, int32) int32)(m, e, O)
	a = m.M
	f = aM
E:
	if f != 0 {
		goto F
	}
	g = e
	h = 0
b:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	if g == 0 {
		q = h
		goto y
	}
	p = g
	x = h
	goto x
k:
	ai = 0
	g = ai
	h = ai
	goto b
C:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto G
	}
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, L, aI)
	a = m.M
	if aJ == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	N = Fn9505(m, u)
	a = m.M
	if N == 0 {
		goto k
	}
	e = N
	goto i
D:
	aN = m.Env.PyObject_GetAttr(m, e, O)
	a = m.M
	f = aN
	goto E
F:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aO = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[234])))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if T == 0 {
		goto H
	}
	aQ = m.T0[T].(func(*base.Module, int32, int32) int32)(m, f, S)
	a = m.M
	c = aQ
I:
	if c != 0 {
		goto J
	}
	g = 0
	h = f
	goto b
H:
	aR = m.Env.PyObject_GetAttr(m, f, S)
	a = m.M
	c = aR
	goto I
J:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aS)+64))
	if W == 0 {
		goto K
	}
	aT = m.G1
	aU = m.Env.Py_EnterRecursiveCall(m, aT+11065)
	a = m.M
	if aU == 0 {
		goto L
	}
	g = c
	h = 0
	goto b
n:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = n
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b
	ab = m.Env.PyObject_VectorcallMethod(m, a0, j+8, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	if ab != 0 {
		r = ab
		goto z
	}
	goto a
K:
	w = 0
	Y = m.Env.PyObject_Call(m, c, l1, w)
	a = m.M
	if Y == w {
		g = c
		h = w
		goto b
	}
	n = Y
	goto n
L:
	v = 0
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if X != 0 {
		n = X
		goto n
	}
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV != 0 {
		g = c
		h = v
		goto b
	}
	aW = m.G1
	aX = m.G19
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.Env.PyErr_SetString(m, aY, aW+43629)
	a = m.M
	g = c
	h = v
	goto b
}
func Fn9897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, ai, b, aj, s, t, w, ak, al, f, p, am, an, ao, q, x int32
	var c, ap, d, y, aq, z, ar, A, as, r, at, au, av, B, C, aw int32
	var e, D, ax, E, ay, F, az, aA, g, G, H, aB, I, aC, J, aD int32
	var aE, i, aF, aG, h, K, L, N, O, P, Q, R, aH, S, T, aI int32
	var aJ, aK, aL, U, V, j, k, W, X, Y, Z, aa, ab, ac, ad, u int32
	var ae, l, n, af, ag, ah, o int32
	var aM int64
	_, _, _ = ao, av, aL
	v = 0
	ai = m.G0
	b = ai - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	aj = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	if l3 == v {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 104833
	at = m.G12
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, r+104287, b+16)
	a = m.M
a:
	ah = m.G1
	Fn9652(m, ah+85930, 1043, ah+2501)
	a = m.M
	o = 0
c:
	m.G0 = b + 96
	return o
h:
	D = 0
	if e != 0 {
		goto r
	}
	j = 0
	k = D
i:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if j == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if k == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto b
	}
	ac = k
s:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
b:
	ad = m.G1
	Fn9652(m, ad+85930, 1044, ad+2501)
	a = m.M
	u = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae == u {
		o = u
		goto c
	}
	l = u
	n = ae
k:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		o = l
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		o = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = l
	goto c
t:
	aw = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	e = aw
	goto h
u:
	if f == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	ap = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[237])))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
v:
	aq = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[238])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if A == 0 {
		goto t
	}
	as = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	e = as
	goto h
f:
	if l2 != 1 {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	c = q
	goto e
g:
	ak = m.G1
	al = Fn9778(m, l3, l1+l2<<2, b+80, b+76, l2, s, ak+87816)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al < 0 {
		goto u
	}
	if l2 != 0 {
		c = f
		goto e
	}
	if f != 0 {
		c = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p + 104833
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, p+104287, b+48)
	a = m.M
	goto a
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
r:
	ax = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[239])))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if F == 0 {
		goto y
	}
	az = m.T0[F].(func(*base.Module, int32, int32) int32)(m, e, E)
	a = m.M
	g = az
z:
	if g == 0 {
		j = e
		k = D
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto l
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aB = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[240])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if J == 0 {
		goto A
	}
	aD = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	i = aD
B:
	if i != 0 {
		goto C
	}
	j = 0
	k = g
	goto i
y:
	aA = m.Env.PyObject_GetAttr(m, e, E)
	a = m.M
	g = aA
	goto z
A:
	aE = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	i = aE
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	h = m.Env.PyObject_VectorcallMethod(m, aG, b+80, int32(-2147483645), int32(0))
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto n
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto o
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if h == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = m.G27
	if R == aH {
		l = h
		n = c
		goto k
	}
	S = m.G5
	if h == S {
		l = S
		n = c
		goto k
	}
	T = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 22063
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	aJ = m.G12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, T+21685, b)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto b
	}
	ac = h
	goto s
}
func Fn10052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, av, b, H, aw, ax, ay, I, J, K, L, q, g, N, az, aA int32
	var u, O, P, aB, k, Q, c, l, v, aC, aD, aE, n, R, aF, o int32
	var S, T, w, U, V, j, aG, aH, aI, aJ, aK, x, W, aL, y, z int32
	var X, aM, Y, Z, aN, A, aO, B, aa, aP, C, aQ, aR, D, ab, ac int32
	var E, ad, aS, r, p, F, ae, af, e, aT, aU, ag, s, ah, G, ai int32
	var aj, ak, aV, aW, d, h, al, am, an, ao, ap, aq, aX, aY, aZ, ar int32
	var as, at, au, f, i int32
	_ = aZ
	t = 0
	av = m.G0
	b = av - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = m.G33
	ax = m.G11
	ay = m.G1
	I = base.B2i32(H != ax) & base.B2i32(H != aw)
	if I != 0 {
		goto q
	}
	J = m.Env.PyDict_Size(m, l1)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K <= 1073741823 {
		goto r
	}
	c = l1
	l = J
c:
	j = 0
f:
	if I != 0 {
		goto s
	}
	aG = m.Env.PyDict_Size(m, c)
	a = m.M
	if l == aG {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+39568)
	a = m.M
	r = j
	p = -1
g:
	if p < 0 {
		f = c
		goto a
	}
	if p != 0 {
		d = r
		goto h
	}
i:
	F = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		i = F
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		i = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = F
b:
	m.G0 = b + 48
	return i
a:
	Fn9903(m, f)
	a = m.M
	i = -1
	goto b
j:
	v = 0
	aC = m.G4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_ExceptionMatches(m, aD)
	a = m.M
	if aE == v {
		f = v
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.Env.PyTuple_Pack(m, int32(1), b)
	a = m.M
	if n == 0 {
		f = v
		goto a
	}
	R = 0
	aF = m.G11
	o = m.Env.PyObject_Call(m, aF, n, R)
	a = m.M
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
	if o == 0 {
		f = R
		goto a
	}
	w = Fn10051(m, l0, o)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		i = w
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		i = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = w
	goto b
q:
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[242])))
	if L == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	q = 0
	g = m.Env.PyObject_VectorcallMethod(m, L, b+44, int32(-2147483647), q)
	a = m.M
	if g == q {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = m.G31
	if N != az {
		goto v
	}
	c = g
	l = q
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + 1
	c = l1
	l = J
	goto c
d:
	Q = 0
	if k == Q {
		goto j
	}
	c = k
	l = Q
	goto c
u:
	aB = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	k = aB
	goto d
v:
	aA = m.G32
	if N == aA {
		c = g
		l = q
		goto c
	}
	u = m.Env.PyObject_GetIter(m, g)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		k = u
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		k = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = u
	goto d
l:
	if al != 1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq + 39326
	aX = m.G12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, aq+104738, b+16)
	a = m.M
w:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		f = c
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = c
	goto a
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	al = m.Env.PyDict_SetDefaultRef(m, l0, d, h, int32(0))
	a = m.M
	if al != 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		j = d
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		j = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = d
	goto f
e:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+87)))
	if aU&4 == 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ag != 2 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ai + 1
A:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	d = s
	goto h
s:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G31
	if Z != aN {
		goto B
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO <= A {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(c+16+A<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if aa < 1073741824 {
		ac = aa
		E = B
		goto p
	}
	e = B
	goto e
t:
	aK = m.Env.PyDict_Next(m, c, b+28, b+44, b+40)
	a = m.M
	if aK == 0 {
		r = j
		p = 0
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		y = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = aL
C:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		Y = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y = aM
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	r = y
	p = 1
	goto g
E:
	ad = m.Env.PyIter_Next(m, c)
	a = m.M
	if ad != 0 {
		e = ad
		goto e
	}
	aS = Fn10053(m)
	a = m.M
	r = j
	p = aS
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
	e = E
	goto e
B:
	aP = m.G32
	if Z != aP {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ <= C {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aR+C<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741824 <= ab {
		e = D
		goto e
	}
	ac = ab
	E = D
	goto p
x:
	aV = Fn10055(m, e, b+36, b+32)
	a = m.M
	if aV != 0 {
		f = c
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = aW
	goto h
y:
	if ag < 0 {
		f = c
		goto a
	}
	Fn10054(m, e)
	a = m.M
	f = c
	goto a
	goto l
}
func Fn10184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ao, b, ap, t, u, A, v, aq, ar, g, n, as, at, au, o int32
	var B, c, C, av, w, aw, j, D, p, ax, ay, az, E, F, G, aA int32
	var aB, aC, H, I, d, aD, aE, x, y, J, K, L, N, h, k, O int32
	var P, Q, e, R, S, T, U, q, aF, V, aG, W, aH, aI, X, r int32
	var Y, aJ, Z, aK, aa, aL, aM, aN, aO, ab, ac, ad, ae, aP, af, aQ int32
	var aR, ag, ah, ai, aj, ak, f, al, i, s, am, an, l int32
	var aS int64
	_, _ = au, az
	z = 0
	ao = m.G0
	b = ao - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ap = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == z {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104833
	ax = m.G12
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, p+104287, b)
	a = m.M
b:
	I = m.G1
	Fn10080(m, I+77624, 150, I+2360)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 0 {
		l = i
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		l = i
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = i
	goto c
a:
	al = m.G1
	Fn10080(m, al+77624, f, al+2360)
	a = m.M
	i = 0
	goto d
e:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = m.G21
	if aD == aE {
		goto p
	}
	h = 0
	k = d
	O = b + 60
	P = -2147483648
q:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	e = Fn10092(m, k, O, P)
	a = m.M
	if h == Q {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	q = 151
	if e == 0 {
		f = q
		goto a
	}
	aF = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[246])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	if W == 0 {
		goto r
	}
	aH = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, e)
	a = m.M
	X = aH
s:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if X < 0 {
		goto t
	}
	if 1073741823 < r {
		goto k
	}
	Y = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aJ = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[247])))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+76))
	if aa == 0 {
		goto u
	}
	aL = m.G5
	aM = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, aL)
	a = m.M
	ab = aM
v:
	if 0 <= ab {
		goto w
	}
	f = 152
	goto a
x:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto l
	}
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_GivenExceptionMatches(m, G, aB)
	a = m.M
	if aC != 0 {
		goto y
	}
	f = 151
	goto a
z:
	if g == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	C = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[244])))
	w = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[245])))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, av, w, aw)
	a = m.M
	if j == 0 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		d = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
	d = j
	goto e
h:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto g
i:
	v = 0
	aq = m.G1
	ar = Fn10172(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, aq+80351, v)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ar < v {
		goto z
	}
	if l2 != 0 {
		c = g
		goto g
	}
	if g != 0 {
		c = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104833
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, n+104287, b+32)
	a = m.M
	goto b
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto i
l:
	H = Fn10099(m, w)
	a = m.M
	if H != 0 {
		d = H
		goto e
	}
	f = 151
	goto a
y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
p:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
C:
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
D:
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
	h = y
	k = x
	O = b + 56
	P = 1
	goto q
r:
	aI = m.Env.PyObject_SetAttr(m, c, V, e)
	a = m.M
	X = aI
	goto s
t:
	if 1073741823 < r {
		f = q
		goto a
	}
	ak = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		f = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = q
	goto a
u:
	aN = m.G5
	aO = m.Env.PyObject_SetAttr(m, c, Z, aN)
	a = m.M
	ab = aO
	goto v
w:
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[248])))
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[249])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	if af == 0 {
		goto E
	}
	aQ = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, ad)
	a = m.M
	ag = aQ
F:
	if 0 <= ag {
		goto G
	}
	f = 153
	goto a
E:
	aR = m.Env.PyObject_SetAttr(m, c, ae, ad)
	a = m.M
	ag = aR
	goto F
G:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		i = ah
		goto d
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	i = aj
	goto d
}
func Fn10223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ap, b, aq, u, v, D, w, ar, as, f, q, at, au, av, r int32
	var E, e, aw, F, ax, G, ay, s, az, aA, aB, H, I, aC, c, k int32
	var J, aD, x, aE, l, K, L, aF, aG, aH, N, d, aI, aJ, y, z int32
	var O, P, Q, R, S, n, h, T, U, i, V, W, X, Y, Z, aa int32
	var ab, ac, ad, aK, A, ae, aL, aM, aN, af, aO, ag, aP, aQ, B, o int32
	var ah, ai, aj, ak, j, al, g, t, am, an, ao, p int32
	var aR int64
	_, _ = av, aB
	C = 0
	ap = m.G0
	b = ap - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	aq = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == C {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 7138
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104833
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, s+104287, b)
	a = m.M
a:
	ao = m.G1
	Fn10080(m, ao+7121, 264, ao+2360)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
j:
	k = 265
	if c == 0 {
		j = k
		goto b
	}
	J = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[244])))
	x = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[250])))
	aE = *(*int32)(unsafe.Add(a, uint32(x)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aD, x, aE)
	a = m.M
	if l == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		d = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 1
	d = l
k:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = m.G21
	if aI == aJ {
		goto u
	}
	S = b + 60
	n = d
	h = 0
	T = -2147483648
v:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	i = Fn10092(m, n, S, T)
	a = m.M
	if h == U {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if i == 0 {
		goto e
	}
	Z = Fn10205(m, c, i)
	a = m.M
	if Z < 0 {
		o = i
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if Z == 0 {
		goto w
	}
	aK = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[248])))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		g = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[248])))
	g = aM
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		p = g
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		p = g
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		p = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = g
	goto c
x:
	aC = m.Env.PyObject_GetAttr(m, e, F)
	a = m.M
	c = aC
	goto j
y:
	if f == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	aw = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[247])))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if G == 0 {
		goto x
	}
	ay = m.T0[G].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	c = ay
	goto j
h:
	if l2 != 1 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	e = r
	goto g
i:
	w = 0
	ar = m.G1
	as = Fn10172(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, ar+7138, w)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if as < w {
		goto y
	}
	if l2 != 0 {
		e = f
		goto g
	}
	if f != 0 {
		e = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 7138
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104833
	at = m.G12
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, q+104287, b+32)
	a = m.M
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto i
b:
	al = m.G1
	Fn10080(m, al+7121, j, al+2360)
	a = m.M
	g = 0
	goto f
m:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if o == 0 {
		j = k
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		j = k
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		j = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = k
	goto b
e:
	o = 0
	goto m
t:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto B
	}
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_GivenExceptionMatches(m, L, aG)
	a = m.M
	if aH == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	N = Fn10099(m, x)
	a = m.M
	if N == 0 {
		goto e
	}
	d = N
	goto k
u:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
C:
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto q
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	S = b + 56
	n = y
	h = z
	T = 1
	goto v
w:
	aN = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[249])))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if ag == 0 {
		goto E
	}
	aP = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, e, af)
	a = m.M
	B = aP
F:
	if B != 0 {
		g = B
		goto f
	}
	j = 267
	goto b
E:
	aQ = m.Env.PyObject_GetAttr(m, e, af)
	a = m.M
	B = aQ
	goto F
}
func Fn10549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, d, av, y, aw, z, ax, ay, c, A, az, r, aA, j, B, C int32
	var aB, aC, aD, D, e, aE, E, aF, F, aG, aH, f, p, G, aI, aJ int32
	var s, t, H, I, J, K, L, k, h, N, b, O, P, Q, R, aK int32
	var aL, aM, aN, S, T, U, V, W, aO, u, aP, l, X, Y, aQ, aR int32
	var aS, Z, g, aT, aU, v, w, aa, ab, ac, ad, ae, n, i, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, aV, q, x, as, at int32
	var o int32
	au = m.G0
	d = au - 16
	m.G0 = d
	av = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[251])))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if z == 0 {
		goto n
	}
	ax = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = ax
o:
	if c == 0 {
		goto p
	}
	A = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[252])))
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[253])))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, az, r, aA)
	a = m.M
	if j == 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		e = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = B + 1
	e = j
e:
	aE = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[254])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if F == 0 {
		goto r
	}
	aG = m.T0[F].(func(*base.Module, int32, int32) int32)(m, e, E)
	a = m.M
	f = aG
s:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto t
	}
	if 1073741823 < p {
		goto f
	}
	G = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G21
	if aI == aJ {
		goto u
	}
	L = d + 12
	k = f
	h = 0
	N = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	b = Fn10443(m, k, L, N)
	a = m.M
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
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if b == 0 {
		goto a
	}
	aK = m.G9
	if b == aK {
		goto h
	}
	aL = m.G10
	if b == aL {
		goto h
	}
	aM = m.G5
	if b != aM {
		goto w
	}
h:
	aN = m.G9
	T = base.B2i32(b == aN)
x:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto i
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	if T == 0 {
		goto y
	}
	W = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[252])))
	u = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[255])))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aO, u, aP)
	a = m.M
	if l == 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		g = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
	g = l
j:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aU = m.G21
	if aT == aU {
		goto A
	}
	ae = d + 12
	n = g
	i = 0
	af = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	ag = Fn10443(m, n, ae, af)
	a = m.M
	if i == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if ag == 0 {
		goto a
	}
	ar = ag
C:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	q = ar
	x = aV
D:
	if 1073741823 < x {
		o = q
		goto b
	}
	as = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		o = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = q
b:
	m.G0 = d + 16
	return o
n:
	ay = m.Env.PyObject_GetAttr(m, l1, y)
	a = m.M
	c = ay
	goto o
p:
	at = m.G1
	Fn10448(m, at+41199, 104, at+1987)
	a = m.M
	o = 0
	goto b
a:
	aq = m.G1
	Fn10448(m, aq+41199, 105, aq+1987)
	a = m.M
	ar = 0
	goto C
q:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto E
	}
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_GivenExceptionMatches(m, C, aC)
	a = m.M
	if aD == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	D = Fn10451(m, r)
	a = m.M
	if D == 0 {
		goto a
	}
	e = D
	goto e
r:
	aH = m.Env.PyObject_GetAttr(m, e, E)
	a = m.M
	f = aH
	goto s
t:
	if 1073741823 < p {
		goto a
	}
	ap = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
u:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
F:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
G:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	L = d + 8
	k = s
	h = t
	N = 2
	goto v
H:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
w:
	S = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if S < 0 {
		goto H
	}
	T = S
	goto x
y:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al <= 1073741823 {
		goto I
	}
	o = c
	goto b
z:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto J
	}
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, Y, aR)
	a = m.M
	if aS == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	Z = Fn10451(m, u)
	a = m.M
	if Z == 0 {
		goto a
	}
	g = Z
	goto j
A:
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aa + 1
K:
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ab + 1
L:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	ae = d + 8
	n = v
	i = w
	af = 2
	goto B
I:
	am = al + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	q = c
	x = am
	goto D
}
func Fn10850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aL, c, b, aM, aN, P, aO, aP, aQ, g, Q, aR, aS, aT, q, aU int32
	var aV, R, S, r, aW, T, s, z, U, V, aX, h, A, d, aY, W int32
	var aZ, B, X, C, Y, Z, D, E, aa, F, k, ab, ac, a0, a1, a2 int32
	var l, ad, ae, af, ag, ah, ai, aj, n, ak, t, al, am, o, a3, a4 int32
	var a5, a6, an, ao, ap, e, aq, a7, ar, as, a8, at, a9, ba, au, av int32
	var aw, bb, bc, G, ax, bd, be, ay, az, aA, p, u, aB, aC, aD, bf int32
	var bg, bh, bi, H, I, aE, aF, J, K, L, v, w, x, aG, aH, i int32
	var j, aI, aJ, f, N, bj, aK, y, O int32
	_, _ = aT, bi
	aL = m.G0
	c = aL - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aM {
	case 0:
		goto u
	case 1:
		goto v
	default:
		O = 0
	}
j:
	m.G0 = c + 32
	return O
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10722(m, l0)
	a = m.M
	O = y
	goto j
a:
	N = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bj == N {
		y = N
		goto c
	}
	aK = m.G1
	Fn10852(m)
	a = m.M
	Fn10711(m, aK+26603, f, aK+2414)
	a = m.M
	y = N
	goto c
d:
	if j == 0 {
		f = i
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		f = i
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		f = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = i
	goto a
k:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		i = v
		j = x
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		i = v
		j = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = v
	j = x
	goto d
l:
	if K == 0 {
		i = J
		j = L
		goto d
	}
	v = J
	w = K
	x = L
	goto k
m:
	J = aE
	K = aF
	L = 0
	goto l
f:
	J = 115
	K = H
	L = I
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	if t == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a3 = m.G9
	if o == a3 {
		goto o
	}
	a4 = m.G10
	if o == a4 {
		goto o
	}
	a5 = m.G5
	if o != a5 {
		goto w
	}
o:
	a6 = m.G9
	ap = base.B2i32(o == a6)
x:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ap == 0 {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
z:
	a7 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if as != 0 {
		goto A
	}
	aD = a7 + 47492
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD
	bf = m.G1
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, bf+57119, c+16)
	a = m.M
	H = n
	I = e
	goto f
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		y = af
		goto c
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	y = ah
	goto c
q:
	ab = m.T0[F].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ab != 0 {
		ai = aa
		aj = F
		n = k
		ak = ab
		goto n
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		l = k
		goto e
	}
	a0 = m.G23
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = Fn10733(m, ac, a1)
	a = m.M
	if a2 != 0 {
		goto C
	}
	aE = 118
	aF = k
	goto m
h:
	aY = m.G32
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A != aY {
		goto D
	}
	if W <= h {
		l = d
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(aZ+h<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if X < 1073741824 {
		Z = X
		D = B
		goto r
	}
	E = B
s:
	ai = h + 1
	aj = 0
	n = d
	ak = E
	goto n
v:
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if l2 == z {
		H = s
		I = z
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if V != 0 {
		aa = U
		F = V
		k = s
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h = U
	A = aX
	d = s
	goto h
u:
	aN = m.G5
	if l2 == aN {
		goto E
	}
	P = 115
	if l2 == 0 {
		f = P
		goto a
	}
	aO = m.G1
	aP = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+27013)
	a = m.M
	f = P
	goto a
E:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Q = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = Q + 97487
		aR = m.G38
		aS = *(*int32)(unsafe.Add(a, uint32(aR)))
		aT = m.Env.PyErr_Format(m, aS, Q+7505, c)
		a = m.M
		f = 118
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aU = m.G32
	if q == aU {
		goto F
	}
	aV = m.G31
	if q != aV {
		goto G
	}
F:
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		h = R
		A = q
		d = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	h = R
	A = q
	d = g
	goto h
G:
	r = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if r == 0 {
		f = 118
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aW)+112))
	if T != 0 {
		aa = -1
		F = T
		k = r
		goto q
	}
	v = 118
	w = r
	x = 0
	goto k
r:
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
	E = D
	goto s
D:
	if W <= h {
		l = d
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+h<<2+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		E = C
		goto s
	}
	Z = Y
	D = C
	goto r
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	l = k
	goto e
w:
	an = 0
	ao = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if ao < an {
		H = n
		I = an
		goto f
	}
	ap = ao
	goto x
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	O = p
	goto j
y:
	bb = m.G5
	if e == bb {
		goto H
	}
	bc = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[256])))
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ax {
		p = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ax + 1
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[256])))
	p = be
	goto b
A:
	a8 = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if at == 0 {
		aD = a8 + 14711
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	au = m.Env.PyObject_VectorcallMethod(m, ba, c+20, int32(-2147483645), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if au != 0 {
		p = au
		goto b
	}
	aE = 115
	aF = n
	goto m
H:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		p = ay
		goto b
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	p = aA
	goto b
}
func Fn10953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, al, b, am, r, s, y, t, an, ao, e, n, ap, aq, ar, o int32
	var z, g, A, as, u, at, h, B, p, au, av, aw, C, D, E, ax int32
	var ay, az, F, c, aA, G, aB, H, aC, aD, d, aE, I, aF, J, aG int32
	var aH, K, aI, aJ, aK, aL, L, N, i, O, P, aM, aN, v, w, Q int32
	var R, S, T, f, j, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, k, q, ai, aj, ak, l int32
	var aO int64
	_, _ = ar, aw
	x = 0
	al = m.G0
	b = al - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	am = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == x {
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 50476
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104833
	au = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, p+104287, b)
	a = m.M
b:
	ak = m.G1
	Fn10711(m, ak+50453, 957, ak+2414)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		l = k
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		l = k
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = k
	goto c
a:
	ah = m.G1
	Fn10711(m, ah+50453, 958, ah+2414)
	a = m.M
	k = 0
	goto j
e:
	aA = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[261])))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if H == 0 {
		goto s
	}
	aC = m.T0[H].(func(*base.Module, int32, int32) int32)(m, g, G)
	a = m.M
	d = aC
t:
	if d == 0 {
		goto d
	}
	aE = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[262])))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aF)+64))
	if J == 0 {
		goto u
	}
	aG = m.G1
	aH = m.Env.Py_EnterRecursiveCall(m, aG+11065)
	a = m.M
	if aH != 0 {
		goto d
	}
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, d, I, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if K != 0 {
		i = K
		goto k
	}
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI != 0 {
		goto d
	}
	aJ = m.G1
	aK = m.G19
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+43629)
	a = m.M
d:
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
	if d == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
v:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto w
	}
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, E, ay)
	a = m.M
	if az == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	F = Fn10718(m, u)
	a = m.M
	if F == 0 {
		goto a
	}
	c = F
	goto e
x:
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
f:
	A = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[259])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[260])))
	at = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, as, u, at)
	a = m.M
	if h == 0 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
	c = h
	goto e
h:
	if l2 != 1 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	g = o
	goto f
i:
	t = 0
	an = m.G1
	ao = Fn10842(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, an+50476, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao < t {
		goto x
	}
	if l2 != 0 {
		g = e
		goto f
	}
	if e != 0 {
		g = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 50476
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104833
	ap = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+104287, b+32)
	a = m.M
	goto b
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
s:
	aD = m.Env.PyObject_GetAttr(m, g, G)
	a = m.M
	d = aD
	goto t
k:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G21
	if aM == aN {
		goto A
	}
	f = 0
	j = c
	U = b + 60
	V = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	W = Fn10701(m, j, U, V)
	a = m.M
	if f == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if W != 0 {
		k = W
		goto j
	}
	goto a
u:
	L = 0
	N = m.Env.PyObject_Call(m, d, I, L)
	a = m.M
	if N == L {
		goto d
	}
	i = N
	goto k
A:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
C:
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = R + 1
D:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto p
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	f = w
	j = v
	U = b + 56
	V = 2
	goto B
}
func Fn11981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, t, ap, k, F, u, G, v, H, w, I, x, J, aq, ar int32
	var y, K, z, L, A, N, B, O, l, as, at, au, av, aw, P, Q int32
	var C, R, D, ax, S, T, E, c, d, ay, az, aA, aB, U, V, e int32
	var f, g, h, n, W, X, Y, Z, aa, ab, ac, ad, i, o, aC, aD int32
	var aE, p, ae, af, q, ag, ah, r, ai, aj, s, ak, al, am, j int32
	var an, aF, aG int64
	_, _ = au, aE
	ao = m.G0
	b = ao - 112
	m.G0 = b
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	t = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	aF = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto l
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 33647
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21920
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+104287, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	am = m.G1
	Fn11626(m, am+33631, 1918, am+2932)
	a = m.M
	j = 0
e:
	m.G0 = b + 112
	return j
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 33647
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21920
	aC = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+104287, b+32)
	a = m.M
	goto c
t:
	i = d + 2
	goto a
u:
	i = d + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n = Fn11982(m, e, f, g, h)
	a = m.M
	if e == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if h == 0 {
		j = n
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		j = n
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		j = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = n
	goto e
p:
	P = 0
	Q = (P - l2) & 3
	if Q == P {
		E = l2
		goto v
	}
	C = b + 96 + l2<<2
	R = Q
	D = l2
w:
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if ax == 0 {
		i = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		C = C + 4
		R = T
		D = S
		goto w
	}
	E = S
v:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + E<<2
	d = E
x:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay == 0 {
		i = d
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if az != 0 {
		goto y
	}
	i = d + 1
	goto a
q:
	av = m.G1
	aw = Fn11780(m, l3, F, b+64, b+96, l2, k, av+33647)
	a = m.M
	if aw < 0 {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	aq = m.G1
	ar = Fn11780(m, l3, F, b+64, b+96, l2, k, aq+33647)
	a = m.M
	if ar < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto o
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aA == 0 {
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aB == 0 {
		goto u
	}
	U = 4
	V = d + U
	if V != U {
		c = c + 16
		d = V
		goto x
	}
	goto b
	goto b
}
func Fn12588(m *base.Module) int32 {
	a := m.M
	var K, b, r, d, k, L, N, O, P, Q, s, l, R, S, T, U int32
	var V, t, j, W, X, Y, Z, aa, ab, u, e, ac, ad, ae, af, ag int32
	var ah, v, ai, aj, ak, al, w, n, am, an, ao, ap, aq, x, f, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, y, g, aB, aC, aD, aE, z int32
	var aF, aG, aH, aI, A, i, aJ, aK, aL, aM, aN, aO, aP, B, h, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, C, c, aY, aZ, a0, a1, a2, D, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, E, F, G, p, H, q int32
	var I, J, o int32
	K = m.G0
	b = K - 112
	m.G0 = b
	r = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		o = r
		goto b
	}
	k = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	O = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[268])))
	P = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[269])))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[270])))
	s = Fn12603(m, b+44, b+48, O, P, Q, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[271]))) = s
	if s == 0 {
		goto a
	}
	l = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[268])))
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[269])))
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[274])))
	t = Fn12603(m, b+40, b+48, T, U, V, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[275]))) = t
	if t == 0 {
		goto a
	}
	j = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[268])))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[279])))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[280])))
	u = Fn12603(m, b+36, b+48, Z, aa, ab, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[281]))) = u
	if u == 0 {
		goto a
	}
	e = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[268])))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	w = Fn12603(m, b+32, b+48, ai, aj, ak, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[290]))) = w
	if w == 0 {
		goto a
	}
	n = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[268])))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[292])))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[293])))
	x = Fn12603(m, b+28, b+48, ao, ap, aq, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[294]))) = x
	if x == 0 {
		goto a
	}
	f = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[268])))
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[300])))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[301])))
	y = Fn12603(m, b+24, b+48, ay, az, aA, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[302]))) = y
	if y == 0 {
		goto a
	}
	g = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[268])))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[307])))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[308])))
	A = Fn12603(m, b+20, b+48, aG, aH, aI, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[309]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[268])))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[314])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[315])))
	B = Fn12603(m, b+16, b+48, aN, aO, aP, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[316]))) = B
	if B == 0 {
		goto a
	}
	h = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[268])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[321])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[322])))
	C = Fn12603(m, b+12, b+48, aV, aW, aX, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[323]))) = C
	if C == 0 {
		goto a
	}
	c = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[268])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[334])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[335])))
	E = Fn12603(m, b+8, b+48, bb, bc, bd, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[336]))) = E
	if E == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		o = 0
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	p = 0
	if G == p {
		J = p
		goto c
	}
	o = p
b:
	m.G0 = b + 112
	return o
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = J
	goto b
a:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		o = r
		goto b
	}
	q = -1
	I = H + q
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		o = q
		goto b
	}
	J = q
	goto c
}
func Fn12705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aw, b, ax, F, G, N, ay, az, c, t, aA, aB, aC, u, O int32
	var l, P, v, Q, aD, R, S, d, aE, w, aF, aG, aH, T, U, aI int32
	var V, W, X, Y, Z, e, aa, aJ, n, aK, aL, aM, aN, aO, j, ab int32
	var ac, aP, H, ad, aQ, aR, f, ae, af, k, o, ag, ah, ai, aj, x int32
	var ak, al, aS, aT, am, I, p, q, r, y, z, an, J, A, B, C int32
	var D, ao, ap, g, h, i, aq, ar, as, at, E, au, av, s int32
	var aU, K int64
	_, _, _ = aC, aE, aH
	L = 0
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	ax = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	if l3 == L {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 62170
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 104833
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, w+104287, b)
	a = m.M
a:
	Z = m.G1
	Fn12602(m, Z+62153, 66, Z+2276)
	a = m.M
	s = 0
b:
	m.G0 = b + 80
	return s
c:
	if h == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	if g == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		s = i
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		s = i
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = av
	if av != 0 {
		s = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = i
	goto b
l:
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		g = A
		h = C
		i = D
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	if ap != 0 {
		g = A
		h = C
		i = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	g = A
	h = C
	i = D
	goto c
d:
	Fn12583(m, z)
	a = m.M
	an = m.G1
	Fn12602(m, an+62153, y, an+2276)
	a = m.M
	J = 0
	if q == J {
		g = p
		h = r
		i = J
		goto c
	}
	A = p
	B = q
	C = r
	D = J
	goto l
g:
	I = 0
	p = 0
	q = I
	r = I
	y = ag
	z = I
	goto d
s:
	x = m.Env.PyUnicode_Concat(m, f, k)
	a = m.M
	if x != 0 {
		goto t
	}
	p = 0
	q = j
	r = f
	y = ae
	z = k
	goto d
h:
	ag = 67
	ah = m.G1
	Fn12602(m, ah+25839, ag, ah+2276)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aa + 1
u:
	aJ = m.G2
	n = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[340])))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[275])))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[269])))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[341])))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[342])))
	j = Fn12696(m, aK, aJ+7063, aL, e, aM, aN, aO)
	a = m.M
	if j == 0 {
		o = e
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aP = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[343])))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		f = H
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[343])))
	f = aR
v:
	ae = 70
	af = 0
	k = m.Env.PyUnicode_Join(m, f, j)
	a = m.M
	if k != 0 {
		goto s
	}
	p = 0
	q = j
	r = f
	y = ae
	z = af
	goto d
o:
	aI = *(*int32)(unsafe.Add(a, uint32(v)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if V != 0 {
		e = V
		goto m
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		o = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	o = Y
	goto h
w:
	if c == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
i:
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[338])))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[339])))
	if Q < 1 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aD != 28 {
		goto o
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[339]))) = S
	d = *(*int32)(unsafe.Add(a, uint32(R+985124+S<<2)+812))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	K = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(d))) = K
	aE = m.Env.PyObject_Init(m, d, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	e = d
	goto m
j:
	if l2 != 1 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = O + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	l = u
	goto i
k:
	ay = m.G1
	az = Fn12693(m, l3, l1+l2<<2, b+64, b+76, l2, F, ay+62170)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az < 0 {
		goto w
	}
	if l2 != 0 {
		l = c
		goto i
	}
	if c != 0 {
		l = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 62170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104833
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, t+104287, b+32)
	a = m.M
	goto a
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < N {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = N + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto k
t:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[344])))
	am = m.Env.PyUnicode_Concat(m, aT, x)
	a = m.M
	if am != 0 {
		A = x
		B = j
		C = f
		D = am
		goto l
	}
	p = x
	q = j
	r = f
	y = 74
	z = af
	goto d
}
