//go:build !arm64 && !amd64

package p139

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p138"
	"unsafe"
)

func Fn391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, T, b, U, o, p, v, V, W, d, j, X, Y, Z, k, w int32
	var q, x, aa, r, ab, f, y, l, ac, ad, ae, z, A, B, af, ag int32
	var ah, C, c, ai, aj, s, t, D, E, F, G, e, g, H, I, ak int32
	var al, J, K, L, N, O, P, h, n, Q, R, S, i int32
	var am int64
	_, _ = Z, ae
	u = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	U = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 27978
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 124857
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+124398, b)
	a = m.M
a:
	S = m.G1
	Fn248(m, S+27971, 302, S+3496)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn248(m, P+27971, 304, P+3496)
	a = m.M
	h = 0
	goto i
d:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G12
	if ai == aj {
		goto n
	}
	e = 0
	g = c
	H = b + 68
	I = -2147483646
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	J = Fn252(m, g, H, I)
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
	af = m.G22
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_GivenExceptionMatches(m, B, ag)
	a = m.M
	if ah == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	C = Fn268(m, r)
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
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[1])))
	r = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	q = k
	goto f
h:
	V = m.G1
	W = Fn344(m, l3, l1+l2<<2, b+64, b+60, l2, o, V+27978)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 27978
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 124857
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+124398, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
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
	H = b + 64
	I = 3
	goto o
}
func Fn404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ab, b, ac, o, p, y, ad, ae, d, af, q, z, ag, r, A int32
	var e, ah, B, C, ai, aj, ak, D, E, s, F, t, l, g, G, H int32
	var al, u, am, h, I, J, an, ao, ap, K, c, aq, ar, v, w, L int32
	var N, O, P, f, i, Q, R, S, T, U, V, W, X, j, n, Y int32
	var Z, aa, k int32
	var as int64
	_ = ak
	x = 0
	ab = m.G0
	b = ab - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	ac = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	if l3 == x {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o <= -1 {
		goto a
	}
	if o == 0 {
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
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 65707
	ah = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if -1 < l2 {
		goto o
	}
	B = e + 7192
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	if -1 < l2 {
		goto q
	}
	C = e + 27538
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, e+124398, b)
	a = m.M
a:
	aa = m.G1
	Fn248(m, aa+65700, 538, aa+3496)
	a = m.M
	k = 0
b:
	m.G0 = b + 32
	return k
h:
	H = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[1])))
	u = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6])))
	am = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, al, u, am)
	a = m.M
	if h == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		c = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
	c = h
i:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = m.G12
	if aq == ar {
		goto t
	}
	f = 0
	i = c
	Q = b + 28
	R = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	S = Fn252(m, i, Q, R)
	a = m.M
	if f == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if S != 0 {
		j = S
		goto v
	}
k:
	X = m.G1
	Fn248(m, X+65700, 562, X+3496)
	a = m.M
	j = 0
v:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if n == 0 {
		k = j
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		k = j
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	k = j
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	G = g
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = t + 1
	g = l
	goto c
w:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= F {
		g = s
		goto c
	}
	t = F
	l = s
	goto e
x:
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
	switch l2 {
	case 0:
		goto y
	case 1:
		goto w
	default:
		goto n
	}
g:
	ad = m.G1
	ae = Fn344(m, l3, l1+l2<<2, b+24, b+20, l2, o, ad+65707)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ae < 0 {
		goto x
	}
	if d != 0 {
		G = d
		goto h
	}
	af = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[5])))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if z < 1073741824 {
		t = z
		l = q
		goto e
	}
	g = q
	goto c
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	goto g
y:
	ag = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[5])))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if A < 1073741824 {
		t = A
		l = r
		goto e
	}
	g = r
	goto c
o:
	B = e + 6718
	goto p
q:
	C = e + 124857
	goto r
s:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto A
	}
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, J, ao)
	a = m.M
	if ap == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	K = Fn268(m, u)
	a = m.M
	if K == 0 {
		goto k
	}
	c = K
	goto i
t:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
B:
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
C:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	f = w
	i = v
	Q = b + 24
	R = 2
	goto u
}
func Fn655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+106006, 96, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+106006, 99, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+106022)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+106022)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 105997
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+105981, 101, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 105997
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+105981, 104, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+105997)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+105997)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 102185
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+102169, 124, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 102185
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+102169, 127, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+102185)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+102185)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 102160
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+102144, 129, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 102160
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+102144, 132, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+102160)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+102160)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 87149
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+87064, 134, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 87149
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+87064, 137, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+87149)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+87149)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 87051
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+86964, 139, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 87051
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+86964, 142, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+87051)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+87051)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 86507
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+86466, 144, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 86507
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+86466, 147, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+86507)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+86507)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 86457
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+86441, 149, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 86457
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+86441, 152, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+86457)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+86457)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 100700
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+100216, 164, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 100700
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+100216, 167, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+100700)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+100700)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 86951
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+86938, 238, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 86951
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+86938, 241, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+86951)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+86951)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 86924
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+86911, 243, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 86924
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+86911, 246, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+86924)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+86924)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 105899
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+105886, 248, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 105899
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+105886, 251, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+105899)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+105899)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 105877
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+105864, 253, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 105877
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+105864, 256, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+105877)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+105877)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 87285
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+87248, 258, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 87285
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+87248, 263, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+87285)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+87285)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 105446
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+105409, 265, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 105446
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+105409, 268, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+105446)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+105446)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 93946
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+93929, 357, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 93946
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+93929, 360, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+93946)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+93946)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 93917
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+93900, 362, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 93917
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+93900, 365, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+93917)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+93917)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 93889
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+93872, 367, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 93889
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+93872, 370, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+93889)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+93889)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 93860
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+93843, 372, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 93860
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+93843, 375, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+93860)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+93860)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 105973
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+105956, 377, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 105973
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+105956, 380, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+105973)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+105973)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 105947
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+105930, 382, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 105947
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+105930, 385, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+105947)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+105947)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 99228
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+99211, 387, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 99228
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+99211, 390, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+99228)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+99228)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 99202
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+99185, 392, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 99202
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+99185, 395, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+99202)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+99202)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 99557
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+99480, 397, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 99557
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+99480, 400, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+99557)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+99557)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 99403
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+124398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn606(m, P+99325, 402, P+1887)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 99403
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G44
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn653(m, af)
	a = m.M
	F = m.G1
	Fn606(m, F+99325, 405, F+1887)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn646(m, l3, v, b+56, b+72, l2, f, X+99403)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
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
	S = m.G1
	T = Fn646(m, l3, v, b+56, b+72, l2, f, S+99403)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn1274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	al = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 102132
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	W = m.G15
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, g+124398, b)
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
	Fn1223(m, R+102039, 14, R+1388)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 102132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ag = m.G9
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	Fn1269(m, ah)
	a = m.M
	H = m.G1
	Fn1223(m, H+102039, 15, H+1388)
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
	aa = Fn1268(m, l3, v, b+56, b+72, l2, f, Z+102132, B)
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
	V = Fn1268(m, l3, v, b+56, b+72, l2, f, U+102132, y)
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
func Fn1280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	al = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[16])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 99472
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	W = m.G15
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, g+124398, b)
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
	Fn1223(m, R+99434, 32, R+1388)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 99472
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ag = m.G9
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	Fn1269(m, ah)
	a = m.M
	H = m.G1
	Fn1223(m, H+99434, 33, H+1388)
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
	aa = Fn1268(m, l3, v, b+56, b+72, l2, f, Z+99472, B)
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
	V = Fn1268(m, l3, v, b+56, b+72, l2, f, U+99472, y)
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
func Fn2417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ap = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[17])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 26918
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 124857
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+124398, b)
	a = m.M
