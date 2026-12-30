//go:build !arm64 && !amd64

package p123

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p122"
	"unsafe"
)

func Fn534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ai, b, A, B, c, C, aj, q, r, D, s, E, F, G, ak int32
	var H, al, I, t, u, J, am, K, L, v, d, e, an, ao, ap, aq int32
	var N, w, O, x, P, j, ar, as, at, Q, au, y, av, g, R, S int32
	var aw, ax, ay, T, U, f, k, V, W, l, X, Y, Z, aa, h, n int32
	var az, aA, aB, o, ab, ac, p, ad, ae, af, ag, ah, i int32
	var aC int64
	_, _ = at, aB
	z = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = 2
	if A < l2 {
		goto l
	}
	B = A
m:
	c = m.Env.PyTuple_FromArray(m, l1+8, B+-2)
	a = m.M
	if c == 0 {
		i = z
		goto a
	}
	C = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aC = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	if l3 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto j
	}
	if q == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
n:
	F = 2
	if l2 < F {
		goto r
	}
	G = F
s:
	ak = m.G1
	H = 0
	al = Fn526(m, l3, l1+l2<<2, b+56, 0, b+72, G, q, ak+81896, H)
	a = m.M
	if al < H {
		goto j
	}
	if 1 < l2 {
		goto b
	}
	I = (2 - l2) & 3
	if I == 0 {
		v = l2
		goto t
	}
	t = b + 72 + l2<<2
	u = l2
	J = I
u:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am == 0 {
		h = u
		goto c
	}
	K = u + 1
	L = J + -1
	if L != 0 {
		t = t + 4
		u = K
		J = L
		goto u
	}
	v = K
t:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = b + 72 + v<<2
	e = v
v:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an == 0 {
		h = e
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ao != 0 {
		goto w
	}
	h = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 81896
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30796
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+124823, b+32)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	ah = m.G1
	Fn389(m, ah+81632, 171, ah+2451)
	a = m.M
	i = z
a:
	m.G0 = b + 80
	return i
l:
	B = l2
	goto m
x:
	h = e + 2
	goto c
y:
	h = e + 3
	goto c
b:
	Q = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	y = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	av = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, au, y, av)
	a = m.M
	if g == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		f = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
	f = g
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= Z {
		i = f
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		i = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = f
	goto a
i:
	if l2 < 2 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto b
r:
	G = l2
	goto s
w:
	ap = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ap == 0 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aq == 0 {
		goto y
	}
	N = e + 4
	if N != 2 {
		d = d + 16
		e = N
		goto v
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 81896
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30796
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, j+124823, b)
	a = m.M
	goto d
z:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto D
	}
	aw = m.G11
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_GivenExceptionMatches(m, S, ax)
	a = m.M
	if ay == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	T = Fn411(m, y)
	a = m.M
	if T != 0 {
		f = T
		goto f
	}
E:
	U = m.G1
	Fn389(m, U+81632, 172, U+2451)
	a = m.M
	f = 0
	goto f
}
func Fn544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ai, b, A, B, c, C, aj, q, r, D, s, E, F, G, ak int32
	var H, al, I, t, u, J, am, K, L, v, d, e, an, ao, ap, aq int32
	var N, w, O, x, P, j, ar, as, at, Q, au, y, av, g, R, S int32
	var aw, ax, ay, T, U, f, k, V, W, l, X, Y, Z, aa, h, n int32
	var az, aA, aB, o, ab, ac, p, ad, ae, af, ag, ah, i int32
	var aC int64
	_, _ = at, aB
	z = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = 2
	if A < l2 {
		goto l
	}
	B = A
m:
	c = m.Env.PyTuple_FromArray(m, l1+8, B+-2)
	a = m.M
	if c == 0 {
		i = z
		goto a
	}
	C = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aC = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	if l3 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto j
	}
	if q == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
n:
	F = 2
	if l2 < F {
		goto r
	}
	G = F
s:
	ak = m.G1
	H = 0
	al = Fn526(m, l3, l1+l2<<2, b+56, 0, b+72, G, q, ak+81896, H)
	a = m.M
	if al < H {
		goto j
	}
	if 1 < l2 {
		goto b
	}
	I = (2 - l2) & 3
	if I == 0 {
		v = l2
		goto t
	}
	t = b + 72 + l2<<2
	u = l2
	J = I
u:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am == 0 {
		h = u
		goto c
	}
	K = u + 1
	L = J + -1
	if L != 0 {
		t = t + 4
		u = K
		J = L
		goto u
	}
	v = K
t:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = b + 72 + v<<2
	e = v
v:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an == 0 {
		h = e
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ao != 0 {
		goto w
	}
	h = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 81896
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30796
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+124823, b+32)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	ah = m.G1
	Fn389(m, ah+81830, 198, ah+2451)
	a = m.M
	i = z
a:
	m.G0 = b + 80
	return i
l:
	B = l2
	goto m
x:
	h = e + 2
	goto c
y:
	h = e + 3
	goto c
b:
	Q = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	y = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	av = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, au, y, av)
	a = m.M
	if g == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		f = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
	f = g
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= Z {
		i = f
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		i = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = f
	goto a
i:
	if l2 < 2 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto b
r:
	G = l2
	goto s
w:
	ap = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ap == 0 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aq == 0 {
		goto y
	}
	N = e + 4
	if N != 2 {
		d = d + 16
		e = N
		goto v
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 81896
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30796
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, j+124823, b)
	a = m.M
	goto d
z:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto D
	}
	aw = m.G11
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_GivenExceptionMatches(m, S, ax)
	a = m.M
	if ay == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	T = Fn411(m, y)
	a = m.M
	if T != 0 {
		f = T
		goto f
	}
E:
	U = m.G1
	Fn389(m, U+81830, 199, U+2451)
	a = m.M
	f = 0
	goto f
}
func Fn545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ai, b, A, B, c, C, aj, q, r, D, s, E, F, G, ak int32
	var H, al, I, t, u, J, am, K, L, v, d, e, an, ao, ap, aq int32
	var N, w, O, x, P, j, ar, as, at, Q, au, y, av, g, R, S int32
	var aw, ax, ay, T, U, f, k, V, W, l, X, Y, Z, aa, h, n int32
	var az, aA, aB, o, ab, ac, p, ad, ae, af, ag, ah, i int32
	var aC int64
	_, _ = at, aB
	z = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = 2
	if A < l2 {
		goto l
	}
	B = A
m:
	c = m.Env.PyTuple_FromArray(m, l1+8, B+-2)
	a = m.M
	if c == 0 {
		i = z
		goto a
	}
	C = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aC = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	if l3 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto j
	}
	if q == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
n:
	F = 2
	if l2 < F {
		goto r
	}
	G = F
s:
	ak = m.G1
	H = 0
	al = Fn526(m, l3, l1+l2<<2, b+56, 0, b+72, G, q, ak+81896, H)
	a = m.M
	if al < H {
		goto j
	}
	if 1 < l2 {
		goto b
	}
	I = (2 - l2) & 3
	if I == 0 {
		v = l2
		goto t
	}
	t = b + 72 + l2<<2
	u = l2
	J = I
u:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am == 0 {
		h = u
		goto c
	}
	K = u + 1
	L = J + -1
	if L != 0 {
		t = t + 4
		u = K
		J = L
		goto u
	}
	v = K
t:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = b + 72 + v<<2
	e = v
v:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an == 0 {
		h = e
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ao != 0 {
		goto w
	}
	h = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 81896
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30796
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+124823, b+32)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	ah = m.G1
	Fn389(m, ah+81867, 209, ah+2451)
	a = m.M
	i = z
a:
	m.G0 = b + 80
	return i
l:
	B = l2
	goto m
x:
	h = e + 2
	goto c
y:
	h = e + 3
	goto c
b:
	Q = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	y = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	av = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, au, y, av)
	a = m.M
	if g == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		f = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
	f = g
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= Z {
		i = f
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		i = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = f
	goto a
i:
	if l2 < 2 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto b
r:
	G = l2
	goto s
w:
	ap = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ap == 0 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aq == 0 {
		goto y
	}
	N = e + 4
	if N != 2 {
		d = d + 16
		e = N
		goto v
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 81896
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30796
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, j+124823, b)
	a = m.M
	goto d
z:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto D
	}
	aw = m.G11
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_GivenExceptionMatches(m, S, ax)
	a = m.M
	if ay == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	T = Fn411(m, y)
	a = m.M
	if T != 0 {
		f = T
		goto f
	}
E:
	U = m.G1
	Fn389(m, U+81867, 210, U+2451)
	a = m.M
	f = 0
	goto f
}
func Fn546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ai, b, A, B, c, C, aj, q, r, D, s, E, F, G, ak int32
	var H, al, I, t, u, J, am, K, L, v, d, e, an, ao, ap, aq int32
	var N, w, O, x, P, j, ar, as, at, Q, au, y, av, g, R, S int32
	var aw, ax, ay, T, U, f, k, V, W, l, X, Y, Z, aa, h, n int32
	var az, aA, aB, o, ab, ac, p, ad, ae, af, ag, ah, i int32
	var aC int64
	_, _ = at, aB
	z = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = 2
	if A < l2 {
		goto l
	}
	B = A
m:
	c = m.Env.PyTuple_FromArray(m, l1+8, B+-2)
	a = m.M
	if c == 0 {
		i = z
		goto a
	}
	C = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aC = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	if l3 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto j
	}
	if q == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
n:
	F = 2
	if l2 < F {
		goto r
	}
	G = F
s:
	ak = m.G1
	H = 0
	al = Fn526(m, l3, l1+l2<<2, b+56, 0, b+72, G, q, ak+81896, H)
	a = m.M
	if al < H {
		goto j
	}
	if 1 < l2 {
		goto b
	}
	I = (2 - l2) & 3
	if I == 0 {
		v = l2
		goto t
	}
	t = b + 72 + l2<<2
	u = l2
	J = I
u:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am == 0 {
		h = u
		goto c
	}
	K = u + 1
	L = J + -1
	if L != 0 {
		t = t + 4
		u = K
		J = L
		goto u
	}
	v = K
t:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = b + 72 + v<<2
	e = v
v:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an == 0 {
		h = e
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ao != 0 {
		goto w
	}
	h = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 81896
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30796
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+124823, b+32)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	ah = m.G1
	Fn389(m, ah+81694, 236, ah+2451)
	a = m.M
	i = z
a:
	m.G0 = b + 80
	return i
l:
	B = l2
	goto m
x:
	h = e + 2
	goto c
y:
	h = e + 3
	goto c
b:
	Q = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	y = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	av = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, au, y, av)
	a = m.M
	if g == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		f = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
	f = g
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= Z {
		i = f
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		i = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = f
	goto a
i:
	if l2 < 2 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto b
r:
	G = l2
	goto s
w:
	ap = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ap == 0 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aq == 0 {
		goto y
	}
	N = e + 4
	if N != 2 {
		d = d + 16
		e = N
		goto v
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 81896
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30796
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, j+124823, b)
	a = m.M
	goto d
z:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto D
	}
	aw = m.G11
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_GivenExceptionMatches(m, S, ax)
	a = m.M
	if ay == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	T = Fn411(m, y)
	a = m.M
	if T != 0 {
		f = T
		goto f
	}
E:
	U = m.G1
	Fn389(m, U+81694, 237, U+2451)
	a = m.M
	f = 0
	goto f
}
func Fn595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, am, b, F, u, v, G, w, H, x, I, y, an, ao, J, ap int32
	var f, K, z, L, aq, N, ar, O, A, as, g, at, au, av, h, P int32
	var Q, i, R, S, j, T, B, C, D, U, aw, k, V, E, ax, W int32
	var ay, X, l, n, az, o, p, Y, Z, q, aa, ab, r, ac, ad, c int32
	var aA, ae, af, ag, aB, aC, aD, s, ah, ai, t, aj, ak, al, d int32
	var aE, aF int64
	_, _, _ = av, aA, aD
	e = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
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
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 95816
	aA = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	ae = c + 6360
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l2 < 1 {
		goto s
	}
	af = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	if l2 < 1 {
		goto u
	}
	ag = c + 30796
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, c+124823, b)
	a = m.M
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn389(m, al+95602, 552, al+2451)
	a = m.M
	d = 0
b:
	m.G0 = b + 96
	return d
c:
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	o = Fn596(m, az, l, n)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		d = o
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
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
		B = 0
		C = e
		goto m
	case 1:
		S = e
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
j:
	y = 0
	an = m.G1
	ao = Fn526(m, l3, l1+l2<<2, b+64, y, b+80, l2, u, an+95816, y)
	a = m.M
	if ao < y {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J != 0 {
		z = J
		goto x
	}
	ap = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[6])))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	z = f
x:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L != 0 {
		A = L
		goto z
	}
	aq = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < N {
		goto A
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = N + 1
A:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	A = O
z:
	if l2 != 0 {
		l = z
		n = A
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if as != 0 {
		l = z
		n = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 95816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 125401
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, g+124823, b+32)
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
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	if B != 0 {
		E = B
		goto F
	}
	aw = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[6])))
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	E = k
F:
	if C != 0 {
		l = E
		n = C
		goto c
	}
	ax = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < W {
		goto H
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = W + 1
H:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	l = E
	n = X
	goto c
n:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	B = j
	C = S
	goto m
w:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	S = i
	goto n
q:
	ae = c + 7330
	goto r
s:
	af = 1
	goto t
u:
	ag = c + 125401
	goto v
}
func Fn610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, V, b, W, u, v, A, w, X, Y, g, n, Z, aa, ab, o int32
	var B, f, ac, C, ad, D, ae, p, af, ag, ah, E, F, ai, c, q int32
	var aj, ak, al, am, G, H, h, I, an, J, ao, K, ap, aq, d, ar int32
	var j, as, at, au, x, av, aw, ax, ay, az, aA, aB, aC, L, N, e int32
	var O, P, k, y, i, r, Q, R, s, t, S, T, U, l int32
	var aD int64
	_, _ = ab, ah
	z = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	W = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	if l3 == z {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 112526
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125401
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, p+124823, b)
	a = m.M
b:
	U = m.G1
	Fn389(m, U+112507, 855, U+2451)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
j:
	q = 0
	if c == q {
		r = q
		goto f
	}
	aj = m.G31
	if c == aj {
		goto k
	}
	ak = m.G30
	if c == ak {
		goto k
	}
	al = m.G5
	if c != al {
		goto q
	}
k:
	am = m.G31
	H = base.B2i32(c == am)
r:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if H != 0 {
		goto s
	}
	if 1073741823 < h {
		goto l
	}
	I = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	an = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[9])))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if K == 0 {
		goto t
	}
	ap = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	d = ap
u:
	if d != 0 {
		goto v
	}
	r = 0
f:
	Fn369(m, r)
	a = m.M
	Q = m.G1
	Fn389(m, Q+112507, 860, Q+2451)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		l = q
		goto c
	}
	s = R
	t = q
w:
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < S {
		l = t
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = T
	if T != 0 {
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = t
	goto c
x:
	ai = m.Env.PyObject_GetAttr(m, f, C)
	a = m.M
	c = ai
	goto j
y:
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
	ac = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[8])))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if D == 0 {
		goto x
	}
	ae = m.T0[D].(func(*base.Module, int32, int32) int32)(m, f, C)
	a = m.M
	c = ae
	goto j
h:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	f = o
	goto g
i:
	w = 0
	X = m.G1
	Y = Fn526(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, X+112526, w)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < w {
		goto y
	}
	if l2 != 0 {
		f = g
		goto g
	}
	if g != 0 {
		f = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 112526
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125401
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, n+124823, b+32)
	a = m.M
	goto b
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
q:
	G = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= G {
		H = G
		goto r
	}
	r = c
	goto f
a:
	s = f
	t = i
	goto w
m:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	i = y
	goto a
v:
	ar = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[6])))
	as = m.G5
	if j != as {
		goto B
	}
	at = m.G5
	au = m.G30
	if d != at {
		goto d
	}
	e = au
e:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		i = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	if k == 1073741823 {
		i = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		i = e
		goto a
	}
	y = e
	goto m
s:
	if 1073741823 < h {
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h == 0 {
		y = c
		goto m
	}
	i = c
	goto a
t:
	aq = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	d = aq
	goto u
d:
	N = m.Env.PyObject_RichCompare(m, d, j, int32(3))
	a = m.M
	if N != 0 {
		e = N
		goto e
	}
	r = d
	goto f
B:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = m.G35
	if x == av {
		goto d
	}
	aw = m.G36
	if x != aw {
		goto C
	}
	ax = m.G30
	if d == j {
		e = ax
		goto e
	}
	goto d
C:
	ay = m.G17
	if x != ay {
		goto d
	}
	az = m.G30
	if d == j {
		e = az
		goto e
	}
	aA = m.G31
	aB = m.G30
	aC = m.Env.PyUnicode_Equal(m, d, j)
	a = m.M
	if aC != 0 {
		goto D
	}
	L = aA
E:
	e = L
	goto e
D:
	L = aB
	goto E
}
func Fn700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ad, b, E, j, F, r, G, s, H, t, I, u, ae, af, v int32
	var J, w, K, x, L, k, ag, ah, ai, y, aj, ak, N, O, z, A int32
	var al, B, C, c, d, am, an, ao, ap, P, e, f, g, l, Q, R int32
	var S, T, U, V, h, n, aq, ar, as, o, W, X, p, Y, Z, q int32
	var aa, ab, ac, i int32
	var at, au int64
	_, _ = ai, as
	D = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 19818
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+124823, b)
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
	Fn389(m, ac+19799, 2104, ac+2451)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 19818
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30796
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+124823, b+32)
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
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn701(m, e, f, g)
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
		C = l2
		goto t
	}
	z = b + 80 + l2<<2
	A = 0
u:
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	if al == 0 {
		goto s
	}
	B = A + 1
	if O^B != 3 {
		z = z + 4
		A = B
		goto u
	}
	C = l2 + B
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + C<<2
	d = C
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
	y = 0
	aj = m.G1
	ak = Fn526(m, l3, F, b+64, y, b+80, l2, j, aj+19818, y)
	a = m.M
	if ak < y {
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
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = 0
	ae = m.G1
	af = Fn526(m, l3, F, b+64, u, b+80, l2, j, ae+19818, u)
	a = m.M
	if af < u {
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
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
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
func Fn752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, X, b, Y, s, t, x, u, Z, aa, g, n, ab, ac, ad, o int32
	var y, d, ae, z, af, A, ag, p, ah, ai, aj, B, C, ak, e, q int32
	var al, am, an, ao, D, E, F, G, H, I, J, ap, K, aq, L, ar int32
	var as, c, N, at, j, au, av, aw, v, ax, ay, az, aA, aB, aC, aD int32
	var aE, O, P, f, Q, R, k, r, S, T, h, i, U, V, W, l int32
	var aF int64
	_, _ = ad, aj
	w = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	Y = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == w {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 47672
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125401
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, p+124823, b)
	a = m.M
a:
	W = m.G1
	Fn389(m, W+47653, 3228, W+2451)
	a = m.M
	l = 0
b:
	m.G0 = b + 80
	return l
k:
	q = 0
	if e == q {
		r = q
		goto c
	}
	al = m.G31
	if e == al {
		goto l
	}
	am = m.G30
	if e == am {
		goto l
	}
	an = m.G5
	if e != an {
		goto q
	}
l:
	ao = m.G31
	E = base.B2i32(e == ao)
r:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto m
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if E == 0 {
		goto s
	}
	H = m.G30
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		h = H
		i = d
		goto f
	}
	J = m.G30
	*(*int32)(unsafe.Add(a, uint32(J))) = I + 1
	h = J
	i = d
f:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		l = h
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		l = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = h
	goto b
t:
	ak = m.Env.PyObject_GetAttr(m, d, z)
	a = m.M
	e = ak
	goto k
u:
	if g == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
g:
	ae = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[8])))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if A == 0 {
		goto t
	}
	ag = m.T0[A].(func(*base.Module, int32, int32) int32)(m, d, z)
	a = m.M
	e = ag
	goto k
i:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto g
j:
	u = 0
	Z = m.G1
	aa = Fn526(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, Z+47672, u)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa < u {
		goto u
	}
	if l2 != 0 {
		d = g
		goto g
	}
	if g != 0 {
		d = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 47672
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125401
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, n+124823, b+32)
	a = m.M
	goto a
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
c:
	Fn369(m, r)
	a = m.M
	S = m.G1
	Fn389(m, S+47653, 3230, S+2451)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		l = q
		goto b
	}
	h = q
	i = T
	goto f
q:
	D = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= D {
		E = D
		goto r
	}
	r = e
	goto c
s:
	ap = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[9])))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if L == 0 {
		goto x
	}
	ar = m.T0[L].(func(*base.Module, int32, int32) int32)(m, d, K)
	a = m.M
	c = ar
y:
	N = 0
	if c == N {
		r = N
		goto c
	}
	at = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[6])))
	au = m.G5
	if j != au {
		goto z
	}
	av = m.G5
	aw = m.G31
	if c != av {
		goto d
	}
	f = aw
e:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < k {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
	if k == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	if k != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	h = f
	i = d
	goto f
x:
	as = m.Env.PyObject_GetAttr(m, d, K)
	a = m.M
	c = as
	goto y
d:
	P = m.Env.PyObject_RichCompare(m, c, j, int32(2))
	a = m.M
	if P != 0 {
		f = P
		goto e
	}
	r = c
	goto c
z:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = m.G35
	if v == ax {
		goto d
	}
	ay = m.G36
	if v != ay {
		goto A
	}
	az = m.G31
	if c == j {
		f = az
		goto e
	}
	goto d
A:
	aA = m.G17
	if v != aA {
		goto d
	}
	aB = m.G31
	if c == j {
		f = aB
		goto e
	}
	aC = m.G30
	aD = m.G31
	aE = m.Env.PyUnicode_Equal(m, c, j)
	a = m.M
	if aE != 0 {
		goto B
	}
	O = aC
C:
	f = O
	goto e
B:
	O = aD
	goto C
}
func Fn812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ae, b, af, t, u, D, v, ag, ah, h, n, ai, aj, ak, o int32
	var E, i, al, F, am, G, an, p, ao, ap, aq, H, I, ar, e, q int32
	var J, as, w, at, j, K, L, x, au, av, aw, y, N, c, ax, ay int32
	var O, P, Q, az, r, z, R, d, aA, S, aB, aC, A, T, aD, aE int32
	var aF, aG, B, U, V, W, X, Y, Z, f, g, aa, k, s, ab, ac int32
	var ad, l int32
	var aH int64
	_, _ = ak, aq
	C = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	af = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	if l3 == C {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 26816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125401
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, p+124823, b)
	a = m.M
b:
	ad = m.G1
	Fn389(m, ad+26797, 4127, ad+2451)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
h:
	q = 0
	if e == q {
		f = q
		g = q
		goto a
	}
	J = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[2])))
	w = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[13])))
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, as, w, at)
	a = m.M
	if j == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		c = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	c = j
i:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G21
	if ax != ay {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O <= 1073741823 {
		goto r
	}
	d = c
d:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if S == 0 {
		goto s
	}
	aB = m.G1
	aC = m.Env.Py_EnterRecursiveCall(m, aB+19531)
	a = m.M
	if aC == 0 {
		goto t
	}
	f = d
	g = 0
a:
	Fn369(m, e)
	a = m.M
	Fn369(m, g)
	a = m.M
	Fn369(m, f)
	a = m.M
	aa = m.G1
	Fn389(m, aa+26797, 4129, aa+2451)
	a = m.M
	k = q
u:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = k
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		l = k
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = k
	goto c
v:
	ar = m.Env.PyObject_GetAttr(m, i, F)
	a = m.M
	e = ar
	goto h
w:
	if h == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
e:
	al = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[12])))
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	G = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if G == 0 {
		goto v
	}
	an = m.T0[G].(func(*base.Module, int32, int32) int32)(m, i, F)
	a = m.M
	e = an
	goto h
f:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	i = o
	goto e
g:
	v = 0
	ag = m.G1
	ah = Fn526(m, l3, l1+l2<<2, b+64, v, b+76, l2, t, ag+26816, v)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah < v {
		goto w
	}
	if l2 != 0 {
		i = h
		goto e
	}
	if h != 0 {
		i = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 26816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125401
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+124823, b+32)
	a = m.M
	goto b
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto g
p:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto z
	}
	x = 0
	au = m.G11
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_GivenExceptionMatches(m, L, av)
	a = m.M
	if aw == x {
		f = x
		g = x
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	y = 0
	N = Fn411(m, w)
	a = m.M
	if N == y {
		f = y
		g = y
		goto a
	}
	c = N
	goto i
j:
	if 1073741823 < z {
		d = r
		goto d
	}
	R = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		d = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = r
	goto d
q:
	Q = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if Q != 0 {
		goto A
	}
	f = 0
	g = c
	goto a
r:
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	r = c
	z = P
	goto j
A:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	r = Q
	z = az
	goto j
k:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	k = V
	goto u
s:
	B = 0
	U = m.Env.PyObject_Call(m, e, d, B)
	a = m.M
	if U == B {
		f = d
		g = B
		goto a
	}
	V = U
	goto k
t:
	A = 0
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, e, d, A)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if T != 0 {
		V = T
		goto k
	}
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD != 0 {
		f = d
		g = A
		goto a
	}
	aE = m.G1
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+56327)
	a = m.M
	f = d
	g = A
	goto a
}
func Fn813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, al, b, u, v, d, am, s, t, w, x, y, an, z, ao, e int32
	var A, B, C, D, E, F, G, H, I, J, l, K, n, ap, aq, ar int32
	var c, as, L, at, N, au, av, f, j, g, h, O, P, Q, R, aw int32
	var S, ax, T, ay, az, U, o, V, W, X, Y, Z, aa, ab, ac, i int32
	var ad, p, ae, af, ag, ah, q, aA, aB, aC, ai, aj, ak, k int32
	var aD int64
	_, _ = ar, aC
	r = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	u = 1
	if u < l2 {
		goto o
	}
	v = u
p:
	d = m.Env.PyTuple_FromArray(m, l1+4, v+-1)
	a = m.M
	if d == 0 {
		k = r
		goto c
	}
	am = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	if l3 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto e
	}
	if l2 == 0 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
q:
	x = 1
	if l2 < x {
		goto s
	}
	y = x
t:
	an = m.G1
	z = 0
	ao = Fn526(m, l3, l1+l2<<2, b+64, 0, b+76, y, s, an+26853, z)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ao < z {
		goto u
	}
	if 0 < l2 {
		c = e
		goto d
	}
	A = (1 - l2) & 7
	if A == 0 {
		F = l2
		goto v
	}
	B = l2
	C = A
w:
	if e == 0 {
		goto f
	}
	D = B + 1
	E = C + -1
	if E != 0 {
		B = D
		C = E
		goto w
	}
	F = D
v:
	if uint32(l2+6) < 7 {
		c = e
		goto d
	}
	G = F + -1
x:
	if e == 0 {
		goto f
	}
	H = G + 8
	if H != 0 {
		G = H
		goto x
	}
	c = e
d:
	as = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[14])))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if N == 0 {
		goto y
	}
	au = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	f = au
z:
	j = 4135
	if f == 0 {
		i = j
		goto b
	}
	g = m.Env.PySequence_List(m, d)
	a = m.M
	if g == 0 {
		goto g
	}
	h = m.Env.PyNumber_Add(m, f, g)
	a = m.M
	if h == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aw = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[14])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(ax)+76))
	if T == 0 {
		goto A
	}
	ay = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, h)
	a = m.M
	U = ay
B:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if U < 0 {
		goto C
	}
	if 1073741823 < o {
		goto j
	}
	V = o + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	W = m.Env.PySequence_List(m, d)
	a = m.M
	if W != 0 {
		p = W
		goto D
	}
	i = 4136
b:
	ad = m.G1
	Fn389(m, ad+26834, i, ad+2451)
	a = m.M
	p = 0
D:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		k = p
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		k = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = p
c:
	m.G0 = b + 80
	return k
o:
	v = l2
	goto p
a:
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
	ak = m.G1
	Fn389(m, ak+26834, 4131, ak+2451)
	a = m.M
	k = r
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 26853
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 125401
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, q+124823, b+32)
	a = m.M
	goto a
e:
	if l2 < 1 {
		goto E
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 1
	c = l
	goto d
s:
	y = l2
	goto t
u:
	if e == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 26853
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+124823, b)
	a = m.M
	goto a
y:
	av = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	f = av
	goto z
m:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	i = j
	goto b
C:
	if 1073741823 < o {
		i = j
		goto b
	}
	ab = o + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		i = j
		goto b
	}
	ac = h
	goto m
g:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if g == 0 {
		i = j
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		i = j
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa == 0 {
		ac = g
		goto m
	}
	i = j
	goto b
A:
	az = m.Env.PyObject_SetAttr(m, c, S, h)
	a = m.M
	U = az
	goto B
}
func Fn939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, X, x, n, y, Y, z, o, A, Z, B, p int32
	var C, aa, D, q, E, ab, F, r, G, ac, H, s, I, ad, J, K int32
	var L, t, ae, u, g, N, e, O, P, Q, v, R, h, S, i, j int32
	var k, T, U, f, V, W int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>4) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = X
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = Y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Z
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = aa
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = ab
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ac
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ad
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ae<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		f = k
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 3
	P = 1
	Q = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[15])))
	if e != 0 {
		goto o
	}
	R = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[16])))
	if l4 != 0 {
		goto q
	}
	S = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&O, int32(uint32(d)>>2)&P, int32(uint32(d)>>(uint(O)%32))&P, c, int32(0), int32(uint32(d)>>7)&1023, R, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>17)&255, S, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	R = e
	goto p
q:
	S = l4
	goto r
}
func Fn1101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, z, ac, j, A, r, B, s, C, ad, ae, t, D, u, E int32
	var k, af, ag, ah, ai, aj, F, v, w, G, ak, H, I, x, e, f int32
	var al, am, an, ao, J, g, c, K, ap, aq, l, L, N, O, P, Q int32
	var R, S, ar, y, n, T, d, U, V, h, o, as, at, au, p, W int32
	var X, q, Y, Z, aa, i int32
	var av int64
	_, _ = ah, au
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	av = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 108185
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+124823, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	aa = m.G1
	Fn938(m, aa+108165, 74, aa+789)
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
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 108185
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30796
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+124823, b+32)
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
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aq, b+56, int32(-2147483646), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q <= 1073741823 {
		goto u
	}
	d = c
