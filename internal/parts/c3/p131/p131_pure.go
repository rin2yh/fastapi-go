//go:build !arm64 && !amd64

package p131

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p130"
	"unsafe"
)

func Fn819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+102398, b)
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
	Fn632(m, ak+93619, 584, ak+1605)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+102398, b+32)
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
	at = Fn760(m, l3, E, b+64, w, b+56, l2, i, as+94235, w)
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
	ao = Fn760(m, l3, E, b+64, t, b+56, l2, i, an+94235, t)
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
	Fn632(m, ab+93619, 586, ab+1605)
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
func Fn825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+102398, b)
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
	Fn632(m, ak+93852, 611, ak+1605)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+102398, b+32)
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
	at = Fn760(m, l3, E, b+64, w, b+56, l2, i, as+94235, w)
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
	ao = Fn760(m, l3, E, b+64, t, b+56, l2, i, an+94235, t)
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
	Fn632(m, ab+93852, 613, ab+1605)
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
func Fn830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+102398, b)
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
	Fn632(m, ak+93419, 635, ak+1605)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+102398, b+32)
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
	at = Fn760(m, l3, E, b+64, w, b+56, l2, i, as+94235, w)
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
	ao = Fn760(m, l3, E, b+64, t, b+56, l2, i, an+94235, t)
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
	Fn632(m, ab+93419, 637, ab+1605)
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
func Fn834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+102398, b)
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
	Fn632(m, ak+94156, 659, ak+1605)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+102398, b+32)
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
	at = Fn760(m, l3, E, b+64, w, b+56, l2, i, as+94235, w)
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
	ao = Fn760(m, l3, E, b+64, t, b+56, l2, i, an+94235, t)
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
	Fn632(m, ab+94156, 661, ab+1605)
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
func Fn838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+102398, b)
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
	Fn632(m, ak+93956, 681, ak+1605)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+102398, b+32)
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
	at = Fn760(m, l3, E, b+64, w, b+56, l2, i, as+94235, w)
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
	ao = Fn760(m, l3, E, b+64, t, b+56, l2, i, an+94235, t)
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
	Fn632(m, ab+93956, 683, ab+1605)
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
func Fn1265(m *base.Module) int32 {
	a := m.M
	var ag, b, l, ah, n, c, ai, aj, ak, al, am, o, h, an, ao, p int32
	var f, ap, aq, ar, q, r, as, s, i, at, au, t, u, av, v, g int32
	var aw, ax, ay, w, x, az, y, z, aA, A, B, aB, C, D, E, aC int32
	var F, G, aD, H, I, aE, J, j, aF, aG, K, L, aH, N, O, aI int32
	var P, d, aJ, aK, aL, aM, aN, Q, R, aO, S, T, U, aP, V, W int32
	var k, aQ, aR, X, Y, aS, Z, aa, ab, aT, ac, e, aU, aV, aW, aX int32
	var ad, aY, aZ, ae, af int32
	ag = m.G0
	b = ag - 32
	m.G0 = b
	l = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	n = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11]))) = n
	if n == 0 {
		goto a
	}
	c = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	o = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = o
	if o == 0 {
		goto a
	}
	h = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20]))) = p
	if p == 0 {
		goto a
	}
	f = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	q = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[23]))) = s
	if s == 0 {
		goto a
	}
	i = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	t = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[28]))) = v
	if v == 0 {
		goto a
	}
	g = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	w = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[32]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[35])))
	C = m.G5
	D = m.Env.PySlice_New(m, aB, C, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[36]))) = D
	if D == 0 {
		goto a
	}
	E = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	F = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[38]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	H = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[40]))) = H
	if H == 0 {
		goto a
	}
	I = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[42]))) = J
	if J == 0 {
		goto a
	}
	j = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	N = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[45]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	P = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[47]))) = P
	if P == 0 {
		goto a
	}
	d = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	Q = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[50])))
	S = m.G5
	T = m.Env.PySlice_New(m, S, aO, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[51]))) = T
	if T == 0 {
		goto a
	}
	U = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[52])))
	V = m.G5
	W = m.Env.PySlice_New(m, aP, V, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[53]))) = W
	if W == 0 {
		goto a
	}
	k = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	X = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56]))) = X
	if X == 0 {
		goto a
	}
	Y = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[57])))
	Z = m.G5
	aa = m.Env.PySlice_New(m, Z, aS, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[58]))) = aa
	if aa == 0 {
		goto a
	}
	ab = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	ac = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[60]))) = ac
	if ac == 0 {
		goto a
	}
	e = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	ad = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61]))) = ad
	if ad == 0 {
		goto a
	}
	aY = m.G24
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	aZ = m.G1
	ae = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[62]))) = ae
	if ae != 0 {
		af = 0
		goto b
	}
a:
	af = -1
b:
	m.G0 = b + 32
	return af
}
func Fn1528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, A, ak, i, B, r, C, s, D, al, am, t, E, u, F int32
	var j, an, ao, ap, aq, ar, G, v, w, H, as, I, J, x, e, f int32
	var at, au, av, aw, K, c, y, L, z, N, ax, d, O, ay, az, k int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, g, l, aa, ab, ac int32
	var ad, h, n, aA, aB, aC, o, ae, af, p, ag, ah, ai, q int32
	var aD int64
	_, _ = ap, aC
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aD = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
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
	B = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, j+102398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ai = m.G1
	Fn1309(m, ai+93805, 180, ai+1774)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, n+102398, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		z = y
		goto u
	}
	L = y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	z = L
u:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	d = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[11])))
	if d == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
w:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[66])))
	k = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483647), d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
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
	if k == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		q = g
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	G = (2 - l2) & 3
	if G == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	H = G
y:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as == 0 {
		h = v
		goto a
	}
	I = v + 1
	J = H + -1
	if J != 0 {
		v = I
		w = w + 4
		H = J
		goto y
	}
	x = I
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = x
	f = b + 72 + x<<2
z:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		h = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	aq = m.G1
	ar = Fn1520(m, l3, B, b+56, b+72, l2, i, aq+94235)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	al = m.G1
	am = Fn1520(m, l3, B, b+56, b+72, l2, i, al+94235)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto j
A:
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aw == 0 {
		goto t
	}
	K = e + 4
	if K != 2 {
		e = K
		f = f + 16
		goto z
	}
	goto d
e:
	Z = m.G1
	Fn1309(m, Z+93805, 182, Z+1774)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < z {
		goto e
	}
	Y = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn1608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, A, ak, i, B, r, C, s, D, al, am, t, E, u, F int32
	var j, an, ao, ap, aq, ar, G, v, w, H, as, I, J, x, e, f int32
	var at, au, av, aw, K, c, y, L, z, N, ax, d, O, ay, az, k int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, g, l, aa, ab, ac int32
	var ad, h, n, aA, aB, aC, o, ae, af, p, ag, ah, ai, q int32
	var aD int64
	_, _ = ap, aC
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aD = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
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
	B = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, j+102398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ai = m.G1
	Fn1309(m, ai+94059, 794, ai+1774)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, n+102398, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		z = y
		goto u
	}
	L = y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	z = L
u:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	d = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[45])))
	if d == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
w:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[66])))
	k = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483647), d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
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
	if k == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		q = g
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	G = (2 - l2) & 3
	if G == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	H = G
y:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as == 0 {
		h = v
		goto a
	}
	I = v + 1
	J = H + -1
	if J != 0 {
		v = I
		w = w + 4
		H = J
		goto y
	}
	x = I
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = x
	f = b + 72 + x<<2
z:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		h = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	aq = m.G1
	ar = Fn1520(m, l3, B, b+56, b+72, l2, i, aq+94235)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	al = m.G1
	am = Fn1520(m, l3, B, b+56, b+72, l2, i, al+94235)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto j
A:
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aw == 0 {
		goto t
	}
	K = e + 4
	if K != 2 {
		e = K
		f = f + 16
		goto z
	}
	goto d
