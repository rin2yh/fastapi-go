//go:build !arm64 && !amd64

package p122

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p121"
	"unsafe"
)

func Fn688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, B, ad, k, C, s, D, t, E, u, ae, af, v, F, w int32
	var G, l, ag, ah, ai, x, aj, ak, H, y, z, I, al, J, K, A int32
	var f, g, am, an, ao, ap, L, h, c, N, aq, ar, d, O, P, n int32
	var o, Q, R, S, e, T, U, V, W, i, p, as, at, au, q, X int32
	var Y, r, Z, aa, ab, j int32
	var av int64
	_, _ = ai, au
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	av = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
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
	C = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 43254
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+124823, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ab = m.G1
	Fn389(m, ab+43235, 1822, ab+2451)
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
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 43254
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30796
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+124823, b+32)
	a = m.M
	goto b
q:
	i = f + 2
	goto a
r:
	i = f + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ar, b+56, int32(-2147483646), int32(0))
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
	if d == 0 {
		goto f
	}
	n = m.Env.PyNumber_Negative(m, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == 0 {
		goto t
	}
	if 1073741823 < o {
		e = n
		goto h
	}
	Q = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		e = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = n
h:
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
	if h == 0 {
		j = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		j = e
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = e
	goto d
m:
	H = (2 - l2) & 3
	if H == 0 {
		A = l2
		goto u
	}
	y = l2
	z = b + 72 + l2<<2
	I = H
v:
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	if al == 0 {
		i = y
		goto a
	}
	J = y + 1
	K = I + -1
	if K != 0 {
		y = J
		z = z + 4
		I = K
		goto v
	}
	A = J
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = A
	g = b + 72 + A<<2
w:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == 0 {
		i = f
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if an != 0 {
		goto x
	}
	i = f + 1
	goto a
n:
	x = 0
	aj = m.G1
	ak = Fn526(m, l3, C, b+56, x, b+72, l2, k, aj+43254, x)
	a = m.M
	if ak < x {
		goto b
	}
	goto m
i:
	if l2 != 2 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = 0
	ae = m.G1
	af = Fn526(m, l3, C, b+56, u, b+72, l2, k, ae+43254, u)
	a = m.M
	if af < u {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
x:
	ao = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ap == 0 {
		goto r
	}
	L = f + 4
	if L != 2 {
		f = L
		g = g + 16
		goto w
	}
	goto e
f:
	S = m.G1
	Fn389(m, S+43235, 1824, S+2451)
	a = m.M
	e = 0
	goto h
t:
	if 1073741823 < o {
		goto f
	}
	R = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto f
}
func Fn804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, z, ac, i, A, p, B, q, C, r, ad, ae, s, D, t int32
	var E, j, af, ag, ah, u, ai, aj, F, v, w, G, ak, H, I, x int32
	var d, e, al, am, an, ao, J, ap, y, aq, c, K, ar, as, at, au int32
	var f, av, aw, g, L, N, O, P, Q, R, k, S, T, U, V, h int32
	var l, ax, ay, az, n, W, X, o, Y, Z, aa int32
	var aA int64
	_, _ = ah, az
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	aA = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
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
	A = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 106314
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30796
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, j+124823, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aa = m.G1
	Fn389(m, aa+106295, 4055, aa+2451)
	a = m.M
d:
	m.G0 = b + 80
	return 0
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 106314
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+124823, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
e:
	ap = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[5])))
	aq = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == aq {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(K)+84))
	as = m.G17
	if K == as {
		goto k
	}
	if ar&268435456 == 0 {
		goto k
	}
s:
	at = m.Env.PyNumber_Remainder(m, y, c)
	a = m.M
	f = at
t:
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	av = m.G4
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	g = Fn400(m, aw, b+60, -2147483647)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		goto f
	}
	O = 0
	Fn402(m, g, O, O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	R = m.G1
	Fn389(m, R+106295, 4056, R+2451)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if c == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
m:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto u
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
v:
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
		goto v
	}
	x = H
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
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
	u = 0
	ai = m.G1
	aj = Fn526(m, l3, A, b+56, u, b+72, l2, i, ai+106314, u)
	a = m.M
	if aj < u {
		goto b
	}
	goto m
i:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	ad = m.G1
	ae = Fn526(m, l3, A, b+56, r, b+72, l2, i, ad+106314, r)
	a = m.M
	if ae < r {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto j
x:
	an = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if an == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ao == 0 {
		goto r
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto w
	}
	goto e
k:
	au = m.Env.PyUnicode_Format(m, y, c)
	a = m.M
	f = au
	goto t
}
func Fn817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, B, ai, k, C, r, D, s, E, t, aj, ak, u, F, v int32
	var G, l, al, am, an, w, ao, ap, H, x, y, I, aq, J, K, z int32
	var f, g, ar, as, at, au, L, av, N, h, c, aw, O, ax, ay, d int32
	var P, az, Q, aA, R, aB, aC, S, T, U, V, W, aD, n, A, X int32
	var e, Y, Z, aa, ab, i, o, aE, aF, aG, p, ac, ad, q, ae, af int32
	var ag, j int32
	var aH int64
	_, _ = an, aG
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aH = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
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
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto m
	case 1:
		goto i
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 64583
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+124823, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn389(m, ag+64564, 4156, ag+2451)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 64583
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30796
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+124823, b+32)
	a = m.M
	goto b
p:
	i = f + 2
	goto a
q:
	i = f + 3
	goto a
e:
	av = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[8])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if O == 0 {
		goto r
	}
	ax = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	d = ax
s:
	if d != 0 {
		goto t
	}
	P = m.G1
	Fn389(m, P+64564, 4171, P+2451)
	a = m.M
	e = 0
f:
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
	if h == 0 {
		j = e
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		j = e
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = e
	goto d
k:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto u
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
v:
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if aq == 0 {
		i = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto v
	}
	z = J
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = z
	g = b + 72 + z<<2
w:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if ar == 0 {
		i = f
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if as != 0 {
		goto x
	}
	i = f + 1
	goto a
m:
	w = 0
	ao = m.G1
	ap = Fn526(m, l3, C, b+56, w, b+72, l2, k, ao+64583, w)
	a = m.M
	if ap < w {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	aj = m.G1
	ak = Fn526(m, l3, C, b+56, t, b+72, l2, k, aj+64583, t)
	a = m.M
	if ak < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
x:
	at = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if at == 0 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if au == 0 {
		goto q
	}
	L = f + 4
	if L != 2 {
		f = L
		g = g + 16
		goto w
	}
	goto e
r:
	ay = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	d = ay
	goto s
t:
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[8])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+76))
	if R == 0 {
		goto C
	}
	aB = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, c, Q, h)
	a = m.M
	S = aB
D:
	T = 0
	if S < T {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U <= 1073741823 {
		goto F
	}
	e = d
	goto f
C:
	aC = m.Env.PyObject_SetAttr(m, c, Q, h)
	a = m.M
	S = aC
	goto D
l:
	if 1073741823 < A {
		e = n
		goto f
	}
	X = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		e = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = n
	goto f
E:
	W = m.G1
	Fn389(m, W+64564, 4172, W+2451)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	n = T
	A = aD
	goto l
F:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	n = d
	A = V
	goto l
}
func Fn822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, b, C, ah, j, D, r, E, s, F, t, ai, aj, u, G, v int32
	var H, k, ak, al, am, w, an, ao, I, x, y, J, ap, K, L, z int32
	var f, g, aq, ar, as, at, N, h, d, O, au, av, c, P, Q, aw int32
	var ax, R, S, T, A, l, B, U, V, W, e, X, Y, Z, aa, i int32
	var n, ay, az, aA, o, ab, ac, p, ad, ae, af, q int32
	var aB int64
	_, _ = am, aA
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	aB = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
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
	D = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 3281
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+124823, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	af = m.G1
	Fn389(m, af+3262, 4252, af+2451)
	a = m.M
	q = 0
h:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 3281
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30796
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+124823, b+32)
	a = m.M
	goto b
r:
	i = f + 2
	goto a
s:
	i = f + 3
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483646), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if c == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = m.G17
	if aw != ax {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R <= 1073741823 {
		goto v
	}
	e = c
f:
	if h == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		q = e
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		q = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = e
	goto h
m:
	I = (2 - l2) & 3
	if I == 0 {
		z = l2
		goto w
	}
	x = l2
	y = b + 72 + l2<<2
	J = I
x:
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if ap == 0 {
		i = x
		goto a
	}
	K = x + 1
	L = J + -1
	if L != 0 {
		x = K
		y = y + 4
		J = L
		goto x
	}
	z = K
w:
	if uint32(l2+1) < 3 {
		goto d
	}
	f = z
	g = b + 72 + z<<2
y:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if aq == 0 {
		i = f
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ar != 0 {
		goto z
	}
	i = f + 1
	goto a
o:
	w = 0
	an = m.G1
	ao = Fn526(m, l3, D, b+56, w, b+72, l2, j, an+3281, w)
	a = m.M
	if ao < w {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto d
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ai = m.G1
	aj = Fn526(m, l3, D, b+56, t, b+72, l2, j, ai+3281, t)
	a = m.M
	if aj < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto k
z:
	as = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if at == 0 {
		goto s
	}
	N = f + 4
	if N != 2 {
		f = N
		g = g + 16
		goto y
	}
	goto d
e:
	W = m.G1
	Fn389(m, W+3262, 4253, W+2451)
	a = m.M
	e = 0
	goto f
E:
	if 1073741823 < A {
		goto e
	}
	V = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
n:
	if 1073741823 < B {
		e = l
		goto f
	}
	U = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		e = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
	goto f
u:
	T = m.Env.PyObject_Str(m, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if T == 0 {
		goto E
	}
	l = T
	B = A
	goto n
v:
	S = R + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	l = c
	B = S
	goto n
}
func Fn1124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, z, ad, l, A, s, B, t, C, ae, af, u, D, v, E int32
	var n, ag, ah, ai, aj, ak, F, w, x, G, al, H, I, y, e, f int32
	var am, an, ao, ap, J, h, c, K, aq, ar, d, L, N, O, o, P int32
	var as, at, i, Q, R, S, g, T, U, V, W, j, p, au, av, aw int32
	var q, X, Y, r, Z, aa, ab, k int32
	var ax int64
	_, _ = ai, aw
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ax = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 10793
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+124823, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ab = m.G1
	Fn938(m, ab+10773, 141, ab+789)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 10793
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30796
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, p+124823, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ar, b+56, int32(-2147483646), int32(0))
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
	if d == 0 {
		goto f
	}
	O = m.Env.PyObject_Size(m, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if O == -1 {
		goto u
	}
	if 1073741823 < o {
		goto k
	}
	P = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	as = m.G31
	at = m.G30
	if O != 0 {
		goto v
	}
	i = as
w:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		g = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
	g = i
l:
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
n:
	F = (2 - l2) & 3
	if F == 0 {
		y = l2
		goto x
	}
	w = l2
	x = b + 72 + l2<<2
	G = F
y:
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if al == 0 {
		j = w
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
	e = y
	f = b + 72 + y<<2
z:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if am == 0 {
		j = e
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if an != 0 {
		goto A
	}
	j = e + 1
	goto a
o:
	aj = m.G1
	ak = Fn1071(m, l3, A, b+56, b+72, l2, l, aj+10793)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	ae = m.G1
	af = Fn1071(m, l3, A, b+56, b+72, l2, l, ae+10793)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto i
A:
	ao = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ao == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ap == 0 {
		goto s
	}
	J = e + 4
	if J != 2 {
		e = J
		f = f + 16
		goto z
	}
	goto e
f:
	S = m.G1
	Fn938(m, S+10773, 142, S+789)
	a = m.M
	g = 0
	goto l
u:
	if 1073741823 < o {
		goto f
	}
	R = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto f
v:
	i = at
	goto w
}
func Fn1591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, t, aj, u, v, B, w, C, x, ak, al, D, am, E, an int32
	var F, d, G, ao, H, ap, I, e, aq, y, ar, z, J, A, K, as int32
	var L, at, au, av, N, aw, O, ax, f, ay, az, aA, g, h, aB, aC int32
	var i, j, P, Q, k, R, S, l, T, U, n, V, W, X, o, aD int32
	var aE, aF, p, Y, Z, q, aa, ab, r, ac, ad, s, ae, af, ag, c int32
	var ah, aG, aH int64
	_, _ = aA, aF
	ai = m.G0
	b = ai - 112
	m.G0 = b
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	t = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	aG = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	if l3 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 50839
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 30796
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, f+124823, b)
	a = m.M
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ag = m.G1
	Fn1374(m, ag+50825, 733, ag+2848)
	a = m.M
	c = 0
b:
	m.G0 = b + 112
	return c
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 50839
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30796
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+124823, b+32)
	a = m.M
	goto d
c:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	i = Fn1592(m, aB, aC, g, h)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if j == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if k == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		c = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		c = i
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		c = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = i
	goto b
k:
	if l2 != 2 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	as = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < L {
		goto s
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = L + 1
s:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	av = m.G30
	N = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < N {
		goto t
	}
	aw = m.G30
	*(*int32)(unsafe.Add(a, uint32(aw))) = N + 1
t:
	O = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	ax = m.G5
	g = ax
	h = O
	goto c
l:
	x = 0
	ak = m.G1
	al = Fn1500(m, l3, l1+l2<<2, b+64, x, b+96, l2, u, ak+50839, x)
	a = m.M
	if al < x {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D != 0 {
		d = D
		goto u
	}
	am = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < E {
		goto v
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = E + 1
v:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	d = F
u:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G != 0 {
		e = G
		goto w
	}
	ao = m.G30
	H = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < H {
		goto x
	}
	ap = m.G30
	*(*int32)(unsafe.Add(a, uint32(ap))) = H + 1
x:
	I = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	e = I
w:
	if 1 < uint32(l2) {
		g = d
		h = e
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aq == 0 {
		X = l2
		goto n
	}
	y = l2 + 1
	if y == 2 {
		g = d
		h = e
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+96+y<<2)))
	if ar == 0 {
		X = y
		goto n
	}
	g = d
	h = e
	goto c
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	goto l
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	goto m
}
func Fn2972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, k, z, q, A, r, B, ae, af, s, C, t, D int32
	var l, ag, ah, ai, aj, ak, E, u, v, F, al, G, H, w, d, e int32
	var am, an, ao, ap, I, aq, J, g, f, ar, K, as, at, c, L, au int32
	var av, N, O, x, P, Q, R, S, h, T, U, V, W, i, n, aw int32
	var ax, ay, o, X, Y, p, Z, aa, ab, j int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto i
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 61823
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+124823, b)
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
	Fn2382(m, ab+61783, 496, ab+2328)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 61823
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30796
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124823, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[20])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto q
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	c = as
r:
	if c == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	x = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		Q = x
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
u:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if N != 0 {
		h = N
		goto v
	}
s:
	S = m.G1
	Fn2382(m, S+61783, 497, S+2328)
	a = m.M
	h = 0
v:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		j = h
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		j = h
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 72 + l2<<2
	F = E
x:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if al == 0 {
		i = u
		goto a
	}
	G = u + 1
	H = F + -1
	if H != 0 {
		u = G
		v = v + 4
		F = H
		goto x
	}
	w = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		i = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	aj = m.G1
	ak = Fn2878(m, l3, z, b+56, b+72, l2, k, aj+61823)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ae = m.G1
	af = Fn2878(m, l3, z, b+56, b+72, l2, k, ae+61823)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto p
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
q:
	at = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	c = at
	goto r
}
func Fn3540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, b int32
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
	U = *(*int32)(unsafe.Add(a, uint32(l0)+96))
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
	W = *(*int32)(unsafe.Add(a, uint32(l0)+100))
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
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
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
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+108))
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
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+112))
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
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ae == 0 {
		goto B
	}
	af = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ae, l2)
	a = m.M
	if af != 0 {
		b = af
		goto a
	}
B:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if ag == 0 {
		goto C
	}
	ah = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ag, l2)
	a = m.M
	if ah != 0 {
		b = ah
		goto a
	}
C:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ai == 0 {
		goto D
	}
	aj = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ai, l2)
	a = m.M
	if aj != 0 {
		b = aj
		goto a
	}
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if ak == 0 {
		goto E
	}
	al = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ak, l2)
	a = m.M
	if al != 0 {
		b = al
		goto a
	}
E:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if am == 0 {
		goto F
	}
	an = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, am, l2)
	a = m.M
	if an != 0 {
		b = an
		goto a
	}
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if ao == 0 {
		goto G
	}
	ap = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ao, l2)
	a = m.M
	if ap != 0 {
		b = ap
		goto a
	}
G:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if aq == 0 {
		goto H
	}
	ar = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aq, l2)
	a = m.M
	if ar != 0 {
		b = ar
		goto a
	}
H:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if as == 0 {
		goto I
	}
	at = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, as, l2)
	a = m.M
	if at != 0 {
		b = at
		goto a
	}
I:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if au == 0 {
		goto J
	}
	av = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, au, l2)
	a = m.M
	if av != 0 {
		b = av
		goto a
	}
J:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if aw == 0 {
		goto K
	}
	ax = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aw, l2)
	a = m.M
	if ax != 0 {
		b = ax
		goto a
	}
K:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if ay == 0 {
		goto L
	}
	az = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ay, l2)
	a = m.M
	if az != 0 {
		b = az
		goto a
	}
L:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if aA == 0 {
		goto M
	}
	aB = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aA, l2)
	a = m.M
	if aB != 0 {
		b = aB
		goto a
	}
M:
	b = 0
a:
	return b
}
func Fn3712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ag, b, ah, q, r, y, ai, aj, e, k, ak, al, am, l, z int32
	var s, A, an, t, ao, h, B, n, ap, aq, ar, C, D, E, as, at int32
	var au, F, d, av, aw, u, v, G, H, I, J, f, K, i, L, N int32
	var c, O, P, Q, R, S, ax, ay, o, T, w, U, V, W, X, Y int32
	var Z, aa, ab, ac, g, p, ad, ae, af, j int32
	var az int64
	_, _ = am, ar
	x = 0
	ag = m.G0
	b = ag - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ah = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == x {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 63269
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+124823, b)
	a = m.M
a:
	af = m.G1
	Fn3449(m, af+63199, 809, af+1025)
	a = m.M
	j = 0
b:
	m.G0 = b + 64
	return j
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		j = g
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		j = g
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		j = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = g
	goto b
c:
	ac = m.G1
	Fn3449(m, ac+63199, 838, ac+1025)
	a = m.M
	g = 0
	goto d
e:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = m.G43
	if av == aw {
		goto p
	}
	f = 0
	K = b + 60
	i = d
	L = -2147483648
q:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = Fn3439(m, i, K, L)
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
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if c == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	o = m.Env.PyObject_VectorcallMethod(m, ay, b+56, int32(-2147483646), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto g
	}
	w = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		V = w
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto g
	}
	V = U
s:
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if o == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		g = Z
		goto d
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	g = ab
	goto d
t:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto u
	}
	as = m.G11
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_GivenExceptionMatches(m, E, at)
	a = m.M
	if au == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	F = Fn3452(m, t)
	a = m.M
	if F == 0 {
		goto c
	}
	d = F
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
h:
	A = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[23])))
	t = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[24])))
	ao = *(*int32)(unsafe.Add(a, uint32(t)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, an, t, ao)
	a = m.M
	if h == 0 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		d = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
	d = h
	goto e
i:
	if l2 != 1 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	s = l
	goto h
j:
	ai = m.G1
	aj = Fn3645(m, l3, l1+l2<<2, b+56, b+52, l2, q, ai+63269)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj < 0 {
		goto v
	}
	if l2 != 0 {
		s = e
		goto h
	}
	if e != 0 {
		s = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 63269
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+124823, b+32)
	a = m.M
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto j
p:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
y:
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto m
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	f = v
	K = b + 56
	i = u
	L = 1
	goto q
}
func Fn4559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, ag, b, ah, q, r, v, ai, aj, g, k, ak, al, am, l, w int32
	var c, an, x, ao, y, ap, n, aq, ar, as, z, A, at, e, i, B int32
	var C, au, av, d, D, s, E, F, G, aw, ax, ay, az, H, I, J int32
	var K, aA, L, aB, N, aC, aD, f, O, P, Q, aE, aF, o, R, t int32
	var S, T, U, V, W, X, Y, Z, aa, ab, h, ac, j, ad, ae, af int32
	var p int32
	var aG int64
	_, _ = am, as
	u = 0
	ag = m.G0
	b = ag - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	ah = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	if l3 == u {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 57025
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+124823, b)
	a = m.M
b:
	af = m.G1
	Fn4395(m, af+56995, 337, af+1687)
	a = m.M
	p = 0
d:
	m.G0 = b + 64
	return p
j:
	i = 347
	if e == 0 {
		h = i
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
p:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	d = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483647), C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto e
	}
	s = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		F = s
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto e
	}
	F = E
q:
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if d == 0 {
		h = i
		goto a
	}
	aw = m.G31
	if d == aw {
		goto k
	}
	ax = m.G30
	if d == ax {
		goto k
	}
	ay = m.G5
	if d != ay {
		goto r
	}
k:
	az = m.G31
	I = base.B2i32(d == az)
s:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if I != 0 {
		goto f
	}
	aA = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[29])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if N == 0 {
		goto t
	}
	aC = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	f = aC
u:
	O = 348
	if f == 0 {
		h = O
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
v:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	o = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483647), Q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto g
	}
	t = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		T = t
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto g
	}
	T = S
w:
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if o == 0 {
		h = O
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		j = X
		goto m
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	j = Z
m:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		p = j
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		p = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = j
	goto d
x:
	at = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	e = at
	goto j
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
c:
	an = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[27])))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if y == 0 {
		goto x
	}
	ap = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	e = ap
	goto j
h:
	if l2 != 1 {
		goto o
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
i:
	ai = m.G1
	aj = Fn4519(m, l3, l1+l2<<2, b+56, b+52, l2, q, ai+57025)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj < 0 {
		goto y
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 57025
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+124823, b+32)
	a = m.M
	goto b
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < v {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = v + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto i
a:
	ac = m.G1
	Fn4395(m, ac+56995, h, ac+1687)
	a = m.M
	j = 0
	goto m
A:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		h = i
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		h = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = i
	goto a
r:
	H = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if H < 0 {
		goto A
	}
	I = H
	goto s
t:
	aD = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	f = aD
	goto u
}
func Fn4985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, an, c, v, ao, ap, w, aq, ar, as, x, at, p, au, i, y int32
	var z, av, aw, ax, A, B, e, ay, C, az, D, aA, aB, b, E, F int32
	var G, aC, q, aD, j, H, I, aE, aF, aG, J, f, aH, K, aI, L int32
	var aJ, aK, g, N, O, aL, aM, r, s, P, Q, R, S, k, h, T int32
	var U, aN, l, V, W, X, Y, Z, aa, ab, ac, ad, ae, n, af, ag int32
	var o, ah, ai, t, aj, ak, d, aO, al, aP, am int32
	var aQ int64
	u = 0
	an = m.G0
	c = an - 32
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ao {
	case 0:
		goto r
	case 1:
		goto s
	default:
		am = u
	}
t:
	m.G0 = c + 32
	return am
g:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	am = aP
	goto t
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4646(m, l0)
	a = m.M
	goto g
a:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aO == 0 {
		goto b
	}
	al = m.G1
	Fn4905(m)
	a = m.M
	Fn4633(m, al+44608, d, al+2676)
	a = m.M
	goto b
c:
	ay = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[33])))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if D == 0 {
		goto u
	}
	aA = m.T0[D].(func(*base.Module, int32, int32) int32)(m, e, C)
	a = m.M
	b = aA
v:
	if b == 0 {
		o = e
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	G = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[31])))
	q = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[34])))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aC, q, aD)
	a = m.M
	if j == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		f = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
	f = j
j:
	aH = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[35])))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if L == 0 {
		goto x
	}
	aJ = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	g = aJ
y:
	if g == 0 {
		o = f
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = m.G43
	if aL == aM {
		goto z
	}
	k = b
	h = 0
	T = c | 4
	U = -2147483644
A:
	aQ = *(*int64)(unsafe.Add(a, uint32(v)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_rotl(aQ, int64(32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aN = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aN
	l = Fn4629(m, k, T, U)
	a = m.M
	if h == 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	ab = 599
	if l == 0 {
		d = ab
		goto a
	}
	ac = Fn4904(m, l0, l, c+28)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if ac == 1 {
		goto B
	}
	if ac != 0 {
		d = ab
		goto a
	}
	goto b
s:
	if l2 != 0 {
		goto C
	}
	d = 599
	goto a
r:
	ap = m.G5
	if l2 == ap {
		goto D
	}
	w = 583
	if l2 == 0 {
		d = w
		goto a
	}
	aq = m.G1
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+79133)
	a = m.M
	d = w
	goto a
D:
	x = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[31])))
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[32])))
	au = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, at, p, au)
	a = m.M
	if i == 0 {
		goto E
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		e = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y + 1
	e = i
	goto c
E:
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z == 0 {
		goto o
	}
	av = m.G11
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, z, aw)
	a = m.M
	if ax != 0 {
		goto F
	}
	d = 599
	goto a
o:
	A = Fn4636(m, p)
	a = m.M
	if A != 0 {
		e = A
		goto c
	}
	d = 599
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
C:
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < B {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = B + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	goto b
u:
	aB = m.Env.PyObject_GetAttr(m, e, C)
	a = m.M
	b = aB
	goto v
e:
	t = 599
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		d = t
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		d = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto a
h:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if b != 0 {
		goto e
	}
	d = 599
	goto a
w:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto H
	}
	aE = m.G11
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, I, aF)
	a = m.M
	if aG == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	J = Fn4636(m, q)
	a = m.M
	if J == 0 {
		goto e
	}
	f = J
	goto j
x:
	aK = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	g = aK
	goto y
z:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = P + 1
I:
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Q + 1
J:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto q
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	k = r
	h = s
	T = c
	U = 5
	goto A
B:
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
}
func Fn4987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, am, d, an, ao, v, ap, aq, ar, w, as, p, at, i, x, y int32
	var au, av, aw, z, A, e, ax, B, ay, C, az, aA, b, D, E, F int32
	var aB, q, aC, j, G, H, aD, aE, aF, I, f, aG, J, aH, K, aI int32
	var aJ, g, L, N, aK, aL, r, s, O, P, Q, R, k, h, S, T int32
	var l, U, V, W, X, Y, Z, aa, ab, ac, ad, n, ae, af, o, ag int32
	var ah, t, ai, aj, c, aM, ak, aN, al int32
	u = 0
	am = m.G0
	d = am - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	an = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch an {
	case 0:
		goto r
	case 1:
		goto s
	default:
		al = u
	}
t:
	m.G0 = d + 16
	return al
g:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = aN
	goto t
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4646(m, l0)
	a = m.M
	goto g
a:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aM == 0 {
		goto b
	}
	ak = m.G1
	Fn4905(m)
	a = m.M
	Fn4633(m, ak+35875, c, ak+2676)
	a = m.M
	goto b
c:
	ax = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[33])))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if C == 0 {
		goto u
	}
	az = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, B)
	a = m.M
	b = az
v:
	if b == 0 {
		o = e
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto i
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[31])))
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[34])))
	aC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aB, q, aC)
	a = m.M
	if j == 0 {
		goto w
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		f = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	f = j
j:
	aG = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[36])))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if K == 0 {
		goto x
	}
	aI = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	g = aI
y:
	if g == 0 {
		o = f
		goto h
	}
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
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = m.G43
	if aK == aL {
		goto z
	}
	k = b
	h = 0
	S = d + 8
	T = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	l = Fn4629(m, k, S, T)
	a = m.M
	if h == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aa = 611
	if l == 0 {
		c = aa
		goto a
	}
	ab = Fn4904(m, l0, l, d+12)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if ab == 1 {
		goto B
	}
	if ab != 0 {
		c = aa
		goto a
	}
	goto b
s:
	if l2 != 0 {
		goto C
	}
	c = 611
	goto a
r:
	ao = m.G5
	if l2 == ao {
		goto D
	}
	v = 602
	if l2 == 0 {
		c = v
		goto a
	}
	ap = m.G1
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.Env.PyErr_SetString(m, ar, ap+79133)
	a = m.M
	c = v
	goto a
D:
	w = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[31])))
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[32])))
	at = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, as, p, at)
	a = m.M
	if i == 0 {
		goto E
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < x {
		e = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = x + 1
	e = i
	goto c
E:
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == 0 {
		goto o
	}
	au = m.G11
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_GivenExceptionMatches(m, y, av)
	a = m.M
	if aw != 0 {
		goto F
	}
	c = 611
	goto a
o:
	z = Fn4636(m, p)
	a = m.M
	if z != 0 {
		e = z
		goto c
	}
	c = 611
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
C:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < A {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = A + 1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	goto b
u:
	aA = m.Env.PyObject_GetAttr(m, e, B)
	a = m.M
	b = aA
	goto v
e:
	t = 611
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		c = t
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = t
	goto a
h:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if b != 0 {
		goto e
	}
	c = 611
	goto a
w:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto H
	}
	aD = m.G11
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, H, aE)
	a = m.M
	if aF == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	I = Fn4636(m, q)
	a = m.M
	if I == 0 {
		goto e
	}
	f = I
	goto j
x:
	aJ = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	g = aJ
	goto y
z:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = O + 1
I:
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto q
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	k = r
	h = s
	S = d + 4
	T = 2
	goto A
B:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
}
func Fn4989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, am, d, an, ao, v, ap, aq, ar, w, as, p, at, i, x, y int32
	var au, av, aw, z, A, e, ax, B, ay, C, az, aA, b, D, E, F int32
	var aB, q, aC, j, G, H, aD, aE, aF, I, f, aG, J, aH, K, aI int32
	var aJ, g, L, N, aK, aL, r, s, O, P, Q, R, k, h, S, T int32
	var l, U, V, W, X, Y, Z, aa, ab, ac, ad, n, ae, af, o, ag int32
	var ah, t, ai, aj, c, aM, ak, aN, al int32
	u = 0
	am = m.G0
	d = am - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	an = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch an {
	case 0:
		goto r
	case 1:
		goto s
	default:
		al = u
	}
t:
	m.G0 = d + 16
	return al
g:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = aN
	goto t
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4646(m, l0)
	a = m.M
	goto g
a:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aM == 0 {
		goto b
	}
	ak = m.G1
	Fn4905(m)
	a = m.M
	Fn4633(m, ak+93706, c, ak+2676)
	a = m.M
	goto b
c:
	ax = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[33])))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if C == 0 {
		goto u
	}
	az = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, B)
	a = m.M
	b = az
v:
	if b == 0 {
		o = e
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto i
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[31])))
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[34])))
	aC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aB, q, aC)
	a = m.M
	if j == 0 {
		goto w
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		f = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	f = j
j:
	aG = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[37])))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if K == 0 {
		goto x
	}
	aI = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	g = aI