g:
	if g == 0 {
		i = d
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		i = d
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = d
	goto d
l:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto v
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
w:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if ak == 0 {
		h = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto w
	}
	x = H
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = x
	f = b + 72 + x<<2
x:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if al == 0 {
		h = e
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if am != 0 {
		goto y
	}
	h = e + 1
	goto a
n:
	ai = m.G1
	aj = Fn1071(m, l3, A, b+56, b+72, l2, j, ai+108185)
	a = m.M
	if aj < 0 {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ad = m.G1
	ae = Fn1071(m, l3, A, b+56, b+72, l2, j, ad+108185)
	a = m.M
	if ae < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	an = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if an == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ao == 0 {
		goto r
	}
	J = e + 4
	if J != 2 {
		e = J
		f = f + 16
		goto x
	}
	goto e
m:
	if 1073741823 < y {
		d = n
		goto g
	}
	T = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
t:
	S = m.G1
	Fn938(m, S+108165, 75, S+789)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	y = ar
	n = 0
	goto m
u:
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	y = R
	n = c
	goto m
}
func Fn1103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, x, ac, j, y, q, z, r, A, ad, ae, s, B, t, C int32
	var k, af, ag, ah, ai, aj, D, u, v, E, ak, F, G, w, d, e int32
	var al, am, an, ao, H, g, c, I, ap, aq, l, J, K, L, N, O int32
	var P, Q, R, f, S, T, U, V, h, n, ar, as, at, o, W, X int32
	var p, Y, Z, aa, i int32
	var au int64
	_, _ = ah, at
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	au = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 72535
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+124823, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	aa = m.G1
	Fn938(m, aa+72515, 84, aa+789)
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
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 72535
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30796
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+124823, b+32)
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
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aq, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if l == 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		f = O
		goto k
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	f = Q
k:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if g == 0 {
		i = f
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		i = f
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		i = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = f
	goto d
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto u
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
v:
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if ak == 0 {
		h = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto v
	}
	w = F
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
w:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if al == 0 {
		h = d
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if am != 0 {
		goto x
	}
	h = d + 1
	goto a
n:
	ai = m.G1
	aj = Fn1071(m, l3, y, b+56, b+72, l2, j, ai+72535)
	a = m.M
	if aj < 0 {
		goto b
	}
	goto m
g:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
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
	ad = m.G1
	ae = Fn1071(m, l3, y, b+56, b+72, l2, j, ad+72535)
	a = m.M
	if ae < 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if an == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ao == 0 {
		goto r
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto w
	}
	goto e
t:
	R = m.G1
	Fn938(m, R+72515, 85, R+789)
	a = m.M
	f = 0
	goto k
}
func Fn1105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, d, b, aB, aC, aD, aE, aF, f, H, aG, aH, aI, p, aJ, aK int32
	var I, J, q, aL, K, r, L, N, O, aM, g, w, e, aN, P, aO int32
	var x, Q, y, R, S, z, A, T, h, B, U, V, aP, aQ, aR, i int32
	var W, X, Y, Z, aa, ab, l, ac, ad, s, ae, af, ag, aS, C, aT int32
	var n, ah, ai, aU, aV, aW, aj, c, aX, aY, D, E, ak, al, am, an int32
	var ao, o, j, ap, aZ, aq, ar, as, at, au, t, av, aw, k, u, ax int32
	var ay, F, a0, az, v, G int32
	_ = aI
	aA = m.G0
	d = aA - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = d + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn949(m, l0)
	a = m.M
	G = v
	goto i
a:
	F = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a0 == F {
		v = F
		goto c
	}
	az = m.G1
	Fn1081(m)
	a = m.M
	Fn938(m, az+33882, 90, az+789)
	a = m.M
	v = F
	goto c
j:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
b:
	if k == 0 {
		goto a
	}
	u = k
	goto j
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	if s == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	ag = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[21])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[22])))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, C, aT)
	a = m.M
	if n == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		c = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	c = n
l:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G43
	if aX == aY {
		goto v
	}
	ao = d + 12
	o = c
	j = 0
	ap = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	aq = Fn963(m, o, ao, ap)
	a = m.M
	if j == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if aq == 0 {
		k = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = aq
	goto i
d:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		v = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	v = aa
	goto c
o:
	U = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U != 0 {
		ab = T
		l = h
		ac = U
		ad = B
		goto k
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		i = h
		goto d
	}
	aP = m.G22
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn960(m, V, aQ)
	a = m.M
	if aR == 0 {
		k = h
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
h:
	aN = m.G20
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != aN {
		goto x
	}
	if P <= g {
		i = e
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aO+g<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1073741824 {
		S = Q
		z = x
		goto p
	}
	A = x
q:
	ab = g + 1
	l = e
	ac = A
	ad = 0
	goto k
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if l2 == L {
		k = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		T = N
		h = r
		B = O
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = N
	w = aM
	e = r
	goto h
s:
	aC = m.G5
	if l2 == aC {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aD = m.G1
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+34698)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 117654
		aG = m.G27
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+11197, d)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G20
	if p == aJ {
		goto z
	}
	aK = m.G21
	if p != aK {
		goto A
	}
z:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		g = I
		w = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	g = I
	w = p
	e = f
	goto h
A:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if K == 0 {
		u = q
		goto j
	}
	T = -1
	h = q
	B = K
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
	A = z
	goto q
x:
	if P <= g {
		i = e
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		A = y
		goto q
	}
	S = R
	z = y
	goto p
u:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto B
	}
	aU = m.G11
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		k = l
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	aj = Fn945(m, C)
	a = m.M
	if aj == 0 {
		k = l
		goto b
	}
	c = aj
	goto l
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
C:
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
D:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ao = d + 8
	o = D
	j = E
	ap = 2
	goto w
}
func Fn1108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, x, ac, j, y, q, z, r, A, ad, ae, s, B, t, C int32
	var k, af, ag, ah, ai, aj, D, u, v, E, ak, F, G, w, d, e int32
	var al, am, an, ao, H, g, c, I, ap, aq, l, J, K, L, N, O int32
	var P, Q, R, f, S, T, U, V, h, n, ar, as, at, o, W, X int32
	var p, Y, Z, aa, i int32
	var au int64
	_, _ = ah, at
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	au = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 72447
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+124823, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	aa = m.G1
	Fn938(m, aa+72427, 97, aa+789)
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
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 72447
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30796
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+124823, b+32)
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
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aq, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if l == 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		f = O
		goto k
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	f = Q
k:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if g == 0 {
		i = f
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		i = f
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		i = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = f
	goto d
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto u
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
v:
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if ak == 0 {
		h = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto v
	}
	w = F
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
w:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if al == 0 {
		h = d
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if am != 0 {
		goto x
	}
	h = d + 1
	goto a
n:
	ai = m.G1
	aj = Fn1071(m, l3, y, b+56, b+72, l2, j, ai+72447)
	a = m.M
	if aj < 0 {
		goto b
	}
	goto m
g:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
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
	ad = m.G1
	ae = Fn1071(m, l3, y, b+56, b+72, l2, j, ad+72447)
	a = m.M
	if ae < 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if an == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ao == 0 {
		goto r
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto w
	}
	goto e
t:
	R = m.G1
	Fn938(m, R+72427, 98, R+789)
	a = m.M
	f = 0
	goto k
}
func Fn1110(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, d, b, aB, aC, aD, aE, aF, f, H, aG, aH, aI, p, aJ, aK int32
	var I, J, q, aL, K, r, L, N, O, aM, g, w, e, aN, P, aO int32
	var x, Q, y, R, S, z, A, T, h, B, U, V, aP, aQ, aR, i int32
	var W, X, Y, Z, aa, ab, l, ac, ad, s, ae, af, ag, aS, C, aT int32
	var n, ah, ai, aU, aV, aW, aj, c, aX, aY, D, E, ak, al, am, an int32
	var ao, o, j, ap, aZ, aq, ar, as, at, au, t, av, aw, k, u, ax int32
	var ay, F, a0, az, v, G int32
	_ = aI
	aA = m.G0
	d = aA - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = d + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn949(m, l0)
	a = m.M
	G = v
	goto i
a:
	F = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a0 == F {
		v = F
		goto c
	}
	az = m.G1
	Fn1081(m)
	a = m.M
	Fn938(m, az+33882, 100, az+789)
	a = m.M
	v = F
	goto c
j:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
b:
	if k == 0 {
		goto a
	}
	u = k
	goto j
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	if s == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	ag = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[21])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[22])))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, C, aT)
	a = m.M
	if n == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		c = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	c = n
l:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G43
	if aX == aY {
		goto v
	}
	ao = d + 12
	o = c
	j = 0
	ap = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	aq = Fn963(m, o, ao, ap)
	a = m.M
	if j == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if aq == 0 {
		k = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = aq
	goto i
d:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		v = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	v = aa
	goto c
o:
	U = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U != 0 {
		ab = T
		l = h
		ac = U
		ad = B
		goto k
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		i = h
		goto d
	}
	aP = m.G22
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn960(m, V, aQ)
	a = m.M
	if aR == 0 {
		k = h
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
h:
	aN = m.G20
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != aN {
		goto x
	}
	if P <= g {
		i = e
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aO+g<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1073741824 {
		S = Q
		z = x
		goto p
	}
	A = x
q:
	ab = g + 1
	l = e
	ac = A
	ad = 0
	goto k
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if l2 == L {
		k = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		T = N
		h = r
		B = O
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = N
	w = aM
	e = r
	goto h
s:
	aC = m.G5
	if l2 == aC {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aD = m.G1
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+34698)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 117654
		aG = m.G27
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+11197, d)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G20
	if p == aJ {
		goto z
	}
	aK = m.G21
	if p != aK {
		goto A
	}
z:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		g = I
		w = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	g = I
	w = p
	e = f
	goto h
A:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if K == 0 {
		u = q
		goto j
	}
	T = -1
	h = q
	B = K
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
	A = z
	goto q
x:
	if P <= g {
		i = e
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		A = y
		goto q
	}
	S = R
	z = y
	goto p
u:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto B
	}
	aU = m.G11
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		k = l
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	aj = Fn945(m, C)
	a = m.M
	if aj == 0 {
		k = l
		goto b
	}
	c = aj
	goto l
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
C:
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
D:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ao = d + 8
	o = D
	j = E
	ap = 2
	goto w
}
func Fn1112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, d, b, aB, aC, aD, aE, aF, f, H, aG, aH, aI, p, aJ, aK int32
	var I, J, q, aL, K, r, L, N, O, aM, g, w, e, aN, P, aO int32
	var x, Q, y, R, S, z, A, T, h, B, U, V, aP, aQ, aR, i int32
	var W, X, Y, Z, aa, ab, l, ac, ad, s, ae, af, ag, aS, C, aT int32
	var n, ah, ai, aU, aV, aW, aj, c, aX, aY, D, E, ak, al, am, an int32
	var ao, o, j, ap, aZ, aq, ar, as, at, au, t, av, aw, k, u, ax int32
	var ay, F, a0, az, v, G int32
	_ = aI
	aA = m.G0
	d = aA - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = d + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn949(m, l0)
	a = m.M
	G = v
	goto i
a:
	F = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a0 == F {
		v = F
		goto c
	}
	az = m.G1
	Fn1081(m)
	a = m.M
	Fn938(m, az+33882, 104, az+789)
	a = m.M
	v = F
	goto c
j:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
b:
	if k == 0 {
		goto a
	}
	u = k
	goto j
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	if s == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	ag = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[21])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[22])))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, C, aT)
	a = m.M
	if n == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		c = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	c = n
l:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G43
	if aX == aY {
		goto v
	}
	ao = d + 12
	o = c
	j = 0
	ap = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	aq = Fn963(m, o, ao, ap)
	a = m.M
	if j == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if aq == 0 {
		k = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = aq
	goto i
d:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		v = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	v = aa
	goto c
o:
	U = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U != 0 {
		ab = T
		l = h
		ac = U
		ad = B
		goto k
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		i = h
		goto d
	}
	aP = m.G22
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn960(m, V, aQ)
	a = m.M
	if aR == 0 {
		k = h
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
h:
	aN = m.G20
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != aN {
		goto x
	}
	if P <= g {
		i = e
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aO+g<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1073741824 {
		S = Q
		z = x
		goto p
	}
	A = x
q:
	ab = g + 1
	l = e
	ac = A
	ad = 0
	goto k
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if l2 == L {
		k = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		T = N
		h = r
		B = O
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = N
	w = aM
	e = r
	goto h
s:
	aC = m.G5
	if l2 == aC {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aD = m.G1
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+34698)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 117654
		aG = m.G27
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+11197, d)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G20
	if p == aJ {
		goto z
	}
	aK = m.G21
	if p != aK {
		goto A
	}
z:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		g = I
		w = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	g = I
	w = p
	e = f
	goto h
A:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if K == 0 {
		u = q
		goto j
	}
	T = -1
	h = q
	B = K
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
	A = z
	goto q
x:
	if P <= g {
		i = e
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		A = y
		goto q
	}
	S = R
	z = y
	goto p
u:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto B
	}
	aU = m.G11
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		k = l
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	aj = Fn945(m, C)
	a = m.M
	if aj == 0 {
		k = l
		goto b
	}
	c = aj
	goto l
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
C:
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
D:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ao = d + 8
	o = D
	j = E
	ap = 2
	goto w
}
func Fn1115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, d, b, aB, aC, aD, aE, aF, f, H, aG, aH, aI, p, aJ, aK int32
	var I, J, q, aL, K, r, L, N, O, aM, g, w, e, aN, P, aO int32
	var x, Q, y, R, S, z, A, T, h, B, U, V, aP, aQ, aR, i int32
	var W, X, Y, Z, aa, ab, l, ac, ad, s, ae, af, ag, aS, C, aT int32
	var n, ah, ai, aU, aV, aW, aj, c, aX, aY, D, E, ak, al, am, an int32
	var ao, o, j, ap, aZ, aq, ar, as, at, au, t, av, aw, k, u, ax int32
	var ay, F, a0, az, v, G int32
	_ = aI
	aA = m.G0
	d = aA - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = d + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn949(m, l0)
	a = m.M
	G = v
	goto i
a:
	F = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a0 == F {
		v = F
		goto c
	}
	az = m.G1
	Fn1081(m)
	a = m.M
	Fn938(m, az+33882, 111, az+789)
	a = m.M
	v = F
	goto c
j:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
b:
	if k == 0 {
		goto a
	}
	u = k
	goto j
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	if s == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	ag = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[21])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[22])))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, C, aT)
	a = m.M
	if n == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		c = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	c = n
l:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G43
	if aX == aY {
		goto v
	}
	ao = d + 12
	o = c
	j = 0
	ap = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	aq = Fn963(m, o, ao, ap)
	a = m.M
	if j == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if aq == 0 {
		k = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = aq
	goto i
d:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		v = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	v = aa
	goto c
o:
	U = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U != 0 {
		ab = T
		l = h
		ac = U
		ad = B
		goto k
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		i = h
		goto d
	}
	aP = m.G22
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn960(m, V, aQ)
	a = m.M
	if aR == 0 {
		k = h
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
h:
	aN = m.G20
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != aN {
		goto x
	}
	if P <= g {
		i = e
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aO+g<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1073741824 {
		S = Q
		z = x
		goto p
	}
	A = x
q:
	ab = g + 1
	l = e
	ac = A
	ad = 0
	goto k
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if l2 == L {
		k = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		T = N
		h = r
		B = O
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = N
	w = aM
	e = r
	goto h
s:
	aC = m.G5
	if l2 == aC {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aD = m.G1
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+34698)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 117654
		aG = m.G27
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+11197, d)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G20
	if p == aJ {
		goto z
	}
	aK = m.G21
	if p != aK {
		goto A
	}
z:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		g = I
		w = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	g = I
	w = p
	e = f
	goto h
A:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if K == 0 {
		u = q
		goto j
	}
	T = -1
	h = q
	B = K
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
	A = z
	goto q
x:
	if P <= g {
		i = e
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		A = y
		goto q
	}
	S = R
	z = y
	goto p
u:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto B
	}
	aU = m.G11
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		k = l
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	aj = Fn945(m, C)
	a = m.M
	if aj == 0 {
		k = l
		goto b
	}
	c = aj
	goto l
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
C:
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
D:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ao = d + 8
	o = D
	j = E
	ap = 2
	goto w
}
func Fn1119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, x, ac, j, y, q, z, r, A, ad, ae, s, B, t, C int32
	var k, af, ag, ah, ai, aj, D, u, v, E, ak, F, G, w, d, e int32
	var al, am, an, ao, H, g, c, I, ap, aq, l, J, K, L, N, O int32
	var P, Q, R, f, S, T, U, V, h, n, ar, as, at, o, W, X int32
	var p, Y, Z, aa, i int32
	var au int64
	_, _ = ah, at
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	au = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 72487
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+124823, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	aa = m.G1
	Fn938(m, aa+72467, 128, aa+789)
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
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 72487
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30796
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+124823, b+32)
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
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aq, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if l == 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		f = O
		goto k
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	f = Q
k:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if g == 0 {
		i = f
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		i = f
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		i = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = f
	goto d
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto u
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
v:
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if ak == 0 {
		h = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto v
	}
	w = F
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
w:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if al == 0 {
		h = d
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if am != 0 {
		goto x
	}
	h = d + 1
	goto a
n:
	ai = m.G1
	aj = Fn1071(m, l3, y, b+56, b+72, l2, j, ai+72487)
	a = m.M
	if aj < 0 {
		goto b
	}
	goto m
g:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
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
	ad = m.G1
	ae = Fn1071(m, l3, y, b+56, b+72, l2, j, ad+72487)
	a = m.M
	if ae < 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if an == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ao == 0 {
		goto r
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto w
	}
	goto e
t:
	R = m.G1
	Fn938(m, R+72467, 129, R+789)
	a = m.M
	f = 0
	goto k
}
func Fn1830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, c, t, am, d, u, e, v, f, w, g, x, h, y, i, z int32
	var A, n, B, an, C, D, j, ao, o, ap, aq, ar, E, as, F, G int32
	var H, I, b, J, K, L, N, O, P, at, p, au, av, Q, aw, q int32
	var R, S, l, T, U, V, W, X, Y, k, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, r int32
	var s int64
	_, _ = ao, ar
	al = m.G0
	c = al - 32
	m.G0 = c
	if l3 == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
		goto d
	}
	am = m.G1
	Fn1819(m, am+41174, l3)
	a = m.M