e:
	Z = m.G1
	Fn1309(m, Z+94059, 796, Z+1774)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < z {
		goto e
	}
	Y = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn1612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, A, ak, i, B, r, C, s, D, al, am, t, E, u, F int32
	var j, an, ao, ap, aq, ar, G, v, w, H, as, I, J, x, e, f int32
	var at, au, av, aw, K, c, y, L, z, N, ax, d, O, ay, az, k int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, g, l, aa, ab, ac int32
	var ad, h, n, aA, aB, aC, o, ae, af, p, ag, ah, ai, q int32
	var aD int64
	_, _ = ap, aC
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aD = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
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
	B = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, j+102398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ai = m.G1
	Fn1309(m, ai+94009, 812, ai+1774)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, n+102398, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		z = y
		goto u
	}
	L = y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	z = L
u:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	d = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[45])))
	if d == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
w:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[66])))
	k = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483647), d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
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
	if k == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		q = g
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	G = (2 - l2) & 3
	if G == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	H = G
y:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as == 0 {
		h = v
		goto a
	}
	I = v + 1
	J = H + -1
	if J != 0 {
		v = I
		w = w + 4
		H = J
		goto y
	}
	x = I
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = x
	f = b + 72 + x<<2
z:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		h = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	aq = m.G1
	ar = Fn1520(m, l3, B, b+56, b+72, l2, i, aq+94235)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	al = m.G1
	am = Fn1520(m, l3, B, b+56, b+72, l2, i, al+94235)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto j
A:
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aw == 0 {
		goto t
	}
	K = e + 4
	if K != 2 {
		e = K
		f = f + 16
		goto z
	}
	goto d
e:
	Z = m.G1
	Fn1309(m, Z+94009, 814, Z+1774)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < z {
		goto e
	}
	Y = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn1617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, B, ak, i, C, r, D, s, E, al, am, t, F, u, G int32
	var j, an, ao, ap, aq, ar, H, v, w, I, as, J, K, x, e, f int32
	var at, au, av, aw, L, c, y, N, z, A, ax, ay, d, O, az, aA int32
	var k, P, Q, R, S, T, U, V, W, X, Y, Z, g, l, aa, ab int32
	var ac, ad, h, n, aB, aC, aD, o, ae, af, p, ag, ah, ai, q int32
	var aE int64
	_, _ = ap, aD
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	B = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	aE = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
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
	C = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, j+102398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ai = m.G1
	Fn1309(m, ai+93718, 850, ai+1774)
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
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, n+102398, b+32)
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
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		z = y
		goto u
	}
	N = y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	z = N
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	d = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44])))
	if d == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
w:
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[66])))
	k = m.Env.PyObject_VectorcallMethod(m, aA, b+64, int32(-2147483647), d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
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
	if k == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		q = g
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	H = (2 - l2) & 3
	if H == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	I = H
y:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as == 0 {
		h = v
		goto a
	}
	J = v + 1
	K = I + -1
	if K != 0 {
		v = J
		w = w + 4
		I = K
		goto y
	}
	x = J
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = x
	f = b + 56 + x<<2
z:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		h = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	aq = m.G1
	ar = Fn1520(m, l3, C, b+64, b+56, l2, i, aq+94235)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	al = m.G1
	am = Fn1520(m, l3, C, b+64, b+56, l2, i, al+94235)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aw == 0 {
		goto t
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto z
	}
	goto d
e:
	Z = m.G1
	Fn1309(m, Z+93718, 852, Z+1774)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < z {
		goto e
	}
	Y = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn2106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, an, b, D, t, u, E, v, F, w, G, x, ao, ap, H, aq int32
	var I, ar, J, i, as, y, at, j, K, z, A, L, B, N, au, O int32
	var av, P, f, aw, Q, R, ax, ay, az, c, aA, S, aB, C, aC, T int32
	var aD, aE, d, aF, U, V, g, W, X, Y, e, k, Z, aa, l, ab int32
	var ac, n, ad, ae, af, o, aG, aH, aI, p, ag, ah, q, ai, aj, r int32
	var ak, al, am, h int32
	var aJ, aK int64
	_, _, _ = aw, az, aI
	s = 0
	an = m.G0
	b = an - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == s {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 9858
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 21592
	aw = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto t
	}
	Q = f + 4913
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if l2 < 2 {
		goto v
	}
	R = 3
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, f+102398, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	am = m.G1
	Fn1902(m, am+9757, 439, am+1577)
	a = m.M
	h = 0
c:
	m.G0 = b + 96
	return h
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 9858
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21592
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, o+102398, b+32)
	a = m.M
	goto d
a:
	aA = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[73])))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if T == 0 {
		goto x
	}
	aD = m.T0[T].(func(*base.Module, int32, int32) int32)(m, C, S)
	a = m.M
	d = aD
y:
	if d == 0 {
		goto o
	}
	aF = m.Env.PyObject_GetOptionalAttr(m, d, aB, b+64)
	a = m.M
	if aF != 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		g = c
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	g = c
p:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		e = g
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		e = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = g
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if n == 0 {
		h = e
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		h = e
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		h = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = e
	goto c
j:
	switch l2 + -2 {
	case 0:
		z = s
		goto q
	case 1:
		goto A
	default:
		goto s
	}
k:
	x = 0
	ao = m.G1
	ap = Fn2040(m, l3, l1+l2<<2, b+64, x, b+80, l2, t, ao+9858, x)
	a = m.M
	if ap < x {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H != 0 {
		i = H
		goto B
	}
	aq = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < I {
		goto C
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = I + 1
C:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	i = J
B:
	if 1 < uint32(l2) {
		c = i
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if as == 0 {
		af = l2
		goto n
	}
	y = l2 + 1
	if y == 2 {
		c = i
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+80+y<<2)))
	if at == 0 {
		af = y
		goto n
	}
	c = i
	goto a
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	goto k
m:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	goto l
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	goto m
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	if z != 0 {
		c = z
		goto a
	}
	au = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < O {
		goto I
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = O + 1
I:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	c = P
	goto a
A:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	z = j
	goto q
t:
	Q = f + 5666
	goto u
v:
	R = 2
	goto w
x:
	aE = m.Env.PyObject_GetAttr(m, C, S)
	a = m.M
	d = aE
	goto y
o:
	Fn1872(m, d)
	a = m.M
	Y = m.G1
	Fn1902(m, Y+9757, 440, Y+1577)
	a = m.M
	e = 0
	goto g
z:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V == 0 {
		goto o
	}
	g = V
	goto p
}
func Fn2113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1915(m, l0)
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
	Fn2086(m)
	a = m.M
	Fn1902(m, aH+87853, i, aH+1577)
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
	aZ = m.G12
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
	a4 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[75])))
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
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+26685)
	a = m.M
	i = Q
	goto a
C:
	aO = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[73])))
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
	aS = m.G12
	if V == aS {
		goto G
	}
	aT = m.G29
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
	a1 = m.G30
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = Fn1927(m, ah, a2)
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
	a6 = m.G23
	if e == a6 {
		goto r
	}
	a7 = m.G24
	if e == a7 {
		goto r
	}
	a8 = m.G5
	if e != a8 {
		goto N
	}
r:
	a9 = m.G23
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
func Fn2145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1915(m, l0)
	a = m.M
	ab = y
	goto l
a:
	Fn1872(m, j)
	a = m.M
	Fn1872(m, i)
	a = m.M
	x = 0
	Fn1872(m, x)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bl == x {
		y = x
		goto c
	}
	aS = m.G1
	Fn2086(m)
	a = m.M
	Fn1902(m, aS+26275, 775, aS+1577)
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
	bi = m.G12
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
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.Env.PyErr_SetString(m, aY, aW+26685)
	a = m.M
	aa = z
	goto e
C:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == 0 {
		ac = m.G1
		*(*int32)(unsafe.Add(a, uint32(n))) = ac + 95682
		aZ = m.G43
		a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
		a1 = m.Env.PyErr_Format(m, a0, ac+7274, n)
		a = m.M
		ad = 0
		i = ad
		j = ad
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = m.G12
	if ae == a2 {
		goto D
	}
	a3 = m.G29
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
	bf = m.G30
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = Fn1927(m, ax, bg)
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
	a7 = m.G12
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
	a9 = m.G12
	if t == a9 {
		goto L
	}
	ba = m.G29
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
	bb = m.G30
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = Fn1927(m, au, bc)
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
func Fn2400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 95682
	az = m.G43
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, z+7274, k)
	a = m.M
a:
	y = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a8 == y {
		j = y
		goto b
	}
	av = m.G1
	Fn2402(m)
	a = m.M
	Fn2173(m, av+26275, 645, av+1168)
	a = m.M
	j = y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2186(m, l0)
	a = m.M
	aw = j
r:
	m.G0 = k + 32
	return aw
s:
	A = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aC = m.G12
	if A == aC {
		goto t
	}
	aD = m.G29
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
	aG = m.G12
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
	am = aL + 46538
B:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = am
	a4 = m.G1
	a5 = m.G18
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, a4+55644, k+16)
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
	aZ = m.G23
	ai = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ai {
		goto C
	}
	a0 = m.G23
	*(*int32)(unsafe.Add(a, uint32(a0))) = ai + 1
C:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = m.G23
	if 1073741823 < aj {
		j = a1
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	a2 = m.G23
	if ak != 0 {
		j = a2
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a3 = m.G23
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
	O = m.G24
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		j = O
		goto b
	}
	Q = m.G24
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
	aI = m.G30
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = Fn2199(m, K, aJ)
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
	Y = Fn2348(m, c, aS)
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
		am = aT + 46674
		goto B
	}
	aV = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[76])))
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
	ad = Fn2348(m, c, i)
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
func Fn3051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	al = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	aK = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[78])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+102398, b)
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
	Fn3000(m, aj+75176, 50, aj+1307)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21592
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, q+102398, b+32)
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
	ay = m.G26
	d = Fn3005(m, ay, b+60, -2147483648)
	a = m.M
	if d == 0 {
		goto s
	}
	az = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[79])))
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
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[80])))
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
	Fn3000(m, Z+75176, p, Z+1307)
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
	as = Fn3046(m, l3, D, b+56, b+72, l2, l, ar+78734)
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
	an = Fn3046(m, l3, D, b+56, b+72, l2, l, am+78734)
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
	Fn3000(m, aa+75176, 51, aa+1307)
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
func Fn3296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[81])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 102944
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, q+102398, b)
	a = m.M
b:
	an = m.G1
	Fn3161(m, an+53071, 342, an+811)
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
	Fn3161(m, aj+53071, e, aj+811)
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
	B = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[82])))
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
	ar = Fn3268(m, l3, l1+l2<<2, b+64, b+76, l2, u, aq+53166)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 102944
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+102398, b+32)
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
	aC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[83])))
	w = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[84])))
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
	O = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[85])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[86])))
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
	S = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[82])))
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
	aE = m.G17
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, H, aF)
	a = m.M
	if aG == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	I = Fn3164(m, w)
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
	X = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[85])))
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
func Fn3538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aI = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[88])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 4842
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+102398, b)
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
	Fn3449(m, ag+4830, 270, ag+2393)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 4842
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21592
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, p+102398, b+32)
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
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[89])))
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
	aA = m.G12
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
	ap = Fn3504(m, l3, A, b+56, b+72, l2, k, ao+4842)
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
	ak = Fn3504(m, l3, A, b+56, b+72, l2, k, aj+4842)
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
	Fn3439(m, c)
	a = m.M
	S = m.G1
	Fn3449(m, S+4830, 271, S+2393)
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
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[90])))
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
func Fn3546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aI = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[88])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 4842
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+102398, b)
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
	Fn3449(m, ag+4809, 308, ag+2393)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 4842
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21592
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, p+102398, b+32)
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
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[89])))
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
	aA = m.G12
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
	ap = Fn3504(m, l3, A, b+56, b+72, l2, k, ao+4842)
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
	ak = Fn3504(m, l3, A, b+56, b+72, l2, k, aj+4842)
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
	Fn3439(m, c)
	a = m.M
	S = m.G1
	Fn3449(m, S+4809, 309, S+2393)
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
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[90])))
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
func Fn3806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aL = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[91])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 50188
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, o+102398, b)
	a = m.M
a:
	ai = m.G1
	Fn3701(m, ai+50174, 176, ai+2189)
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
	m.Env.PyErr_SetString(m, az, ax+42410)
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
	Fn3701(m, ae+50174, 178, ae+2189)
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
	E = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[92])))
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
	am = Fn3786(m, l3, l1+l2<<2, b+64, b+60, l2, v, al+50188, C)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 50188
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+102398, b+32)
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
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[95])))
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
	p = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[93])))
	x = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[94])))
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
	W = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[96])))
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
func Fn4047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, am, b, an, w, x, E, ao, ap, g, p, aq, ar, as, q, F int32
	var c, G, h, at, y, i, au, H, z, r, av, aw, ax, I, J, K int32
	var A, L, ay, l, e, f, j, az, N, s, O, P, Q, R, S, T int32
	var aA, aB, aC, U, V, k, W, X, B, Y, Z, C, aa, ab, t, ac int32
	var ad, n, u, ae, af, v, ag, ah, ai, d, aj, ak, al, o int32
	var aD int64
	_, _ = as, ax
	D = 0
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	an = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == D {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 65355
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 102944
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, r+102398, b)
	a = m.M
a:
	al = m.G1
	Fn3936(m, al+65347, 220, al+2554)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
l:
	j = m.Env.PySequence_List(m, c)
	a = m.M
	if j == 0 {
		goto m
	}
	az = m.Env.PyList_Sort(m, j)
	a = m.M
	if az < 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+92))
	s = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = l
	if s == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	if e == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		d = j
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		d = j
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		d = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = j
b:
	if c == 0 {
		o = d
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		o = d
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		o = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = d
	goto c
s:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
u:
	ay = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	l = i
	e = A
	f = ay
	goto l
v:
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
d:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(h)+92))
	y = at
w:
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	if i == 0 {
		goto x
	}
	au = m.G5
	if i != au {
		goto s
	}
x:
	H = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if H != 0 {
		y = H
		goto w
	}
	z = 0
	l = z
	e = z
	f = z
	goto l
j:
	if l2 != 1 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		c = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
	c = q
	goto d
k:
	ao = m.G1
	ap = Fn3991(m, l3, l1+l2<<2, b+56, b+68, l2, w, ao+65355)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ap < 0 {
		goto v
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 65355
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 102944
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, p+102398, b+32)
	a = m.M
	goto a
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	goto k
m:
	Fn3919(m, j)
	a = m.M
	aA = m.G17
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = Fn4023(m, h, aB)
	a = m.M
	if aC != 0 {
		goto z
	}
	Fn4001(m, h, e, l, f)
	a = m.M
	n = 225
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	ai = m.G1
	Fn3936(m, ai+65347, n, ai+2554)
	a = m.M
	d = 0
	goto b
z:
	U = m.G1
	Fn3936(m, U+65347, 225, U+2554)
	a = m.M
	Fn4000(m, h, b+56, b+76, b+72)
	a = m.M
	V = m.Env.PySequence_List(m, c)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	Fn4001(m, h, e, l, f)
	a = m.M
	d = V
	goto b
A:
	Fn4001(m, h, e, l, f)
	a = m.M
	t = 227
	if k == 0 {
		n = t
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		n = t
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		n = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = t
	goto e
}
func Fn4190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	aI = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[100])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 31122
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 21592
	ay = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto u
	}
	R = d + 4913
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 3 {
		goto w
	}
	S = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, d+102398, b)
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
	Fn4131(m, al+31025, 99, al+1148)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 31122
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21592
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, l+102398, b+32)
	a = m.M
	goto c