y:
	if g == 0 {
		o = f
		goto h
	}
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
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = m.G43
	if aK == aL {
		goto z
	}
	k = b
	h = 0
	S = d + 8
	T = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	l = Fn4629(m, k, S, T)
	a = m.M
	if h == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aa = 623
	if l == 0 {
		c = aa
		goto a
	}
	ab = Fn4904(m, l0, l, d+12)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if ab == 1 {
		goto B
	}
	if ab != 0 {
		c = aa
		goto a
	}
	goto b
s:
	if l2 != 0 {
		goto C
	}
	c = 623
	goto a
r:
	ao = m.G5
	if l2 == ao {
		goto D
	}
	v = 614
	if l2 == 0 {
		c = v
		goto a
	}
	ap = m.G1
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.Env.PyErr_SetString(m, ar, ap+79133)
	a = m.M
	c = v
	goto a
D:
	w = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[31])))
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[32])))
	at = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, as, p, at)
	a = m.M
	if i == 0 {
		goto E
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < x {
		e = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = x + 1
	e = i
	goto c
E:
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == 0 {
		goto o
	}
	au = m.G11
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_GivenExceptionMatches(m, y, av)
	a = m.M
	if aw != 0 {
		goto F
	}
	c = 623
	goto a
o:
	z = Fn4636(m, p)
	a = m.M
	if z != 0 {
		e = z
		goto c
	}
	c = 623
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
C:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < A {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = A + 1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	goto b
u:
	aA = m.Env.PyObject_GetAttr(m, e, B)
	a = m.M
	b = aA
	goto v
e:
	t = 623
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		c = t
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = t
	goto a
h:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if b != 0 {
		goto e
	}
	c = 623
	goto a
w:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto H
	}
	aD = m.G11
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, H, aE)
	a = m.M
	if aF == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	I = Fn4636(m, q)
	a = m.M
	if I == 0 {
		goto e
	}
	f = I
	goto j
x:
	aJ = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	g = aJ
	goto y
z:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = O + 1
I:
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto q
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	k = r
	h = s
	S = d + 4
	T = 2
	goto A
B:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
}
func Fn5196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 94566
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30796
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+124823, b)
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
	Fn5133(m, aa+94520, 64, aa+2109)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 94566
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+124823, b+32)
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
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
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
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn5180(m, l3, C, b+64, b+80, l2, g, ah+94566)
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
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn5180(m, l3, C, b+64, b+80, l2, g, ac+94566)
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
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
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
		goto w
	}
	goto b
	goto b
}
func Fn5500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, p, ad, q, r, w, s, x, ae, y, af, z, ag, A, ah int32
	var B, e, ai, aj, C, ak, al, am, t, an, u, D, v, E, ao, F int32
	var ap, aq, ar, G, as, at, au, f, av, aw, ax, c, ay, H, az, g int32
	var I, J, h, K, L, N, O, aA, i, P, aB, Q, aC, aD, R, j int32
	var aE, aF, aG, k, S, T, l, U, V, n, W, X, o, Y, Z, aa int32
	var d int32
	var ab, aH, aI int64
	_, _ = ax, aG
	ac = m.G0
	b = ac - 112
	m.G0 = b
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	p = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	aH = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 76190
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 30796
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, f+124823, b)
	a = m.M
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aa = m.G1
	Fn5252(m, aa+76156, 186, aa+2253)
	a = m.M
	d = 0
b:
	m.G0 = b + 112
	return d
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if k == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 76190
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 30796
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, j+124823, b+32)
	a = m.M
	goto d
c:
	ay = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < H {
		goto q
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = H + 1
q:
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if g == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if h == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto n
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aA = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if i == 0 {
		d = aA
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	aB = m.G5
	if 1073741823 < P {
		d = aB
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	aC = m.G5
	if Q != 0 {
		d = aC
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aD = m.G5
	d = aD
	goto b
j:
	if l2 != 2 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	ao = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < F {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = F + 1
t:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = m.G30
	G = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < G {
		goto u
	}
	as = m.G30
	*(*int32)(unsafe.Add(a, uint32(as))) = G + 1
u:
	at = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	au = m.G5
	c = au
	goto c
k:
	ae = m.G1
	y = 0
	af = Fn5469(m, l3, l1+l2<<2, b+64, b+96, l2, q, ae+76190, y)
	a = m.M
	if af < y {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z != 0 {
		e = z
		goto v
	}
	ag = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < A {
		goto w
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = A + 1
w:
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	e = B
v:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai != 0 {
		goto x
	}
	aj = m.G30
	C = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < C {
		goto y
	}
	ak = m.G30
	*(*int32)(unsafe.Add(a, uint32(ak))) = C + 1
y:
	al = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
x:
	if 1 < uint32(l2) {
		c = e
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if am == 0 {
		R = l2
		goto m
	}
	t = l2 + 1
	if t == 2 {
		c = e
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+96+t<<2)))
	if an == 0 {
		R = t
		goto m
	}
	c = e
	goto c
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	goto l
}
func Fn6438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, b, w, ah, o, p, x, q, y, r, ai, aj, z, ak, A, al int32
	var B, s, am, h, an, ao, ap, i, C, D, j, E, t, u, F, aq int32
	var G, ar, H, d, as, I, e, at, J, au, f, av, K, L, N, aw int32
	var ax, ay, k, O, P, Q, az, c, R, aA, aB, l, S, v, T, U int32
	var V, W, X, Y, Z, aa, ab, g, ac, ad, ae, af, n int32
	var aC int64
	_, _, _ = ap, av, ay
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	aC = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	if l3 == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 57025
	av = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	K = f + 6360
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	if l2 < 1 {
		goto t
	}
	L = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	if l2 < 1 {
		goto v
	}
	N = f + 30796
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, f+124823, b)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
d:
	Q = m.G1
	Fn6307(m, Q+56785, 105, Q+1716)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
j:
	if c == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto f
	}
	v = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		U = v
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto f
	}
	U = T
y:
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if l == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		g = Y
		goto m
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	g = aa
m:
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
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		n = g
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = g
	goto e
z:
	az = m.Env.PyObject_GetAttr(m, e, I)
	a = m.M
	c = az
	goto j
b:
	as = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[45])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if J == 0 {
		goto z
	}
	au = m.T0[J].(func(*base.Module, int32, int32) int32)(m, e, I)
	a = m.M
	c = au
	goto j
g:
	switch l2 + -1 {
	case 0:
		t = 0
		goto o
	case 1:
		goto A
	default:
		goto q
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
h:
	r = 0
	ai = m.G1
	aj = Fn6420(m, l3, l1+l2<<2, b+56, r, b+72, l2, o, ai+57025, r)
	a = m.M
	if aj < r {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z != 0 {
		s = z
		goto B
	}
	ak = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < A {
		goto C
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = A + 1
C:
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	s = B
B:
	if l2 != 0 {
		d = s
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am != 0 {
		d = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 57025
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 125401
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, h+124823, b+32)
	a = m.M
	goto c
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < y {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	goto h
p:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < x {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = x + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	if t != 0 {
		d = t
		goto b
	}
	aq = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < G {
		goto G
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = G + 1
G:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	d = H
	goto b
A:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	t = j
	goto o
r:
	K = f + 7330
	goto s
t:
	L = 1
	goto u
v:
	N = f + 125401
	goto w
k:
	ab = m.G1
	Fn6307(m, ab+56785, 116, ab+1716)
	a = m.M
	g = 0
	goto m
}
func Fn6439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, q, ae, r, s, y, t, z, u, af, ag, A, ah, B, ai int32
	var C, e, aj, ak, D, al, am, an, v, ao, w, E, x, F, ap, f int32
	var aq, G, ar, H, g, as, at, au, c, av, I, aw, h, J, K, i int32
	var L, N, O, P, ax, j, Q, ay, R, az, aA, S, k, aB, aC, aD int32
	var l, T, U, n, V, W, o, X, Y, p, Z, aa, ab, d int32
	var ac, aE, aF int64
	_, _ = au, aD
	ad = m.G0
	b = ad - 112
	m.G0 = b
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	q = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	aE = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 58895
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30796
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, g+124823, b)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	ab = m.G1
	Fn6307(m, ab+58822, 118, ab+1716)
	a = m.M
	d = 0
b:
	m.G0 = b + 112
	return d
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 58895
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 30796
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, k+124823, b+32)
	a = m.M
	goto d
c:
	av = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < I {
		goto r
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = I + 1
r:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto h
	}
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
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto i
	}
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
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ax = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		d = ax
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = m.G5
	if 1073741823 < Q {
		d = ay
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	az = m.G5
	if R != 0 {
		d = az
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aA = m.G5
	d = aA
	goto b
j:
	if l2 != 2 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	ap = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(ap)))
	if f < 1073741824 {
		goto u
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
o:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	c = H
	goto c
k:
	u = 0
	af = m.G1
	ag = Fn6420(m, l3, l1+l2<<2, b+64, u, b+96, l2, r, af+58895, u)
	a = m.M
	if ag < u {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A != 0 {
		e = A
		goto v
	}
	ah = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < B {
		goto w
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = B + 1
w:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	e = C
v:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj != 0 {
		goto x
	}
	ak = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < D {
		goto y
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = D + 1
y:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
x:
	if 1 < uint32(l2) {
		c = e
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if an == 0 {
		S = l2
		goto m
	}
	v = l2 + 1
	if v == 2 {
		c = e
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b+96+v<<2)))
	if ao == 0 {
		S = v
		goto m
	}
	c = e
	goto c
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	goto k
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	goto l
u:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	if f == 1073741823 {
		goto o
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = f + 2
	goto o
}
func Fn6516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 75865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30796
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+124823, b)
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
	Fn6470(m, aa+75835, 34, aa+2550)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 75865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+124823, b+32)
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
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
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
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn6510(m, l3, C, b+64, b+80, l2, g, ah+75865)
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
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn6510(m, l3, C, b+64, b+80, l2, g, ac+75865)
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
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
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
		goto w
	}
	goto b
	goto b
}
func Fn6517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 75823
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30796
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+124823, b)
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
	Fn6470(m, aa+75793, 48, aa+2550)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 75823
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+124823, b+32)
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
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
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
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn6510(m, l3, C, b+64, b+80, l2, g, ah+75823)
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
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn6510(m, l3, C, b+64, b+80, l2, g, ac+75823)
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
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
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
		goto w
	}
	goto b
	goto b
}
func Fn6518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 7167
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30796
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+124823, b)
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
	Fn6470(m, aa+7137, 62, aa+2550)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 7167
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+124823, b+32)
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
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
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
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn6510(m, l3, C, b+64, b+80, l2, g, ah+7167)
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
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn6510(m, l3, C, b+64, b+80, l2, g, ac+7167)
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
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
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
		goto w
	}
	goto b
	goto b
}
func Fn6736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, v, ag, o, p, w, q, x, ah, ai, y, aj, z, ak, A int32
	var r, al, h, am, an, ao, i, B, C, j, D, s, t, E, ap, F int32
	var aq, G, d, ar, H, e, as, I, at, f, au, J, K, L, av, aw int32
	var ax, k, N, O, P, ay, c, Q, az, aA, l, R, u, S, T, U int32
	var V, W, X, Y, Z, aa, g, ab, ac, ad, ae, n int32
	var aB int64
	_, _, _ = ao, au, ax
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aB = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 88875
	au = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	J = f + 6360
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	if l2 < 1 {
		goto t
	}
	K = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	if l2 < 1 {
		goto v
	}
	L = f + 30796
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, f+124823, b)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
d:
	P = m.G1
	Fn6553(m, P+88749, 183, P+2799)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
j:
	if c == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto f
	}
	u = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		T = u
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto f
	}
	T = S
y:
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if l == 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		g = X
		goto m
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	g = Z
m:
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
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		n = g
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = g
	goto e
z:
	ay = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	c = ay
	goto j
b:
	ar = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[56])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if I == 0 {
		goto z
	}
	at = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, H)
	a = m.M
	c = at
	goto j
g:
	switch l2 + -1 {
	case 0:
		s = 0
		goto o
	case 1:
		goto A
	default:
		goto q
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
h:
	ah = m.G1
	ai = Fn6710(m, l3, l1+l2<<2, b+56, b+72, l2, o, ah+88875)
	a = m.M
	if ai < 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y != 0 {
		r = y
		goto B
	}
	aj = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < z {
		goto C
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = z + 1
C:
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	r = A
B:
	if l2 != 0 {
		d = r
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al != 0 {
		d = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 88875
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 125401
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, h+124823, b+32)
	a = m.M
	goto c
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	goto h
p:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	if s != 0 {
		d = s
		goto b
	}
	ap = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < F {
		goto G
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = F + 1
G:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	d = G
	goto b
A:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	s = j
	goto o
r:
	J = f + 7330
	goto s
t:
	K = 1
	goto u
v:
	L = f + 125401
	goto w
k:
	aa = m.G1
	Fn6553(m, aa+88749, 184, aa+2799)
	a = m.M
	g = 0
	goto m
}
func Fn6891(m *base.Module, l0 int32) {
	a := m.M
	var al, am, an, ao, ap, aq, ar, b, w, x, c, y, z, d, A, B int32
	var e, C, D, f, E, F, g, G, H, h, I, J, i, K, L, j int32
	var N, O, k, P, Q, l, R, S, n, T, U, o, V, W, p, X int32
	var Y, q, Z, aa, r, ab, ac, s, ad, ae, t, af, ag, u, ah, ai int32
	var as, aj, v, at, ak, au int32
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+196))
	if am == 0 {
		goto a
	}
	an = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if an != 0 {
		goto a
	}
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if aq != ao+4291 {
		goto a
	}
	ar = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ar != 0 {
		goto u
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	as = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[58])))
	if 7 < v {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if at != 84 {
		goto v
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[58]))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(ak+965044+v<<2+1188))) = l0
	return
u:
	return
v:
	au = *(*int32)(unsafe.Add(a, uint32(aj)+160))
	m.T0[au].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto u
}
func Fn6988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, r, A, ad, B, C, ae, l, D, af, i, s int32
	var E, t, F, G, H, I, j, J, u, v, w, ag, ah, x, K, ai int32
	var y, L, aj, N, O, c, ak, al, am, an, ao, n, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, o, V, W, aI, aJ, k, X, p, e, aK int32
	var aL, aM, aN, aO, q, Y, Z, b int32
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
	if base.F64_ge(aP, aQ) == 0 {
		goto b
	}
	return 1
a:
	return b
f:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if e != 0 {
		goto l
	}
	return -1
d:
	return int32(uint32(p^-1) >> 31)
e:
	if k != 0 {
		goto m
	}
	return 1
b:
	return 0
n:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aI - aJ
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if d != 0 {
		goto o
	}
	return -1