e:
	E = m.G1
	Fn1638(m, E+41122, 63, E+1586)
	a = m.M
	r = 0
b:
	m.G0 = c + 32
	return r
a:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		r = k
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		r = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = k
	goto b
k:
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	k = Y
	goto a
c:
	T = m.G1
	Fn1638(m, T+41122, 63, T+1586)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		k = 0
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	W = 0
	if V != 0 {
		k = W
		goto a
	}
	X = l
	Y = W
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = L + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 1
s:
	at = m.G2
	p = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27])))
	av = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	Q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29])))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30])))
	q = Fn1821(m, au, at+852, av, b, Q, Q, aw)
	a = m.M
	if q == 0 {
		l = b
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		k = q
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S == 0 {
		X = b
		Y = q
		goto k
	}
	k = q
	goto a
m:
	as = *(*int32)(unsafe.Add(a, uint32(n)+152))
	F = m.T0[as].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if F != 0 {
		b = F
		goto l
	}
	G = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		l = G
		goto c
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	l = I
	goto c
d:
	if l2 != 6 {
		goto t
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
u:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
v:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
w:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
x:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = y + 1
y:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
z:
	A = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[25])))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[26])))
	if B < 1 {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if an != 32 {
		goto m
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[26]))) = D
	j = *(*int32)(unsafe.Add(a, uint32(C+929412+D<<2)+996))
	s = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(j))) = s
	ao = m.Env.PyObject_Init(m, j, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	b = j
	goto l
t:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 6
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 41174
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o + 30796
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, o+124823, c)
	a = m.M
	goto e
}
func Fn2151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, al, c, am, an, v, ao, ap, aq, w, ar, p, as, h, x, y int32
	var at, au, av, z, b, A, aw, q, ax, i, B, C, ay, az, aA, D int32
	var d, aB, E, aC, F, aD, aE, f, G, H, aF, aG, r, s, I, J int32
	var K, L, g, j, N, O, k, P, Q, R, S, T, U, V, W, X int32
	var Y, t, Z, aa, n, ab, ac, ad, ae, aH, l, af, ag, o, ah, ai int32
	var e, aI, aj, aJ, ak int32
	u = 0
	al = m.G0
	c = al - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	am = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch am {
	case 0:
		goto r
	case 1:
		goto s
	default:
		ak = u
	}
t:
	m.G0 = c + 16
	return ak
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = aJ
	goto t
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2042(m, l0)
	a = m.M
	goto g
a:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aI == 0 {
		goto b
	}
	aj = m.G1
	Fn2148(m)
	a = m.M
	Fn2025(m, aj+36726, e, aj+2220)
	a = m.M
	goto b
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	o = 111
	if l == 0 {
		e = o
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		e = o
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		e = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = o
	goto a
j:
	l = 0
	goto h
c:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		goto b
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = ae + 1
	goto b
d:
	e = 111
	goto a
s:
	if l2 != 0 {
		goto c
	}
	goto d
r:
	an = m.G5
	if l2 == an {
		goto u
	}
	v = 102
	if l2 == 0 {
		e = v
		goto a
	}
	ao = m.G1
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+79133)
	a = m.M
	e = v
	goto a
u:
	w = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[31])))
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[32])))
	as = *(*int32)(unsafe.Add(a, uint32(p)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ar, p, as)
	a = m.M
	if h == 0 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		b = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
	b = h
k:
	A = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[31])))
	q = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[33])))
	ax = *(*int32)(unsafe.Add(a, uint32(q)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aw, q, ax)
	a = m.M
	if i == 0 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	d = i
l:
	aB = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[34])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if F == 0 {
		goto x
	}
	aD = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, E)
	a = m.M
	f = aD
y:
	if f == 0 {
		l = d
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto m
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aG = m.G43
	if aF == aG {
		goto z
	}
	g = 0
	j = b
	N = c + 8
	O = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	k = Fn2028(m, j, N, O)
	a = m.M
	if g == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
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
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	V = 111
	if k == 0 {
		e = V
		goto a
	}
	W = Fn2147(m, l0, k, c+12)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if W == 1 {
		goto B
	}
	if W != 0 {
		e = V
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
v:
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == 0 {
		goto C
	}
	at = m.G11
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, y, au)
	a = m.M
	if av == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	z = Fn2032(m, p)
	a = m.M
	if z == 0 {
		goto d
	}
	b = z
	goto k
w:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto D
	}
	ay = m.G11
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, C, az)
	a = m.M
	if aA == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	D = Fn2032(m, q)
	a = m.M
	if D == 0 {
		goto j
	}
	d = D
	goto l
x:
	aE = m.Env.PyObject_GetAttr(m, d, E)
	a = m.M
	f = aE
	goto y
z:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
E:
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
F:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto q
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	g = s
	j = r
	N = c + 4
	O = 2
	goto A
B:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
}
func Fn2278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ae, b, af, v, w, z, ag, ah, f, l, ai, aj, ak, n, A int32
	var i, B, o, C, al, D, E, g, am, p, an, ao, ap, F, G, aq int32
	var H, I, J, K, L, d, N, q, r, h, s, ar, c, as, O, t int32
	var P, Q, j, R, S, T, U, V, W, X, Y, Z, aa, e, u, ab int32
	var ac, k int32
	var at, x, ad int64
	_, _, _ = ak, am, ap
	y = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	af = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	if l3 == y {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 24628
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125401
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, p+124823, b)
	a = m.M
a:
	L = m.G1
	Fn2190(m, L+24604, 83, L+1291)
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
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		k = e
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = e
	goto c
i:
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	e = aa
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	if r == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	if s == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		e = c
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		e = c
		goto b
	}
	Z = d
	aa = c
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto d
e:
	R = m.G1
	Fn2190(m, R+24604, 83, R+1291)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		e = 0
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	U = 0
	if T != 0 {
		e = U
		goto b
	}
	Z = j
	aa = U
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
q:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[38])))
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[39])))
	s = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[40])))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[41])))
	c = m.Env.X_PyObject_GC_New(m, ar)
	a = m.M
	if c == 0 {
		j = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	as = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as + 1165
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
r:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(t)
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	if h == t {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
	goto d
m:
	aq = *(*int32)(unsafe.Add(a, uint32(o)+152))
	H = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if H != 0 {
		d = H
		goto l
	}
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		j = I
		goto e
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	j = K
	goto e
t:
	if f == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	B = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[36])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[37])))
	if C < 1 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if al != 28 {
		goto m
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[37]))) = E
	g = *(*int32)(unsafe.Add(a, uint32(D+933140+E<<2)+640))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	x = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(g))) = x
	am = m.Env.PyObject_Init(m, g, o)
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
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	i = n
	goto f
h:
	ag = m.G1
	ah = Fn2267(m, l3, l1+l2<<2, b+64, b+76, l2, v, ag+24628)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 24628
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+124823, b+32)
	a = m.M
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto h
}
func Fn2883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, y, aa, l, z, r, A, s, B, ab, ac, t, C, u, D int32
	var n, ad, ae, af, ag, ah, E, v, w, F, ai, G, H, x, f, g int32
	var aj, ak, al, am, I, an, J, d, h, ao, K, ap, aq, c, ar, as int32
	var at, L, au, av, i, N, O, P, e, Q, R, S, T, j, o, aw int32
	var ax, ay, p, U, V, q, W, X, Y, k int32
	var az int64
	_, _ = af, ay
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	z = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 106283
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, n+124823, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	Y = m.G1
	Fn2382(m, Y+106253, 96, Y+2328)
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
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 106283
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30796
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+124823, b+32)
	a = m.M
	goto b
q:
	j = f + 2
	goto a
r:
	j = f + 3
	goto a
e:
	an = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[44])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if K == 0 {
		goto s
	}
	ap = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = ap
t:
	if c == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+87)))
	if as&16 == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if L == 0 {
		goto k
	}
	au = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = au