a:
	U = m.G1
	Fn2310(m, U+26614, 119, U+1281)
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
	C = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[19])))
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
	Fn2310(m, Q+26614, 126, Q+1281)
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
	y = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[18])))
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
	Y = Fn2393(m, l3, l1+l2<<2, b+64, b+76, l2, r, X+26918)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 26918
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 124857
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, l+124398, b+32)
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
func Fn3337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[20])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 27117
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 124857
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+124398, b)
	a = m.M
a:
	U = m.G1
	Fn3188(m, U+27108, 79, U+2677)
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
	Fn3188(m, R+27108, 81, R+2677)
	a = m.M
	h = 0
	goto i
d:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = m.G12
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
	L = Fn3215(m, g, I, J, K)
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
	ah = m.G22
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_GivenExceptionMatches(m, C, ai)
	a = m.M
	if aj == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	D = Fn3195(m, s)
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
	ac = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[21])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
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
	Y = Fn3302(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, X+27117, q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 27117
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 124857
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, j+124398, b+32)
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
func Fn3346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	V = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	al = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 10806
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124398, b)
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
	Fn3188(m, T+10797, 104, T+2677)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 10806
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27538
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+124398, b+32)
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
	Fn3188(m, J+10797, 106, J+2677)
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
	ac = Fn3302(m, l3, z, b+56, u, b+72, l2, j, ab+10806, u)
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
	X = Fn3302(m, l3, z, b+56, r, b+72, l2, j, W+10806, r)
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
func Fn3347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	V = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	al = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 68829
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124398, b)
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
	Fn3188(m, T+68820, 108, T+2677)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 68829
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27538
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+124398, b+32)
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
	Fn3188(m, J+68820, 110, J+2677)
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
	ac = Fn3302(m, l3, z, b+56, u, b+72, l2, j, ab+68829, u)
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
	X = Fn3302(m, l3, z, b+56, r, b+72, l2, j, W+68829, r)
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
func Fn3350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	V = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	al = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 50845
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124398, b)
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
	Fn3188(m, T+50836, 116, T+2677)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 50845
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27538
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+124398, b+32)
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
	Fn3188(m, J+50836, 118, J+2677)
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
	ac = Fn3302(m, l3, z, b+56, u, b+72, l2, j, ab+50845, u)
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
	X = Fn3302(m, l3, z, b+56, r, b+72, l2, j, W+50845, r)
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
func Fn3356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	V = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	al = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 10773
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124398, b)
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
	Fn3188(m, T+10764, 136, T+2677)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 10773
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27538
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+124398, b+32)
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
	Fn3188(m, J+10764, 138, J+2677)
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
	ac = Fn3302(m, l3, z, b+56, u, b+72, l2, j, ab+10773, u)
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
	X = Fn3302(m, l3, z, b+56, r, b+72, l2, j, W+10773, r)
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
func Fn3357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	V = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	al = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 73791
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124398, b)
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
	Fn3188(m, T+73782, 140, T+2677)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 73791
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27538
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+124398, b+32)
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
	g = Fn3358(m, e, f, 0)
	a = m.M
	if g != 0 {
		goto p
	}
	J = m.G1
	Fn3188(m, J+73782, 142, J+2677)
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
	ac = Fn3302(m, l3, z, b+56, u, b+72, l2, j, ab+73791, u)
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
	X = Fn3302(m, l3, z, b+56, r, b+72, l2, j, W+73791, r)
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
func Fn3359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	V = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	al = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 5971
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124398, b)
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
	Fn3188(m, T+5962, 144, T+2677)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 5971
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27538
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+124398, b+32)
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
	Fn3188(m, J+5962, 146, J+2677)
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
	ac = Fn3302(m, l3, z, b+56, u, b+72, l2, j, ab+5971, u)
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
	X = Fn3302(m, l3, z, b+56, r, b+72, l2, j, W+5971, r)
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
func Fn3360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	V = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	al = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 35958
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124398, b)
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
	Fn3188(m, T+35949, 148, T+2677)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 35958
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27538
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+124398, b+32)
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
	g = Fn3361(m, e, f, 0)
	a = m.M
	if g != 0 {
		goto p
	}
	J = m.G1
	Fn3188(m, J+35949, 150, J+2677)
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
	ac = Fn3302(m, l3, z, b+56, u, b+72, l2, j, ab+35958, u)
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
	X = Fn3302(m, l3, z, b+56, r, b+72, l2, j, W+35958, r)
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
func Fn3651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[25])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 14665
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 124857
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+124398, b)
	a = m.M