j:
	ae = m.G36
	if h != ae {
		goto p
	}
	l = 1
	if l0 == l1 {
		b = l
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = m.G36
	if D != af {
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != s {
		goto r
	}
	j = int32(uint32(i) >> 3)
s:
	if j == 0 {
		b = l
		goto a
	}
	if j == 1 {
		goto n
	}
	J = j<<2 + 8
	u = l0 + J
	v = l1 + J
	w = j
t:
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
		goto t
	}
	k = x
	goto e
k:
	ac = m.G36
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(r) {
		goto u
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ge(f, base.F64_convert_i32_s(ad*(A-r&3))) == 0 {
		goto b
	}
	b = A
	goto a
u:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto v
	}
	if base.F64_ge(f, float64(0)) == 0 {
		goto b
	}
	return 1
v:
	B = r & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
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
w:
	if B == 0 {
		goto b
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
p:
	ap = m.G17
	if h != ap {
		goto x
	}
	if l0 != l1 {
		goto y
	}
	return 1
q:
	ai = m.G35
	if D != ai {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto z
	}
	L = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_le(g, base.F64_convert_i32_s(aj*(L-y&3))) != 0 {
		b = L
		goto a
	}
	goto b
r:
	E = 3
	t = i & E
	F = s & E
	if !(uint32(t) <= uint32(F)) {
		p = -1
		goto d
	}
	if !(uint32(F) <= uint32(t)) {
		p = 1
		goto d
	}
	G = 3
	H = int32(uint32(i) >> (uint(G) % 32))
	I = (H - int32(uint32(s)>>(uint(G)%32))) * (1 - t)
	if I != 0 {
		p = I
		goto d
	}
	j = H
	goto s
z:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto A
	}
	if base.F64_le(g, float64(0)) == 0 {
		goto b
	}
	b = l
	goto a
A:
	N = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto B
	}
	O = 1
	if uint32(O) < uint32(N) {
		goto b
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		b = O
		goto a
	}
C:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if c != 0 {
		goto D
	}
	return -1
B:
	if N == 0 {
		b = l
		goto a
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto C
D:
	ak = m.G31
	if c == ak {
		goto g
	}
	al = m.G30
	if c == al {
		goto g
	}
	am = m.G5
	if c != am {
		goto E
	}
g:
	an = m.G31
	n = base.B2i32(c == an)
F:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		b = n
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return n
E:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	n = ao
	goto F
x:
	at = m.G37
	if h != at {
		goto G
	}
	if l0 != l1 {
		goto H
	}
	return 1
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G17
	if aq != ar {
		goto c
	}
	R = -1
	S = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if S != R {
		goto I
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		b = R
		goto a
	}
I:
	return int32(uint32(S^-1) >> 31)
G:
	ay = m.G38
	if h != ay {
		goto c
	}
	if l0 != l1 {
		goto J
	}
	return 1
H:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G37
	if T == au {
		av = Fn6994(m, l0, l1)
		a = m.M
		return av
	}
	aw = m.G38
	if T != aw {
		goto c
	}
	ax = Fn6995(m, l0, l1)
	a = m.M
	return ax
J:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G38
	if U == az {
		aA = Fn6996(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G37
	if U != aB {
		goto c
	}
	aC = Fn6997(m, l0, l1)
	a = m.M
	return aC
o:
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
	o = base.B2i32(d == aG)
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		b = o
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = o
	goto a
K:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	o = aH
	goto L
m:
	if i&2 != 0 {
		goto M
	}
	X = k
N:
	p = X
	goto d
M:
	X = 0 - k
	goto N
l:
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
		goto O
	}
i:
	aN = m.G31
	q = base.B2i32(e == aN)
P:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		b = q
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return q
O:
	aO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	q = aO
	goto P
}
func Fn7236(m *base.Module, l0 int32) {
	a := m.M
	var al, am, an, ao, ap, aq, ar, b, w, x, c, y, z, d, A, B int32
	var e, C, D, f, E, F, g, G, H, h, I, J, i, K, L, j int32
	var N, O, k, P, Q, l, R, S, n, T, U, o, V, W, p, X int32
	var Y, q, Z, aa, r, ab, ac, s, ad, ae, t, af, ag, u, ah, ai int32
	var as, aj, v, at, ak, au int32
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+196))
	if am == 0 {
		goto a
	}
	an = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if an != 0 {
		goto a
	}
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if aq != ao+4453 {
		goto a
	}
	ar = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ar != 0 {
		goto u
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	as = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[59])))
	if 7 < v {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if at != 88 {
		goto v
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[59]))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(ak+966500+v<<2+2100))) = l0
	return
u:
	return
v:
	au = *(*int32)(unsafe.Add(a, uint32(aj)+160))
	m.T0[au].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto u
}
func Fn8158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, av, d, e, aw, ax, E, ay, az, aA, aB, F, u, aC, G, aD int32
	var aE, c, H, aF, aG, I, J, K, k, aH, L, aI, p, q, r, v int32
	var N, O, P, aJ, aK, w, Q, R, n, b, h, i, aL, aM, S, aN int32
	var x, T, y, U, V, z, A, W, X, aO, aP, aQ, Y, Z, aa, ab int32
	var aR, B, ac, s, ad, ae, l, af, ag, aS, aT, o, ah, ai, aj, ak int32
	var al, am, C, an, ao, t, ap, aq, f, g, ar, as, j, aU, at, aV int32
	var au int32
	D = 0
	av = m.G0
	d = av - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aw {
	case 0:
		goto r
	case 1:
		goto s
	default:
		au = D
	}
t:
	m.G0 = d + 16
	return au
h:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = aV
	goto t
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7992(m, l0)
	a = m.M
	goto h
a:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aU == 0 {
		goto d
	}
	at = m.G1
	Fn8127(m)
	a = m.M
	Fn7979(m, at+73993, j, at+2741)
	a = m.M
	goto d
b:
	if f == 0 {
		j = g
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		j = g
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		j = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = g
	goto a
c:
	i = n
u:
	if h != 0 {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = m.G20
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL != aM {
		goto w
	}
	if S <= i {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aN+i<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if T < 1073741824 {
		V = T
		z = x
		goto i
	}
	A = x
j:
	B = i + 1
	ac = A
x:
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	if s == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
y:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	o = m.Env.PyObject_VectorcallMethod(m, aT, d+4, int32(-2147483647), ag)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aj = 152
	if o == 0 {
		f = b
		g = aj
		goto b
	}
	ak = Fn8126(m, l0, o, d+12)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if ak == 1 {
		goto m
	}
	if ak != 0 {
		f = b
		g = aj
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < an {
		goto n
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ao
	if ao != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	i = B
	goto u
o:
	w = 151
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		f = k
		g = w
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		f = k
		g = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
	g = w
	goto b
s:
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = P
	if l2 == P {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	n = aK
	b = O
	h = aJ
	goto c
r:
	ax = m.G5
	if l2 == ax {
		goto A
	}
	E = 150
	if l2 == 0 {
		j = E
		goto a
	}
	ay = m.G1
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+79133)
	a = m.M
	j = E
	goto a
A:
	aB = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[61])))
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if G == 0 {
		goto B
	}
	aD = m.T0[G].(func(*base.Module, int32, int32) int32)(m, u, F)
	a = m.M
	c = aD
C:
	if c != 0 {
		goto D
	}
	j = 151
	goto a
B:
	aE = m.Env.PyObject_GetAttr(m, u, F)
	a = m.M
	c = aE
	goto C
D:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = m.G20
	if H == aF {
		goto E
	}
	aG = m.G21
	if H != aG {
		goto F
	}
E:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I <= 1073741823 {
		goto G
	}
	n = 0
	b = c
	h = 0
	goto c
p:
	if 1073741823 < v {
		n = p
		b = q
		h = r
		goto c
	}
	N = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		n = p
		b = q
		h = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = p
	b = q
	h = r
	goto c
F:
	k = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if k == 0 {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	if L == 0 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	p = -1
	q = k
	r = L
	v = aI
	goto p
G:
	J = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	K = 0
	p = K
	q = c
	r = K
	v = J
	goto p
z:
	f = O
	g = 152
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		goto d
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = ab + 1
	goto d
v:
	W = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if W != 0 {
		B = i
		ac = W
		goto x
	}
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto e
	}
	aO = m.G22
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = Fn8015(m, X, aP)
	a = m.M
	if aQ != 0 {
		goto H
	}
	f = b
	g = 151
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
	A = z
	goto j
w:
	if S <= i {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+i<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		A = y
		goto j
	}
	V = U
	z = y
	goto i
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
	goto m
}
func Fn8566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, r, A, ad, B, C, c, ae, af, ag, ah, ai int32
	var l, D, E, aj, n, F, ak, i, s, G, t, H, I, J, K, j int32
	var L, u, v, w, al, am, x, N, an, y, O, ao, P, Q, d, ap int32
	var aq, ar, as, at, o, R, S, au, av, aw, T, U, ax, ay, V, az int32
	var aA, aB, aC, aD, W, aE, aF, aG, aH, e, aI, aJ, aK, aL, aM, p int32
	var X, Y, b, aN, aO, k, Z, q int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G35
	if h != aa {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G35
	if z != ab {
		goto j
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_le(aP, aQ) == 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(q < 1)
e:
	if k != 0 {
		goto k
	}
	return 1
b:
	return 0
l:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aN - aO
	goto e
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if e != 0 {
		goto m
	}
	return -1
i:
	aj = m.G36
	if h != aj {
		goto n
	}
	n = 1
	if l0 == l1 {
		b = n
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = m.G36
	if F != ak {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != s {
		goto p
	}
	j = int32(uint32(i) >> 3)
q:
	if j == 0 {
		b = n
		goto a
	}
	if j == 1 {
		goto l
	}
	L = j<<2 + 8
	u = l0 + L
	v = l1 + L
	w = j
r:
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
		goto r
	}
	k = x
	goto e
j:
	ac = m.G36
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(r) {
		goto s
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_le(f, base.F64_convert_i32_s(ad*(A-r&3))) == 0 {
		goto b
	}
	b = A
	goto a
s:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto t
	}
	if base.F64_le(f, float64(0)) == 0 {
		goto b
	}
	return 1
t:
	B = r & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto u
	}
	C = 1
	if uint32(C) < uint32(B) {
		goto b
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		b = C
		goto a
	}
v:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if c != 0 {
		goto w
	}
	return -1
u:
	if B == 0 {
		return 1
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto v
w:
	ae = m.G31
	if c == ae {
		goto f
	}
	af = m.G30
	if c == af {
		goto f
	}
	ag = m.G5
	if c != ag {
		goto x
	}
f:
	ah = m.G31
	l = base.B2i32(c == ah)
y:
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
x:
	ai = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ai
	goto y
n:
	au = m.G17
	if h != au {
		goto z
	}
	if l0 != l1 {
		goto A
	}
	return 1
o:
	an = m.G35
	if F != an {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto B
	}
	O = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ge(g, base.F64_convert_i32_s(ao*(O-y&3))) != 0 {
		b = O
		goto a
	}
	goto b
p:
	G = 3
	t = i & G
	H = s & G
	if !(uint32(t) <= uint32(H)) {
		q = -1
		goto d
	}
	if !(uint32(H) <= uint32(t)) {
		q = 1
		goto d
	}
	I = 3
	J = int32(uint32(i) >> (uint(I) % 32))
	K = (J - int32(uint32(s)>>(uint(I)%32))) * (1 - t)
	if K != 0 {
		q = K
		goto d
	}
	j = J
	goto q
B:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto C
	}
	if base.F64_ge(g, float64(0)) == 0 {
		goto b
	}
	b = n
	goto a
C:
	P = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto D
	}
	Q = 1
	if uint32(Q) < uint32(P) {
		b = Q
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto b
	}
E:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if d != 0 {
		goto F
	}
	return -1
D:
	if P == 0 {
		goto b
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		b = n
		goto a
	}
	goto E
F:
	ap = m.G31
	if d == ap {
		goto g
	}
	aq = m.G30
	if d == aq {
		goto g
	}
	ar = m.G5
	if d != ar {
		goto G
	}
g:
	as = m.G31
	o = base.B2i32(d == as)
H:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		b = o
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return o
G:
	at = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	o = at
	goto H
z:
	ay = m.G37
	if h != ay {
		goto I
	}
	if l0 != l1 {
		goto J
	}
	return 1
A:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = m.G17
	if av != aw {
		goto c
	}
	T = -1
	U = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if U != T {
		goto K
	}
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax != 0 {
		b = T
		goto a
	}
K:
	return base.B2i32(U < 1)
I:
	aD = m.G38
	if h != aD {
		goto c
	}
	if l0 != l1 {
		goto L
	}
	return 1
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G37
	if V == az {
		aA = Fn8569(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G38
	if V != aB {
		goto c
	}
	aC = Fn8570(m, l0, l1)
	a = m.M
	return aC
L:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = m.G38
	if W == aE {
		aF = Fn8571(m, l0, l1)
		a = m.M
		return aF
	}
	aG = m.G37
	if W != aG {
		goto c
	}
	aH = Fn8572(m, l0, l1)
	a = m.M
	return aH
m:
	aI = m.G31
	if e == aI {
		goto h
	}
	aJ = m.G30
	if e == aJ {
		goto h
	}
	aK = m.G5
	if e != aK {
		goto M
	}
h:
	aL = m.G31
	p = base.B2i32(e == aL)
N:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		b = p
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = p
	goto a
M:
	aM = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	p = aM
	goto N
k:
	if i&2 != 0 {
		goto O
	}
	Z = k
P:
	q = Z
	goto d
O:
	Z = 0 - k
	goto P
}
func Fn9075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, D, ai, g, o, E, p, F, aj, ak, q, G, r, s, t int32
	var H, I, u, J, v, al, K, L, am, an, w, N, x, O, ao, P int32
	var ap, aq, Q, y, z, R, ar, S, T, A, d, e, as, at, au, av int32
	var U, B, V, C, W, h, aw, ax, ay, c, X, i, Y, Z, aa, ab int32
	var f, j, az, aA, aB, k, ac, ad, l, ae, af, ag, n int32
	var aC int64
	_, _ = ay, aB
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aC = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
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
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 95816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30796
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, h+124823, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	ag = m.G1
	Fn8873(m, ag+95117, 618, ag+775)
	a = m.M
	n = 0
f:
	m.G0 = b + 96
	return n
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 95816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 30796
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, j+124823, b+32)
	a = m.M
	goto c
n:
	f = d + 2
	goto a
o:
	f = d + 3
	goto a
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		n = c
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		n = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = c
	goto f
h:
	if l2 != 2 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto b
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+87)))
	if ak&4 == 0 {
		goto s
	}
	q = l2 << 2
	G = l1 + q
	r = b + 64 + q
	s = 0