q:
	aD = m.G60
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	T = 0
	Fn4175(m, aE, T)
	a = m.M
	U = m.G1
	Fn4131(m, U+31025, 120, U+1148)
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
	aq = Fn4171(m, l3, l1+l2<<2, b+64, b+96, l2, s, ap+31122)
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
	R = d + 5666
	goto v
w:
	S = 3
	goto x
}
func Fn4204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aM = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[101])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 102944
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, q+102398, b)
	a = m.M
b:
	am = m.G1
	Fn4131(m, am+75914, 213, am+1148)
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
	Fn4131(m, aj+75914, h, aj+1148)
	a = m.M
	j = 0
	goto d
q:
	ax = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[102])))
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
	aq = Fn4171(m, l3, l1+l2<<2, b+56, b+52, l2, u, ap+78734)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 102944
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, o+102398, b+32)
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
	aB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[103])))
	w = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[104])))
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
	aH = m.G28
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
	g = Fn4124(m, l, S, T, U)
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
	aD = m.G17
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, L, aE)
	a = m.M
	if aF != 0 {
		goto C
	}
	h = 217
	goto a
l:
	N = Fn4137(m, w)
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
	Z = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[105])))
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
func Fn4253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aK = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[101])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 102944
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+102398, b)
	a = m.M
a:
	aj = m.G1
	Fn4131(m, aj+52397, 563, aj+1148)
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
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[107])))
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
	m.Env.PyErr_SetString(m, aC, aA+42410)
	a = m.M
	h = 565
b:
	ag = m.G1
	Fn4131(m, ag+52397, h, ag+1148)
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
	z = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[106])))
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
	an = Fn4171(m, l3, l1+l2<<2, b+64, b+60, l2, r, am+53166)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 102944
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, j+102398, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[108])))
	u = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[109])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[107])))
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
func Fn4652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ax = m.G35
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, aw+102482, b+16)
	a = m.M
e:
	B = m.G1
	Fn4423(m, B+66995, 847, B+2220)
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
	t = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[111])))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		l = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[111])))
	l = aG
f:
	r = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if r != 0 {
		goto t
	}
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 29929
	aM = m.G18
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, N+55644, b)
	a = m.M
u:
	ae = 852
	af = l
v:
	ag = m.G1
	Fn4423(m, ag+66995, ae, ag+2220)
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
	A = 21592
z:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + A
	aA = m.G35
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, z+44210, b+32)
	a = m.M
	goto e
y:
	A = 102944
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
	Fn4423(m, ad+66995, 851, ad+2220)
	a = m.M
	ah = 0
	goto w
s:
	aH = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[110])))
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
	aR = m.G28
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
	W = Fn4448(m, n, T, U, V)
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
func Fn4976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aj, b, ak, s, t, y, al, am, f, n, an, ao, ap, o, z int32
	var e, A, aq, u, ar, h, B, p, as, at, au, C, D, E, av, aw int32
	var ax, F, d, ay, G, az, H, aA, aB, c, q, I, J, K, aC, aD int32
	var i, L, N, aE, aF, v, w, O, P, Q, R, j, S, g, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, k, r, ag, ah, ai int32
	var l int32
	var aG int64
	_, _ = ap, au
	x = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ak = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 59804
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+102398, b)
	a = m.M
b:
	ai = m.G1
	Fn4841(m, ai+59790, 545, ai+890)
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
	Fn4841(m, af+59790, 546, af+890)
	a = m.M
	k = 0
	goto i
d:
	ay = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[115])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if H == 0 {
		goto r
	}
	aA = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	c = aA
s:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto t
	}
	if 1073741823 < q {
		goto j
	}
	I = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
u:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	i = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483647), K)
	a = m.M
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
	if i == 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = m.G28
	if aE == aF {
		goto w
	}
	j = c
	S = b + 60
	g = 0
	T = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	U = Fn4847(m, j, S, T)
	a = m.M
	if g == 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if U == 0 {
		goto a
	}
	k = U
	goto i
y:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto z
	}
	av = m.G17
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, E, aw)
	a = m.M
	if ax == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	F = Fn4865(m, u)
	a = m.M
	if F == 0 {
		goto a
	}
	d = F
	goto d
A:
	if f == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
f:
	A = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[113])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[114])))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aq, u, ar)
	a = m.M
	if h == 0 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
	d = h
	goto d
g:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	e = o
	goto f
h:
	al = m.G1
	am = Fn4920(m, l3, l1+l2<<2, b+56, b+52, l2, s, al+59804)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < 0 {
		goto A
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 59804
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 102944
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+102398, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
r:
	aB = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	c = aB
	goto s
n:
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
	goto n
t:
	if 1073741823 < q {
		goto a
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab == 0 {
		ae = d
		goto n
	}
	goto a
w:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
D:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
E:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto o
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	j = v
	S = b + 56
	g = w
	T = 2
	goto x
}
func Fn4978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aj, b, ak, s, t, y, al, am, f, n, an, ao, ap, o, z int32
	var e, A, aq, u, ar, h, B, p, as, at, au, C, D, E, av, aw int32
	var ax, F, d, ay, G, az, H, aA, aB, c, q, I, J, K, aC, aD int32
	var i, L, N, aE, aF, v, w, O, P, Q, R, j, S, g, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, k, r, ag, ah, ai int32
	var l int32
	var aG int64
	_, _ = ap, au
	x = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ak = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 59804
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+102398, b)
	a = m.M
b:
	ai = m.G1
	Fn4841(m, ai+59790, 550, ai+890)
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
	Fn4841(m, af+59790, 551, af+890)
	a = m.M
	k = 0
	goto i
d:
	ay = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[117])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if H == 0 {
		goto r
	}
	aA = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	c = aA
s:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto t
	}
	if 1073741823 < q {
		goto j
	}
	I = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
u:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	i = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483647), K)
	a = m.M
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
	if i == 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = m.G28
	if aE == aF {
		goto w
	}
	j = c
	S = b + 60
	g = 0
	T = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	U = Fn4847(m, j, S, T)
	a = m.M
	if g == 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if U == 0 {
		goto a
	}
	k = U
	goto i
y:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto z
	}
	av = m.G17
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, E, aw)
	a = m.M
	if ax == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	F = Fn4865(m, u)
	a = m.M
	if F == 0 {
		goto a
	}
	d = F
	goto d
A:
	if f == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
f:
	A = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[113])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[114])))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aq, u, ar)
	a = m.M
	if h == 0 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
	d = h
	goto d
g:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	e = o
	goto f
h:
	al = m.G1
	am = Fn4920(m, l3, l1+l2<<2, b+56, b+52, l2, s, al+59804)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < 0 {
		goto A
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 59804
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 102944
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+102398, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
r:
	aB = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	c = aB
	goto s
n:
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
	goto n
t:
	if 1073741823 < q {
		goto a
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab == 0 {
		ae = d
		goto n
	}
	goto a
w:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
D:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
E:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto o
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	j = v
	S = b + 56
	g = w
	T = 2
	goto x
}
func Fn5003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aM = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[112])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 60009
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 102944
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+102398, b)
	a = m.M
b:
	af = m.G1
	Fn4841(m, af+59993, 777, af+890)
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
	au = m.G23
	if c == au {
		goto i
	}
	av = m.G24
	if c == av {
		goto i
	}
	aw = m.G5
	if c != aw {
		goto o
	}