u:
	if i == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		e = i
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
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
	if d == 0 {
		k = e
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		k = e
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
m:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto v
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
w:
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	if ai == 0 {
		j = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto w
	}
	x = G
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = x
	g = b + 72 + x<<2
x:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if aj == 0 {
		j = f
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ak != 0 {
		goto y
	}
	j = f + 1
	goto a
n:
	ag = m.G1
	ah = Fn2878(m, l3, z, b+56, b+72, l2, l, ag+106283)
	a = m.M
	if ah < 0 {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ab = m.G1
	ac = Fn2878(m, l3, z, b+56, b+72, l2, l, ab+106283)
	a = m.M
	if ac < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	al = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if al == 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if am == 0 {
		goto r
	}
	I = f + 4
	if I != 2 {
		f = I
		g = g + 16
		goto x
	}
	goto e
s:
	aq = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = aq
	goto t
j:
	Fn2287(m, c)
	a = m.M
	P = m.G1
	Fn2382(m, P+106253, 97, P+2328)
	a = m.M
	e = 0
	goto g
k:
	av = m.Env.PyObject_GetAttr(m, c, d)
	a = m.M
	i = av
	goto u
}
func Fn2987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, x, aj, s, t, y, ak, al, z, am, A, an, B, u, ao int32
	var j, ap, aq, ar, k, C, D, v, E, as, F, at, G, f, H, l int32
	var w, I, au, J, K, e, av, n, aw, ax, ay, o, L, N, O, az int32
	var P, Q, R, S, c, T, U, aA, g, aB, aC, aD, aE, aF, p, V int32
	var W, h, X, Y, Z, aa, ab, ac, d, q, ad, ae, r, af, ag, i int32
	var aG, ah int64
	_, _, _ = ar, av, ay
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aG = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	if l3 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 85418
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124823, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	O = m.G1
	Fn2382(m, O+85393, 575, O+2328)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = d
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		i = d
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = d
	goto c
k:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = ab
	goto a
g:
	X = m.G1
	Fn2382(m, X+85393, 575, X+2328)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		d = 0
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	aa = 0
	if Z != 0 {
		d = aa
		goto a
	}
	ab = aa
	ac = h
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = U + 1
q:
	aA = m.G2
	g = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	p = Fn2895(m, aB, aA+1404, aC, c, aD, aE, aF)
	a = m.M
	if p == 0 {
		h = c
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		d = p
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W == 0 {
		ab = p
		ac = c
		goto k
	}
	d = p
	goto a
m:
	az = *(*int32)(unsafe.Add(a, uint32(l)+152))
	P = m.T0[az].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if P != 0 {
		c = P
		goto l
	}
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		h = Q
		goto g
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	h = S
	goto g
h:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[47])))
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[48])))
	if I < 1 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if au != 20 {
		goto m
	}
	J = m.G1
	K = I + -1
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[48]))) = K
	e = *(*int32)(unsafe.Add(a, uint32(J+933860+K<<2)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(e))) = ah
	av = m.Env.PyObject_Init(m, e, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto l
i:
	if l2 != 1 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	as = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < F {
		goto s
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = F + 1
s:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	f = G
	goto h
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
j:
	ak = m.G1
	al = Fn2878(m, l3, l1+l2<<2, b+56, b+72, l2, s, ak+85418)
	a = m.M
	if al < 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z != 0 {
		u = z
		goto t
	}
	am = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < A {
		goto u
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = A + 1
u:
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	u = B
t:
	if l2 != 0 {
		f = u
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao != 0 {
		f = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 85418
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125401
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+124823, b+32)
	a = m.M
	goto d
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	goto j
}
func Fn2989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, x, aj, s, t, y, ak, al, z, am, A, an, B, u, ao int32
	var j, ap, aq, ar, k, C, D, v, E, as, F, at, G, e, H, l int32
	var w, I, au, J, K, f, av, n, aw, ax, ay, o, L, N, O, az int32
	var P, Q, R, S, c, T, U, aA, g, aB, aC, aD, aE, aF, p, V int32
	var W, h, X, Y, Z, aa, ab, ac, d, q, ad, ae, r, af, ag, i int32
	var aG, ah int64
	_, _, _ = ar, av, ay
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aG = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	if l3 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 20921
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124823, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	O = m.G1
	Fn2382(m, O+20896, 582, O+2328)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = d
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		i = d
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = d
	goto c
k:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = ab
	goto a
g:
	X = m.G1
	Fn2382(m, X+20896, 582, X+2328)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		d = 0
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	aa = 0
	if Z != 0 {
		d = aa
		goto a
	}
	ab = aa
	ac = h
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
q:
	aA = m.G2
	g = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	p = Fn2895(m, aB, aA+1405, aC, c, aD, aE, aF)
	a = m.M
	if p == 0 {
		h = c
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		d = p
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W == 0 {
		ab = p
		ac = c
		goto k
	}
	d = p
	goto a
m:
	az = *(*int32)(unsafe.Add(a, uint32(l)+152))
	P = m.T0[az].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if P != 0 {
		c = P
		goto l
	}
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		h = Q
		goto g
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	h = S
	goto g
h:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[57])))
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[58])))
	if I < 1 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if au != 16 {
		goto m
	}
	J = m.G1
	K = I + -1
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[58]))) = K
	f = *(*int32)(unsafe.Add(a, uint32(J+933860+K<<2)+uint32(_consts[62])))
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
	av = m.Env.PyObject_Init(m, f, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
	goto l
i:
	if l2 != 1 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	as = m.G31
	F = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < F {
		goto s
	}
	at = m.G31
	*(*int32)(unsafe.Add(a, uint32(at))) = F + 1
s:
	G = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	e = G
	goto h
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
j:
	ak = m.G1
	al = Fn2878(m, l3, l1+l2<<2, b+56, b+72, l2, s, ak+20921)
	a = m.M
	if al < 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z != 0 {
		u = z
		goto t
	}
	am = m.G31
	A = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < A {
		goto u
	}
	an = m.G31
	*(*int32)(unsafe.Add(a, uint32(an))) = A + 1
u:
	B = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	u = B
t:
	if l2 != 0 {
		e = u
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao != 0 {
		e = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 20921
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125401
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+124823, b+32)
	a = m.M
	goto d
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	goto j
}
func Fn2998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, x, aj, s, t, y, ak, al, z, am, A, an, B, u, ao int32
	var j, ap, aq, ar, k, C, D, v, E, as, F, at, G, e, H, l int32
	var w, I, au, J, K, f, av, n, aw, ax, ay, o, L, N, O, az int32
	var P, Q, R, S, c, T, U, aA, g, aB, aC, aD, aE, aF, p, V int32
	var W, h, X, Y, Z, aa, ab, ac, d, q, ad, ae, r, af, ag, i int32
	var aG, ah int64
	_, _, _ = ar, av, ay
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aG = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	if l3 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 42941
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124823, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	O = m.G1
	Fn2382(m, O+42916, 640, O+2328)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = d
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		i = d
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = d
	goto c
k:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = ab
	goto a
g:
	X = m.G1
	Fn2382(m, X+42916, 640, X+2328)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		d = 0
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	aa = 0
	if Z != 0 {
		d = aa
		goto a
	}
	ab = aa
	ac = h
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
q:
	aA = m.G2
	g = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	p = Fn2895(m, aB, aA+1408, aC, c, aD, aE, aF)
	a = m.M
	if p == 0 {
		h = c
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		d = p
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W == 0 {
		ab = p
		ac = c
		goto k
	}
	d = p
	goto a
m:
	az = *(*int32)(unsafe.Add(a, uint32(l)+152))
	P = m.T0[az].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if P != 0 {
		c = P
		goto l
	}
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		h = Q
		goto g
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	h = S
	goto g
h:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[63])))
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[64])))
	if I < 1 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if au != 16 {
		goto m
	}
	J = m.G1
	K = I + -1
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[64]))) = K
	f = *(*int32)(unsafe.Add(a, uint32(J+933860+K<<2)+uint32(_consts[68])))
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
	av = m.Env.PyObject_Init(m, f, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
	goto l
i:
	if l2 != 1 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	as = m.G31
	F = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < F {
		goto s
	}
	at = m.G31
	*(*int32)(unsafe.Add(a, uint32(at))) = F + 1
s:
	G = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	e = G
	goto h
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
j:
	ak = m.G1
	al = Fn2878(m, l3, l1+l2<<2, b+56, b+72, l2, s, ak+42941)
	a = m.M
	if al < 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z != 0 {
		u = z
		goto t
	}
	am = m.G31
	A = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < A {
		goto u
	}
	an = m.G31
	*(*int32)(unsafe.Add(a, uint32(an))) = A + 1
u:
	B = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	u = B
t:
	if l2 != 0 {
		e = u
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao != 0 {
		e = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 42941
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125401
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+124823, b+32)
	a = m.M
	goto d
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	goto j
}
func Fn3004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, x, aj, s, t, y, ak, al, z, am, A, an, B, u, ao int32
	var j, ap, aq, ar, k, C, D, v, E, as, F, at, G, f, H, l int32
	var w, I, au, J, K, e, av, n, aw, ax, ay, o, L, N, O, az int32
	var P, Q, R, S, c, T, U, aA, g, aB, aC, aD, aE, aF, p, V int32
	var W, h, X, Y, Z, aa, ab, ac, d, q, ad, ae, r, af, ag, i int32
	var aG, ah int64
	_, _, _ = ar, av, ay
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aG = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	if l3 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 79757
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124823, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	O = m.G1
	Fn2382(m, O+79732, 662, O+2328)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = d
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		i = d
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = d
	goto c
k:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = ab
	goto a
g:
	X = m.G1
	Fn2382(m, X+79732, 662, X+2328)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		d = 0
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	aa = 0
	if Z != 0 {
		d = aa
		goto a
	}
	ab = aa
	ac = h
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = U + 1
q:
	aA = m.G2
	g = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	p = Fn2895(m, aB, aA+1411, aC, c, aD, aE, aF)
	a = m.M
	if p == 0 {
		h = c
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		d = p
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W == 0 {
		ab = p
		ac = c
		goto k
	}
	d = p
	goto a
m:
	az = *(*int32)(unsafe.Add(a, uint32(l)+152))
	P = m.T0[az].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if P != 0 {
		c = P
		goto l
	}
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		h = Q
		goto g
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	h = S
	goto g
h:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[69])))
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[70])))
	if I < 1 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if au != 20 {
		goto m
	}
	J = m.G1
	K = I + -1
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[70]))) = K
	e = *(*int32)(unsafe.Add(a, uint32(J+933860+K<<2)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(e))) = ah
	av = m.Env.PyObject_Init(m, e, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto l
i:
	if l2 != 1 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	as = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < F {
		goto s
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = F + 1
s:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	f = G
	goto h
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
j:
	ak = m.G1
	al = Fn2878(m, l3, l1+l2<<2, b+56, b+72, l2, s, ak+79757)
	a = m.M
	if al < 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z != 0 {
		u = z
		goto t
	}
	am = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < A {
		goto u
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = A + 1
u:
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	u = B
t:
	if l2 != 0 {
		f = u
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao != 0 {
		f = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 79757
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125401
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+124823, b+32)
	a = m.M
	goto d
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	goto j
}
func Fn3011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, x, aj, s, t, y, ak, al, z, am, A, an, B, u, ao int32
	var j, ap, aq, ar, k, C, D, v, E, as, F, at, G, e, H, l int32
	var w, I, au, J, K, f, av, n, aw, ax, ay, o, L, N, O, az int32
	var P, Q, R, S, c, T, U, aA, g, aB, aC, aD, aE, aF, p, V int32
	var W, h, X, Y, Z, aa, ab, ac, d, q, ad, ae, r, af, ag, i int32
	var aG, ah int64
	_, _, _ = ar, av, ay
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aG = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	if l3 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 36167
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124823, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	O = m.G1
	Fn2382(m, O+36142, 682, O+2328)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = d
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		i = d
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = d
	goto c
k:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = ab
	goto a
g:
	X = m.G1
	Fn2382(m, X+36142, 682, X+2328)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		d = 0
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	aa = 0
	if Z != 0 {
		d = aa
		goto a
	}
	ab = aa
	ac = h
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
q:
	aA = m.G2
	g = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	p = Fn2895(m, aB, aA+1414, aC, c, aD, aE, aF)
	a = m.M
	if p == 0 {
		h = c
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		d = p
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W == 0 {
		ab = p
		ac = c
		goto k
	}
	d = p
	goto a
m:
	az = *(*int32)(unsafe.Add(a, uint32(l)+152))
	P = m.T0[az].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if P != 0 {
		c = P
		goto l
	}
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		h = Q
		goto g
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	h = S
	goto g
h:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[75])))
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[76])))
	if I < 1 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if au != 16 {
		goto m
	}
	J = m.G1
	K = I + -1
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[76]))) = K
	f = *(*int32)(unsafe.Add(a, uint32(J+933860+K<<2)+uint32(_consts[80])))
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
	av = m.Env.PyObject_Init(m, f, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
	goto l
i:
	if l2 != 1 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	as = m.G31
	F = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < F {
		goto s
	}
	at = m.G31
	*(*int32)(unsafe.Add(a, uint32(at))) = F + 1
s:
	G = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	e = G
	goto h
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
j:
	ak = m.G1
	al = Fn2878(m, l3, l1+l2<<2, b+56, b+72, l2, s, ak+36167)
	a = m.M
	if al < 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z != 0 {
		u = z
		goto t
	}
	am = m.G31
	A = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < A {
		goto u
	}
	an = m.G31
	*(*int32)(unsafe.Add(a, uint32(an))) = A + 1
u:
	B = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	u = B
t:
	if l2 != 0 {
		e = u
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao != 0 {
		e = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 36167
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125401
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+124823, b+32)
	a = m.M
	goto d
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	goto j
}
func Fn3017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, x, aj, s, t, y, ak, al, z, am, A, an, B, u, ao int32
	var j, ap, aq, ar, k, C, D, v, E, as, F, at, G, e, H, l int32
	var w, I, au, J, K, f, av, n, aw, ax, ay, o, L, N, O, az int32
	var P, Q, R, S, c, T, U, aA, g, aB, aC, aD, aE, aF, p, V int32
	var W, h, X, Y, Z, aa, ab, ac, d, q, ad, ae, r, af, ag, i int32
	var aG, ah int64
	_, _, _ = ar, av, ay
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aG = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	if l3 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 81326
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124823, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	O = m.G1
	Fn2382(m, O+81301, 703, O+2328)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = d
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		i = d
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = d
	goto c
k:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = ab
	goto a
g:
	X = m.G1
	Fn2382(m, X+81301, 703, X+2328)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		d = 0
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	aa = 0
	if Z != 0 {
		d = aa
		goto a
	}
	ab = aa
	ac = h
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
q:
	aA = m.G2
	g = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	p = Fn2895(m, aB, aA+1417, aC, c, aD, aE, aF)
	a = m.M
	if p == 0 {
		h = c
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		d = p
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W == 0 {
		ab = p
		ac = c
		goto k
	}
	d = p
	goto a
m:
	az = *(*int32)(unsafe.Add(a, uint32(l)+152))
	P = m.T0[az].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if P != 0 {
		c = P
		goto l
	}
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		h = Q
		goto g
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	h = S
	goto g
h:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[81])))
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[82])))
	if I < 1 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if au != 16 {
		goto m
	}
	J = m.G1
	K = I + -1
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[82]))) = K
	f = *(*int32)(unsafe.Add(a, uint32(J+933860+K<<2)+uint32(_consts[86])))
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
	av = m.Env.PyObject_Init(m, f, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
	goto l
i:
	if l2 != 1 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	as = m.G31
	F = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < F {
		goto s
	}
	at = m.G31
	*(*int32)(unsafe.Add(a, uint32(at))) = F + 1
s:
	G = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	e = G
	goto h
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
j:
	ak = m.G1
	al = Fn2878(m, l3, l1+l2<<2, b+56, b+72, l2, s, ak+81326)
	a = m.M
	if al < 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z != 0 {
		u = z
		goto t
	}
	am = m.G31
	A = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < A {
		goto u
	}
	an = m.G31
	*(*int32)(unsafe.Add(a, uint32(an))) = A + 1
u:
	B = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	u = B
t:
	if l2 != 0 {
		e = u
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao != 0 {
		e = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 81326
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125401
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+124823, b+32)
	a = m.M
	goto d
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	goto j
}
func Fn3045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, x, aj, s, t, y, ak, al, z, am, A, an, B, u, ao int32
	var j, ap, aq, ar, k, C, D, v, E, as, F, at, G, e, H, l int32
	var w, I, au, J, K, f, av, n, aw, ax, ay, o, L, N, O, az int32
	var P, Q, R, S, c, T, U, aA, g, aB, aC, aD, aE, aF, p, V int32
	var W, h, X, Y, Z, aa, ab, ac, d, q, ad, ae, r, af, ag, i int32
	var aG, ah int64
	_, _, _ = ar, av, ay
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aG = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	if l3 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 38906
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124823, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	O = m.G1
	Fn2382(m, O+38881, 814, O+2328)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = d
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		i = d
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = d
	goto c
k:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = ab
	goto a
g:
	X = m.G1
	Fn2382(m, X+38881, 814, X+2328)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		d = 0
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	aa = 0
	if Z != 0 {
		d = aa
		goto a
	}
	ab = aa
	ac = h
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
q:
	aA = m.G2
	g = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	p = Fn2895(m, aB, aA+1430, aC, c, aD, aE, aF)
	a = m.M
	if p == 0 {
		h = c
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		d = p
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W == 0 {
		ab = p
		ac = c
		goto k
	}
	d = p
	goto a
m:
	az = *(*int32)(unsafe.Add(a, uint32(l)+152))
	P = m.T0[az].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if P != 0 {
		c = P
		goto l
	}
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		h = Q
		goto g
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	h = S
	goto g
h:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[87])))
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[88])))
	if I < 1 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if au != 16 {
		goto m
	}
	J = m.G1
	K = I + -1
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[88]))) = K
	f = *(*int32)(unsafe.Add(a, uint32(J+933860+K<<2)+uint32(_consts[92])))
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
	av = m.Env.PyObject_Init(m, f, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
	goto l
i:
	if l2 != 1 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	as = m.G31
	F = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < F {
		goto s
	}
	at = m.G31
	*(*int32)(unsafe.Add(a, uint32(at))) = F + 1
s:
	G = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	e = G
	goto h
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
j:
	ak = m.G1
	al = Fn2878(m, l3, l1+l2<<2, b+56, b+72, l2, s, ak+38906)
	a = m.M
	if al < 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z != 0 {
		u = z
		goto t
	}
	am = m.G31
	A = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < A {
		goto u
	}
	an = m.G31
	*(*int32)(unsafe.Add(a, uint32(an))) = A + 1
u:
	B = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	u = B
t:
	if l2 != 0 {
		e = u
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao != 0 {
		e = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 38906
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125401
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+124823, b+32)
	a = m.M
	goto d
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	goto j
}
func Fn3072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, x, aj, s, t, y, ak, al, z, am, A, an, B, u, ao int32
	var j, ap, aq, ar, k, C, D, v, E, as, F, at, G, f, H, l int32
	var w, I, au, J, K, e, av, n, aw, ax, ay, o, L, N, O, az int32
	var P, Q, R, S, c, T, U, aA, g, aB, aC, aD, aE, aF, p, V int32
	var W, h, X, Y, Z, aa, ab, ac, d, q, ad, ae, r, af, ag, i int32
	var aG, ah int64
	_, _, _ = ar, av, ay
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aG = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	if l3 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 20084
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124823, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	O = m.G1
	Fn2382(m, O+20059, 946, O+2328)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = d
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		i = d
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = d
	goto c
k:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = ab
	goto a
g:
	X = m.G1
	Fn2382(m, X+20059, 946, X+2328)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		d = 0
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	aa = 0
	if Z != 0 {
		d = aa
		goto a
	}
	ab = aa
	ac = h
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = U + 1
q:
	aA = m.G2
	g = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	p = Fn2895(m, aB, aA+1441, aC, c, aD, aE, aF)
	a = m.M
	if p == 0 {
		h = c
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		d = p
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W == 0 {
		ab = p
		ac = c
		goto k
	}
	d = p
	goto a
m:
	az = *(*int32)(unsafe.Add(a, uint32(l)+152))
	P = m.T0[az].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if P != 0 {
		c = P
		goto l
	}
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		h = Q
		goto g
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	h = S
	goto g
h:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[93])))
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[94])))
	if I < 1 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if au != 20 {
		goto m
	}
	J = m.G1
	K = I + -1
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[94]))) = K
	e = *(*int32)(unsafe.Add(a, uint32(J+933860+K<<2)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(e))) = ah
	av = m.Env.PyObject_Init(m, e, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto l
i:
	if l2 != 1 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	as = m.G31
	F = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < F {
		goto s
	}
	at = m.G31
	*(*int32)(unsafe.Add(a, uint32(at))) = F + 1
s:
	G = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	f = G
	goto h
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
j:
	ak = m.G1
	al = Fn2878(m, l3, l1+l2<<2, b+56, b+72, l2, s, ak+20084)
	a = m.M
	if al < 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z != 0 {
		u = z
		goto t
	}
	am = m.G31
	A = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < A {
		goto u
	}
	an = m.G31
	*(*int32)(unsafe.Add(a, uint32(an))) = A + 1
u:
	B = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	u = B
t:
	if l2 != 0 {
		f = u
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao != 0 {
		f = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 20084
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125401
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+124823, b+32)
	a = m.M
	goto d
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	goto j
}
func Fn3091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, ak, b, x, y, e, al, s, t, z, A, B, am, an, f, C int32
	var D, E, F, G, H, I, J, n, K, c, d, o, ao, ap, aq, L int32
	var N, ar, O, as, P, at, au, h, av, aw, ax, Q, R, u, ay, S int32
	var v, az, aA, T, aB, aC, aD, aE, U, p, V, W, g, X, Y, Z int32
	var aa, ab, w, ac, i, j, ad, ae, k, af, ag, q, aF, aG, aH, ah int32
	var ai, aj, l int32
	var aI int64
	_, _ = aq, aH
	r = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	x = 1
	if x < l2 {
		goto n
	}
	y = x
o:
	e = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if e == 0 {
		l = r
		goto c
	}
	al = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto h
	}
	if l2 == 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