t:
	t = s << 2
	H = *(*int32)(unsafe.Add(a, uint32(l3+16+t)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if I == 0 {
		goto u
	}
	u = r + 4
	J = I
	v = b + 80 + q
v:
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if al == H {
		goto w
	}
	K = 4
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L != 0 {
		u = u + K
		J = L
		v = v + K
		goto v
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	am = m.G1
	an = Fn8998(m, H, b+64, r, b+92, am+95816)
	a = m.M
	switch an + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto x
	}
k:
	P = s + 1
	if P != g {
		s = P
		goto t
	}
y:
	if 1 < l2 {
		goto b
	}
	Q = (2 - l2) & 3
	if Q == 0 {
		A = l2
		goto z
	}
	y = l2
	z = b + 80 + l2<<2
	R = Q
A:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if ar == 0 {
		f = y
		goto a
	}
	S = y + 1
	T = R + -1
	if T != 0 {
		y = S
		z = z + 4
		R = T
		goto A
	}
	A = S
z:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = A
	e = b + 80 + A<<2
B:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as == 0 {
		f = d
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if at != 0 {
		goto C
	}
	f = d + 1
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	goto i
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	goto j
s:
	ap = m.G1
	aq = Fn9000(m, l3, b+64, b+80, l2, g, ap+95816, 1)
	a = m.M
	if aq < 0 {
		goto c
	}
	goto y
x:
	x = *(*int32)(unsafe.Add(a, uint32(G+t)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
F:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+80+ao<<2))) = x
	goto k
w:
	w = *(*int32)(unsafe.Add(a, uint32(G+t)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	goto k
C:
	au = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if au == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if av == 0 {
		goto o
	}
	U = d + 4
	if U != 2 {
		d = U
		e = e + 16
		goto B
	}
	goto b
	goto b
}
func Fn9628(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, r, A, ad, B, C, ae, l, D, af, i, s int32
	var E, t, F, G, H, I, j, J, u, v, w, ag, ah, x, K, ai int32
	var y, L, aj, N, O, c, ak, al, am, an, ao, n, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, o, V, W, aI, aJ, k, X, p, e, aK int32
	var aL, aM, aN, aO, q, Y, Z, b int32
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
	if base.F64_ge(aP, aQ) == 0 {
		goto b
	}
	return 1
a:
	return b
f:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if e != 0 {
		goto l
	}
	return -1
d:
	return int32(uint32(p^-1) >> 31)
e:
	if k != 0 {
		goto m
	}
	return 1
b:
	return 0
n:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aI - aJ
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if d != 0 {
		goto o
	}
	return -1
j:
	ae = m.G36
	if h != ae {
		goto p
	}
	l = 1
	if l0 == l1 {
		b = l
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = m.G36
	if D != af {
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != s {
		goto r
	}
	j = int32(uint32(i) >> 3)
s:
	if j == 0 {
		b = l
		goto a
	}
	if j == 1 {
		goto n
	}
	J = j<<2 + 8
	u = l0 + J
	v = l1 + J
	w = j
t:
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
		goto t
	}
	k = x
	goto e
k:
	ac = m.G36
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(r) {
		goto u
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ge(f, base.F64_convert_i32_s(ad*(A-r&3))) == 0 {
		goto b
	}
	b = A
	goto a
u:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto v
	}
	if base.F64_ge(f, float64(0)) == 0 {
		goto b
	}
	return 1
v:
	B = r & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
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
w:
	if B == 0 {
		goto b
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
p:
	ap = m.G17
	if h != ap {
		goto x
	}
	if l0 != l1 {
		goto y
	}
	return 1
q:
	ai = m.G35
	if D != ai {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto z
	}
	L = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_le(g, base.F64_convert_i32_s(aj*(L-y&3))) != 0 {
		b = L
		goto a
	}
	goto b
r:
	E = 3
	t = i & E
	F = s & E
	if !(uint32(t) <= uint32(F)) {
		p = -1
		goto d
	}
	if !(uint32(F) <= uint32(t)) {
		p = 1
		goto d
	}
	G = 3
	H = int32(uint32(i) >> (uint(G) % 32))
	I = (H - int32(uint32(s)>>(uint(G)%32))) * (1 - t)
	if I != 0 {
		p = I
		goto d
	}
	j = H
	goto s
z:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto A
	}
	if base.F64_le(g, float64(0)) == 0 {
		goto b
	}
	b = l
	goto a
A:
	N = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto B
	}
	O = 1
	if uint32(O) < uint32(N) {
		goto b
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		b = O
		goto a
	}
C:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if c != 0 {
		goto D
	}
	return -1
B:
	if N == 0 {
		b = l
		goto a
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto C
D:
	ak = m.G31
	if c == ak {
		goto g
	}
	al = m.G30
	if c == al {
		goto g
	}
	am = m.G5
	if c != am {
		goto E
	}
g:
	an = m.G31
	n = base.B2i32(c == an)
F:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		b = n
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return n
E:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	n = ao
	goto F
x:
	at = m.G37
	if h != at {
		goto G
	}
	if l0 != l1 {
		goto H
	}
	return 1
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G17
	if aq != ar {
		goto c
	}
	R = -1
	S = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if S != R {
		goto I
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		b = R
		goto a
	}
I:
	return int32(uint32(S^-1) >> 31)
G:
	ay = m.G38
	if h != ay {
		goto c
	}
	if l0 != l1 {
		goto J
	}
	return 1
H:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G37
	if T == au {
		av = Fn9629(m, l0, l1)
		a = m.M
		return av
	}
	aw = m.G38
	if T != aw {
		goto c
	}
	ax = Fn9630(m, l0, l1)
	a = m.M
	return ax
J:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G38
	if U == az {
		aA = Fn9631(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G37
	if U != aB {
		goto c
	}
	aC = Fn9632(m, l0, l1)
	a = m.M
	return aC
o:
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
	o = base.B2i32(d == aG)
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		b = o
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = o
	goto a
K:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	o = aH
	goto L
m:
	if i&2 != 0 {
		goto M
	}
	X = k
N:
	p = X
	goto d
M:
	X = 0 - k
	goto N
l:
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
		goto O
	}
i:
	aN = m.G31
	q = base.B2i32(e == aN)
P:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		b = q
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return q
O:
	aO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	q = aO
	goto P
}
func Fn9662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, n, b, aB, aC, L, aD, aE, aF, e, N, aG, aH, aI, o, aJ int32
	var aK, O, P, p, aL, Q, q, R, S, T, aM, f, B, c, aN, U int32
	var aO, C, V, D, W, X, E, F, Y, i, G, Z, aa, aP, aQ, aR int32
	var j, ab, ac, ad, ae, af, ag, r, ah, ai, s, aj, ak, al, l, am int32
	var aS, aT, aU, aV, k, aW, aX, an, H, I, ao, aY, aZ, ap, aq, a0 int32
	var t, ar, as, at, au, u, v, w, x, y, z, av, aw, g, h, ax int32
	var ay, d, J, a1, az, A, K int32
	_ = aI
	aA = m.G0
	n = aA - 16
	m.G0 = n
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto q
	case 1:
		goto r
	default:
		K = 0
	}
i:
	m.G0 = n + 16
	return K
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9221(m, l0)
	a = m.M
	K = A
	goto i
a:
	J = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a1 == J {
		A = J
		goto b
	}
	az = m.G1
	Fn9526(m)
	a = m.M
	Fn9193(m, az+33882, d, az+967)
	a = m.M
	A = J
	goto b
c:
	if g == 0 {
		d = h
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		d = h
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		d = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = h
	goto a
j:
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < av {
		g = x
		h = y
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	if aw != 0 {
		g = x
		h = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	g = x
	h = y
	goto c
e:
	if w == 0 {
		g = u
		h = v
		goto c
	}
	x = u
	y = v
	z = w
	goto j
k:
	u = 0
	v = at
	w = au
	goto e
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	if s == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	al = 1158
	l = m.G1
	am = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[64])))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[66])))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	k = Fn9198(m, l+832612, am, aS, b, aT, aU, aV)
	a = m.M
	if k == am {
		at = al
		au = r
		goto k
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[68])))
	an = 0
	H = m.Env.PyObject_CallObject(m, aX, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = H
	if H == an {
		u = k
		v = al
		w = r
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ao {
		ap = I
		aq = H
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ao + 1
	aY = *(*int32)(unsafe.Add(a, uint32(k)+56))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ap = aZ
	aq = aY
s:
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	a0 = m.G2
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = a0 + 5784
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = k
	goto i
d:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		A = ad
		goto b
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	A = af
	goto b
n:
	Z = m.T0[G].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Z != 0 {
		ag = Y
		r = i
		ah = Z
		ai = G
		goto l
	}
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		j = i
		goto d
	}
	aP = m.G22
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn9243(m, aa, aQ)
	a = m.M
	if aR != 0 {
		goto t
	}
	at = 1161
	au = i
	goto k
h:
	aN = m.G20
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B != aN {
		goto u
	}
	if U <= f {
		j = c
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(aO+f<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if V < 1073741824 {
		X = V
		E = C
		goto o
	}
	F = C
p:
	ag = f + 1
	r = c
	ah = F
	ai = 0
	goto l
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	if l2 != 0 {
		goto v
	}
	u = R
	v = 1158
	w = q
	goto e
q:
	aC = m.G5
	if l2 == aC {
		goto w
	}
	L = 1158
	if l2 == 0 {
		d = L
		goto a
	}
	aD = m.G1
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+34698)
	a = m.M
	d = L
	goto a
w:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(n))) = N + 117654
		aG = m.G27
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, N+11197, n)
		a = m.M
		d = 1161
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = m.G20
	if o == aJ {
		goto x
	}
	aK = m.G21
	if o != aK {
		goto y
	}
x:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		f = O
		B = o
		c = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
	f = O
	B = o
	c = e
	goto h
y:
	p = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if p == 0 {
		d = 1161
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if Q != 0 {
		Y = -1
		i = p
		G = Q
		goto n
	}
	x = 0
	y = 1161
	z = p
	goto j
v:
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if T != 0 {
		Y = S
		i = q
		G = T
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = S
	B = aM
	c = q
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
	F = E
	goto p
u:
	if U <= f {
		j = c
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+f<<2+16)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		F = D
		goto p
	}
	X = W
	E = D
	goto o
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	j = i
	goto d
}
func Fn10156(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, av, b, e, aw, v, f, ax, F, w, G, x, H, ay, c, k int32
	var d, az, I, aA, J, aB, aC, h, aD, aE, aF, K, p, L, N, O int32
	var P, Q, R, y, i, S, aG, T, aH, aI, l, U, aJ, aK, aL, q int32
	var V, W, X, aM, Y, aN, z, Z, aa, A, ab, ac, B, ad, aO, ae int32
	var af, C, ag, ah, D, ai, aj, E, ak, al, am, an, n, aP, aQ, aR int32
	var aS, aT, aU, r, s, ao, ap, o, t, aq, ar, u, as, at, au, j int32
	g = 0
	av = m.G0
	b = av - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	e = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(e)+92))
	v = aw
n:
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	if f == 0 {
		goto o
	}
	ax = m.G5
	if f != ax {
		goto p
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if F != 0 {
		v = F
		goto n
	}
	w = 0
	c = w
	k = w
	d = w
q:
	az = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[69])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if J == 0 {
		goto r
	}
	aB = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, I)
	a = m.M
	h = aB
s:
	if h != 0 {
		goto t
	}
	Fn10093(m, 0)
	a = m.M
	aD = m.G4
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = Fn10158(m, e, aE)
	a = m.M
	if aF != 0 {
		goto u
	}
	Fn10159(m, e, c, k, d)
	a = m.M
	o = 76
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if u == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	au = m.G1
	Fn10104(m, au+64063, o, au+1990)
	a = m.M
	j = 0
a:
	m.G0 = b + 32
	return j
p:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
v:
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
w:
	ay = m.Env.PyException_GetTraceback(m, f)
	a = m.M
	c = x
	k = f
	d = ay
	goto q
r:
	aC = m.Env.PyObject_GetAttr(m, l0, I)
	a = m.M
	h = aC
	goto s
u:
	y = m.G1
	Fn10104(m, y+64063, 76, y+1990)
	a = m.M
	Fn10160(m, e, b+28, b+24, b+20)
	a = m.M
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10161(m, i, b+16, b+12, b+8)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[70])))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if T == 0 {
		goto x
	}
	aH = m.T0[T].(func(*base.Module, int32, int32) int32)(m, l0, S)
	a = m.M
	l = aH
y:
	if l != 0 {
		goto z
	}
	U = 0
	Fn10093(m, U)
	a = m.M
	aJ = m.G4
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = Fn10158(m, i, aK)
	a = m.M
	if aL == U {
		goto A
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+88))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = V
	if q == V {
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
	aM = m.G30
	Y = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < Y {
		goto B
	}
	aN = m.G30
	*(*int32)(unsafe.Add(a, uint32(aN))) = Y + 1
B:
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ac
	if ac != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	aO = m.G30
	if 1073741823 < ad {
		n = aO
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ae
	af = m.G30
	if ae == 0 {
		am = B
		an = af
		goto k
	}
	n = af
c:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn10159(m, i, aP, aQ, aR)
	a = m.M
	Fn10159(m, e, c, k, d)
	a = m.M
	j = n
	goto a
t:
	K = *(*int32)(unsafe.Add(a, uint32(e)+92))
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = k
	if p == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	if c == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if d == 0 {
		j = h
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		j = h
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		j = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = h
	goto a
x:
	aI = m.Env.PyObject_GetAttr(m, l0, S)
	a = m.M
	l = aI
	goto y
A:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn10159(m, i, aS, aT, aU)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn10159(m, e, c, k, d)
	a = m.M
	s = 79
	if r == 0 {
		o = s
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		o = s
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		o = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	o = s
	goto b
k:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	n = an
	goto c
z:
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ah
	if ah != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ai {
		goto m
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aj
	if aj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		n = l
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = al
	if al != 0 {
		n = l
		goto c
	}
	am = E
	an = l
	goto k
}
func Fn10465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, ae, b, af, o, p, r, ag, ah, f, i, ai, aj, ak, j, s int32
	var c, al, t, am, u, an, k, ao, ap, aq, v, w, ar, d, x, as int32
	var at, au, av, y, z, A, B, aw, C, ax, D, ay, az, aA, aB, E int32
	var F, G, aC, aD, l, H, I, J, K, L, N, O, P, aE, aF, Q int32
	var aG, aH, g, R, S, T, U, V, W, X, Y, Z, e, aa, h, ab int32
	var ac, ad, n int32
	var aI int64
	_, _ = ak, aq
	q = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	af = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	if l3 == q {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 75676
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 125401
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, k+124823, b)
	a = m.M
b:
	ad = m.G1
	Fn10270(m, ad+75497, 127, ad+1767)
	a = m.M
	n = 0
d:
	m.G0 = b + 64
	return n
g:
	x = 138
	if d == 0 {
		e = x
		goto a
	}
	as = m.G31
	if d == as {
		goto h
	}
	at = m.G30
	if d == at {
		goto h
	}
	au = m.G5
	if d != au {
		goto p
	}
h:
	av = m.G31
	z = base.B2i32(d == av)
q:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if z == 0 {
		goto r
	}
	aw = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[72])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ax)+76))
	if D == 0 {
		goto s
	}
	ay = m.G30
	az = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, c, C, ay)
	a = m.M
	E = az
t:
	if 0 <= E {
		goto u
	}
	e = 139
a:
	aa = m.G1
	Fn10270(m, aa+75497, e, aa+1767)
	a = m.M
	h = 0
j:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		n = h
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		n = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = h
	goto d
v:
	ar = m.Env.PyObject_GetAttr(m, c, t)
	a = m.M
	d = ar
	goto g
w:
	if f == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
c:
	al = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[72])))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if u == 0 {
		goto v
	}
	an = m.T0[u].(func(*base.Module, int32, int32) int32)(m, c, t)
	a = m.M
	d = an
	goto g