i:
	ax = m.G23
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
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	o = 781
	aA = m.G35
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	i = Fn4847(m, aB, b+68, -2147483647)
	a = m.M
	if i == H {
		e = o
		goto a
	}
	Fn4940(m, i, 0)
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
	Fn4841(m, ac+59993, e, ac+890)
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
	z = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[118])))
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
	aj = Fn4920(m, l3, l1+l2<<2, b+64, b+60, l2, s, ai+60009)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 60009
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 102944
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, j+102398, b+32)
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
		m.Env.PyErr_SetString(m, aE, aC+42410)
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
	p = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[119])))
	u = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[120])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[122])))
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
func Fn5230(m *base.Module) int32 {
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
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[127])))
	v = Fn5248(m, b+60, b+64, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[128]))) = v
	if v == 0 {
		goto a
	}
	k = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	X = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	w = Fn5248(m, b+56, b+64, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[132]))) = w
	if w == 0 {
		goto a
	}
	g = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	x = Fn5248(m, b+52, b+64, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137]))) = x
	if x == 0 {
		goto a
	}
	d = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	y = Fn5248(m, b+48, b+64, ak, al, am, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145]))) = y
	if y == 0 {
		goto a
	}
	l = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125])))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[147])))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[148])))
	z = Fn5248(m, b+44, b+64, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149]))) = z
	if z == 0 {
		goto a
	}
	h = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153])))
	A = Fn5248(m, b+40, b+64, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[157])))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[158])))
	B = Fn5248(m, b+36, b+64, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[159]))) = B
	if B == 0 {
		goto a
	}
	o = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[161])))
	C = Fn5248(m, b+32, b+64, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[162]))) = C
	if C == 0 {
		goto a
	}
	p = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[164])))
	D = Fn5248(m, b+28, b+64, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[165]))) = D
	if D == 0 {
		goto a
	}
	i = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	E = Fn5248(m, b+24, b+64, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170]))) = E
	if E == 0 {
		goto a
	}
	q = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[125])))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[172])))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[173])))
	F = Fn5248(m, b+20, b+64, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[174]))) = F
	if F == 0 {
		goto a
	}
	e = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	G = Fn5248(m, b+16, b+64, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181]))) = G
	if G == 0 {
		goto a
	}
	f = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	H = Fn5248(m, b+12, b+64, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188]))) = H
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
func Fn5319(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn5320(m, l0, a, 1)
	return b
}
func Fn5429(m *base.Module) int32 {
	a := m.M
	var I, b, r, c, g, J, K, L, N, O, P, Q, R, s, e, S int32
	var T, U, V, W, X, Y, Z, aa, t, d, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, u, n, ao, ap, aq, ar, as, v, j int32
	var at, au, av, aw, ax, ay, az, w, h, aA, aB, aC, aD, aE, aF, aG int32
	var aH, x, k, aI, y, aJ, aK, aL, aM, aN, z, i, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, A, l, aW, aX, aY, aZ, a0, a1, a2, B, f, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, C, D, E, p, F, q, G int32
	var H, o int32
	var bd, be int64
	I = m.G0
	b = I - 96
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	g = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	s = Fn5440(m, b+44, b+48, P, Q, R, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197]))) = s
	if s == 0 {
		goto a
	}
	e = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	bd = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bd
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	t = Fn5440(m, b+40, b+48, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	be = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = be
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	u = Fn5440(m, b+36, b+48, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216]))) = u
	if u == 0 {
		goto a
	}
	n = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[194])))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[199])))
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[218])))
	v = Fn5440(m, b+32, b+48, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[219]))) = v
	if v == 0 {
		goto a
	}
	j = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[194])))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[223])))
	az = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[224])))
	w = Fn5440(m, b+28, b+48, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[225]))) = w
	if w == 0 {
		goto a
	}
	h = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[229])))
	x = Fn5440(m, b+24, b+48, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[230]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194])))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[233])))
	z = Fn5440(m, b+20, b+48, aM, y, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[234]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[194])))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[237])))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[238])))
	A = Fn5440(m, b+16, b+48, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[239]))) = A
	if A == 0 {
		goto a
	}
	l = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[194])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[243])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[244])))
	B = Fn5440(m, b+12, b+48, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[245]))) = B
	if B == 0 {
		goto a
	}
	f = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194])))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[250])))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[251])))
	C = Fn5440(m, b+8, b+48, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[252]))) = C
	if C == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		o = 0
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	p = 0
	if E == p {
		H = p
		goto c
	}
	o = p
b:
	m.G0 = b + 96
	return o
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = H
	goto b
a:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		o = r
		goto b
	}
	q = -1
	G = F + q
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		o = q
		goto b
	}
	H = q
	goto c
}
func Fn5536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	at = Fn5526(m, l3, l1+l2<<2, b+40, e, b+32, C, u, as+30276, 1)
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
	G = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[253])))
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
	O = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[223])))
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
	aH = m.G28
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
	Fn5439(m, aq+30243, 89, aq+1454)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 30276
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21592
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+102398, b)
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
	Fn5439(m, ai+30243, 90, ai+1454)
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
func Fn5679(m *base.Module) int32 {
	a := m.M
	var O, b, u, c, d, P, Q, R, S, T, U, v, e, V, W, X int32
	var Y, Z, aa, w, f, ab, ac, ad, ae, af, ag, x, g, ah, ai, aj int32
	var ak, al, am, y, h, an, ao, ap, aq, ar, as, z, i, at, au, av int32
	var aw, ax, ay, A, j, az, aA, aB, aC, aD, aE, B, k, aF, aG, aH int32
	var aI, aJ, aK, C, l, aL, aM, aN, aO, aP, aQ, D, n, aR, aS, aT int32
	var aU, aV, aW, E, o, aX, aY, aZ, a0, a1, a2, F, p, a3, a4, a5 int32
	var a6, a7, a8, G, q, a9, ba, bb, bc, bd, be, H, I, J, s, K int32
	var t, L, N, r int32
	O = m.G0
	b = O - 64
	m.G0 = b
	u = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		r = u
		goto b
	}
	d = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[257])))
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[259])))
	v = Fn5691(m, b+52, b+56, S, T, U, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260]))) = v
	if v == 0 {
		goto a
	}
	e = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263])))
	w = Fn5691(m, b+48, b+56, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264]))) = w
	if w == 0 {
		goto a
	}
	f = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[257])))
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[258])))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[266])))
	x = Fn5691(m, b+44, b+56, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[267]))) = x
	if x == 0 {
		goto a
	}
	g = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[257])))
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[262])))
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[269])))
	y = Fn5691(m, b+40, b+56, ak, al, am, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[270]))) = y
	if y == 0 {
		goto a
	}
	h = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[257])))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[258])))
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[272])))
	z = Fn5691(m, b+36, b+56, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[273]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[257])))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[262])))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[275])))
	A = Fn5691(m, b+32, b+56, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[276]))) = A
	if A == 0 {
		goto a
	}
	j = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[257])))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[258])))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[272])))
	B = Fn5691(m, b+28, b+56, aC, aD, aE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[278]))) = B
	if B == 0 {
		goto a
	}
	k = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[257])))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[262])))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[280])))
	C = Fn5691(m, b+24, b+56, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[281]))) = C
	if C == 0 {
		goto a
	}
	l = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[257])))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[258])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[283])))
	D = Fn5691(m, b+20, b+56, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[284]))) = D
	if D == 0 {
		goto a
	}
	n = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[257])))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[262])))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[286])))
	E = Fn5691(m, b+16, b+56, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[287]))) = E
	if E == 0 {
		goto a
	}
	o = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[257])))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[258])))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[289])))
	F = Fn5691(m, b+12, b+56, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[290]))) = F
	if F == 0 {
		goto a
	}
	p = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[257])))
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[262])))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[292])))
	G = Fn5691(m, b+8, b+56, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[293]))) = G
	if G == 0 {
		goto a
	}
	q = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[257])))
	bd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[297])))
	be = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[298])))
	H = Fn5691(m, b+4, b+56, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[299]))) = H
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
	m.G0 = b + 64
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
func Fn5952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, E, ao, p, F, v, G, w, H, x, ap, aq, y, I, z int32
	var J, q, ar, as, at, A, au, av, K, B, C, L, aw, N, O, D int32
	var g, h, ax, ay, az, aA, P, i, c, aB, aC, Q, R, S, d, aD int32
	var aE, T, U, V, W, X, Y, e, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var Z, aN, j, aa, ab, ac, ad, k, l, ae, af, f, r, ag, ah, n int32
	var s, aO, aP, aQ, t, ai, aj, u, ak, al, am, o int32
	var aR int64
	_, _ = at, aQ
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	aR = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 88411
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21592
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, q+102398, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	am = m.G1
	Fn5790(m, am+88365, 182, am+1713)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 88411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21592
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, s+102398, b+32)
	a = m.M
	goto b