a:
	U = m.G1
	Fn3445(m, U+14612, 394, U+4445)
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
	Fn3445(m, R+14612, 399, R+4445)
	a = m.M
	h = 0
	goto i
d:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = m.G12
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
	L = Fn3456(m, g, I, J, K)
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
	ah = m.G22
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_GivenExceptionMatches(m, C, ai)
	a = m.M
	if aj == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	D = Fn3464(m, s)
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
	ac = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[26])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[27])))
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
	Y = Fn3571(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, X+14665, q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 14665
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 124857
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, j+124398, b+32)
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
func Fn3701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[25])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 7474
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 124857
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+124398, b)
	a = m.M
a:
	Q = m.G1
	Fn3445(m, Q+7461, 896, Q+4445)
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
	Fn3445(m, N+7461, 900, N+4445)
	a = m.M
	h = 0
	goto i
e:
	ag = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[29])))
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
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[30])))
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
	ad = m.G22
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_GivenExceptionMatches(m, A, ae)
	a = m.M
	if af == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	B = Fn3464(m, r)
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
	Y = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[26])))
	r = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[28])))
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
	U = Fn3571(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, T+7474, q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 7474
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 124857
	V = m.G15
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+124398, b+32)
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
func Fn3702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[25])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 52443
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 124857
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+124398, b)
	a = m.M
a:
	Q = m.G1
	Fn3445(m, Q+52430, 902, Q+4445)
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
	Fn3445(m, N+52430, 906, N+4445)
	a = m.M
	h = 0
	goto i
e:
	ag = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[29])))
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
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[31])))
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
	ad = m.G22
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_GivenExceptionMatches(m, A, ae)
	a = m.M
	if af == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	B = Fn3464(m, r)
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
	Y = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[26])))
	r = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[28])))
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
	U = Fn3571(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, T+52443, q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 52443
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 124857
	V = m.G15
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+124398, b+32)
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
func Fn3703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[25])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 47784
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 124857
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+124398, b)
	a = m.M
a:
	Q = m.G1
	Fn3445(m, Q+47771, 908, Q+4445)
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
	Fn3445(m, N+47771, 912, N+4445)
	a = m.M
	h = 0
	goto i
e:
	ag = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[29])))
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
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[32])))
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
	ad = m.G22
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_GivenExceptionMatches(m, A, ae)
	a = m.M
	if af == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	B = Fn3464(m, r)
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
	Y = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[26])))
	r = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[28])))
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
	U = Fn3571(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, T+47784, q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 47784
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 124857
	V = m.G15
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+124398, b+32)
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
func Fn4084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	am = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 99841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, g+124398, b)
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
	Fn3922(m, S+99813, 423, S+2454)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 99841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27538
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, j+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G44
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	w = 0
	Fn3955(m, ai, w, w)
	a = m.M
	I = m.G1
	Fn3922(m, I+99813, 429, I+2454)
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
	ab = Fn4005(m, l3, y, b+56, s, b+72, l2, f, aa+99841, s)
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
	W = Fn4005(m, l3, y, b+56, p, b+72, l2, f, V+99841, p)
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
func Fn4232(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = m.G10
	if h != J {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G10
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
	ag = m.G26
	if h != ag {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = m.G26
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
	N = m.G26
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
	S = m.G10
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
	U = m.G33
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if U != q {
		b = q
		goto a
	}
	V = m.G33
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto b
	}
	W = m.G33
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	if s != 0 {
		goto b
	}
	X = m.G33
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
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, ac+124702, c)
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
	ar = m.G33
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ar != D {
		b = D
		goto a
	}
	as = m.G33
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < E {
		goto c
	}
	at = m.G33
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	if F != 0 {
		goto c
	}
	au = m.G33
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
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, az+124702, c+16)
	a = m.M
	b = 0
	goto a