p:
	A = 1
	if l2 < A {
		goto r
	}
	B = A
s:
	am = m.G1
	an = Fn2878(m, l3, l1+l2<<2, b+64, b+76, B, s, am+21398)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an < 0 {
		goto t
	}
	if 0 < l2 {
		c = f
		goto e
	}
	C = (1 - l2) & 7
	if C == 0 {
		H = l2
		goto u
	}
	D = l2
	E = C
v:
	if f == 0 {
		goto i
	}
	F = D + 1
	G = E + -1
	if G != 0 {
		D = F
		E = G
		goto v
	}
	H = F
u:
	if uint32(l2+6) < 7 {
		c = f
		goto e
	}
	I = H + -1
w:
	if f == 0 {
		goto i
	}
	J = I + 8
	if J != 0 {
		I = J
		goto w
	}
	c = f
e:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto x
	}
d:
	ab = m.G1
	Fn2382(m, ab+21373, 1023, ab+2328)
	a = m.M
	w = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == w {
		k = w
		goto f
	}
	i = ac
	j = w
g:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		k = j
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		k = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
f:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		l = k
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = k
c:
	m.G0 = b + 80
	return l
n:
	y = l2
	goto o
a:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aj = m.G1
	Fn2382(m, aj+21373, 1022, aj+2328)
	a = m.M
	l = r
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 21398
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 125401
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+124823, b+32)
	a = m.M
	goto a
x:
	ar = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[100])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if P == 0 {
		goto y
	}
	at = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	h = at
z:
	if h != 0 {
		goto A
	}
	g = 0
b:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if g == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
t:
	if f == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 21398
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, o+124823, b)
	a = m.M
	goto a
h:
	if l2 < 1 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	c = n
	goto e
r:
	B = l2
	goto s
y:
	au = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	h = au
	goto z
A:
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[101])))
	ax = m.Env.PyDict_SetItem(m, d, aw, h)
	a = m.M
	if ax < 0 {
		g = h
		goto b
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(u)+4))
	S = *(*int32)(unsafe.Add(a, uint32(ay)+64))
	if S == 0 {
		goto D
	}
	v = 0
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
	a = m.M
	if aA != 0 {
		g = v
		goto b
	}
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, u, e, d)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if T != 0 {
		p = T
		goto m
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		g = v
		goto b
	}
	aC = m.G1
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	g = v
	goto b
m:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		i = c
		j = p
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		i = c
		j = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = c
	j = p
	goto g
D:
	U = m.Env.PyObject_Call(m, u, e, d)
	a = m.M
	if U != 0 {
		p = U
		goto m
	}
	g = 0
	goto b
}
func Fn4345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, w, ae, j, x, p, y, q, z, af, ag, r, A, s, B int32
	var k, ah, ai, aj, ak, al, C, t, u, D, am, E, F, v, d, e int32
	var an, ao, ap, aq, G, ar, H, f, c, as, I, at, au, av, aw, J int32
	var K, ax, L, ay, N, az, aA, O, P, Q, R, S, T, g, U, V int32
	var W, X, h, l, aB, aC, aD, n, Y, Z, o, aa, ab, ac, i int32
	var aE int64
	_, _ = aj, aD
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aE = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+124823, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	ac = m.G1
	Fn4009(m, ac+101495, 660, ac+2358)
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
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, l+124823, b+32)
	a = m.M
	goto b
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
e:
	ar = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[104])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(as)+76))
	if I == 0 {
		goto q
	}
	at = m.G5
	au = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, c, H, at)
	a = m.M
	J = au
r:
	K = 0
	if K <= J {
		goto s
	}
	S = 661
t:
	T = m.G1
	Fn4009(m, T+101495, S, T+2358)
	a = m.M
	g = K
i:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 0 {
		i = g
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		i = g
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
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
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if am == 0 {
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
l:
	ak = m.G1
	al = Fn4222(m, l3, x, b+56, b+72, l2, j, ak+104311)
	a = m.M
	if al < 0 {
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
	af = m.G1
	ag = Fn4222(m, l3, x, b+56, b+72, l2, j, af+104311)
	a = m.M
	if ag < 0 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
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
	av = m.G5
	aw = m.Env.PyObject_SetAttr(m, c, H, av)
	a = m.M
	J = aw
	goto r
s:
	ax = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[105])))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ay)+76))
	if N == 0 {
		goto C
	}
	az = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, c, L, f)
	a = m.M
	O = az
D:
	if 0 <= O {
		goto E
	}
	S = 662
	goto t
C:
	aA = m.Env.PyObject_SetAttr(m, c, L, f)
	a = m.M
	O = aA
	goto D
E:
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		g = P
		goto i
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	g = R
	goto i
}
func Fn4574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, ai, b, w, aj, ak, x, al, am, an, ao, y, o, ap, z, aq int32
	var ar, d, i, A, B, as, at, e, C, p, D, E, F, G, H, au int32
	var av, c, I, q, J, K, L, aw, N, ax, O, ay, P, Q, j, az int32
	var R, h, aA, aB, S, aC, aD, T, k, l, U, V, r, aE, W, X int32
	var f, Y, Z, s, aa, ab, aF, ac, t, aG, ad, aH, n, ae, af, aI int32
	var u, g, aJ, ag, aK, ah int32
	v = 0
	ai = m.G0
	b = ai - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aj {
	case 0:
		goto p
	case 1:
		goto q
	default:
		ah = v
	}
r:
	m.G0 = b + 16
	return ah
g:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = aK
	goto r
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4408(m, l0)
	a = m.M
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	goto c
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aJ == 0 {
		goto c
	}
	ag = m.G1
	Fn4543(m)
	a = m.M
	Fn4395(m, ag+104490, g, ag+1687)
	a = m.M
	goto c
h:
	if u != 0 {
		goto s
	}
	g = 458
	goto a
t:
	aI = m.Env.PyObject_GetAttr(m, t, ac)
	a = m.M
	u = aI
	goto h
u:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
i:
	aF = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[108])))
	t = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if ad == 0 {
		goto t
	}
	aH = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, t, ac)
	a = m.M
	u = aH
	goto h
b:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 1 {
		goto u
	}
	if f != 0 {
		g = i
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto i
l:
	aE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+40))
	if W == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if X == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = X
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	f = 1
	goto b
q:
	if l2 != 0 {
		goto i
	}
	g = 457
	goto a
p:
	ak = m.G5
	if l2 == ak {
		goto v
	}
	x = 456
	if l2 == 0 {
		g = x
		goto a
	}
	al = m.G1
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	m.Env.PyErr_SetString(m, an, al+34698)
	a = m.M
	g = x
	goto a
v:
	ao = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[106])))
	o = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if z == 0 {
		goto w
	}
	aq = m.T0[z].(func(*base.Module, int32, int32) int32)(m, o, y)
	a = m.M
	d = aq
x:
	i = 457
	if d == 0 {
		g = i
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
y:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	e = m.Env.PyObject_VectorcallMethod(m, at, b+4, int32(-2147483647), B)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto e
	}
	p = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		E = p
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto e
	}
	E = D
z:
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if e == 0 {
		g = i
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
A:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	c = m.Env.PyObject_VectorcallMethod(m, av, b+4, int32(-2147483647), H)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto f
	}
	q = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		K = q
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto f
	}
	K = J
B:
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if c == 0 {
		g = i
		goto a
	}
	aw = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[110])))
	if N != ax {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
D:
	ay = m.G5
	P = Fn4413(m, c, ay, b+12)
	a = m.M
	if P != 1 {
		k = c
		l = P
		goto n
	}
	r = c
	goto l
w:
	ar = m.Env.PyObject_GetAttr(m, o, y)
	a = m.M
	d = ar
	goto x
n:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		f = l
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		f = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = l
	goto b
C:
	Q = *(*int32)(unsafe.Add(a, uint32(N)+108))
	if Q == 0 {
		goto E
	}
	j = m.T0[Q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if j != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = -1
	goto b
o:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+112))
	S = m.T0[aB].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	if S != 0 {
		r = h
		goto l
	}
	aC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aD = Fn4428(m, aC, b+12)
	a = m.M
	if aD != 0 {
		goto G
	}
	T = 0
H:
	k = h
	l = T
	goto n
E:
	R = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if R != 0 {
		h = R
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = -1
	goto b
F:
	az = m.Env.PyIter_Check(m, j)
	a = m.M
	if az != 0 {
		h = j
		goto o
	}
	Fn4575(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = -1
	goto b
G:
	T = -1
	goto H
}
func Fn6266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ae, b, af, w, x, z, ag, ah, f, l, ai, aj, ak, n, A int32
	var g, B, o, C, al, D, E, h, am, p, an, ao, ap, F, G, aq int32
	var H, I, J, K, L, d, N, i, q, r, s, t, ar, c, as, O int32
	var u, P, Q, R, S, T, U, j, V, W, X, Y, Z, aa, e, v int32
	var ab, ac, k int32
	var at, ad int64
	_, _, _ = ak, am, ap
	y = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	af = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	if l3 == y {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 14515
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125401
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, p+124823, b)
	a = m.M
a:
	L = m.G1
	Fn6181(m, L+14219, 16, L+1894)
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
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ab {
		k = e
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ac
	if ac != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = e
	goto c
h:
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	e = aa
	goto b
d:
	V = m.G1
	Fn6181(m, V+14219, 16, V+1894)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		e = 0
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	Y = 0
	if X != 0 {
		e = Y
		goto b
	}
	Z = j
	aa = Y
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
q:
	i = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	c = m.Env.X_PyObject_GC_New(m, ar)
	a = m.M
	if c == 0 {
		j = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	as = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as + 3899
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
r:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	if r == u {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < P {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	if s == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	if q == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = R + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	if t == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = S + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		e = c
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U == 0 {
		Z = d
		aa = c
		goto h
	}
	e = c
	goto b
n:
	aq = *(*int32)(unsafe.Add(a, uint32(o)+152))
	H = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if H != 0 {
		d = H
		goto i
	}
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		j = I
		goto d
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	j = K
	goto d
s:
	if f == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	B = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[112])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[113])))
	if C < 1 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if al != 12 {
		goto n
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[113]))) = E
	h = *(*int32)(unsafe.Add(a, uint32(D+960692+E<<2)+452))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	am = m.Env.PyObject_Init(m, h, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	d = h
	goto i
f:
	if l2 != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto e
g:
	ag = m.G1
	ah = Fn6267(m, l3, l1+l2<<2, b+64, b+76, l2, w, ag+14515)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah < 0 {
		goto s
	}
	if l2 != 0 {
		g = f
		goto e
	}
	if f != 0 {
		g = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 14515
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+124823, b+32)
	a = m.M
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto g
}
func Fn8552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, f, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, g, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, ap, h, N, i, O, P, j int32
	var Q, R, k, S, T, e, l, aq, ar, as, n, U, V, o, W, X int32
	var p, Y, Z, aa int32
	var at, au int64
	_, _ = ag, as
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == A {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto j
	}
	C = l1 + l2<<2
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 56129
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30796
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, g+124823, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	aa = m.G1
	Fn8439(m, aa+56062, 144, aa+2142)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 56129
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+124823, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + x
	goto a
b:
	ao = m.G57
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	h = 0
	Fn8472(m, ap, h, h, h)
	a = m.M
	N = m.G1
	Fn8439(m, N+56062, 149, N+2142)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == h {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto t
	}
	w = b + 80 + l2<<2
	x = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto u
	}
	z = l2 + y
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
v:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn8529(m, l3, C, b+64, b+80, l2, f, ah+56129)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn8529(m, l3, C, b+64, b+80, l2, f, ac+56129)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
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
	L = d + 4
	if L != 3 {
		c = c + 16
		d = L
		goto v
	}
	goto b
	goto b
}
func Fn8717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, q, A, ad, B, C, c, ae, af, ag, ah, ai int32
	var l, D, E, aj, F, ak, i, r, G, s, H, I, J, K, j, t int32
	var L, u, v, w, al, am, x, N, an, y, O, ao, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, n, V, W, aI, aJ, e, aK, aL, aM, aN int32
	var aO, o, X, Y, k, Z, p, b int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G35
	if h != aa {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G35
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
	aj = m.G36
	if h != aj {
		goto q
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = m.G36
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
	ac = m.G36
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
	ae = m.G31
	if c == ae {
		goto g
	}
	af = m.G30
	if c == af {
		goto g
	}
	ag = m.G5
	if c != ag {
		goto A
	}
g:
	ah = m.G31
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
	ap = m.G17
	if h != ap {
		goto C
	}
	if l0 == l1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G17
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
	an = m.G35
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
	at = m.G37
	if h != at {
		goto H
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G37
	if T != au {
		goto I
	}
	av = Fn8724(m, l0, l1)
	a = m.M
	return av
H:
	ay = m.G38
	if h != ay {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G38
	if U != az {
		goto J
	}
	aA = Fn8726(m, l0, l1)
	a = m.M
	return aA
I:
	aw = m.G38
	if T != aw {
		goto c
	}
	ax = Fn8725(m, l0, l1)
	a = m.M
	return ax
J:
	aB = m.G37
	if U != aB {
		goto c
	}
	aC = Fn8727(m, l0, l1)
	a = m.M
	return aC
p:
	aD = m.G31
	if d == aD {
		goto h
	}
	aE = m.G30
	if d == aE {
		goto h
	}
	aF = m.G5
	if d != aF {
		goto K
	}
h:
	aG = m.G31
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
	aK = m.G31
	if e == aK {
		goto i
	}
	aL = m.G30
	if e == aL {
		goto i
	}
	aM = m.G5
	if e != aM {
		goto M
	}
i:
	aN = m.G31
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
func Fn9565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, af, c, f, ag, ah, t, ai, aj, ak, al, u, n, am, v, an int32
	var ao, g, w, x, ap, y, z, aq, ar, A, o, as, B, at, au, d int32
	var C, D, E, av, aw, F, G, p, H, I, J, ax, K, q, ay, L int32
	var az, aA, b, i, aB, aC, h, N, j, O, aD, aE, aF, P, k, Q int32
	var R, aG, S, T, U, V, aH, W, l, X, Y, r, Z, aa, ab, ac int32
	var aI, e, aJ, ad, aK, ae int32
	s = 0
	af = m.G0
	c = af - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ag {
	case 0:
		goto l
	case 1:
		goto m
	default:
		ae = s
	}
n:
	m.G0 = c + 16
	return ae
g:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = aK
	goto n
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9221(m, l0)
	a = m.M
	goto g
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aJ == 0 {
		goto b
	}
	ad = m.G1
	Fn9526(m)
	a = m.M
	Fn9193(m, ad+89646, e, ad+967)
	a = m.M
	goto b
d:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		goto b
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = ac + 1
	goto b
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = Fn9534(m, l0, aH, c+4)
	a = m.M
	if W == 1 {
		goto o
	}
	if W == 0 {
		goto p
	}
	e = 418
	goto a
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		e = i
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		e = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = i
	goto a
j:
	aG = m.Env.PyList_Append(m, b, h)
	a = m.M
	if 0 <= aG {
		goto c
	}
	goto i
m:
	if l2 != 0 {
		goto d
	}
	e = 418
	goto a
l:
	ah = m.G5
	if l2 == ah {
		goto q
	}
	t = 393
	if l2 == 0 {
		e = t
		goto a
	}
	ai = m.G1
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.Env.PyErr_SetString(m, ak, ai+79133)
	a = m.M
	e = t
	goto a
q:
	al = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[121])))
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(n)+4))
	v = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if v == 0 {
		goto r
	}
	an = m.T0[v].(func(*base.Module, int32, int32) int32)(m, n, u)
	a = m.M
	g = an