t:
	n = g + 2
	goto a
u:
	n = g + 3
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G11
	if aB != aC {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		d = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
	d = c
l:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aE = m.G11
	if aD != aE {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		e = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	e = i
m:
	aF = m.G5
	if d != aF {
		goto x
	}
	aG = m.G5
	aH = m.G23
	if e == aG {
		j = aH
		goto g
	}
y:
	aN = m.G24
	j = aN
g:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		k = j
		l = c
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		k = j
		l = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = j
	l = c
h:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		f = k
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		f = k
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = k
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		o = f
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		o = f
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		o = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	o = f
	goto d
o:
	K = (2 - l2) & 3
	if K == 0 {
		D = l2
		goto z
	}
	B = l2
	C = b + 72 + l2<<2
	L = K
A:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if aw == 0 {
		n = B
		goto a
	}
	N = B + 1
	O = L + -1
	if O != 0 {
		B = N
		C = C + 4
		L = O
		goto A
	}
	D = N
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = D
	h = b + 72 + D<<2
B:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if ax == 0 {
		n = g
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ay != 0 {
		goto C
	}
	n = g + 1
	goto a
q:
	A = 0
	au = m.G1
	av = Fn5908(m, l3, F, b+56, A, b+72, l2, p, au+88411, A)
	a = m.M
	if av < A {
		goto b
	}
	goto o
j:
	if l2 != 2 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	ap = m.G1
	aq = Fn5908(m, l3, F, b+56, x, b+72, l2, p, ap+88411, x)
	a = m.M
	if aq < x {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
C:
	az = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if az == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aA == 0 {
		goto u
	}
	P = g + 4
	if P != 2 {
		g = P
		h = h + 16
		goto B
	}
	goto e
p:
	Fn5765(m, V)
	a = m.M
	W = m.G1
	Fn5790(m, W+88365, 183, W+1713)
	a = m.M
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y != 0 {
		k = X
		l = Y
		goto h
	}
	f = X
	goto i
v:
	R = 0
	S = m.Env.PyObject_Str(m, c)
	a = m.M
	if S == R {
		V = R
		goto p
	}
	d = S
	goto l
w:
	U = m.Env.PyObject_Str(m, i)
	a = m.M
	if U != 0 {
		e = U
		goto m
	}
	V = d
	goto p
x:
	aI = m.G5
	if e == aI {
		goto y
	}
	aJ = m.G23
	if d == e {
		j = aJ
		goto g
	}
	aK = m.G24
	aL = m.G23
	aM = m.Env.PyUnicode_Equal(m, d, e)
	a = m.M
	if aM != 0 {
		goto H
	}
	Z = aK
I:
	j = Z
	goto g
H:
	Z = aL
	goto I
}
func Fn6023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, D, as, v, w, E, x, F, y, at, au, G, av, k, H int32
	var z, aw, l, ax, ay, az, n, I, J, o, K, A, B, L, aA, p int32
	var N, e, O, q, C, P, aB, Q, R, g, aC, f, aD, S, T, U int32
	var aE, aF, aG, r, V, W, X, aH, Y, Z, aa, ab, c, ac, ad, aI int32
	var h, aJ, aK, aL, aM, aN, s, ae, af, i, ag, ah, ai, aj, ak, al int32
	var d, t, am, an, u, ao, ap, j int32
	var aO, aq int64
	_, _, _, _ = az, aC, aD, aG
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aO = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 66863
	aD = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	S = f + 4913
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 < 1 {
		goto t
	}
	T = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	if l2 < 1 {
		goto v
	}
	U = f + 21592
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, f+102398, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	X = m.G1
	Fn5790(m, X+66782, 485, X+1713)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		j = d
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		j = d
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = al
	goto a
h:
	ag = m.G1
	Fn5790(m, ag+66782, 485, ag+1713)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		d = 0
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	aj = 0
	if ai != 0 {
		d = aj
		goto a
	}
	ak = i
	al = aj
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ac + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
y:
	aI = m.G2
	h = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[307])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[308])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[309])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[310])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[311])))
	s = Fn5971(m, aJ, aI+3105, aK, c, aL, aM, aN)
	a = m.M
	if s == 0 {
		i = c
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		d = s
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		ak = c
		al = s
		goto l
	}
	d = s
	goto a
n:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+152))
	Y = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if Y != 0 {
		c = Y
		goto m
	}
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		i = Z
		goto h
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	i = ab
	goto h
d:
	O = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[305])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[306])))
	if P < 1 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aB != 16 {
		goto n
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[306]))) = R
	g = *(*int32)(unsafe.Add(a, uint32(Q+913092+R<<2)+2796))
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(g))) = aq
	aC = m.Env.PyObject_Init(m, g, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto m
i:
	switch l2 + -1 {
	case 0:
		A = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	y = 0
	at = m.G1
	au = Fn5908(m, l3, l1+l2<<2, b+56, y, b+72, l2, v, at+66863, y)
	a = m.M
	if au < y {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G != 0 {
		z = G
		goto A
	}
	av = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[304])))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	z = k
A:
	if l2 != 0 {
		e = z
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw != 0 {
		e = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 66863
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+102398, b+32)
	a = m.M
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto j
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if A != 0 {
		e = A
		goto d
	}
	aA = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[304])))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	A = o
	goto o
r:
	S = f + 5666
	goto s
t:
	T = 1
	goto u
v:
	U = f + 102944
	goto w
}
func Fn8950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, D, ar, v, w, E, x, F, as, at, G, au, k, H, y int32
	var av, l, aw, ax, ay, n, I, J, o, K, z, A, L, az, p, N int32
	var e, O, q, B, P, aA, Q, R, f, aB, g, aC, S, T, U, aD int32
	var aE, aF, r, V, W, X, aG, Y, Z, aa, ab, c, ac, ad, aH, h int32
	var aI, aJ, aK, aL, aM, s, ae, af, i, ag, ah, ai, aj, ak, al, d int32
	var t, am, an, u, ao, ap, j int32
	var aN, C int64
	_, _, _, _ = ay, aB, aC, aF
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	if l3 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 36510
	aC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	S = g + 4913
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 < 1 {
		goto t
	}
	T = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	if l2 < 1 {
		goto v
	}
	U = g + 21592
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, g+102398, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	X = m.G1
	Fn8718(m, X+36479, 136, X+1043)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		j = d
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		j = d
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = al
	goto a
h:
	ag = m.G1
	Fn8718(m, ag+36479, 136, ag+1043)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		d = 0
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	aj = 0
	if ai != 0 {
		d = aj
		goto a
	}
	ak = i
	al = aj
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
y:
	aH = m.G2
	h = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[317])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[318])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[319])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[320])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[321])))
	s = Fn8922(m, aI, aH+4843, aJ, c, aK, aL, aM)
	a = m.M
	if s == 0 {
		i = c
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		d = s
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		ak = c
		al = s
		goto l
	}
	d = s
	goto a
n:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+152))
	Y = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if Y != 0 {
		c = Y
		goto m
	}
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		i = Z
		goto h
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	i = ab
	goto h
d:
	O = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[315])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[316])))
	if P < 1 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aA != 24 {
		goto n
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[316]))) = R
	f = *(*int32)(unsafe.Add(a, uint32(Q+936436+R<<2)+1228))
	C = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(f))) = C
	aB = m.Env.PyObject_Init(m, f, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
	goto m
i:
	switch l2 + -1 {
	case 0:
		z = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	as = m.G1
	at = Fn8909(m, l3, l1+l2<<2, b+56, b+72, l2, v, as+36510)
	a = m.M
	if at < 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G != 0 {
		y = G
		goto A
	}
	au = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[314])))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	y = k