l:
	ao = m.G10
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
	am = m.G26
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
func Fn4265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, n, o, y, b, f, p, g, q, r, s, t, c, u, h, i int32
	var j, z, A, k, v, B, C, D, E, l, F, G, d, w, e int32
	x = m.G5
	if l0 == x {
		goto c
	}
	n = 1
	if l0 == l1 {
		l = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = m.G26
	if o != y {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto f
	}
	c = int32(uint32(b) >> 3)
g:
	if c == 0 {
		l = n
		goto b
	}
	if c == 1 {
		goto h
	}
	u = c<<2 + 8
	h = l0 + u
	i = l1 + u
	j = c
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	k = z - A
	if uint32(j) < 2 {
		d = k
		goto d
	}
	v = -4
	if k == 0 {
		h = h + v
		i = i + v
		j = j + -1
		goto i
	}
	d = k
d:
	if d != 0 {
		goto j
	}
	return 1
a:
	return base.B2i32(e < 1)
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = F - G
	goto d
b:
	return l
c:
	D = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	E = Fn4208(m, D)
	a = m.M
	l = E
	goto b
e:
	B = m.G10
	if o != B {
		goto c
	}
	C = Fn4269(m, l0, l1)
	a = m.M
	return C
f:
	p = 3
	g = b & p
	q = f & p
	if !(uint32(g) <= uint32(q)) {
		e = -1
		goto a
	}
	if !(uint32(q) <= uint32(g)) {
		e = 1
		goto a
	}
	r = 3
	s = int32(uint32(b) >> (uint(r) % 32))
	t = (s - int32(uint32(f)>>(uint(r)%32))) * (1 - g)
	if t != 0 {
		e = t
		goto a
	}
	c = s
	goto g
j:
	if b&2 != 0 {
		goto k
	}
	w = d
l:
	e = w
	goto a
k:
	w = 0 - d
	goto l
}
func Fn4369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 115928
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 124857
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+124398, b)
	a = m.M
a:
	S = m.G1
	Fn4106(m, S+115910, 1577, S+3479)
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
	t = Fn4116(m, f, -1, 1)
	a = m.M
	if t != 0 {
		goto n
	}
	N = f
o:
	p = N
	q = 0
c:
	Fn4091(m, p)
	a = m.M
	Fn4091(m, q)
	a = m.M
	O = m.G1
	Fn4106(m, O+115910, 1578, O+3479)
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
	x = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[36])))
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
	W = Fn4198(m, l3, l1+l2<<2, b+64, b+76, l2, r, V+115928)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 115928
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 124857
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, l+124398, b+32)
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
	D = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[36])))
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
	al = Fn4362(m, g, -1, d)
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
func Fn4376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ah = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 7169
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 124857
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+124398, b)
	a = m.M
a:
	O = m.G1
	Fn4106(m, O+7151, 1606, O+3479)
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
	ac = m.G14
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
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[37])))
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
	Fn4106(m, x+7151, 1607, x+3479)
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
	S = Fn4198(m, l3, l1+l2<<2, b+56, b+52, l2, o, R+7169)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 7169
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 124857
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, h+124398, b+32)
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
	Fn4106(m, F+7151, 1608, F+3479)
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
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[38])))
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
func Fn4916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[39])))
	if D < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 64 {
		goto d
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[39]))) = F
	c = *(*int32)(unsafe.Add(a, uint32(E+987860+F<<2)+996))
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
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[39])))
	if Z < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 64 {
		goto g
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[39]))) = ab
	d = *(*int32)(unsafe.Add(a, uint32(aa+987860+ab<<2)+996))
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
func Fn6144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aq = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[40])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 11846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 124857
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+124398, b)
	a = m.M