s:
	if g != 0 {
		goto t
	}
	e = 414
	goto a
r:
	ao = m.Env.PyObject_GetAttr(m, n, u)
	a = m.M
	g = ao
	goto s
t:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto k
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	ap = m.G5
	if g != ap {
		goto u
	}
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
		goto b
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = z + 1
	goto b
u:
	ar = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[122])))
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = *(*int32)(unsafe.Add(a, uint32(o)+4))
	B = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if B == 0 {
		goto v
	}
	at = m.T0[B].(func(*base.Module, int32, int32) int32)(m, o, A)
	a = m.M
	d = at
w:
	C = 416
	if d == 0 {
		e = C
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
x:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	F = m.Env.PyObject_VectorcallMethod(m, aw, c+8, int32(-2147483647), E)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto e
	}
	p = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		I = p
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto e
	}
	I = H
y:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if F == 0 {
		e = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	ax = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[121])))
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+4))
	L = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if L == 0 {
		goto z
	}
	az = m.T0[L].(func(*base.Module, int32, int32) int32)(m, q, K)
	a = m.M
	b = az
A:
	i = 417
	if b == 0 {
		e = i
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = m.G20
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aB != aC {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N <= j {
		goto j
	}
	if j <= N>>1 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j + 1
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aD+j<<2))) = h
	goto c
v:
	au = m.Env.PyObject_GetAttr(m, o, A)
	a = m.M
	d = au
	goto w
z:
	aA = m.Env.PyObject_GetAttr(m, q, K)
	a = m.M
	b = aA
	goto A
B:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	P = 0
	k = m.Env.PyObject_VectorcallMethod(m, aF, c+8, int32(-2147483646), P)
	a = m.M
	if k == P {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
p:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
o:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
}
func Fn9612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ac, b, ad, j, z, q, A, r, ae, af, s, ag, ah, ai, k int32
	var aj, ak, al, t, B, C, am, u, an, f, D, l, ao, ap, aq, E int32
	var ar, as, at, F, c, au, G, av, H, aw, ax, d, n, I, ay, az int32
	var v, w, J, K, L, N, O, g, e, P, x, Q, R, S, T, U int32
	var V, W, h, o, X, Y, p, Z, aa, ab, i int32
	var aA int64
	_, _ = al, aq
	y = 0
	ac = m.G0
	b = ac - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ad = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	if l3 == y {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 79917
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 125401
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, l+124823, b)
	a = m.M
a:
	ab = m.G1
	Fn9193(m, ab+79883, 771, ab+967)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		i = h
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		i = h
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = h
	goto c
b:
	W = m.G1
	Fn9193(m, W+79883, 778, W+967)
	a = m.M
	h = 0
	goto i
d:
	au = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[128])))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if H == 0 {
		goto p
	}
	aw = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	d = aw
q:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto r
	}
	if 1073741823 < n {
		goto j
	}
	I = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = m.G43
	if ay == az {
		goto s
	}
	O = b + 60
	g = d
	e = 0
	P = -2147483648
t:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	Q = Fn9203(m, g, O, P, x)
	a = m.M
	if e == x {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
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
	if Q == 0 {
		goto b
	}
	h = Q
	goto i
u:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto v
	}
	ar = m.G11
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_GivenExceptionMatches(m, E, as)
	a = m.M
	if at == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	F = Fn9213(m, u)
	a = m.M
	if F == 0 {
		goto b
	}
	c = F
	goto d
f:
	C = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[126])))
	u = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[127])))
	an = *(*int32)(unsafe.Add(a, uint32(u)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, am, u, an)
	a = m.M
	if f == 0 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = D + 1
	c = f
	goto d
g:
	if l2 != 1 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto f
m:
	s = 0
	ag = m.G1
	ah = Fn9492(m, l3, z, b+56, s, b+52, l2, j, ag+79917, s)
	a = m.M
	if ah < s {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ai != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 79917
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+124823, b+32)
	a = m.M
	goto a
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	r = 0
	ae = m.G1
	af = Fn9492(m, l3, z, b+56, r, b+52, l2, j, ae+79917, r)
	a = m.M
	if r <= af {
		goto f
	}
	goto h
p:
	ax = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	d = ax
	goto q
r:
	if 1073741823 < n {
		goto b
	}
	V = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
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
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
y:
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
z:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	O = b + 56
	g = v
	e = w
	P = 1
	goto t
}
func Fn11288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, w, ae, j, x, p, y, q, z, af, ag, r, A, s, B int32
	var k, ah, ai, aj, ak, al, C, t, u, D, am, E, F, v, d, e int32
	var an, ao, ap, aq, G, ar, H, f, c, as, I, at, au, J, K, av int32
	var L, aw, N, ax, ay, az, aA, O, P, Q, R, S, T, g, U, V int32
	var W, X, h, l, aB, aC, aD, n, Y, Z, o, aa, ab, ac, i int32
	var aE int64
	_, _ = aj, aD
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aE = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 54267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+124823, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	ac = m.G1
	Fn11032(m, ac+54013, 838, ac+933)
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
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 54267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, l+124823, b+32)
	a = m.M
	goto b
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
e:
	ar = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[131])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(as)+76))
	if I == 0 {
		goto q
	}
	at = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, c, H, f)
	a = m.M
	J = at
r:
	K = 0
	if K <= J {
		goto s
	}
	S = 839
t:
	T = m.G1
	Fn11032(m, T+54013, S, T+933)
	a = m.M
	g = K
i:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 0 {
		i = g
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		i = g
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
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
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if am == 0 {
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
l:
	ak = m.G1
	al = Fn11199(m, l3, x, b+56, b+72, l2, j, ak+54267)
	a = m.M
	if al < 0 {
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
	af = m.G1
	ag = Fn11199(m, l3, x, b+56, b+72, l2, j, af+54267)
	a = m.M
	if ag < 0 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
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
	au = m.Env.PyObject_SetAttr(m, c, H, f)
	a = m.M
	J = au
	goto r
s:
	av = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[132])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aw)+76))
	if N == 0 {
		goto C
	}
	ax = m.G31
	ay = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, c, L, ax)
	a = m.M
	O = ay
D:
	if 0 <= O {
		goto E
	}
	S = 840
	goto t
C:
	az = m.G31
	aA = m.Env.PyObject_SetAttr(m, c, L, az)
	a = m.M
	O = aA
	goto D
E:
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		g = P
		goto i
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	g = R
	goto i
}
func Fn11331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, aa, b, ab, p, q, u, ac, ad, e, h, ae, af, ag, i, v int32
	var d, ah, w, ai, x, aj, ak, j, al, am, an, y, z, ao, ap, A int32
	var B, f, aq, ar, as, C, D, E, k, r, at, au, av, F, G, aw int32
	var ax, c, H, I, J, K, L, ay, az, l, N, s, O, P, Q, R int32
	var S, T, U, V, n, W, g, X, Y, Z, o int32
	var aA int64
	_, _ = ag, an
	t = 0
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	ab = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == t {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 74971
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 125401
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, j+124823, b)
	a = m.M
a:
	Z = m.G1
	Fn11032(m, Z+74209, 1241, Z+933)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
h:
	B = 0
	if B <= A {
		goto o
	}
	n = 1242
d:
	W = m.G1
	Fn11032(m, W+74209, n, W+933)
	a = m.M
	g = B
i:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		o = g
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		o = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = g
	goto c
p:
	ao = m.G5
	ap = m.Env.PyObject_SetAttr(m, d, w, ao)
	a = m.M
	A = ap
	goto h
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
b:
	ah = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[134])))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ai)+76))
	if x == 0 {
		goto p
	}
	aj = m.G5
	ak = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, d, w, aj)
	a = m.M
	A = ak
	goto h
f:
	if l2 != 1 {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		d = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v + 1
	d = i
	goto b
g:
	ac = m.G1
	ad = Fn11199(m, l3, l1+l2<<2, b+64, b+60, l2, p, ac+74971)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad < 0 {
		goto q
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 74971
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 125401
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+124823, b+32)
	a = m.M
	goto a
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < u {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = u + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto g
o:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		aq = m.G1
		ar = m.G6
		as = *(*int32)(unsafe.Add(a, uint32(ar)))
		m.Env.PyErr_SetString(m, as, aq+55529)
		a = m.M
		n = 1243
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	D = b + 68
	E = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[135])))
	r = *(*int32)(unsafe.Add(a, uint32(k)+4))
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[136])))
	if r != at {
		goto t
	}
	F = 24
u:
	G = *(*int32)(unsafe.Add(a, uint32(k+F)))
	if G == 0 {
		goto j
	}
	aw = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, D, -2147483646, 0)
	a = m.M
	c = aw
v:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	J = 1243
	if c == 0 {
		n = J
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
w:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	l = m.Env.PyObject_VectorcallMethod(m, az, b+64, int32(-2147483647), L)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto e
	}
	s = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		P = s
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto e
	}
	P = O
x:
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if l == 0 {
		n = J
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		g = T
		goto i
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	g = V
	goto i
j:
	ax = m.Env.PyObject_VectorcallDict(m, k, D, int32(-2147483646), int32(0))
	a = m.M
	c = ax
	goto v
t:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r)+85)))
	if au&8 == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)+28))
	F = av
	goto u
}
func Fn12222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ag, b, ah, r, s, z, t, ai, aj, e, k, ak, al, am, l int32
	var A, u, B, an, v, ao, h, C, n, ap, aq, ar, D, E, F, as int32
	var at, au, G, c, av, H, aw, I, ax, ay, d, o, J, az, aA, w int32
	var x, K, L, N, O, i, f, P, Q, R, p, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, g, q, ad, ae, af, j int32
	var aB int64
	_, _ = am, ar
	y = 0
	ag = m.G0
	b = ag - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ah = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == y {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 58561
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+124823, b)
	a = m.M
a:
	af = m.G1
	Fn11952(m, af+58547, 1083, af+1743)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		j = g
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		j = g
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = g
	goto c
b:
	ac = m.G1
	Fn11952(m, ac+58547, 1085, ac+1743)
	a = m.M
	g = 0
	goto d
e:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[141])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if I == 0 {
		goto p
	}
	ax = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	d = ax
q:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto r
	}
	if 1073741823 < o {
		goto j
	}
	J = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = m.G43
	if az == aA {
		goto s
	}
	i = d
	f = 0
	P = b + 60
	Q = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	R = 0
	p = Fn11940(m, i, P, Q, R)
	a = m.M
	if f == R {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if p == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		g = Y
		goto d
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	g = aa
	goto d
u:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto v
	}
	as = m.G11
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_GivenExceptionMatches(m, F, at)
	a = m.M
	if au == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	G = Fn11955(m, v)
	a = m.M
	if G == 0 {
		goto b
	}
	c = G
	goto e
w:
	if e == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	B = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[139])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[140])))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, an, v, ao)
	a = m.M
	if h == 0 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	c = h
	goto e
h:
	if l2 != 1 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	u = l
	goto g
i:
	t = 0
	ai = m.G1
	aj = Fn12121(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ai+58561, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj < t {
		goto w
	}
	if l2 != 0 {
		u = e
		goto g
	}
	if e != 0 {
		u = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 58561
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+124823, b+32)
	a = m.M
	goto a
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
p:
	ay = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	d = ay
	goto q
r:
	if 1073741823 < o {
		goto b
	}
	ab = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
z:
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
A:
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
	i = w
	f = x
	P = b + 56
	Q = 2
	goto t
}
func Fn12223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ag, b, ah, r, s, z, t, ai, aj, e, k, ak, al, am, l int32
	var A, u, B, an, v, ao, h, C, n, ap, aq, ar, D, E, F, as int32
	var at, au, G, c, av, H, aw, I, ax, ay, d, o, J, az, aA, w int32
	var x, K, L, N, O, i, f, P, Q, R, p, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, g, q, ad, ae, af, j int32
	var aB int64
	_, _ = am, ar
	y = 0
	ag = m.G0
	b = ag - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ah = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == y {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 58653
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+124823, b)
	a = m.M
a:
	af = m.G1
	Fn11952(m, af+58639, 1088, af+1743)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		j = g
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		j = g
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = g
	goto c
b:
	ac = m.G1
	Fn11952(m, ac+58639, 1090, ac+1743)
	a = m.M
	g = 0
	goto d
e:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[141])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if I == 0 {
		goto p
	}
	ax = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	d = ax
q:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto r
	}
	if 1073741823 < o {
		goto j
	}
	J = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = m.G43
	if az == aA {
		goto s
	}
	i = d
	f = 0
	P = b + 60
	Q = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	R = 0
	p = Fn11940(m, i, P, Q, R)
	a = m.M
	if f == R {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if p == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		g = Y
		goto d
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	g = aa
	goto d
u:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto v
	}
	as = m.G11
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_GivenExceptionMatches(m, F, at)
	a = m.M
	if au == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	G = Fn11955(m, v)
	a = m.M
	if G == 0 {
		goto b
	}
	c = G
	goto e
w:
	if e == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	B = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[139])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[142])))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, an, v, ao)
	a = m.M
	if h == 0 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	c = h
	goto e
h:
	if l2 != 1 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	u = l
	goto g
i:
	t = 0
	ai = m.G1
	aj = Fn12121(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ai+58653, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj < t {
		goto w
	}
	if l2 != 0 {
		u = e
		goto g
	}
	if e != 0 {
		u = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 58653
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+124823, b+32)
	a = m.M
	goto a
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
p:
	ay = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	d = ay
	goto q
r:
	if 1073741823 < o {
		goto b
	}
	ab = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
z:
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
A:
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
	i = w
	f = x
	P = b + 56
	Q = 2
	goto t
}
func Fn12227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ag, b, ah, r, s, z, t, ai, aj, e, k, ak, al, am, l int32
	var A, u, B, an, v, ao, h, C, n, ap, aq, ar, D, E, F, as int32
	var at, au, G, c, av, H, aw, I, ax, ay, d, o, J, az, aA, w int32
	var x, K, L, N, O, i, f, P, Q, R, p, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, g, q, ad, ae, af, j int32
	var aB int64
	_, _ = am, ar
	y = 0
	ag = m.G0
	b = ag - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ah = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == y {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 58530
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+124823, b)
	a = m.M
a:
	af = m.G1
	Fn11952(m, af+58516, 1118, af+1743)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		j = g
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		j = g
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = g
	goto c
b:
	ac = m.G1
	Fn11952(m, ac+58516, 1120, ac+1743)
	a = m.M
	g = 0
	goto d
e:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[143])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if I == 0 {
		goto p
	}
	ax = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	d = ax
q:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto r
	}
	if 1073741823 < o {
		goto j
	}
	J = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = m.G43
	if az == aA {
		goto s
	}
	i = d
	f = 0
	P = b + 60
	Q = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	R = 0
	p = Fn11940(m, i, P, Q, R)
	a = m.M
	if f == R {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if p == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		g = Y
		goto d
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	g = aa
	goto d
u:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto v
	}
	as = m.G11
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_GivenExceptionMatches(m, F, at)
	a = m.M
	if au == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	G = Fn11955(m, v)
	a = m.M
	if G == 0 {
		goto b
	}
	c = G
	goto e
w:
	if e == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	B = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[139])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[140])))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, an, v, ao)
	a = m.M
	if h == 0 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	c = h
	goto e
h:
	if l2 != 1 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	u = l
	goto g