A:
	if l2 != 0 {
		e = y
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av != 0 {
		e = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 36510
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+102398, b+32)
	a = m.M
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto j
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if z != 0 {
		e = z
		goto d
	}
	az = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[314])))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = o
	goto o
r:
	S = g + 5666
	goto s
t:
	T = 1
	goto u
v:
	U = g + 102944
	goto w
}
func Fn9188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9189(m, av+31616, l2)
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
	aw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[322])))
	t = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[323])))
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
	E = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[324])))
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
	Fn9135(m, ar+31593, 126, ar+2760)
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
	ay = m.G17
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, C, az)
	a = m.M
	if aA == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	D = Fn9137(m, t)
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
	aF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[322])))
	u = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[323])))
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
	O = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[324])))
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
	aH = m.G17
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, L, aI)
	a = m.M
	if aJ == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	N = Fn9137(m, u)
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
	S = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[325])))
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
	aU = m.Env.Py_EnterRecursiveCall(m, aT+10679)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[326])))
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
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.Env.PyErr_SetString(m, aY, aW+42561)
	a = m.M
	g = c
	h = v
	goto b
}
func Fn9528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aM = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[327])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 102944
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, r+102398, b+16)
	a = m.M
a:
	ah = m.G1
	Fn9284(m, ah+84313, 1043, ah+2460)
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
	Fn9284(m, ad+84313, 1044, ad+2460)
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
	d = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[328])))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
v:
	aq = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[329])))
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
	al = Fn9409(m, l3, l1+l2<<2, b+80, b+76, l2, s, ak+86199)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p + 102944
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, p+102398, b+48)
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
	E = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[330])))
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
	I = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[331])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[332])))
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
	aH = m.G11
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
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 21735
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, T+21363, b)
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
func Fn9682(m *base.Module, l0 int32, l1 int32) int32 {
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
	ax = m.G9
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
	m.Env.PyErr_SetString(m, aJ, aH+38869)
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
	Fn9534(m, f)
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
	aF = m.G9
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
	w = Fn9681(m, l0, o)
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
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[333])))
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
	az = m.G29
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
	aA = m.G12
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq + 38627
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, aq+102849, b+16)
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
	aN = m.G29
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
	aS = Fn9683(m)
	a = m.M
	r = j
	p = aS
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
	e = E
	goto e
B:
	aP = m.G12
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
	aV = Fn9685(m, e, b+36, b+32)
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
	Fn9684(m, e)
	a = m.M
	f = c
	goto a
	goto l
}
func Fn10178(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[334])))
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
	az = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[335])))
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[336])))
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
	E = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[337])))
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
	aJ = m.G28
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
	b = Fn10073(m, k, L, N)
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
	aK = m.G23
	if b == aK {
		goto h
	}
	aL = m.G24
	if b == aL {
		goto h
	}
	aM = m.G5
	if b != aM {
		goto w
	}
h:
	aN = m.G23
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
	aO = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[335])))
	u = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[338])))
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
	aU = m.G28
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
	ag = Fn10073(m, n, ae, af)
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
	Fn10078(m, at+40500, 104, at+1982)
	a = m.M
	o = 0
	goto b
a:
	aq = m.G1
	Fn10078(m, aq+40500, 105, aq+1982)
	a = m.M
	ar = 0
	goto C
q:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto E
	}
	aB = m.G17
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_GivenExceptionMatches(m, C, aC)
	a = m.M
	if aD == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	D = Fn10081(m, r)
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
	aQ = m.G17
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, Y, aR)
	a = m.M
	if aS == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	Z = Fn10081(m, u)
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
func Fn10179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, av, b, C, aw, w, x, D, E, ax, ay, F, az, G, aA, H int32
	var y, I, aB, i, J, z, K, aC, L, aD, aE, aF, j, N, aG, k int32
	var aH, aI, aJ, l, O, P, n, Q, R, o, S, T, U, e, f, V int32
	var p, A, W, aK, X, Y, q, aL, aM, Z, aa, ab, ac, c, ad, ae int32
	var af, aN, r, aO, aP, ag, aQ, s, ah, ai, g, aj, ak, al, am, an int32
	var ao, d, t, ap, aq, u, ar, as, v, at, au, h int32
	var aR int64
	_, _ = aJ, aL
	B = 0
	av = m.G0
	b = av - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	C = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	aR = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	if l3 == B {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w <= -1 {
		goto a
	}
	if w == 0 {
		goto i
	}
	if l2 != 1 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	E = 0
	ax = m.G1
	ay = Fn10180(m, l3, l1+l2<<2, b+32, b+48|4, E, w, ax+18170)
	a = m.M
	if ay < E {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if F != 0 {
		y = F
		goto p
	}
	az = m.G24
	G = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < G {
		goto q
	}
	aA = m.G24
	*(*int32)(unsafe.Add(a, uint32(aA))) = G + 1
q:
	H = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	y = H
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I != 0 {
		e = I
		f = y
		goto k
	}
	aB = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[341])))
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	e = i
	f = y
k:
	V = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[342])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[343])))
	if W < 1 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aK != 80 {
		goto l
	}
	X = m.G1
	Y = W + -1
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[343]))) = Y
	q = *(*int32)(unsafe.Add(a, uint32(X+949972+Y<<2)+936))
	base.MemoryFill(m, q, int32(0), int32(80))
	aL = m.Env.PyObject_Init(m, q, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	c = q
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ad + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
v:
	aN = m.G2
	r = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[344])))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[345])))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[346])))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[347])))
	s = Fn10182(m, aO, aN+5608, aP, c, ag, ag, aQ)
	a = m.M
	if s == 0 {
		g = c
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		d = s
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai == 0 {
		an = s
		ao = c
		goto m
	}
	d = s
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if t == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		h = d
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		h = d
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		h = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = d
c:
	m.G0 = b + 64
	return h
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	U = m.G1
	Fn10078(m, U+18138, 108, U+1982)
	a = m.M
	h = 0
	goto c
o:
	l = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if l == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 18170
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 102944
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, k+102398, b)
	a = m.M
	goto a
i:
	if l2 != 1 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	aC = m.G24
	L = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < L {
		goto x
	}
	aD = m.G24
	*(*int32)(unsafe.Add(a, uint32(aD))) = L + 1
x:
	aE = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	aF = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[341])))
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	aG = m.G24
	e = j
	f = aG
	goto k
m:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	d = an
	goto b
d:
	aj = m.G1
	Fn10078(m, aj+18138, 108, aj+1982)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		d = 0
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	am = 0
	if al != 0 {
		d = am
		goto b
	}
	an = am
	ao = g
	goto m
l:
	aM = *(*int32)(unsafe.Add(a, uint32(p)+152))
	Z = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto s
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		g = aa
		goto d
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	g = ac
	goto d
}
func Fn10478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10351(m, l0)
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
	Fn10480(m)
	a = m.M
	Fn10340(m, aK+26275, f, aK+2409)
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
	a3 = m.G23
	if o == a3 {
		goto o
	}
	a4 = m.G24
	if o == a4 {
		goto o
	}
	a5 = m.G5
	if o != a5 {
		goto w
	}
o:
	a6 = m.G23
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
	aD = a7 + 46308
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD
	bf = m.G1
	bg = m.G18
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, bf+55644, c+16)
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
	a0 = m.G30
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = Fn10362(m, ac, a1)
	a = m.M
	if a2 != 0 {
		goto C
	}
	aE = 118
	aF = k
	goto m
h:
	aY = m.G12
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
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+26685)
	a = m.M
	f = P
	goto a
E:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Q = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = Q + 95682
		aR = m.G43
		aS = *(*int32)(unsafe.Add(a, uint32(aR)))
		aT = m.Env.PyErr_Format(m, aS, Q+7274, c)
		a = m.M
		f = 118
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aU = m.G12
	if q == aU {
		goto F
	}
	aV = m.G29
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
	G = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[348])))
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ax {
		p = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ax + 1
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[348])))
	p = be
	goto b