e:
	if l2 != 1 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < s {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = s + 1
	c = j
	goto c
f:
	ag = m.G1
	ah = Fn10443(m, l3, l1+l2<<2, b+56, b+52, l2, o, ag+75676)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah < 0 {
		goto w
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 75676
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 125401
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, i+124823, b+32)
	a = m.M
	goto b
n:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < r {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = r + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto f
k:
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	e = Y
	goto a
y:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		e = x
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	X = 138
	if W != 0 {
		e = X
		goto a
	}
	Y = X
	Z = d
	goto k
p:
	y = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if y < 0 {
		goto y
	}
	z = y
	goto q
r:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	Q = 142
	aG = m.G6
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	g = Fn10269(m, aH, b+60, -2147483647)
	a = m.M
	if g == P {
		e = Q
		goto a
	}
	R = 0
	Fn10303(m, g, R, R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		e = Q
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	U = 142
	if T == 0 {
		Y = U
		Z = g
		goto k
	}
	e = U
	goto a
s:
	aA = m.G30
	aB = m.Env.PyObject_SetAttr(m, c, C, aA)
	a = m.M
	E = aB
	goto t
u:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
z:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483647), G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if l == 0 {
		e = 140
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto m
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		h = L
		goto j
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	h = O
	goto j
}
func Fn10676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 88040
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30796
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+124823, b)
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
	Fn10622(m, aa+88005, 167, aa+1558)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 88040
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+124823, b+32)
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
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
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
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn10663(m, l3, C, b+64, b+80, l2, g, ah+88040)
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
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn10663(m, l3, C, b+64, b+80, l2, g, ac+88040)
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
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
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
		goto w
	}
	goto b
	goto b
}
func Fn10678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 88463
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30796
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+124823, b)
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
	Fn10622(m, aa+88363, 182, aa+1558)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 88463
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+124823, b+32)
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
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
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
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn10663(m, l3, C, b+64, b+80, l2, g, ah+88463)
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
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn10663(m, l3, C, b+64, b+80, l2, g, ac+88463)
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
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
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
		goto w
	}
	goto b
	goto b
}
func Fn10679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 6877
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30796
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+124823, b)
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
	Fn10622(m, aa+6775, 189, aa+1558)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 6877
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+124823, b+32)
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
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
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
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn10663(m, l3, C, b+64, b+80, l2, g, ah+6877)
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
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn10663(m, l3, C, b+64, b+80, l2, g, ac+6877)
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
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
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
		goto w
	}
	goto b
	goto b
}
func Fn10860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, A, ag, k, B, t, C, u, D, ah, ai, v, E, w, F int32
	var l, aj, ak, al, am, an, G, x, y, H, ao, I, J, z, f, g int32
	var ap, aq, ar, as, K, d, n, c, at, L, au, N, av, aw, O, o int32
	var P, Q, R, S, T, U, V, h, W, X, e, p, Y, Z, i, q int32
	var ax, ay, az, r, aa, ab, s, ac, ad, ae, j int32
	var aA int64
	_, _ = al, az
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aA = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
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
	B = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 12287
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+124823, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ae = m.G1
	Fn10708(m, ae+12200, 289, ae+1833)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 12287
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30796
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+124823, b+32)
	a = m.M
	goto b
q:
	i = f + 2
	goto a
r:
	i = f + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = 0
	c = m.Env.PyList_New(m, n)
	a = m.M
	if c == n {
		goto s
	}
	at = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[83])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(au)+76))
	if N == 0 {
		goto t
	}
	av = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, d, L, c)
	a = m.M
	O = av
u:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if O < 0 {
		goto v
	}
	if 1073741823 < o {
		goto k
	}
	P = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		h = Q
		goto g
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	h = S
g:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		e = h
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		e = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = h
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		j = e
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		j = e
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = e
	goto d
l:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto w
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
x:
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if ao == 0 {
		i = x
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
	f = z
	g = b + 72 + z<<2
y:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap == 0 {
		i = f
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aq != 0 {
		goto z
	}
	i = f + 1
	goto a
n:
	am = m.G1
	an = Fn10815(m, l3, B, b+56, b+72, l2, k, am+12287)
	a = m.M
	if an < 0 {
		goto b
	}
	goto l
i:
	if l2 != 2 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	ah = m.G1
	ai = Fn10815(m, l3, B, b+56, b+72, l2, k, ah+12287)
	a = m.M
	if ai < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
z:
	ar = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ar == 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if as == 0 {
		goto r
	}
	K = f + 4
	if K != 2 {
		f = K
		g = g + 16
		goto y
	}
	goto e
s:
	V = m.G1
	Fn10708(m, V+12200, 290, V+1833)
	a = m.M
	if d == 0 {
		e = n
		goto h
	}
	h = n
	goto g
t:
	aw = m.Env.PyObject_SetAttr(m, d, L, c)
	a = m.M
	O = aw
	goto u
v:
	if 1073741823 < o {
		goto m
	}
	T = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	U = m.G1
	Fn10708(m, U+12200, 290, U+1833)
	a = m.M
	h = 0
	goto g
}
func Fn10863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, A, ag, k, B, t, C, u, D, ah, ai, v, E, w, F int32
	var l, aj, ak, al, am, an, G, x, y, H, ao, I, J, z, f, g int32
	var ap, aq, ar, as, K, d, n, c, at, L, au, N, av, aw, O, o int32
	var P, Q, R, S, T, U, V, h, W, X, e, p, Y, Z, i, q int32
	var ax, ay, az, r, aa, ab, s, ac, ad, ae, j int32
	var aA int64
	_, _ = al, az
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aA = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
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
	B = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 12287
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+124823, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ae = m.G1
	Fn10708(m, ae+12235, 302, ae+1833)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 12287
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30796
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+124823, b+32)
	a = m.M
	goto b
q:
	i = f + 2
	goto a
r:
	i = f + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = 0
	c = m.Env.PyList_New(m, n)
	a = m.M
	if c == n {
		goto s
	}
	at = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[83])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(au)+76))
	if N == 0 {
		goto t
	}
	av = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, d, L, c)
	a = m.M
	O = av
u:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if O < 0 {
		goto v
	}
	if 1073741823 < o {
		goto k
	}
	P = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		h = Q
		goto g
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	h = S
g:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		e = h
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		e = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = h
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		j = e
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		j = e
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = e
	goto d
l:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto w
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
x:
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if ao == 0 {
		i = x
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
	f = z
	g = b + 72 + z<<2
y:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap == 0 {
		i = f
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aq != 0 {
		goto z
	}
	i = f + 1
	goto a
n:
	am = m.G1
	an = Fn10815(m, l3, B, b+56, b+72, l2, k, am+12287)
	a = m.M
	if an < 0 {
		goto b
	}
	goto l
i:
	if l2 != 2 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	ah = m.G1
	ai = Fn10815(m, l3, B, b+56, b+72, l2, k, ah+12287)
	a = m.M
	if ai < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
z:
	ar = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ar == 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if as == 0 {
		goto r
	}
	K = f + 4
	if K != 2 {
		f = K
		g = g + 16
		goto y
	}
	goto e
s:
	V = m.G1
	Fn10708(m, V+12235, 303, V+1833)
	a = m.M
	if d == 0 {
		e = n
		goto h
	}
	h = n
	goto g
t:
	aw = m.Env.PyObject_SetAttr(m, d, L, c)
	a = m.M
	O = aw
	goto u
v:
	if 1073741823 < o {
		goto m
	}
	T = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	U = m.G1
	Fn10708(m, U+12235, 303, U+1833)
	a = m.M
	h = 0
	goto g
}
func Fn11118(m *base.Module, l0 int32) {
	a := m.M
	var al, am, an, ao, ap, aq, ar, b, w, x, c, y, z, d, A, B int32
	var e, C, D, f, E, F, g, G, H, h, I, J, i, K, L, j int32
	var N, O, k, P, Q, l, R, S, n, T, U, o, V, W, p, X int32
	var Y, q, Z, aa, r, ab, ac, s, ad, ae, t, af, ag, u, ah, ai int32
	var as, aj, v, at, ak, au int32
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+196))
	if am == 0 {
		goto a
	}
	an = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if an != 0 {
		goto a
	}
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if aq != ao+6838 {
		goto a
	}
	ar = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ar != 0 {
		goto u
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	as = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[84])))
	if 7 < v {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if at != 84 {
		goto v
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[84]))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(ak+995844+v<<2+2828))) = l0
	return
u:
	return
v:
	au = *(*int32)(unsafe.Add(a, uint32(aj)+160))
	m.T0[au].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto u
}
func Fn11310(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, r, A, ad, B, C, ae, l, D, af, i, s int32
	var E, t, F, G, H, I, j, J, u, v, w, ag, ah, x, K, ai int32
	var y, L, aj, N, O, c, ak, al, am, an, ao, n, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, o, V, W, aI, aJ, k, X, p, e, aK int32
	var aL, aM, aN, aO, q, Y, Z, b int32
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
	if base.F64_ge(aP, aQ) == 0 {
		goto b
	}
	return 1
a:
	return b
f:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if e != 0 {
		goto l
	}
	return -1
d:
	return int32(uint32(p^-1) >> 31)
e:
	if k != 0 {
		goto m
	}
	return 1
b:
	return 0
n:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aI - aJ
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if d != 0 {
		goto o
	}
	return -1
j:
	ae = m.G36
	if h != ae {
		goto p
	}
	l = 1
	if l0 == l1 {
		b = l
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = m.G36
	if D != af {
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != s {
		goto r
	}
	j = int32(uint32(i) >> 3)
s:
	if j == 0 {
		b = l
		goto a
	}
	if j == 1 {
		goto n
	}
	J = j<<2 + 8
	u = l0 + J
	v = l1 + J
	w = j
t:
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
		goto t
	}
	k = x
	goto e
k:
	ac = m.G36
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(r) {
		goto u
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ge(f, base.F64_convert_i32_s(ad*(A-r&3))) == 0 {
		goto b
	}
	b = A
	goto a
u:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto v
	}
	if base.F64_ge(f, float64(0)) == 0 {
		goto b
	}
	return 1
v:
	B = r & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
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
w:
	if B == 0 {
		goto b
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
p:
	ap = m.G17
	if h != ap {
		goto x
	}
	if l0 != l1 {
		goto y
	}
	return 1
q:
	ai = m.G35
	if D != ai {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto z
	}
	L = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_le(g, base.F64_convert_i32_s(aj*(L-y&3))) != 0 {
		b = L
		goto a
	}
	goto b
r:
	E = 3
	t = i & E
	F = s & E
	if !(uint32(t) <= uint32(F)) {
		p = -1
		goto d
	}
	if !(uint32(F) <= uint32(t)) {
		p = 1
		goto d
	}
	G = 3
	H = int32(uint32(i) >> (uint(G) % 32))
	I = (H - int32(uint32(s)>>(uint(G)%32))) * (1 - t)
	if I != 0 {
		p = I
		goto d
	}
	j = H
	goto s
z:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto A
	}
	if base.F64_le(g, float64(0)) == 0 {
		goto b
	}
	b = l
	goto a
A:
	N = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto B
	}
	O = 1
	if uint32(O) < uint32(N) {
		goto b
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		b = O
		goto a
	}
C:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if c != 0 {
		goto D
	}
	return -1
B:
	if N == 0 {
		b = l
		goto a
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto C
D:
	ak = m.G31
	if c == ak {
		goto g
	}
	al = m.G30
	if c == al {
		goto g
	}
	am = m.G5
	if c != am {
		goto E
	}
g:
	an = m.G31
	n = base.B2i32(c == an)
F:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		b = n
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return n
E:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	n = ao
	goto F
x:
	at = m.G37
	if h != at {
		goto G
	}
	if l0 != l1 {
		goto H
	}
	return 1
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G17
	if aq != ar {
		goto c
	}
	R = -1
	S = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if S != R {
		goto I
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		b = R
		goto a
	}
I:
	return int32(uint32(S^-1) >> 31)
G:
	ay = m.G38
	if h != ay {
		goto c
	}
	if l0 != l1 {
		goto J
	}
	return 1
H:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G37
	if T == au {
		av = Fn11313(m, l0, l1)
		a = m.M
		return av
	}
	aw = m.G38
	if T != aw {
		goto c
	}
	ax = Fn11314(m, l0, l1)
	a = m.M
	return ax
J:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G38
	if U == az {
		aA = Fn11315(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G37
	if U != aB {
		goto c
	}
	aC = Fn11316(m, l0, l1)
	a = m.M
	return aC
o:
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
	o = base.B2i32(d == aG)
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		b = o
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = o
	goto a
K:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	o = aH
	goto L
m:
	if i&2 != 0 {
		goto M
	}
	X = k
N:
	p = X
	goto d
M:
	X = 0 - k
	goto N
l:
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
		goto O
	}
i:
	aN = m.G31
	q = base.B2i32(e == aN)
P:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		b = q
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return q
O:
	aO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	q = aO
	goto P
}
func Fn11729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, b, A, ah, k, B, q, C, r, D, s, ai, aj, t, E, u int32
	var F, l, ak, al, am, v, an, ao, G, w, x, H, ap, I, J, y int32
	var e, f, aq, ar, as, at, K, au, L, h, c, av, N, aw, ax, g int32
	var O, P, ay, Q, az, R, aA, aB, z, S, T, U, V, W, d, X int32
	var Y, Z, aa, i, n, aC, aD, aE, o, ab, ac, p, ad, ae, af, j int32
	var aF int64
	_, _ = am, aE
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	aF = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto m
	case 1:
		goto i
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 37854
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+124823, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	af = m.G1
	Fn11585(m, af+37810, 113, af+1119)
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
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 37854
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30796
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, n+124823, b+32)
	a = m.M
	goto b
p:
	i = e + 2
	goto a
q:
	i = e + 3
	goto a
e:
	au = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[87])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if N == 0 {
		goto r
	}
	aw = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	g = aw
s:
	if g != 0 {
		goto t
	}
	V = 114
u:
	W = m.G1
	Fn11585(m, W+37810, V, W+1119)
	a = m.M
	d = 0
g:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if h == 0 {
		j = d
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		j = d
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = d
	goto d
k:
	G = (2 - l2) & 3
	if G == 0 {
		y = l2
		goto v
	}
	w = l2
	x = b + 72 + l2<<2
	H = G
w:
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if ap == 0 {
		i = w
		goto a
	}
	I = w + 1
	J = H + -1
	if J != 0 {
		w = I
		x = x + 4
		H = J
		goto w
	}
	y = I
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
x:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if aq == 0 {
		i = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ar != 0 {
		goto y
	}
	i = e + 1
	goto a
m:
	v = 0
	an = m.G1
	ao = Fn11713(m, l3, B, b+56, v, b+72, l2, k, an+37854, v)
	a = m.M
	if ao < v {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = 0
	ai = m.G1
	aj = Fn11713(m, l3, B, b+56, s, b+72, l2, k, ai+37854, s)
	a = m.M
	if aj < s {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
y:
	as = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if as == 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if at == 0 {
		goto q
	}
	K = e + 4
	if K != 2 {
		e = K
		f = f + 16
		goto x
	}
	goto e
r:
	ax = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	g = ax
	goto s
t:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h != g {
		goto D
	}
	ay = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[88])))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if R == 0 {
		goto E
	}
	aA = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	z = aA
F:
	if z != 0 {
		d = z
		goto g
	}
	V = 115
	goto u
D:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		d = S
		goto g
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	d = U
	goto g
E:
	aB = m.Env.PyObject_GetAttr(m, c, Q)
	a = m.M
	z = aB
	goto F
}
func Fn12175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, ak, b, s, t, f, al, q, r, u, v, w, am, x, an, e int32
	var y, z, A, B, C, D, E, F, j, G, c, H, I, ao, ap, d int32
	var J, K, k, aq, ar, as, at, l, au, av, aw, L, N, O, P, Q int32
	var R, S, ax, ay, az, n, T, U, V, W, X, Y, Z, aa, ab, g int32
	var ac, h, ad, ae, af, ag, o, aA, aB, aC, ah, ai, aj, i int32
	var aD int64
	_, _ = aw, aC
	p = 0
	ak = m.G0
	b = ak - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	s = 1
	if s < l2 {
		goto o
	}
	t = s
p:
	f = m.Env.PyTuple_FromArray(m, l1+4, t+-1)
	a = m.M
	if f == 0 {
		i = p
		goto b
	}
	al = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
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
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = u + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
q:
	v = 1
	if l2 < v {
		goto s
	}
	w = v
t:
	am = m.G1
	x = 0
	an = Fn12121(m, l3, l1+l2<<2, b+56, 0, b+52, w, q, am+37886, x)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if an < x {
		goto u
	}
	if 0 < l2 {
		c = e
		goto c
	}
	y = (1 - l2) & 7
	if y == 0 {
		D = l2
		goto v
	}
	z = l2
	A = y
w:
	if e == 0 {
		goto g
	}
	B = z + 1
	C = A + -1
	if C != 0 {
		z = B
		A = C
		goto w
	}
	D = B