a:
	T = m.G1
	Fn5680(m, T+11794, 3028, T+3791)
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
	ai = m.G18
	if d == ai {
		goto j
	}
	aj = m.G17
	if d == aj {
		goto j
	}
	ak = m.G5
	if d != ak {
		goto n
	}
j:
	al = m.G18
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
	F = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[41])))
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
	n = Fn5877(m, h, -1, 1)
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
	w = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[41])))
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
	X = Fn5882(m, l3, l1+l2<<2, b+64, b+76, l2, o, W+11846)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 11846
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 124857
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+124398, b+32)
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
	Fn5630(m, r)
	a = m.M
	P = m.G1
	Fn5680(m, P+11794, s, P+3791)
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
func Fn6148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aq = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[40])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 11846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 124857
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+124398, b)
	a = m.M
a:
	T = m.G1
	Fn5680(m, T+11738, 3049, T+3791)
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
	ai = m.G18
	if d == ai {
		goto j
	}
	aj = m.G17
	if d == aj {
		goto j
	}
	ak = m.G5
	if d != ak {
		goto n
	}
j:
	al = m.G18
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
	F = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[41])))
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
	n = Fn5877(m, h, -1, 1)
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
	w = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[41])))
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
	X = Fn5882(m, l3, l1+l2<<2, b+64, b+76, l2, o, W+11846)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 11846
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 124857
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+124398, b+32)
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
	Fn5630(m, r)
	a = m.M
	P = m.G1
	Fn5680(m, P+11738, s, P+3791)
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
func Fn7618(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = m.G10
	if h != J {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G10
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
	ag = m.G26
	if h != ag {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = m.G26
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
	N = m.G26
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
	S = m.G10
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
	U = m.G33
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if U != q {
		b = q
		goto a
	}
	V = m.G33
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto b
	}
	W = m.G33
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	if s != 0 {
		goto b
	}
	X = m.G33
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
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, ac+124702, c)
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
	ar = m.G33
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ar != D {
		b = D
		goto a
	}
	as = m.G33
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < E {
		goto c
	}
	at = m.G33
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	if F != 0 {
		goto c
	}
	au = m.G33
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
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, az+124702, c+16)
	a = m.M
	b = 0
	goto a
l:
	ao = m.G10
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
	am = m.G26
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
func Fn7621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7473(m, l0)
	a = m.M
	B = p
	goto h
a:
	Fn7445(m, j)
	a = m.M
	Fn7445(m, i)
	a = m.M
	A = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aI == A {
		p = A
		goto b
	}
	ah = m.G1
	Fn7629(m)
	a = m.M
	Fn7462(m, ah+35791, 489, ah+1676)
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
	ax = m.G14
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
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Y + 46740
	aD = m.G11
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, Y+62460, g+16)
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
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	m.Env.PyErr_SetString(m, an, al+36494)
	a = m.M
	z = q
	goto e
u:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		C = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = C + 117058
		ao = m.G41
		ap = *(*int32)(unsafe.Add(a, uint32(ao)))
		aq = m.Env.PyErr_Format(m, ap, C+9011, g)
		a = m.M
		D = 0
		i = D
		j = D
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = m.G14
	if E == ar {
		goto v
	}
	as = m.G13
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
	az = m.G25
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = Fn7484(m, P, aA)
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
func Fn8445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ak = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 59491
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, g+124398, b)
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
	Fn8298(m, W+59465, 550, W+2515)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 59491
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, n+124398, b+32)
	a = m.M
	goto d
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = Fn8446(m, af, ag, h)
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
	Z = Fn8423(m, l3, l1+l2<<2, b+64, u, b+80, l2, r, Y+59491, u)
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
func Fn8937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	aj = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 75123
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27538
	W = m.G15
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, i+124398, b)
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
	Fn8736(m, R+75083, 630, R+3760)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 75123
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+124398, b+32)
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
	Fn8736(m, H+75083, 639, H+3760)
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
	aa = Fn8873(m, l3, x, b+56, b+72, l2, h, Z+75123)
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
	V = Fn8873(m, l3, x, b+56, b+72, l2, h, U+75123)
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
func Fn8964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	aj = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 76944
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27538
	W = m.G15
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, i+124398, b)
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
	Fn8736(m, R+76904, 1015, R+3760)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 76944
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+124398, b+32)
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
	Fn8736(m, H+76904, 1027, H+3760)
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
	aa = Fn8873(m, l3, x, b+56, b+72, l2, h, Z+76944)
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
	V = Fn8873(m, l3, x, b+56, b+72, l2, h, U+76944)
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
func Fn9270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ak = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[46])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 39860
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 124857
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+124398, b)
	a = m.M