i:
	t = 0
	ai = m.G1
	aj = Fn12121(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ai+58530, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj < t {
		goto w
	}
	if l2 != 0 {
		u = e
		goto g
	}
	if e != 0 {
		u = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 58530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+124823, b+32)
	a = m.M
	goto a
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
p:
	ay = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	d = ay
	goto q
r:
	if 1073741823 < o {
		goto b
	}
	ab = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
z:
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
A:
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
	i = w
	f = x
	P = b + 56
	Q = 2
	goto t
}
func Fn12228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ag, b, ah, r, s, z, t, ai, aj, e, k, ak, al, am, l int32
	var A, u, B, an, v, ao, h, C, n, ap, aq, ar, D, E, F, as int32
	var at, au, G, c, av, H, aw, I, ax, ay, d, o, J, az, aA, w int32
	var x, K, L, N, O, i, f, P, Q, R, p, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, g, q, ad, ae, af, j int32
	var aB int64
	_, _ = am, ar
	y = 0
	ag = m.G0
	b = ag - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ah = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == y {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 58616
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+124823, b)
	a = m.M
a:
	af = m.G1
	Fn11952(m, af+58602, 1123, af+1743)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		j = g
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		j = g
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = g
	goto c
b:
	ac = m.G1
	Fn11952(m, ac+58602, 1125, ac+1743)
	a = m.M
	g = 0
	goto d
e:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[143])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if I == 0 {
		goto p
	}
	ax = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	d = ax
q:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto r
	}
	if 1073741823 < o {
		goto j
	}
	J = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = m.G43
	if az == aA {
		goto s
	}
	i = d
	f = 0
	P = b + 60
	Q = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	R = 0
	p = Fn11940(m, i, P, Q, R)
	a = m.M
	if f == R {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if p == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		g = Y
		goto d
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	g = aa
	goto d
u:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto v
	}
	as = m.G11
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_GivenExceptionMatches(m, F, at)
	a = m.M
	if au == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	G = Fn11955(m, v)
	a = m.M
	if G == 0 {
		goto b
	}
	c = G
	goto e
w:
	if e == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	B = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[139])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[142])))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, an, v, ao)
	a = m.M
	if h == 0 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	c = h
	goto e
h:
	if l2 != 1 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	u = l
	goto g
i:
	t = 0
	ai = m.G1
	aj = Fn12121(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ai+58616, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj < t {
		goto w
	}
	if l2 != 0 {
		u = e
		goto g
	}
	if e != 0 {
		u = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 58616
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+124823, b+32)
	a = m.M
	goto a
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
p:
	ay = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	d = ay
	goto q
r:
	if 1073741823 < o {
		goto b
	}
	ab = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
z:
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
A:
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
	i = w
	f = x
	P = b + 56
	Q = 2
	goto t
}
func Fn12338(m *base.Module) int32 {
	a := m.M
	var J, b, s, c, g, K, L, N, O, P, Q, t, e, R, S, T int32
	var U, V, u, h, W, X, Y, Z, aa, ab, v, k, ac, ad, ae, af int32
	var ag, w, f, ah, ai, aj, ak, al, am, an, x, l, ao, ap, aq, ar int32
	var as, y, d, at, au, av, aw, ax, ay, az, aA, z, n, aB, aC, aD int32
	var aE, aF, A, i, aG, aH, aI, aJ, aK, aL, B, j, aM, aN, aO, aP int32
	var aQ, aR, C, o, aS, aT, aU, aV, aW, D, E, F, q, G, r, H int32
	var I, p int32
	var aX, aY int64
	J = m.G0
	b = J - 80
	m.G0 = b
	s = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		p = s
		goto b
	}
	g = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	t = Fn12352(m, b+44, b+48, O, P, Q, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150]))) = t
	if t == 0 {
		goto a
	}
	e = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	aX = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aX
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	aY = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = base.I64_rotl(aY, int64(32))
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	u = Fn12352(m, b+40, b+48, T, U, V, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156]))) = u
	if u == 0 {
		goto a
	}
	h = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	v = Fn12352(m, b+36, b+48, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161]))) = v
	if v == 0 {
		goto a
	}
	k = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[147])))
	af = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[163])))
	w = Fn12352(m, b+32, b+48, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164]))) = w
	if w == 0 {
		goto a
	}
	f = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	x = Fn12352(m, b+28, b+48, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[147])))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[171])))
	as = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[172])))
	y = Fn12352(m, b+24, b+48, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[173]))) = y
	if y == 0 {
		goto a
	}
	d = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	z = Fn12352(m, b+20, b+48, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179]))) = z
	if z == 0 {
		goto a
	}
	n = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[147])))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181])))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182])))
	A = Fn12352(m, b+16, b+48, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[183]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[187])))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	B = Fn12352(m, b+12, b+48, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189]))) = B
	if B == 0 {
		goto a
	}
	j = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192])))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[193])))
	C = Fn12352(m, b+8, b+48, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[194]))) = C
	if C == 0 {
		goto a
	}
	o = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[196])))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[197])))
	D = Fn12352(m, b+4, b+48, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[198]))) = D
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		p = 0
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	q = 0
	if F == q {
		I = q
		goto c
	}
	p = q
b:
	m.G0 = b + 80
	return p
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = I
	goto b
a:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		p = s
		goto b
	}
	r = -1
	H = G + r
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		p = r
		goto b
	}
	I = r
	goto c
}
func Fn12533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, x, ak, q, r, y, s, z, al, am, A, an, B, ao, C int32
	var t, ap, h, aq, ar, as, i, D, E, j, F, u, v, G, at, H int32
	var au, I, c, w, J, av, aw, k, e, ax, K, L, N, ay, az, aA int32
	var l, O, P, Q, aB, R, aC, S, aD, d, aE, T, aF, U, aG, aH int32
	var V, W, X, Y, Z, aa, ab, ac, n, f, ad, ae, o, af, ag, p int32
	var ah, ai, g int32
	var aI int64
	_, _, _ = as, ax, aA
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aI = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	if l3 == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto e
	}
	if q == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 104311
	ax = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	K = e + 6360
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	if l2 < 1 {
		goto s
	}
	L = 2
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	if l2 < 1 {
		goto u
	}
	N = e + 30796
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, e+124823, b)
	a = m.M
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	Q = m.G1
	Fn12493(m, Q+100608, 14, Q+874)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
k:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto g
	}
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
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		g = f
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		g = f
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = f
	goto b
m:
	ac = m.G1
	Fn12493(m, ac+100608, ab, ac+874)
	a = m.M
	n = aa
	f = 0
	goto k
c:
	aE = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[201])))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aF)+76))
	if U == 0 {
		goto w
	}
	aG = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, w, T, d)
	a = m.M
	V = aG
x:
	if 0 <= V {
		goto y
	}
	aa = d
	ab = 17
	goto m
z:
	aB = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < R {
		d = k
		goto c
	}
	aC = m.G5
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = S
	if S != 0 {
		d = k
		goto c
	}
	aD = m.G5
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	d = k
	goto c
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
A:
	av = m.G5
	if c != av {
		d = c
		goto c
	}
	aw = m.G5
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto z
	}
	aa = aw
	ab = 16
	goto m
h:
	switch l2 + -1 {
	case 0:
		u = 0
		goto n
	case 1:
		goto B
	default:
		goto p
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
i:
	al = m.G1
	am = Fn12534(m, l3, l1+l2<<2, b+56, b+72, l2, q, al+104311)
	a = m.M
	if am < 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A != 0 {
		t = A
		goto C
	}
	an = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < B {
		goto D
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = B + 1
D:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	t = C
C:
	if l2 != 0 {
		c = t
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap != 0 {
		c = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 125401
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, h+124823, b+32)
	a = m.M
	goto e
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	goto i
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto j
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	if u != 0 {
		c = u
		goto d
	}
	at = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < H {
		goto H
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = H + 1
H:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	c = I
	goto d
B:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = F + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = j
	goto n
q:
	K = e + 7330
	goto r
s:
	L = 1
	goto t
u:
	N = e + 125401
	goto v
w:
	aH = m.Env.PyObject_SetAttr(m, w, T, d)
	a = m.M
	V = aH
	goto x
y:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		Z = W
		goto J
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	Z = Y
J:
	n = d
	f = Z
	goto k
}
func Fn13235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	az = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[202])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, o+124823, b)
	a = m.M
a:
	ad = m.G1
	Fn13172(m, ad+102030, 132, ad+2284)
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
	Fn13172(m, aa+102030, 133, aa+2284)
	a = m.M
	g = 0
	goto d
e:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G43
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
	d = Fn13194(m, j, K, L)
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
	S = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[205])))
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
	aq = m.G11
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_GivenExceptionMatches(m, E, ar)
	a = m.M
	if as == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	F = Fn13171(m, u)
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
	al = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[203])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[204])))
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
	ah = Fn13214(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ag+104311, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+124823, b+32)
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
func Fn13644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, an, b, E, F, u, v, G, w, H, x, I, ao, J, ap, K int32
	var aq, L, ar, N, y, O, f, P, z, as, g, at, au, av, h, Q int32
	var R, i, S, T, j, U, A, B, C, V, aw, W, ax, X, D, k int32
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
	aD = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[207])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 14515
	az = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	af = c + 6360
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
	ah = c + 30796
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, c+124823, b)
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
	Fn13461(m, am+14422, 257, am+2597)
	a = m.M
	d = 0
b:
	m.G0 = b + 96
	return d
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	o = Fn13645(m, ay, l, n)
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
	ap = Fn13583(m, l3, l1+l2<<2, b+64, b+80, l2, u, ao+14515, J)
	a = m.M
	if ap < J {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K != 0 {
		y = K
		goto x
	}
	aq = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < L {
		goto y
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = L + 1
y:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	y = N
x:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O != 0 {
		z = O
		goto z
	}
	f = *(*int32)(unsafe.Add(a, uint32(F)+8))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	z = f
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 14515
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 125401
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, g+124823, b+32)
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
	aw = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < W {
		goto G
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = W + 1
G:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	D = X
F:
	if B != 0 {
		l = D
		n = B
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(F)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	l = D
	n = k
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
	af = c + 7330
	goto r
s:
	ag = 1
	goto t
u:
	ah = c + 125401
	goto v
}
func Fn14364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, ab, b, ac, p, q, v, r, ad, ae, e, j, af, ag, ah, k int32
	var w, c, x, ai, y, aj, z, ak, l, al, am, an, A, B, ao, d int32
	var s, ap, C, aq, D, ar, as, f, at, E, au, F, av, aw, g, h int32
	var G, H, I, J, K, L, ax, ay, N, O, P, Q, R, S, T, U int32
	var V, W, t, X, n, o, Y, Z, aa, i int32
	var az int64
	_, _ = ah, an
	u = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	ac = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	if l3 == u {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 53460
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 125401
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+124823, b)
	a = m.M
a:
	aa = m.G1
	Fn14065(m, aa+53420, 184, aa+2827)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
h:
	s = 0
	if d == s {
		h = s
		goto i
	}
	ap = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[210])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if D == 0 {
		goto q
	}
	ar = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	f = ar
r:
	if f == 0 {
		h = s
		goto i
	}
	at = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[211])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if F == 0 {
		goto s
	}
	av = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	g = av
t:
	if g != 0 {
		goto u
	}
	h = f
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
	if d == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if h == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	W = m.G1
	Fn14065(m, W+53420, 188, W+2827)
	a = m.M
	t = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X == t {
		i = t
		goto b
	}
	n = X
	o = t
v:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		i = o
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		i = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = o
	goto b
w:
	ao = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	d = ao
	goto h
x:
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
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
y:
	ai = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[209])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if z == 0 {
		goto w
	}
	ak = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	d = ak
	goto h
f:
	if l2 != 1 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	c = k
	goto e
g:
	r = 0
	ad = m.G1
	ae = Fn14322(m, l3, l1+l2<<2, b+64, r, b+60, l2, p, ad+53460, r)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae < r {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 53460
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125401
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, j+124823, b+32)
	a = m.M
	goto a
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto g
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	N = m.Env.PyObject_VectorcallMethod(m, ay, b+64, int32(-2147483644), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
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
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if N != 0 {
		n = c
		o = N
		goto v
	}
	goto c
q:
	as = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	f = as
	goto r
s:
	aw = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	g = aw
	goto t
}
func Fn14640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, aj, b, x, y, g, ak, s, t, z, A, B, al, am, e, C int32
	var D, E, F, G, H, I, J, K, L, l, N, n, an, ao, ap, c int32
	var aq, O, ar, P, as, at, f, o, u, h, Q, d, R, S, au, T int32
	var av, aw, v, U, ax, ay, az, aA, w, V, W, X, Y, Z, aa, i int32
	var j, ab, p, ac, ad, ae, af, q, aB, aC, aD, ag, ah, ai, k int32
	var aE int64
	_, _ = ap, aD
	r = 0
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	x = 1
	if x < l2 {
		goto m
	}
	y = x
n:
	g = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if g == 0 {
		k = r
		goto c
	}
	ak = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	if l3 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto e
	}
	if l2 == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
o:
	A = 1
	if l2 < A {
		goto q
	}
	B = A
r:
	al = m.G1
	am = Fn14609(m, l3, l1+l2<<2, b+64, b+76, B, s, al+113838)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am < 0 {
		goto s
	}
	if 0 < l2 {
		c = e
		goto d
	}
	C = (1 - l2) & 7
	if C == 0 {
		H = l2
		goto t
	}
	D = l2
	E = C
u:
	if e == 0 {
		goto f
	}
	F = D + 1
	G = E + -1
	if G != 0 {
		D = F
		E = G
		goto u
	}
	H = F
t:
	if uint32(l2+6) < 7 {
		c = e
		goto d
	}
	I = H + -1
v:
	if e == 0 {
		goto f
	}
	J = I + 8
	if J != 0 {
		I = J
		goto v
	}
	c = e
d:
	aq = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[214])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if P == 0 {
		goto w
	}
	as = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	f = as
x:
	o = 0
	if f == o {
		i = o
		j = o
		goto b
	}
	u = 0
	h = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if h == u {
		i = u
		j = u
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
y:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	d = m.Env.PyNumber_Add(m, h, g)
	a = m.M
	if d != 0 {
		goto z
	}
	i = 0
	j = h
b:
	Fn14559(m, f)
	a = m.M
	Fn14559(m, j)
	a = m.M
	Fn14559(m, i)
	a = m.M
	ab = m.G1
	Fn14569(m, ab+113830, 104, ab+2579)
	a = m.M
	p = o
A:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		k = p
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		k = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = p
c:
	m.G0 = b + 80
	return k
m:
	y = l2
	goto n
a:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	ai = m.G1
	Fn14569(m, ai+113830, 103, ai+2579)
	a = m.M
	k = r
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 113838
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 125401
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, q+124823, b+32)
	a = m.M
	goto a
e:
	if l2 < 1 {
		goto B
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	c = l
	goto d
q:
	B = l2
	goto r
s:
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 113838
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+124823, b)
	a = m.M
	goto a
w:
	at = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	f = at
	goto x
z:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(au)+64))
	if T == 0 {
		goto C
	}
	av = m.G1
	aw = m.Env.Py_EnterRecursiveCall(m, av+19531)
	a = m.M
	if aw == 0 {
		goto D
	}
	i = d
	j = 0
	goto b
j:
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
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	p = W
	goto A
C:
	w = 0
	V = m.Env.PyObject_Call(m, f, d, w)
	a = m.M
	if V == w {
		i = d
		j = w
		goto b
	}
	W = V
	goto j
D:
	v = 0
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, f, d, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if U != 0 {
		W = U
		goto j
	}
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax != 0 {
		i = d
		j = v
		goto b
	}
	ay = m.G1
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+56327)
	a = m.M
	i = d
	j = v
	goto b
}