v:
	if uint32(l2+6) < 7 {
		c = e
		goto c
	}
	E = D + -1
x:
	if e == 0 {
		goto g
	}
	F = E + 8
	if F != 0 {
		E = F
		goto x
	}
	c = e
c:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
y:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ap, b+56, int32(-2147483647), I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	k = 445
	if d == 0 {
		g = k
		goto d
	}
	aq = m.G31
	if d == aq {
		goto i
	}
	ar = m.G30
	if d == ar {
		goto i
	}
	as = m.G5
	if d != as {
		goto z
	}
i:
	at = m.G31
	P = base.B2i32(d == at)
A:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if P != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
B:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483646), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if n != 0 {
		goto C
	}
	g = 446
d:
	ac = m.G1
	Fn11952(m, ac+37872, g, ac+1743)
	a = m.M
	h = 0
l:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		i = h
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = h
b:
	m.G0 = b + 64
	return i
o:
	t = l2
	goto p
a:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aj = m.G1
	Fn11952(m, aj+37872, 444, aj+1743)
	a = m.M
	i = p
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 37886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 125401
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+124823, b+32)
	a = m.M
	goto a
D:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		g = k
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		g = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = k
	goto d
z:
	O = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if O < 0 {
		goto D
	}
	P = O
	goto A
u:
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
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 37886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 125401
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+124823, b)
	a = m.M
	goto a
f:
	if l2 < 1 {
		goto E
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	c = j
	goto c
s:
	w = l2
	goto t
e:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		h = X
		goto l
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	h = Z
	goto l
C:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto e
}
func Fn12454(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, r, A, ad, B, C, c, ae, af, ag, ah, ai int32
	var l, D, E, aj, n, F, ak, i, s, G, t, H, I, J, K, j int32
	var L, u, v, w, al, am, x, N, an, y, O, ao, P, Q, d, ap int32
	var aq, ar, as, at, o, R, S, au, av, aw, T, U, ax, ay, V, az int32
	var aA, aB, aC, aD, W, aE, aF, aG, aH, e, aI, aJ, aK, aL, aM, p int32
	var X, Y, b, aN, aO, k, Z, q int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G35
	if h != aa {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G35
	if z != ab {
		goto j
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_le(aP, aQ) == 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(q < 1)
e:
	if k != 0 {
		goto k
	}
	return 1
b:
	return 0
l:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aN - aO
	goto e
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if e != 0 {
		goto m
	}
	return -1
i:
	aj = m.G36
	if h != aj {
		goto n
	}
	n = 1
	if l0 == l1 {
		b = n
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = m.G36
	if F != ak {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != s {
		goto p
	}
	j = int32(uint32(i) >> 3)
q:
	if j == 0 {
		b = n
		goto a
	}
	if j == 1 {
		goto l
	}
	L = j<<2 + 8
	u = l0 + L
	v = l1 + L
	w = j
r:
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
		goto r
	}
	k = x
	goto e
j:
	ac = m.G36
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(r) {
		goto s
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_le(f, base.F64_convert_i32_s(ad*(A-r&3))) == 0 {
		goto b
	}
	b = A
	goto a
s:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto t
	}
	if base.F64_le(f, float64(0)) == 0 {
		goto b
	}
	return 1
t:
	B = r & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto u
	}
	C = 1
	if uint32(C) < uint32(B) {
		goto b
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		b = C
		goto a
	}
v:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if c != 0 {
		goto w
	}
	return -1
u:
	if B == 0 {
		return 1
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto v
w:
	ae = m.G31
	if c == ae {
		goto f
	}
	af = m.G30
	if c == af {
		goto f
	}
	ag = m.G5
	if c != ag {
		goto x
	}
f:
	ah = m.G31
	l = base.B2i32(c == ah)
y:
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
x:
	ai = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ai
	goto y
n:
	au = m.G17
	if h != au {
		goto z
	}
	if l0 != l1 {
		goto A
	}
	return 1
o:
	an = m.G35
	if F != an {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto B
	}
	O = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ge(g, base.F64_convert_i32_s(ao*(O-y&3))) != 0 {
		b = O
		goto a
	}
	goto b
p:
	G = 3
	t = i & G
	H = s & G
	if !(uint32(t) <= uint32(H)) {
		q = -1
		goto d
	}
	if !(uint32(H) <= uint32(t)) {
		q = 1
		goto d
	}
	I = 3
	J = int32(uint32(i) >> (uint(I) % 32))
	K = (J - int32(uint32(s)>>(uint(I)%32))) * (1 - t)
	if K != 0 {
		q = K
		goto d
	}
	j = J
	goto q
B:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto C
	}
	if base.F64_ge(g, float64(0)) == 0 {
		goto b
	}
	b = n
	goto a
C:
	P = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto D
	}
	Q = 1
	if uint32(Q) < uint32(P) {
		b = Q
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto b
	}
E:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if d != 0 {
		goto F
	}
	return -1
D:
	if P == 0 {
		goto b
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		b = n
		goto a
	}
	goto E
F:
	ap = m.G31
	if d == ap {
		goto g
	}
	aq = m.G30
	if d == aq {
		goto g
	}
	ar = m.G5
	if d != ar {
		goto G
	}
g:
	as = m.G31
	o = base.B2i32(d == as)
H:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		b = o
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return o
G:
	at = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	o = at
	goto H
z:
	ay = m.G37
	if h != ay {
		goto I
	}
	if l0 != l1 {
		goto J
	}
	return 1
A:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = m.G17
	if av != aw {
		goto c
	}
	T = -1
	U = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if U != T {
		goto K
	}
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax != 0 {
		b = T
		goto a
	}
K:
	return base.B2i32(U < 1)
I:
	aD = m.G38
	if h != aD {
		goto c
	}
	if l0 != l1 {
		goto L
	}
	return 1
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G37
	if V == az {
		aA = Fn12455(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G38
	if V != aB {
		goto c
	}
	aC = Fn12456(m, l0, l1)
	a = m.M
	return aC
L:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = m.G38
	if W == aE {
		aF = Fn12457(m, l0, l1)
		a = m.M
		return aF
	}
	aG = m.G37
	if W != aG {
		goto c
	}
	aH = Fn12458(m, l0, l1)
	a = m.M
	return aH
m:
	aI = m.G31
	if e == aI {
		goto h
	}
	aJ = m.G30
	if e == aJ {
		goto h
	}
	aK = m.G5
	if e != aK {
		goto M
	}
h:
	aL = m.G31
	p = base.B2i32(e == aL)
N:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		b = p
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = p
	goto a
M:
	aM = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	p = aM
	goto N
k:
	if i&2 != 0 {
		goto O
	}
	Z = k
P:
	q = Z
	goto d
O:
	Z = 0 - k
	goto P
}
func Fn12548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, af, b, w, n, o, x, p, y, q, z, ag, ah, A, ai, B int32
	var aj, C, r, ak, al, D, am, an, ao, e, ap, aq, ar, f, E, F int32
	var G, s, H, I, g, J, K, t, u, L, as, N, at, O, v, au int32
	var P, av, aw, c, ax, ay, Q, h, R, S, T, U, i, V, W, d int32
	var az, X, Y, Z, aA, aB, aC, j, aa, ab, k, ac, ad, ae int32
	var aD, aE int64
	_, _, _ = ar, az, aC
	l = 0
	af = m.G0
	b = af - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	w = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	if l3 == l {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 22797
	az = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	X = d + 6360
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	if l2 < 1 {
		goto s
	}
	Y = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	if l2 < 1 {
		goto u
	}
	Z = d + 30796
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, d+124823, b)
	a = m.M
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	ae = m.G1
	Fn12493(m, ae+22702, 77, ae+874)
	a = m.M
b:
	m.G0 = b + 96
	return 0
c:
	ax = m.G57
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	Fn12541(m, ay)
	a = m.M
	Q = m.G1
	Fn12493(m, Q+22702, 96, Q+874)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto g
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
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
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if i == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
h:
	G = 1
	switch l2 + -1 {
	case 0:
		K = G
		t = l
		goto m
	case 1:
		I = G
		goto n
	case 2:
		goto w
	default:
		goto p
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if f == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
i:
	ag = m.G1
	ah = Fn12534(m, l3, l1+l2<<2, b+64, b+80, l2, n, ag+22797)
	a = m.M
	if ah < 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A != 0 {
		r = A
		goto x
	}
	ai = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < B {
		goto y
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = B + 1
y:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	r = C
x:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak != 0 {
		goto z
	}
	al = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < D {
		goto A
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = D + 1
A:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
z:
	if l2 != 0 {
		c = r
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ao != 0 {
		c = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 22797
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125401
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, e+124823, b+32)
	a = m.M
	goto d
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	goto i
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	goto j
o:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	goto k
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	if t != 0 {
		v = t
		goto F
	}
	as = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < N {
		goto G
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = N + 1
G:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	v = O
F:
	if K == 0 {
		c = v
		goto c
	}
	au = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < P {
		goto H
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = P + 1
H:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	c = v
	goto c
n:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	K = I
	t = g
	goto m
w:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	I = 0
	goto n
q:
	X = d + 7330
	goto r
s:
	Y = 1
	goto t
u:
	Z = d + 125401
	goto v
}
func Fn12566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, r, A, ad, B, C, c, ae, af, ag, ah, ai int32
	var l, D, E, aj, n, F, ak, i, s, G, t, H, I, J, K, j int32
	var L, u, v, w, al, am, x, N, an, y, O, ao, P, Q, d, ap int32
	var aq, ar, as, at, o, R, S, au, av, aw, T, U, ax, ay, V, az int32
	var aA, aB, aC, aD, W, aE, aF, aG, aH, e, aI, aJ, aK, aL, aM, p int32
	var X, Y, b, aN, aO, k, Z, q int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G35
	if h != aa {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G35
	if z != ab {
		goto j
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_le(aP, aQ) == 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(q < 1)
e:
	if k != 0 {
		goto k
	}
	return 1
b:
	return 0
l:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aN - aO
	goto e
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if e != 0 {
		goto m
	}
	return -1
i:
	aj = m.G36
	if h != aj {
		goto n
	}
	n = 1
	if l0 == l1 {
		b = n
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = m.G36
	if F != ak {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != s {
		goto p
	}
	j = int32(uint32(i) >> 3)
q:
	if j == 0 {
		b = n
		goto a
	}
	if j == 1 {
		goto l
	}
	L = j<<2 + 8
	u = l0 + L
	v = l1 + L
	w = j
r:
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
		goto r
	}
	k = x
	goto e
j:
	ac = m.G36
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(r) {
		goto s
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_le(f, base.F64_convert_i32_s(ad*(A-r&3))) == 0 {
		goto b
	}
	b = A
	goto a
s:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto t
	}
	if base.F64_le(f, float64(0)) == 0 {
		goto b
	}
	return 1
t:
	B = r & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto u
	}
	C = 1
	if uint32(C) < uint32(B) {
		goto b
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		b = C
		goto a
	}
v:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if c != 0 {
		goto w
	}
	return -1
u:
	if B == 0 {
		return 1
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto v
w:
	ae = m.G31
	if c == ae {
		goto f
	}
	af = m.G30
	if c == af {
		goto f
	}
	ag = m.G5
	if c != ag {
		goto x
	}
f:
	ah = m.G31
	l = base.B2i32(c == ah)
y:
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
x:
	ai = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ai
	goto y
n:
	au = m.G17
	if h != au {
		goto z
	}
	if l0 != l1 {
		goto A
	}
	return 1
o:
	an = m.G35
	if F != an {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto B
	}
	O = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ge(g, base.F64_convert_i32_s(ao*(O-y&3))) != 0 {
		b = O
		goto a
	}
	goto b
p:
	G = 3
	t = i & G
	H = s & G
	if !(uint32(t) <= uint32(H)) {
		q = -1
		goto d
	}
	if !(uint32(H) <= uint32(t)) {
		q = 1
		goto d
	}
	I = 3
	J = int32(uint32(i) >> (uint(I) % 32))
	K = (J - int32(uint32(s)>>(uint(I)%32))) * (1 - t)
	if K != 0 {
		q = K
		goto d
	}
	j = J
	goto q
B:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto C
	}
	if base.F64_ge(g, float64(0)) == 0 {
		goto b
	}
	b = n
	goto a
C:
	P = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto D
	}
	Q = 1
	if uint32(Q) < uint32(P) {
		b = Q
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto b
	}
E:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if d != 0 {
		goto F
	}
	return -1
D:
	if P == 0 {
		goto b
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		b = n
		goto a
	}
	goto E
F:
	ap = m.G31
	if d == ap {
		goto g
	}
	aq = m.G30
	if d == aq {
		goto g
	}
	ar = m.G5
	if d != ar {
		goto G
	}
g:
	as = m.G31
	o = base.B2i32(d == as)
H:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		b = o
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return o
G:
	at = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	o = at
	goto H
z:
	ay = m.G37
	if h != ay {
		goto I
	}
	if l0 != l1 {
		goto J
	}
	return 1
A:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = m.G17
	if av != aw {
		goto c
	}
	T = -1
	U = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if U != T {
		goto K
	}
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax != 0 {
		b = T
		goto a
	}
K:
	return base.B2i32(U < 1)
I:
	aD = m.G38
	if h != aD {
		goto c
	}
	if l0 != l1 {
		goto L
	}
	return 1
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G37
	if V == az {
		aA = Fn12573(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G38
	if V != aB {
		goto c
	}
	aC = Fn12574(m, l0, l1)
	a = m.M
	return aC
L:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = m.G38
	if W == aE {
		aF = Fn12575(m, l0, l1)
		a = m.M
		return aF
	}
	aG = m.G37
	if W != aG {
		goto c
	}
	aH = Fn12576(m, l0, l1)
	a = m.M
	return aH
m:
	aI = m.G31
	if e == aI {
		goto h
	}
	aJ = m.G30
	if e == aJ {
		goto h
	}
	aK = m.G5
	if e != aK {
		goto M
	}
h:
	aL = m.G31
	p = base.B2i32(e == aL)
N:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		b = p
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = p
	goto a
M:
	aM = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	p = aM
	goto N
k:
	if i&2 != 0 {
		goto O
	}
	Z = k
P:
	q = Z
	goto d
O:
	Z = 0 - k
	goto P
}
func Fn12669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, C, ai, k, D, s, E, t, F, u, aj, ak, v, G, w int32
	var H, l, al, am, an, x, ao, ap, I, y, z, J, aq, K, L, A int32
	var d, e, ar, as, at, au, N, av, c, O, P, aw, ax, ay, az, Q int32
	var B, R, S, T, U, aA, aB, n, aC, aD, g, V, W, h, X, f int32
	var o, Y, Z, aa, ab, i, p, aE, aF, aG, q, ac, ad, r, ae, af int32
	var ag, j int32
	var aH int64
	var aI float64
	_, _ = an, aG
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aH = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto i
	}
	D = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 6014
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+124823, b)
	a = m.M
d:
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
	Fn12603(m, ag+5983, 85, ag+2472)
	a = m.M
	j = 0
e:
	m.G0 = b + 80
	return j
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 6014
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30796
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+124823, b+32)
	a = m.M
	goto c
q:
	i = d + 2
	goto a
r:
	i = d + 3
	goto a
f:
	av = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[96])))
	if c == O {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G36
	if P != aw {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = ax & 1
k:
	if B == 0 {
		goto u
	}
s:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		f = R
		goto l
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	f = T
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if c == 0 {
		j = f
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		j = f
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		j = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = f
	goto e
m:
	I = (2 - l2) & 3
	if I == 0 {
		A = l2
		goto v
	}
	y = l2
	z = b + 72 + l2<<2
	J = I
w:
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	if aq == 0 {
		i = y
		goto a
	}
	K = y + 1
	L = J + -1
	if L != 0 {
		y = K
		z = z + 4
		J = L
		goto w
	}
	A = K
v:
	if uint32(l2+1) < 3 {
		goto f
	}
	d = A
	e = b + 72 + A<<2
x:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto y
	}
	i = d + 1
	goto a
n:
	x = 0
	ao = m.G1
	ap = Fn12643(m, l3, D, b+56, x, b+72, l2, k, ao+6014, x)
	a = m.M
	if ap < x {
		goto c
	}
	goto m
i:
	if l2 != 2 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto f
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = 0
	aj = m.G1
	ak = Fn12643(m, l3, D, b+56, u, b+72, l2, k, aj+6014, u)
	a = m.M
	if ak < u {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
y:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto r
	}
	N = d + 4
	if N != 2 {
		d = N
		e = e + 16
		goto x
	}
	goto f
b:
	X = m.G1
	Fn12603(m, X+5983, h, X+2472)
	a = m.M
	f = 0
	goto l
u:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	n = 88
	aC = m.G25
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	g = Fn12601(m, aD, b+60, -2147483647)
	a = m.M
	if g == U {
		h = n
		goto b
	}
	Fn12659(m, g)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		h = n
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = n
	goto b
t:
	ay = m.G35
	if P == ay {
		aI = *(*float64)(unsafe.Add(a, uint32(c)+8))
		B = base.F64_eq(aI, float64(0))
		goto k
	}
	az = m.Env.PyObject_RichCompare(m, c, O, int32(2))
	a = m.M
	Q = Fn12655(m, az)
	a = m.M
	if Q < 0 {
		h = 86
		goto b
	}
	B = Q
	goto k
}
func Fn12671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, B, ag, k, C, s, D, t, E, u, ah, ai, v, F, w int32
	var G, l, aj, ak, al, x, am, an, H, y, z, I, ao, J, K, A int32
	var d, e, ap, aq, ar, as, L, at, c, au, av, aw, N, O, P, Q int32
	var R, S, ax, ay, n, az, aA, g, T, U, h, V, f, o, W, X int32
	var Y, Z, i, p, aB, aC, aD, q, aa, ab, r, ac, ad, ae, j int32
	var aE int64
	_, _ = al, aD
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aE = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto i
	}
	C = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 64487
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+124823, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ae = m.G1
	Fn12603(m, ae+64456, 94, ae+2472)
	a = m.M
	j = 0
e:
	m.G0 = b + 80
	return j
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 64487
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30796
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+124823, b+32)
	a = m.M
	goto c
q:
	i = d + 2
	goto a
r:
	i = d + 3
	goto a
f:
	at = m.G31
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at == c {
		goto k
	}
	au = m.G30
	if c == au {
		goto k
	}
	av = m.G5
	if c != av {
		goto s
	}
k:
	aw = m.G31
	O = base.B2i32(c == aw)
t:
	if O != 0 {
		goto u
	}
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		f = P
		goto l
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	f = R
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if c == 0 {
		j = f
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		j = f
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		j = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = f
	goto e
m:
	H = (2 - l2) & 3
	if H == 0 {
		A = l2
		goto v
	}
	y = l2
	z = b + 72 + l2<<2
	I = H
w:
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	if ao == 0 {
		i = y
		goto a
	}
	J = y + 1
	K = I + -1
	if K != 0 {
		y = J
		z = z + 4
		I = K
		goto w
	}
	A = J
v:
	if uint32(l2+1) < 3 {
		goto f
	}
	d = A
	e = b + 72 + A<<2
x:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap == 0 {
		i = d
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aq != 0 {
		goto y
	}
	i = d + 1
	goto a
n:
	x = 0
	am = m.G1
	an = Fn12643(m, l3, C, b+56, x, b+72, l2, k, am+64487, x)
	a = m.M
	if an < x {
		goto c
	}
	goto m
i:
	if l2 != 2 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto f
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = 0
	ah = m.G1
	ai = Fn12643(m, l3, C, b+56, u, b+72, l2, k, ah+64487, u)
	a = m.M
	if ai < u {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
y:
	ar = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ar == 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if as == 0 {
		goto r
	}
	L = d + 4
	if L != 2 {
		d = L
		e = e + 16
		goto x
	}
	goto f
b:
	V = m.G1
	Fn12603(m, V+64456, h, V+2472)
	a = m.M
	f = 0
	goto l
s:
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= N {
		O = N
		goto t
	}
	h = 95
	goto b
u:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	n = 97
	az = m.G25
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	g = Fn12601(m, aA, b+60, -2147483647)
	a = m.M
	if g == S {
		h = n
		goto b
	}
	Fn12659(m, g)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		h = n
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = n
	goto b
}
func Fn12764(m *base.Module, l0 int32) {
	a := m.M
	var al, am, an, ao, ap, aq, ar, b, w, x, c, y, z, d, A, B int32
	var e, C, D, f, E, F, g, G, H, h, I, J, i, K, L, j int32
	var N, O, k, P, Q, l, R, S, n, T, U, o, V, W, p, X int32
	var Y, q, Z, aa, r, ab, ac, s, ad, ae, t, af, ag, u, ah, ai int32
	var as, aj, v, at, ak, au int32
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+196))
	if am == 0 {
		goto a
	}
	an = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if an != 0 {
		goto a
	}
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if aq != ao+7853 {
		goto a
	}
	ar = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ar != 0 {
		goto u
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	as = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[101])))
	if 7 < v {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if at != 84 {
		goto v
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[101]))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(ak+1008980+v<<2+2524))) = l0
	return