A:
	a8 = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if at == 0 {
		aD = a8 + 14389
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[349])))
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
func Fn10581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aO = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[350])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 49173
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, p+102398, b)
	a = m.M
b:
	ak = m.G1
	Fn10340(m, ak+49150, 957, ak+2409)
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
	Fn10340(m, ah+49150, 958, ah+2409)
	a = m.M
	k = 0
	goto j
e:
	aA = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[353])))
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
	I = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[354])))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aF)+64))
	if J == 0 {
		goto u
	}
	aG = m.G1
	aH = m.Env.Py_EnterRecursiveCall(m, aG+10679)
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
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+42561)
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
	ax = m.G17
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, E, ay)
	a = m.M
	if az == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	F = Fn10347(m, u)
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
	as = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[351])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[352])))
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
	ao = Fn10470(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, an+49173, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 49173
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 102944
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+102398, b+32)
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
	aN = m.G28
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
	W = Fn10330(m, j, U, V)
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
func Fn10815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aR = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[355])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 102944
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, s+102398, b)
	a = m.M
a:
	ak = m.G1
	Fn10645(m, ak+86189, 325, ak+2510)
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
	G = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[357])))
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
	Fn10620(m, l)
	a = m.M
	Fn10620(m, n)
	a = m.M
	Fn10620(m, k)
	a = m.M
	ah = m.G1
	Fn10645(m, ah+86189, 326, ah+2510)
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
	C = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[356])))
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
	ao = Fn10745(m, l3, l1+l2<<2, b+64, b+60, l2, w, an+86199)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 102944
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+102398, b+32)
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
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[358])))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aG = m.G11
	if aF == aG {
		e = t
		goto z
	}
	L = Fn10816(m, t, aE)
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
	aI = m.G11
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
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[358])))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aM = m.G11
	if aL == aM {
		f = u
		goto B
	}
	R = Fn10816(m, u, aK)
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
	aN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[360])))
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
	aa = Fn10817(m, b+64, 4, aP+aQ+y, W<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(W)>>(uint(y)%32))&Z|(V<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(V)>>(uint(y)%32))&Z))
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
func Fn11606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	aF = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[363])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 33288
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+102398, b)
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
	Fn11252(m, am+33272, 1918, am+2891)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 33288
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21592
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+102398, b+32)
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
	n = Fn11607(m, e, f, g, h)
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
	aw = Fn11405(m, l3, F, b+64, b+96, l2, k, av+33288)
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
	ar = Fn11405(m, l3, F, b+64, b+96, l2, k, aq+33288)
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
func Fn12200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, b, j, p, v, ac, ad, ae, af, ag, ah, ai, w, x, h, y int32
	var aj, ak, al, z, A, am, an, c, B, C, q, D, ao, ap, aq, E int32
	var r, ar, i, as, k, at, f, F, G, H, I, au, av, g, J, s int32
	var K, L, N, t, O, aw, ax, ay, az, aA, aB, aC, aD, P, Q, l int32
	var u, R, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, n, aO, aP, S int32
	var T, aQ, aR, U, aS, aT, aU, aV, aW, V, W, d, e, X, o, Y int32
	var Z, aa int32
	_, _, _, _, _, _ = ae, al, aq, ay, aG, aW
	ab = m.G0
	b = ab - 112
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if p != 0 {
		goto k
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 16875
	ac = m.G18
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, v+55644, b)
	a = m.M
l:
	d = 0
	e = 106
a:
	X = m.G1
	Fn12080(m, X+33304, e, X+1955)
	a = m.M
	o = d
	Y = 0
m:
	if o == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	m.G0 = b + 112
	return Y
n:
	w = 0
	x = m.Env.PyDict_Contains(m, p, l1)
	a = m.M
	if w <= x {
		goto o
	}
	d = w
	e = 106
	goto a
k:
	af = m.G5
	if p != af {
		goto n
	}
	ag = m.G1
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+59857)
	a = m.M
	goto l
o:
	if x != 0 {
		l = 0
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if h != 0 {
		goto p
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 15003
	aj = m.G18
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, y+55644, b+16)
	a = m.M
	d = 0
	e = 107
	goto a
e:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		d = c
		e = i
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		d = c
		e = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	e = i
	goto a
g:
	aS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = m.G1
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, aT+60018, b+48)
	a = m.M
	d = c
	e = 108
	goto a
c:
	u = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if u != 0 {
		goto q
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R + 16875
	aE = m.G18
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, R+55644, b+80)
	a = m.M
h:
	d = l
	e = 110
	goto a
p:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l1
	A = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	c = m.Env.PyObject_VectorcallMethod(m, an, b+100, int32(-2147483645), int32(0))
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if c == 0 {
		d = 0
		e = 107
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if q == 0 {
		D = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 15003
		ao = m.G18
		ap = *(*int32)(unsafe.Add(a, uint32(ao)))
		aq = m.Env.PyErr_Format(m, ap, D+55644, b+32)
		a = m.M
		d = c
		e = 108
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = *(*int32)(unsafe.Add(a, uint32(E)+56))
	if r == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ar == 0 {
		goto g
	}
	i = 108
	as = m.G5
	k = m.Env.PySlice_New(m, l1, c, as)
	a = m.M
	if k == 0 {
		d = c
		e = i
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = m.T0[at].(func(*base.Module, int32, int32) int32)(m, q, k)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if f == 0 {
		d = c
		e = i
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
s:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	g = m.Env.PyObject_VectorcallMethod(m, av, b+100, int32(-2147483647), I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto f
	}
	s = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		L = s
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto f
	}
	L = K
t:
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if g == 0 {
		d = c
		e = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if t == 0 {
		O = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = O + 16875
		aw = m.G18
		ax = *(*int32)(unsafe.Add(a, uint32(aw)))
		ay = m.Env.PyErr_Format(m, ax, O+55644, b+64)
		a = m.M
		goto e
	}
	az = m.G5
	if t == az {
		aA = m.G1
		aB = m.G15
		aC = *(*int32)(unsafe.Add(a, uint32(aB)))
		m.Env.PyErr_SetString(m, aC, aA+59626)
		a = m.M
		goto e
	}
	aD = m.Env.PyDict_SetItem(m, t, l1, g)
	a = m.M
	if aD < 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		l = c
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		l = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = c
	goto c
q:
	aH = m.G5
	if u == aH {
		aI = m.G1
		aJ = m.G15
		aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
		m.Env.PyErr_SetString(m, aK, aI+59626)
		a = m.M
		goto h
	}
	aL = m.Env.PyDict_GetItemRef(m, u, l1, b+100)
	a = m.M
	if aL != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+87)))
	if aN&4 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l1
	n = m.Env.PyTuple_Pack(m, int32(1), b+96)
	a = m.M
	if n == 0 {
		goto b
	}
	aO = m.G31
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetObject(m, aP, n)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if U != 0 {
		o = l
		Y = U
		goto m
	}
	goto h
u:
	aQ = m.G31
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetObject(m, aR, l1)
	a = m.M
	goto b
}
func Fn12326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[367])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 60695
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 102944
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, w+102398, b)
	a = m.M
a:
	Z = m.G1
	Fn12224(m, Z+60678, 66, Z+2271)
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
	Fn12205(m, z)
	a = m.M
	an = m.G1
	Fn12224(m, an+60678, y, an+2271)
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
	Fn12224(m, ah+25511, ag, ah+2271)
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
	aK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[370])))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[371])))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[372])))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[373])))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[374])))
	j = Fn12317(m, aK, aJ+6799, aL, e, aM, aN, aO)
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
	H = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[375])))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		f = H
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[375])))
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
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[368])))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[369])))
	if Q < 1 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aD != 28 {
		goto o
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[369]))) = S
	d = *(*int32)(unsafe.Add(a, uint32(R+970244+S<<2)+812))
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
	az = Fn12314(m, l3, l1+l2<<2, b+64, b+76, l2, F, ay+60695)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 60695
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 102944
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, t+102398, b+32)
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
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[376])))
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