a:
	S = m.G1
	Fn9125(m, S+39842, 606, S+2093)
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
	Fn9125(m, P+39842, 608, P+2093)
	a = m.M
	h = 0
	goto i
d:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G12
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
	J = Fn9118(m, g, H, I)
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
	af = m.G22
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_GivenExceptionMatches(m, B, ag)
	a = m.M
	if ah == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	C = Fn9128(m, r)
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
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[47])))
	r = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[48])))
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
	W = Fn9182(m, l3, l1+l2<<2, b+56, b+52, l2, o, V+39860)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 39860
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 124857
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+124398, b+32)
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
func Fn9314(m *base.Module) int32 {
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
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	aG = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	p = Fn9326(m, b+28, b+32, I, J, K, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59]))) = p
	if p == 0 {
		goto a
	}
	h = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	q = Fn9326(m, b+24, b+32, P, Q, R, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64]))) = q
	if q == 0 {
		goto a
	}
	i = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	W = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[67])))
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	r = Fn9326(m, b+20, b+32, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69]))) = r
	if r == 0 {
		goto a
	}
	j = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	s = Fn9326(m, b+16, b+32, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	aH = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aH
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aI = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aI
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	t = Fn9326(m, b+12, b+32, al, ak, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84]))) = t
	if t == 0 {
		goto a
	}
	e = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	aJ = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	u = Fn9326(m, b+8, b+32, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	aK = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aK
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	v = Fn9326(m, b+4, b+32, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90]))) = v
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
func Fn9771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	an = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[92])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 100700
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27538
	W = m.G15
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, h+124398, b)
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
	Fn9626(m, R+100447, 1539, R+2429)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 100700
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27538
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+124398, b+32)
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
	ai = m.G17
	aj = m.G18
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
	aa = Fn9730(m, l3, x, b+56, b+72, l2, g, Z+100700)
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
	V = Fn9730(m, l3, x, b+56, b+72, l2, g, U+100700)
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
func Fn11144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ak = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[94])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 103879
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27538
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+124398, b)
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
	Fn11015(m, S+103400, 166, S+2158)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 103879
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27538
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+124398, b+32)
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
	k = Fn11145(m, e, f)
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
	ab = Fn11120(m, l3, z, b+56, u, b+72, l2, i, aa+103879, u)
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
	W = Fn11120(m, l3, z, b+56, r, b+72, l2, i, V+103879, r)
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
func Fn11166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ak = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[94])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 103879
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27538
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+124398, b)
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
	Fn11015(m, S+103505, 281, S+2158)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 103879
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27538
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+124398, b+32)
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
	k = Fn11167(m, e, f)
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
	ab = Fn11120(m, l3, z, b+56, u, b+72, l2, i, aa+103879, u)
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
	W = Fn11120(m, l3, z, b+56, r, b+72, l2, i, V+103879, r)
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
func Fn11633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[96])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 86201
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27538
	V = m.G15
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+124398, b)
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
	Fn11507(m, Q+86168, 79, Q+2541)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 86201
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27538
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+124398, b+32)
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
	Z = Fn11625(m, l3, z, b+56, u, b+72, l2, i, Y+86201, u)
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
	U = Fn11625(m, l3, z, b+56, r, b+72, l2, i, T+86201, r)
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