u:
	return
v:
	au = *(*int32)(unsafe.Add(a, uint32(aj)+160))
	m.T0[au].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto u
}
func Fn12838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, ak, b, D, E, c, F, r, s, G, t, H, u, I, J, K int32
	var al, L, am, N, O, v, w, an, x, y, d, e, ao, ap, aq, ar int32
	var P, z, Q, A, R, B, S, k, as, at, au, f, g, h, C, T int32
	var U, V, W, X, Y, Z, aa, i, l, av, aw, ax, n, ab, ac, o int32
	var ad, ae, p, af, ag, ah, ai, aj, j int32
	var ay, az int64
	_, _ = au, ax
	q = 0
	ak = m.G0
	b = ak - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = 3
	if D < l2 {
		goto m
	}
	E = D
n:
	c = m.Env.PyTuple_FromArray(m, l1+12, E+-3)
	a = m.M
	if c == 0 {
		j = q
		goto a
	}
	F = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto k
	}
	if r == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
o:
	J = 3
	if l2 < J {
		goto u
	}
	K = J
v:
	al = m.G1
	L = 0
	am = Fn12822(m, l3, l1+l2<<2, b+64, 0, b+80, K, r, al+40438, L)
	a = m.M
	if am < L {
		goto k
	}
	if 2 < l2 {
		goto b
	}
	N = 3
	O = l2 & N
	if O == N {
		y = l2
		goto w
	}
	v = b + 80 + l2<<2
	w = 0
x:
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if an == 0 {
		goto y
	}
	x = w + 1
	if O^x != 3 {
		v = v + 4
		w = x
		goto x
	}
	y = l2 + x
w:
	if uint32(l2) < 3 {
		goto b
	}
	d = y
	e = b + 80 + y<<2
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if ao == 0 {
		i = d
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ap != 0 {
		goto A
	}
	i = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 40438
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, l+124823, b+32)
	a = m.M
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aj = m.G1
	Fn12702(m, aj+40395, 91, aj+903)
	a = m.M
	j = q
a:
	m.G0 = b + 96
	return j
m:
	E = l2
	goto n
B:
	i = d + 2
	goto c
C:
	i = d + 3
	goto c
y:
	i = l2 + w
	goto c
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	C = Fn12839(m, f, g, h, c)
	a = m.M
	if f == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if g == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= Z {
		j = C
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		j = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = C
	goto a
j:
	if l2 < 3 {
		goto D
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto b
u:
	K = l2
	goto v
A:
	aq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aq == 0 {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ar == 0 {
		goto C
	}
	P = d + 4
	if P != 3 {
		d = P
		e = e + 16
		goto z
	}
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 40438
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+124823, b)
	a = m.M
	goto d
}
func Fn13232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ai, b, aj, s, t, z, u, ak, al, e, o, am, an, ao, p int32
	var A, f, B, ap, v, aq, h, C, q, ar, as, at, D, E, F, au int32
	var av, aw, G, c, H, ax, w, ay, i, I, J, az, aA, aB, K, g int32
	var d, j, L, N, O, P, Q, R, S, T, aC, U, aD, V, aE, aF int32
	var W, r, X, Y, Z, aa, ab, ac, ad, x, ae, k, l, af, ag, ah int32
	var n int32
	var aG int64
	_, _ = ao, at
	y = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	aj = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 125401
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, q+124823, b)
	a = m.M
b:
	ah = m.G1
	Fn13172(m, ah+103745, 109, ah+2284)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
d:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		n = k
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = k
	goto c
a:
	ad = m.G1
	Fn13172(m, ad+103745, 110, ad+2284)
	a = m.M
	x = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae == x {
		n = x
		goto c
	}
	k = x
	l = ae
	goto d
e:
	H = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[105])))
	w = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[107])))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ax, w, ay)
	a = m.M
	if i == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		g = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	g = i
i:
	d = Fn13230(m, c, g, 0)
	a = m.M
	if d != 0 {
		goto r
	}
	j = g
s:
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
	if j == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P == 0 {
		ac = j
		goto k
	}
	goto a
t:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto u
	}
	au = m.G11
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_GivenExceptionMatches(m, F, av)
	a = m.M
	if aw == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	G = Fn13171(m, v)
	a = m.M
	if G == 0 {
		goto a
	}
	c = G
	goto e
v:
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
	ap = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[105])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[106])))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ap, v, aq)
	a = m.M
	if h == 0 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	c = h
	goto e
g:
	if l2 != 1 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	f = p
	goto f
h:
	u = 0
	ak = m.G1
	al = Fn13214(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, ak+104311, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al < u {
		goto v
	}
	if l2 != 0 {
		f = e
		goto f
	}
	if e != 0 {
		f = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 125401
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, o+124823, b+32)
	a = m.M
	goto b
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto h
k:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto a
r:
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
	aC = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[108])))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aD)+76))
	if V == 0 {
		goto y
	}
	aE = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, f, U, d)
	a = m.M
	W = aE
z:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if W < 0 {
		goto A
	}
	if 1073741823 < r {
		goto n
	}
	X = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		k = Y
		l = f
		goto d
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	k = aa
	l = f
	goto d
q:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto B
	}
	az = m.G11
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, J, aA)
	a = m.M
	if aB == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	K = Fn13171(m, w)
	a = m.M
	if K != 0 {
		g = K
		goto i
	}
C:
	j = 0
	goto s
y:
	aF = m.Env.PyObject_SetAttr(m, f, U, d)
	a = m.M
	W = aF
	goto z
A:
	if 1073741823 < r {
		goto a
	}
	ab = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto a
	}
	ac = d
	goto k
}
func Fn14010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, r, A, ad, B, C, ae, l, D, af, i, s int32
	var E, t, F, G, H, I, j, J, u, v, w, ag, ah, x, K, ai int32
	var y, L, aj, N, O, c, ak, al, am, an, ao, n, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, o, V, W, aI, aJ, k, X, p, e, aK int32
	var aL, aM, aN, aO, q, Y, Z, b int32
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
	if base.F64_ge(aP, aQ) == 0 {
		goto b
	}
	return 1
a:
	return b
f:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if e != 0 {
		goto l
	}
	return -1
d:
	return int32(uint32(p^-1) >> 31)
e:
	if k != 0 {
		goto m
	}
	return 1
b:
	return 0
n:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aI - aJ
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if d != 0 {
		goto o
	}
	return -1
j:
	ae = m.G36
	if h != ae {
		goto p
	}
	l = 1
	if l0 == l1 {
		b = l
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = m.G36
	if D != af {
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != s {
		goto r
	}
	j = int32(uint32(i) >> 3)
s:
	if j == 0 {
		b = l
		goto a
	}
	if j == 1 {
		goto n
	}
	J = j<<2 + 8
	u = l0 + J
	v = l1 + J
	w = j
t:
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
		goto t
	}
	k = x
	goto e
k:
	ac = m.G36
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(r) {
		goto u
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ge(f, base.F64_convert_i32_s(ad*(A-r&3))) == 0 {
		goto b
	}
	b = A
	goto a
u:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto v
	}
	if base.F64_ge(f, float64(0)) == 0 {
		goto b
	}
	return 1
v:
	B = r & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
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
w:
	if B == 0 {
		goto b
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
p:
	ap = m.G17
	if h != ap {
		goto x
	}
	if l0 != l1 {
		goto y
	}
	return 1
q:
	ai = m.G35
	if D != ai {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto z
	}
	L = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_le(g, base.F64_convert_i32_s(aj*(L-y&3))) != 0 {
		b = L
		goto a
	}
	goto b
r:
	E = 3
	t = i & E
	F = s & E
	if !(uint32(t) <= uint32(F)) {
		p = -1
		goto d
	}
	if !(uint32(F) <= uint32(t)) {
		p = 1
		goto d
	}
	G = 3
	H = int32(uint32(i) >> (uint(G) % 32))
	I = (H - int32(uint32(s)>>(uint(G)%32))) * (1 - t)
	if I != 0 {
		p = I
		goto d
	}
	j = H
	goto s
z:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto A
	}
	if base.F64_le(g, float64(0)) == 0 {
		goto b
	}
	b = l
	goto a
A:
	N = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto B
	}
	O = 1
	if uint32(O) < uint32(N) {
		goto b
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		b = O
		goto a
	}
C:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if c != 0 {
		goto D
	}
	return -1
B:
	if N == 0 {
		b = l
		goto a
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto C
D:
	ak = m.G31
	if c == ak {
		goto g
	}
	al = m.G30
	if c == al {
		goto g
	}
	am = m.G5
	if c != am {
		goto E
	}
g:
	an = m.G31
	n = base.B2i32(c == an)
F:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		b = n
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return n
E:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	n = ao
	goto F
x:
	at = m.G37
	if h != at {
		goto G
	}
	if l0 != l1 {
		goto H
	}
	return 1
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G17
	if aq != ar {
		goto c
	}
	R = -1
	S = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if S != R {
		goto I
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		b = R
		goto a
	}
I:
	return int32(uint32(S^-1) >> 31)
G:
	ay = m.G38
	if h != ay {
		goto c
	}
	if l0 != l1 {
		goto J
	}
	return 1
H:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G37
	if T == au {
		av = Fn14011(m, l0, l1)
		a = m.M
		return av
	}
	aw = m.G38
	if T != aw {
		goto c
	}
	ax = Fn14012(m, l0, l1)
	a = m.M
	return ax
J:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G38
	if U == az {
		aA = Fn14013(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G37
	if U != aB {
		goto c
	}
	aC = Fn14014(m, l0, l1)
	a = m.M
	return aC
o:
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
	o = base.B2i32(d == aG)
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		b = o
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = o
	goto a
K:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	o = aH
	goto L
m:
	if i&2 != 0 {
		goto M
	}
	X = k
N:
	p = X
	goto d
M:
	X = 0 - k
	goto N
l:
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
		goto O
	}
i:
	aN = m.G31
	q = base.B2i32(e == aN)
P:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		b = q
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return q
O:
	aO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	q = aO
	goto P
}
