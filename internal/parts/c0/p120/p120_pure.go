//go:build !arm64 && !amd64

package p120

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p119"
	"unsafe"
)

func Fn598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aE = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[1])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 76758
	aA = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	ae = c + 5792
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
	ag = c + 24710
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, c+98279, b)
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
	Fn393(m, al+76672, 552, al+1936)
	a = m.M
	d = 0
b:
	m.G0 = b + 96
	return d
c:
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	o = Fn599(m, az, l, n)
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
	ao = Fn529(m, l3, l1+l2<<2, b+64, y, b+80, l2, u, an+76758, y)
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
	f = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 76758
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 98896
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, g+98279, b+32)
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
	k = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[2])))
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
	ae = c + 6863
	goto r
s:
	af = 1
	goto t
u:
	ag = c + 98896
	goto v
}
func Fn807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 83432
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 24710
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, j+98279, b)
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
	Fn393(m, aa+83413, 4055, aa+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 83432
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24710
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+98279, b+32)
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
	g = Fn404(m, aw, b+60, -2147483647)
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
	Fn406(m, g, O, O)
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
	Fn393(m, R+83413, 4056, R+1936)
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
	aj = Fn529(m, l3, A, b+56, u, b+72, l2, i, ai+83432, u)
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
	ae = Fn529(m, l3, A, b+56, r, b+72, l2, i, ad+83432, r)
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
func Fn816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aD = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[6])))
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
	ao = Fn529(m, l3, l1+l2<<2, b+64, 0, b+76, y, s, an+22196, z)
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
	L = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[7])))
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
	S = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[7])))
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
	Fn393(m, ad+22177, i, ad+1936)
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
	Fn393(m, ak+22177, 4131, ak+1936)
	a = m.M
	k = r
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 22196
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 98896
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, q+98279, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 22196
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 98896
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+98279, b)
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
func Fn1103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	av = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 85799
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24710
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+98279, b)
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
	Fn941(m, aa+85779, 74, aa+825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 85799
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24710
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+98279, b+32)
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
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[10])))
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
	aj = Fn1073(m, l3, A, b+56, b+72, l2, j, ai+85799)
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
	ae = Fn1073(m, l3, A, b+56, b+72, l2, j, ad+85799)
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
	Fn941(m, S+85779, 75, S+825)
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
func Fn1105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	au = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 59669
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24710
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+98279, b)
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
	Fn941(m, aa+59649, 84, aa+825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 59669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24710
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+98279, b+32)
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
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[11])))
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
	aj = Fn1073(m, l3, y, b+56, b+72, l2, j, ai+59669)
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
	ae = Fn1073(m, l3, y, b+56, b+72, l2, j, ad+59669)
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
	Fn941(m, R+59649, 85, R+825)
	a = m.M
	f = 0
	goto k
}
func Fn1107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn952(m, l0)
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
	Fn1083(m)
	a = m.M
	Fn941(m, az+29334, 90, az+825)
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
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[13])))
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
	aq = Fn966(m, o, ao, ap)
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
	aR = Fn963(m, V, aQ)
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
	m.Env.PyErr_SetString(m, aF, aD+30419)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 91938
		aG = m.G27
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+11032, d)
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
	aj = Fn948(m, C)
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
func Fn1110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	au = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 59581
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24710
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+98279, b)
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
	Fn941(m, aa+59561, 97, aa+825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 59581
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24710
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+98279, b+32)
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
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[14])))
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
	aj = Fn1073(m, l3, y, b+56, b+72, l2, j, ai+59581)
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
	ae = Fn1073(m, l3, y, b+56, b+72, l2, j, ad+59581)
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
	Fn941(m, R+59561, 98, R+825)
	a = m.M
	f = 0
	goto k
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
	Fn952(m, l0)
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
	Fn1083(m)
	a = m.M
	Fn941(m, az+29334, 100, az+825)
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
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[13])))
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
	aq = Fn966(m, o, ao, ap)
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
	aR = Fn963(m, V, aQ)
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
	m.Env.PyErr_SetString(m, aF, aD+30419)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 91938
		aG = m.G27
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+11032, d)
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
	aj = Fn948(m, C)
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
func Fn1114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn952(m, l0)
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
	Fn1083(m)
	a = m.M
	Fn941(m, az+29334, 104, az+825)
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
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[13])))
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
	aq = Fn966(m, o, ao, ap)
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
	aR = Fn963(m, V, aQ)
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
	m.Env.PyErr_SetString(m, aF, aD+30419)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 91938
		aG = m.G27
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+11032, d)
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
	aj = Fn948(m, C)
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
func Fn1117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn952(m, l0)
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
	Fn1083(m)
	a = m.M
	Fn941(m, az+29334, 111, az+825)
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
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[13])))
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
	aq = Fn966(m, o, ao, ap)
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
	aR = Fn963(m, V, aQ)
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
	m.Env.PyErr_SetString(m, aF, aD+30419)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 91938
		aG = m.G27
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+11032, d)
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
	aj = Fn948(m, C)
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
func Fn1121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	au = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 59621
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24710
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+98279, b)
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
	Fn941(m, aa+59601, 128, aa+825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 59621
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24710
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+98279, b+32)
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
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[15])))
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
	aj = Fn1073(m, l3, y, b+56, b+72, l2, j, ai+59621)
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
	ae = Fn1073(m, l3, y, b+56, b+72, l2, j, ad+59621)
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
	Fn941(m, R+59601, 129, R+825)
	a = m.M
	f = 0
	goto k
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
	aj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	aG = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 41557
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 24710
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, f+98279, b)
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
	Fn1375(m, ag+41543, 733, ag+2201)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 41557
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24710
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+98279, b+32)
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
	al = Fn1500(m, l3, l1+l2<<2, b+64, x, b+96, l2, u, ak+41557, x)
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
func Fn1840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aC = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[20])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 76758
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24710
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, h+98279, b)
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
	Fn1639(m, ag+76469, 618, ag+787)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 76758
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 24710
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, j+98279, b+32)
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
	an = Fn1763(m, H, b+64, r, b+92, am+76758)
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
	aq = Fn1765(m, l3, b+64, b+80, l2, g, ap+76758, 1)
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
func Fn2329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1986(m, l0)
	a = m.M
	goto g
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aJ == 0 {
		goto b
	}
	ad = m.G1
	Fn2290(m)
	a = m.M
	Fn1958(m, ad+73065, e, ad+1003)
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
	W = Fn2298(m, l0, aH, c+4)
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
	m.Env.PyErr_SetString(m, ak, ai+64609)
	a = m.M
	e = t
	goto a
q:
	al = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[21])))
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
	A = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[22])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[23])))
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
	K = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[21])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[24])))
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
func Fn2392(m *base.Module, l0 int32, l1 int32) int32 {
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
		av = Fn2393(m, l0, l1)
		a = m.M
		return av
	}
	aw = m.G38
	if T != aw {
		goto c
	}
	ax = Fn2394(m, l0, l1)
	a = m.M
	return ax
J:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G38
	if U == az {
		aA = Fn2395(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G37
	if U != aB {
		goto c
	}
	aC = Fn2396(m, l0, l1)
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
func Fn3227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aI = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[25])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 61755
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 98896
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, k+98279, b)
	a = m.M
b:
	ad = m.G1
	Fn3033(m, ad+61665, 127, ad+1449)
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
	C = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[26])))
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
	Fn3033(m, aa+61665, e, aa+1449)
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
	t = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[26])))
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
	ah = Fn3205(m, l3, l1+l2<<2, b+56, b+52, l2, o, ag+61755)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 61755
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 98896
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, i+98279, b+32)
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
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	Q = 142
	aG = m.G6
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	g = Fn3032(m, aH, b+60, -2147483647)
	a = m.M
	if g == P {
		e = Q
		goto a
	}
	R = 0
	Fn3066(m, g, R, R)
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
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[28])))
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
func Fn3438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[30])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 71587
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24710
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+98279, b)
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
	Fn3384(m, aa+71552, 167, aa+1368)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 71587
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24710
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+98279, b+32)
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
	ai = Fn3425(m, l3, C, b+64, b+80, l2, g, ah+71587)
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
	ad = Fn3425(m, l3, C, b+64, b+80, l2, g, ac+71587)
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
func Fn3440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[32])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 72010
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24710
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+98279, b)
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
	Fn3384(m, aa+71910, 182, aa+1368)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 72010
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24710
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+98279, b+32)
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
	ai = Fn3425(m, l3, C, b+64, b+80, l2, g, ah+72010)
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
	ad = Fn3425(m, l3, C, b+64, b+80, l2, g, ac+72010)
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
func Fn3441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 6309
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24710
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+98279, b)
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
	Fn3384(m, aa+6207, 189, aa+1368)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 6309
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24710
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+98279, b+32)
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
	ai = Fn3425(m, l3, C, b+64, b+80, l2, g, ah+6309)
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
	ad = Fn3425(m, l3, C, b+64, b+80, l2, g, ac+6309)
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
func Fn3624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aA = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[36])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 12165
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+98279, b)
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
	Fn3470(m, ae+12113, 302, ae+1529)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 12165
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 24710
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+98279, b+32)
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
	L = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[37])))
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
	an = Fn3576(m, l3, B, b+56, b+72, l2, k, am+12165)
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
	ai = Fn3576(m, l3, B, b+56, b+72, l2, k, ah+12165)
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
	Fn3470(m, V+12113, 303, V+1529)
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
	Fn3470(m, U+12113, 303, U+1529)
	a = m.M
	h = 0
	goto g
}
func Fn3877(m *base.Module, l0 int32) {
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
	if aq != ao+2124 {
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
	v = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[38])))
	if 7 < v {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if at != 84 {
		goto v
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[38]))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(ak+802388+v<<2+2828))) = l0
	return
u:
	return
v:
	au = *(*int32)(unsafe.Add(a, uint32(aj)+160))
	m.T0[au].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto u
}
func Fn4047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aE = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[40])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 45313
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24710
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+98279, b)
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
	Fn3792(m, ac+45059, 838, ac+969)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 45313
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24710
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, l+98279, b+32)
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
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[41])))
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
	Fn3792(m, T+45059, S, T+969)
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
	al = Fn3958(m, l3, x, b+56, b+72, l2, j, ak+45313)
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
	ag = Fn3958(m, l3, x, b+56, b+72, l2, j, af+45313)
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
	L = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[42])))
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
func Fn4069(m *base.Module, l0 int32, l1 int32) int32 {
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
		av = Fn4072(m, l0, l1)
		a = m.M
		return av
	}
	aw = m.G38
	if T != aw {
		goto c
	}
	ax = Fn4073(m, l0, l1)
	a = m.M
	return ax
J:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G38
	if U == az {
		aA = Fn4074(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G37
	if U != aB {
		goto c
	}
	aC = Fn4075(m, l0, l1)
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
func Fn4978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 48374
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 98896
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+98279, b)
	a = m.M
a:
	af = m.G1
	Fn4709(m, af+48360, 1083, af+1425)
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
	Fn4709(m, ac+48360, 1085, ac+1425)
	a = m.M
	g = 0
	goto d
e:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[46])))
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
	p = Fn4697(m, i, P, Q, R)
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
	G = Fn4712(m, v)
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
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[45])))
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
	aj = Fn4877(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ai+48374, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 48374
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+98279, b+32)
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
func Fn4979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 48466
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 98896
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+98279, b)
	a = m.M
a:
	af = m.G1
	Fn4709(m, af+48452, 1088, af+1425)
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
	Fn4709(m, ac+48452, 1090, ac+1425)
	a = m.M
	g = 0
	goto d
e:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[46])))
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
	p = Fn4697(m, i, P, Q, R)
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
	G = Fn4712(m, v)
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
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[47])))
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
	aj = Fn4877(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ai+48466, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 48466
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+98279, b+32)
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
func Fn4983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 48343
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 98896
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+98279, b)
	a = m.M
a:
	af = m.G1
	Fn4709(m, af+48329, 1118, af+1425)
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
	Fn4709(m, ac+48329, 1120, ac+1425)
	a = m.M
	g = 0
	goto d
e:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[48])))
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
	p = Fn4697(m, i, P, Q, R)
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
	G = Fn4712(m, v)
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
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[45])))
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
	aj = Fn4877(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ai+48343, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 48343
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+98279, b+32)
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
func Fn4984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 48429
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 98896
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+98279, b)
	a = m.M
a:
	af = m.G1
	Fn4709(m, af+48415, 1123, af+1425)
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
	Fn4709(m, ac+48415, 1125, ac+1425)
	a = m.M
	g = 0
	goto d
e:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[48])))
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
	p = Fn4697(m, i, P, Q, R)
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
	G = Fn4712(m, v)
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
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[47])))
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
	aj = Fn4877(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ai+48429, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 48429
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+98279, b+32)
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
func Fn5208(m *base.Module, l0 int32, l1 int32) int32 {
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
		aA = Fn5209(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G38
	if V != aB {
		goto c
	}
	aC = Fn5210(m, l0, l1)
	a = m.M
	return aC
L:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = m.G38
	if W == aE {
		aF = Fn5211(m, l0, l1)
		a = m.M
		return aF
	}
	aG = m.G37
	if W != aG {
		goto c
	}
	aH = Fn5212(m, l0, l1)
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
func Fn5287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aI = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[50])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 81865
	ax = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	K = e + 5792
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
	N = e + 24710
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, e+98279, b)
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
	Fn5247(m, Q+79039, 14, Q+910)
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
	Fn5247(m, ac+79039, ab, ac+910)
	a = m.M
	n = aa
	f = 0
	goto k
c:
	aE = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[51])))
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
	am = Fn5288(m, l3, l1+l2<<2, b+56, b+72, l2, q, al+81865)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 98896
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, h+98279, b+32)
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
	K = e + 6863
	goto r
s:
	L = 1
	goto t
u:
	N = e + 98896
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
func Fn5302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aD = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[53])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 18550
	az = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	X = d + 5792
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
	Z = d + 24710
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, d+98279, b)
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
	Fn5247(m, ae+18455, 77, ae+910)
	a = m.M
b:
	m.G0 = b + 96
	return 0
c:
	ax = m.G57
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	Fn5295(m, ay)
	a = m.M
	Q = m.G1
	Fn5247(m, Q+18455, 96, Q+910)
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
	ah = Fn5288(m, l3, l1+l2<<2, b+64, b+80, l2, n, ag+18550)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 18550
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, e+98279, b+32)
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
	X = d + 6863
	goto r
s:
	Y = 1
	goto t
u:
	Z = d + 98896
	goto v
}
func Fn5320(m *base.Module, l0 int32, l1 int32) int32 {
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
		aA = Fn5327(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G38
	if V != aB {
		goto c
	}
	aC = Fn5328(m, l0, l1)
	a = m.M
	return aC
L:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = m.G38
	if W == aE {
		aF = Fn5329(m, l0, l1)
		a = m.M
		return aF
	}
	aG = m.G37
	if W != aG {
		goto c
	}
	aH = Fn5330(m, l0, l1)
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
func Fn5425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aE = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[55])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 53561
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+98279, b)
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
	Fn5357(m, ae+53530, 94, ae+1957)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 53561
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+98279, b+32)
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
	an = Fn5397(m, l3, C, b+56, x, b+72, l2, k, am+53561, x)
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
	ai = Fn5397(m, l3, C, b+56, u, b+72, l2, k, ah+53561, u)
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
	Fn5357(m, V+53530, h, V+1957)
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
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	n = 97
	az = m.G25
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	g = Fn5355(m, aA, b+60, -2147483647)
	a = m.M
	if g == S {
		h = n
		goto b
	}
	Fn5413(m, g)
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
func Fn5517(m *base.Module, l0 int32) {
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
	if aq != ao+3133 {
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
	v = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[57])))
	if 7 < v {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if at != 84 {
		goto v
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[57]))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(ak+815524+v<<2+2524))) = l0
	return
u:
	return
v:
	au = *(*int32)(unsafe.Add(a, uint32(aj)+160))
	m.T0[au].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto u
}
func Fn5985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aG = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[58])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 98896
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, q+98279, b)
	a = m.M
b:
	ah = m.G1
	Fn5925(m, ah+81674, 109, ah+1863)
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
	Fn5925(m, ad+81674, 110, ad+1863)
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
	ax = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[59])))
	w = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[61])))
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
	d = Fn5983(m, c, g, 0)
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
	G = Fn5924(m, v)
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
	ap = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[59])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[60])))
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
	al = Fn5967(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, ak+81865, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 98896
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, o+98279, b+32)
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
	U = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[62])))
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
	K = Fn5924(m, w)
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
func Fn6762(m *base.Module, l0 int32, l1 int32) int32 {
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
		av = Fn6763(m, l0, l1)
		a = m.M
		return av
	}
	aw = m.G38
	if T != aw {
		goto c
	}
	ax = Fn6764(m, l0, l1)
	a = m.M
	return ax
J:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G38
	if U == az {
		aA = Fn6765(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G37
	if U != aB {
		goto c
	}
	aC = Fn6766(m, l0, l1)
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
func Fn7115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	az = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[63])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 44580
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 98896
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+98279, b)
	a = m.M
a:
	aa = m.G1
	Fn6817(m, aa+44540, 184, aa+2180)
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
	C = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[65])))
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
	E = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[66])))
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
	Fn6817(m, W+44540, 188, W+2180)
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
	y = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[64])))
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
	ae = Fn7073(m, l3, l1+l2<<2, b+64, r, b+60, l2, p, ad+44580, r)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 44580
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 98896
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, j+98279, b+32)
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
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[67])))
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
func Fn7391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aE = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[68])))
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
	am = Fn7360(m, l3, l1+l2<<2, b+64, b+76, B, s, al+89293)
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
	O = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[69])))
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
	Fn7310(m, f)
	a = m.M
	Fn7310(m, j)
	a = m.M
	Fn7310(m, i)
	a = m.M
	ab = m.G1
	Fn7320(m, ab+89285, 104, ab+2004)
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
	Fn7320(m, ai+89285, 103, ai+2004)
	a = m.M
	k = r
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 89293
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 98896
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, q+98279, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 89293
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 98896
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+98279, b)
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
	aw = m.Env.Py_EnterRecursiveCall(m, av+15237)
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
	m.Env.PyErr_SetString(m, aA, ay+46857)
	a = m.M
	i = d
	j = v
	goto b
}
func Fn7905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, af, b, ag, u, v, C, ah, ai, e, o, aj, ak, al, p, D int32
	var d, E, q, F, am, G, H, j, an, r, ao, ap, aq, I, J, ar int32
	var K, L, N, O, P, f, Q, as, k, at, au, av, aw, ax, c, R int32
	var S, ay, az, w, aA, aB, aC, l, T, x, U, V, aD, aE, aF, g int32
	var W, X, aG, aH, s, Y, Z, t, y, z, aa, A, ab, h, i, ac int32
	var ad, n int32
	var aI, ae int64
	_, _, _, _ = al, an, aq, aE
	B = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	ag = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == B {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 36471
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 98896
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, r+98279, b)
	a = m.M
a:
	P = m.G1
	Fn7806(m, P+36450, 89, P+1614)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
c:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		n = i
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		n = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto b
e:
	Fn7785(m, y)
	a = m.M
	Fn7785(m, z)
	a = m.M
	aa = m.G1
	Fn7806(m, aa+36450, 90, aa+1614)
	a = m.M
	A = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == A {
		n = A
		goto b
	}
	h = ab
	i = A
	goto c
d:
	y = 0
	z = t
	goto e
p:
	aD = m.G5
	aE = Fn7823(m, c, aD, b+64)
	a = m.M
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aF)
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g != 0 {
		goto q
	}
	y = c
	z = 0
	goto e
f:
	T = m.G1
	Fn7806(m, T+28338, 90, T+1614)
	a = m.M
	x = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		t = x
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		t = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = x
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
r:
	as = m.G2
	k = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	c = Fn7907(m, at, as+4449, au, f, av, aw, ax)
	a = m.M
	if c == 0 {
		l = f
		goto f
	}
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
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(az)
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	if ay == w {
		goto p
	}
	aA = m.G1
	aB = m.G25
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+51657)
	a = m.M
	y = c
	z = w
	goto e
l:
	ar = *(*int32)(unsafe.Add(a, uint32(q)+152))
	K = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if K != 0 {
		f = K
		goto j
	}
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		l = L
		goto f
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	l = O
	goto f
s:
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
g:
	E = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[71])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[72])))
	if F < 1 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if am != 16 {
		goto l
	}
	G = m.G1
	H = F + -1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[72]))) = H
	j = *(*int32)(unsafe.Add(a, uint32(G+834948+H<<2)+736))
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(j))) = ae
	an = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	f = j
	goto j
h:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < D {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	d = p
	goto g
i:
	ah = m.G1
	ai = Fn7891(m, l3, l1+l2<<2, b+64, b+76, l2, u, ah+36471)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto s
	}
	if l2 != 0 {
		d = e
		goto g
	}
	if e != 0 {
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 36471
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 98896
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+98279, b+32)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
q:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[78])))
	s = m.Env.PyUnicode_Join(m, aH, g)
	a = m.M
	if s == 0 {
		t = g
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		h = d
		i = s
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		h = d
		i = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = d
	i = s
	goto c
}
func Fn8122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ag, b, ah, u, v, D, w, ai, aj, e, o, ak, al, am, p int32
	var E, d, F, q, G, an, H, I, j, ao, r, ap, aq, ar, J, K int32
	var as, L, N, O, P, Q, f, R, at, k, au, av, aw, ax, ay, c int32
	var S, T, az, aA, x, aB, aC, aD, l, U, y, V, W, aE, aF, aG int32
	var g, X, Y, aH, aI, s, Z, aa, t, z, A, ab, B, ac, h, i int32
	var ad, ae, n int32
	var aJ, af int64
	_, _, _, _ = am, ao, ar, aF
	C = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	ah = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 84124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 98896
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, r+98279, b)
	a = m.M
a:
	Q = m.G1
	Fn7966(m, Q+83486, 142, Q+1698)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
c:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		n = i
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		n = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto b
e:
	Fn7932(m, z)
	a = m.M
	Fn7932(m, A)
	a = m.M
	ab = m.G1
	Fn7966(m, ab+83486, 143, ab+1698)
	a = m.M
	B = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == B {
		n = B
		goto b
	}
	h = ac
	i = B
	goto c
d:
	z = 0
	A = t
	goto e
p:
	aE = m.G5
	aF = Fn7982(m, c, aE, b+64)
	a = m.M
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aG)
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g != 0 {
		goto q
	}
	z = c
	A = 0
	goto e
f:
	U = m.G1
	Fn7966(m, U+28991, 143, U+1698)
	a = m.M
	y = 0
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		t = y
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		t = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = y
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
r:
	at = m.G2
	k = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	c = Fn8124(m, au, at+4542, av, f, aw, ax, ay)
	a = m.M
	if c == 0 {
		l = f
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aA)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	if az == x {
		goto p
	}
	aB = m.G1
	aC = m.G25
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+51657)
	a = m.M
	z = c
	A = x
	goto e
l:
	as = *(*int32)(unsafe.Add(a, uint32(q)+152))
	L = m.T0[as].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if L != 0 {
		f = L
		goto j
	}
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		l = N
		goto f
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	l = P
	goto f
s:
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
g:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[80])))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[81])))
	if G < 1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if an != 16 {
		goto l
	}
	H = m.G1
	I = G + -1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[81]))) = I
	j = *(*int32)(unsafe.Add(a, uint32(H+835812+I<<2)+uint32(_consts[88])))
	af = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(j))) = af
	ao = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	f = j
	goto j
h:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	d = p
	goto g
i:
	w = 0
	ai = m.G1
	aj = Fn8112(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, ai+84124, w)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj < w {
		goto s
	}
	if l2 != 0 {
		d = e
		goto g
	}
	if e != 0 {
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 84124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 98896
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+98279, b+32)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
q:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[87])))
	s = m.Env.PyUnicode_Join(m, aI, g)
	a = m.M
	if s == 0 {
		t = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		h = d
		i = s
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		h = d
		i = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = d
	i = s
	goto c
}
func Fn8128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ag, b, ah, u, v, D, w, ai, aj, e, o, ak, al, am, p int32
	var E, d, F, q, G, an, H, I, j, ao, r, ap, aq, ar, J, K int32
	var as, L, N, O, P, Q, f, R, at, k, au, av, aw, ax, ay, c int32
	var S, T, az, aA, x, aB, aC, aD, l, U, y, V, W, aE, aF, aG int32
	var g, X, Y, aH, aI, s, Z, aa, t, z, A, ab, B, ac, h, i int32
	var ad, ae, n int32
	var aJ, af int64
	_, _, _, _ = am, ao, ar, aF
	C = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	ah = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 58049
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 98896
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, r+98279, b)
	a = m.M
a:
	Q = m.G1
	Fn7966(m, Q+57630, 149, Q+1698)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
c:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		n = i
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		n = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto b
e:
	Fn7932(m, z)
	a = m.M
	Fn7932(m, A)
	a = m.M
	ab = m.G1
	Fn7966(m, ab+57630, 151, ab+1698)
	a = m.M
	B = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == B {
		n = B
		goto b
	}
	h = ac
	i = B
	goto c
d:
	z = 0
	A = t
	goto e
p:
	aE = m.G5
	aF = Fn7982(m, c, aE, b+64)
	a = m.M
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aG)
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g != 0 {
		goto q
	}
	z = c
	A = 0
	goto e
f:
	U = m.G1
	Fn7966(m, U+28658, 151, U+1698)
	a = m.M
	y = 0
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		t = y
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		t = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = y
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
r:
	at = m.G2
	k = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	c = Fn8124(m, au, at+4543, av, f, aw, ax, ay)
	a = m.M
	if c == 0 {
		l = f
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aA)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	if az == x {
		goto p
	}
	aB = m.G1
	aC = m.G25
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+51657)
	a = m.M
	z = c
	A = x
	goto e
l:
	as = *(*int32)(unsafe.Add(a, uint32(q)+152))
	L = m.T0[as].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if L != 0 {
		f = L
		goto j
	}
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		l = N
		goto f
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	l = P
	goto f
s:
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
g:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[89])))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[90])))
	if G < 1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if an != 16 {
		goto l
	}
	H = m.G1
	I = G + -1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[90]))) = I
	j = *(*int32)(unsafe.Add(a, uint32(H+835812+I<<2)+uint32(_consts[93])))
	af = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(j))) = af
	ao = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	f = j
	goto j
h:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	d = p
	goto g
i:
	w = 0
	ai = m.G1
	aj = Fn8112(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, ai+58049, w)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj < w {
		goto s
	}
	if l2 != 0 {
		d = e
		goto g
	}
	if e != 0 {
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 58049
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 98896
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+98279, b+32)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
q:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[87])))
	s = m.Env.PyUnicode_Join(m, aI, g)
	a = m.M
	if s == 0 {
		t = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		h = d
		i = s
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		h = d
		i = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = d
	i = s
	goto c
}
func Fn8154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ag, b, ah, u, v, D, w, ai, aj, e, o, ak, al, am, p int32
	var E, d, F, q, G, an, H, I, j, ao, r, ap, aq, ar, J, K int32
	var as, L, N, O, P, Q, f, R, at, k, au, av, aw, ax, ay, c int32
	var S, T, az, aA, x, aB, aC, aD, l, U, y, V, W, aE, aF, aG int32
	var g, X, Y, aH, aI, s, Z, aa, t, z, A, ab, B, ac, h, i int32
	var ad, ae, n int32
	var aJ, af int64
	_, _, _, _ = am, ao, ar, aF
	C = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	ah = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 58049
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 98896
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, r+98279, b)
	a = m.M
a:
	Q = m.G1
	Fn7966(m, Q+57869, 280, Q+1698)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
c:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		n = i
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		n = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto b
e:
	Fn7932(m, z)
	a = m.M
	Fn7932(m, A)
	a = m.M
	ab = m.G1
	Fn7966(m, ab+57869, 282, ab+1698)
	a = m.M
	B = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == B {
		n = B
		goto b
	}
	h = ac
	i = B
	goto c
d:
	z = 0
	A = t
	goto e
p:
	aE = m.G5
	aF = Fn7982(m, c, aE, b+64)
	a = m.M
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aG)
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g != 0 {
		goto q
	}
	z = c
	A = 0
	goto e
f:
	U = m.G1
	Fn7966(m, U+28709, 282, U+1698)
	a = m.M
	y = 0
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		t = y
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		t = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = y
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
r:
	at = m.G2
	k = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	c = Fn8124(m, au, at+4547, av, f, aw, ax, ay)
	a = m.M
	if c == 0 {
		l = f
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aA)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	if az == x {
		goto p
	}
	aB = m.G1
	aC = m.G25
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+51657)
	a = m.M
	z = c
	A = x
	goto e
l:
	as = *(*int32)(unsafe.Add(a, uint32(q)+152))
	L = m.T0[as].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if L != 0 {
		f = L
		goto j
	}
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		l = N
		goto f
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	l = P
	goto f
s:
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
g:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[94])))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	if G < 1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if an != 16 {
		goto l
	}
	H = m.G1
	I = G + -1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[95]))) = I
	j = *(*int32)(unsafe.Add(a, uint32(H+835812+I<<2)+uint32(_consts[98])))
	af = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(j))) = af
	ao = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	f = j
	goto j
h:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	d = p
	goto g
i:
	w = 0
	ai = m.G1
	aj = Fn8112(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, ai+58049, w)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj < w {
		goto s
	}
	if l2 != 0 {
		d = e
		goto g
	}
	if e != 0 {
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 58049
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 98896
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+98279, b+32)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
q:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[87])))
	s = m.Env.PyUnicode_Join(m, aI, g)
	a = m.M
	if s == 0 {
		t = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		h = d
		i = s
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		h = d
		i = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = d
	i = s
	goto c
}
func Fn8158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ag, b, ah, u, v, D, w, ai, aj, e, o, ak, al, am, p int32
	var E, d, F, q, G, an, H, I, j, ao, r, ap, aq, ar, J, K int32
	var as, L, N, O, P, Q, f, R, at, k, au, av, aw, ax, ay, c int32
	var S, T, az, aA, x, aB, aC, aD, l, U, y, V, W, aE, aF, aG int32
	var g, X, Y, aH, aI, s, Z, aa, t, z, A, ab, B, ac, h, i int32
	var ad, ae, n int32
	var aJ, af int64
	_, _, _, _ = am, ao, ar, aF
	C = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	ah = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 10861
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 98896
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, r+98279, b)
	a = m.M
a:
	Q = m.G1
	Fn7966(m, Q+10778, 303, Q+1698)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
c:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		n = i
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		n = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto b
e:
	Fn7932(m, z)
	a = m.M
	Fn7932(m, A)
	a = m.M
	ab = m.G1
	Fn7966(m, ab+10778, 305, ab+1698)
	a = m.M
	B = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == B {
		n = B
		goto b
	}
	h = ac
	i = B
	goto c
d:
	z = 0
	A = t
	goto e
p:
	aE = m.G5
	aF = Fn7982(m, c, aE, b+64)
	a = m.M
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aG)
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g != 0 {
		goto q
	}
	z = c
	A = 0
	goto e
f:
	U = m.G1
	Fn7966(m, U+27582, 305, U+1698)
	a = m.M
	y = 0
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		t = y
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		t = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = y
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
r:
	at = m.G2
	k = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	c = Fn8124(m, au, at+4548, av, f, aw, ax, ay)
	a = m.M
	if c == 0 {
		l = f
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aA)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	if az == x {
		goto p
	}
	aB = m.G1
	aC = m.G25
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+51657)
	a = m.M
	z = c
	A = x
	goto e
l:
	as = *(*int32)(unsafe.Add(a, uint32(q)+152))
	L = m.T0[as].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if L != 0 {
		f = L
		goto j
	}
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		l = N
		goto f
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	l = P
	goto f
s:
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
g:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[100])))
	if G < 1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if an != 16 {
		goto l
	}
	H = m.G1
	I = G + -1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[100]))) = I
	j = *(*int32)(unsafe.Add(a, uint32(H+835812+I<<2)+uint32(_consts[103])))
	af = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(j))) = af
	ao = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	f = j
	goto j
h:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	d = p
	goto g
i:
	w = 0
	ai = m.G1
	aj = Fn8112(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, ai+10861, w)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj < w {
		goto s
	}
	if l2 != 0 {
		d = e
		goto g
	}
	if e != 0 {
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 10861
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 98896
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+98279, b+32)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
q:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[87])))
	s = m.Env.PyUnicode_Join(m, aI, g)
	a = m.M
	if s == 0 {
		t = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		h = d
		i = s
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		h = d
		i = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = d
	i = s
	goto c
}
func Fn8173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ad, b, ae, w, x, E, y, af, ag, j, s, ah, ai, aj, t int32
	var F, e, z, u, f, v, ak, al, am, G, H, an, I, ao, J, ap int32
	var aq, c, K, L, ar, o, as, at, A, au, av, aw, d, ax, ay, az int32
	var aA, aB, B, N, O, P, aC, p, Q, R, S, T, C, U, g, aD int32
	var V, aE, W, aF, aG, q, X, Y, k, l, n, Z, aH, h, i, aa int32
	var ab, ac, r int32
	var aI int64
	_, _ = aj, am
	D = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	ae = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == D {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 22722
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 98896
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, v+98279, b)
	a = m.M
b:
	ac = m.G1
	Fn7966(m, ac+22689, 390, ac+1698)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
c:
	if h == 0 {
		r = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		r = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		r = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = i
	goto d
a:
	Fn7932(m, l)
	a = m.M
	Fn7932(m, k)
	a = m.M
	Z = m.G1
	Fn7966(m, Z+22689, n, Z+1698)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = aH
	i = 0
	goto c
p:
	an = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[104])))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if J == 0 {
		goto q
	}
	ap = m.T0[J].(func(*base.Module, int32, int32) int32)(m, f, I)
	a = m.M
	c = ap
r:
	if c != 0 {
		goto s
	}
	k = 0
	l = f
	n = u
	goto a
t:
	if j == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	z = 0
	u = 392
	f = Fn8133(m, e, 2, z)
	a = m.M
	if f != 0 {
		goto p
	}
	k = 0
	l = z
	n = u
	goto a
h:
	if l2 != 1 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	e = t
	goto g
i:
	y = 0
	af = m.G1
	ag = Fn8112(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, af+22722, y)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag < y {
		goto t
	}
	if l2 != 0 {
		e = j
		goto g
	}
	if j != 0 {
		e = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 22722
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, s+98279, b+32)
	a = m.M
	goto b
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto i
q:
	aq = m.Env.PyObject_GetAttr(m, f, I)
	a = m.M
	c = aq
	goto r
s:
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
	ar = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[105])))
	as = m.G5
	if o != as {
		goto w
	}
	at = m.G5
	if c != at {
		goto e
	}
	p = 0
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if p == 0 {
		goto x
	}
	S = 0
	T = m.Env.PyList_New(m, S)
	a = m.M
	if T != 0 {
		h = e
		i = T
		goto c
	}
	k = S
	l = 0
	n = 393
	goto a
y:
	aC = m.Env.PyUnicode_Equal(m, c, o)
	a = m.M
	p = base.B2i32(aC == 0)
	goto f
e:
	d = m.Env.PyObject_RichCompare(m, c, o, int32(3))
	a = m.M
	if d == 0 {
		k = c
		l = z
		n = u
		goto a
	}
	ax = m.G31
	if d == ax {
		goto l
	}
	ay = m.G30
	if d == ay {
		goto l
	}
	az = m.G5
	if d != az {
		goto z
	}
l:
	aA = m.G31
	B = base.B2i32(d == aA)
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
	P = 0
	if P <= B {
		p = B
		goto f
	}
	k = c
	l = P
	n = u
	goto a
w:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G35
	if A == au {
		goto e
	}
	av = m.G36
	if A != av {
		goto B
	}
	if c != o {
		goto e
	}
	p = 0
	goto f
B:
	aw = m.G17
	if A != aw {
		goto e
	}
	if c != o {
		goto y
	}
	p = 0
	goto f
z:
	aB = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	B = aB
	goto A
x:
	C = 0
	U = 394
	g = Fn8133(m, e, 2, C)
	a = m.M
	if g == 0 {
		k = 0
		l = C
		n = U
		goto a
	}
	aD = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[106])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if W == 0 {
		goto C
	}
	aF = m.T0[W].(func(*base.Module, int32, int32) int32)(m, g, V)
	a = m.M
	q = aF
D:
	if q == 0 {
		k = g
		l = C
		n = U
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		h = e
		i = q
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		h = e
		i = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = e
	i = q
	goto c
C:
	aG = m.Env.PyObject_GetAttr(m, g, V)
	a = m.M
	q = aG
	goto D
}
func Fn8174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ad, b, ae, w, x, E, y, af, ag, j, s, ah, ai, aj, t int32
	var F, e, z, u, f, v, ak, al, am, G, H, an, I, ao, J, ap int32
	var aq, c, K, L, ar, o, as, at, A, au, av, aw, d, ax, ay, az int32
	var aA, aB, B, N, O, P, aC, p, Q, R, S, T, C, U, g, aD int32
	var V, aE, W, aF, aG, q, X, Y, k, l, n, Z, aH, h, i, aa int32
	var ab, ac, r int32
	var aI int64
	_, _ = aj, am
	D = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	ae = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == D {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 22485
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 98896
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, v+98279, b)
	a = m.M
b:
	ac = m.G1
	Fn7966(m, ac+22452, 396, ac+1698)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
c:
	if h == 0 {
		r = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		r = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		r = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = i
	goto d
a:
	Fn7932(m, l)
	a = m.M
	Fn7932(m, k)
	a = m.M
	Z = m.G1
	Fn7966(m, Z+22452, n, Z+1698)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = aH
	i = 0
	goto c
p:
	an = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[104])))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if J == 0 {
		goto q
	}
	ap = m.T0[J].(func(*base.Module, int32, int32) int32)(m, f, I)
	a = m.M
	c = ap
r:
	if c != 0 {
		goto s
	}
	k = 0
	l = f
	n = u
	goto a
t:
	if j == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	z = 0
	u = 398
	f = Fn8133(m, e, 2, z)
	a = m.M
	if f != 0 {
		goto p
	}
	k = 0
	l = z
	n = u
	goto a
h:
	if l2 != 1 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	e = t
	goto g
i:
	y = 0
	af = m.G1
	ag = Fn8112(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, af+22485, y)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag < y {
		goto t
	}
	if l2 != 0 {
		e = j
		goto g
	}
	if j != 0 {
		e = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 22485
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, s+98279, b+32)
	a = m.M
	goto b
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto i
q:
	aq = m.Env.PyObject_GetAttr(m, f, I)
	a = m.M
	c = aq
	goto r
s:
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
	ar = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[105])))
	as = m.G5
	if o != as {
		goto w
	}
	at = m.G5
	if c != at {
		goto e
	}
	p = 0
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if p == 0 {
		goto x
	}
	S = 0
	T = m.Env.PyList_New(m, S)
	a = m.M
	if T != 0 {
		h = e
		i = T
		goto c
	}
	k = S
	l = 0
	n = 399
	goto a
y:
	aC = m.Env.PyUnicode_Equal(m, c, o)
	a = m.M
	p = base.B2i32(aC == 0)
	goto f
e:
	d = m.Env.PyObject_RichCompare(m, c, o, int32(3))
	a = m.M
	if d == 0 {
		k = c
		l = z
		n = u
		goto a
	}
	ax = m.G31
	if d == ax {
		goto l
	}
	ay = m.G30
	if d == ay {
		goto l
	}
	az = m.G5
	if d != az {
		goto z
	}
l:
	aA = m.G31
	B = base.B2i32(d == aA)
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
	P = 0
	if P <= B {
		p = B
		goto f
	}
	k = c
	l = P
	n = u
	goto a
w:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G35
	if A == au {
		goto e
	}
	av = m.G36
	if A != av {
		goto B
	}
	if c != o {
		goto e
	}
	p = 0
	goto f
B:
	aw = m.G17
	if A != aw {
		goto e
	}
	if c != o {
		goto y
	}
	p = 0
	goto f
z:
	aB = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	B = aB
	goto A
x:
	C = 0
	U = 400
	g = Fn8133(m, e, 2, C)
	a = m.M
	if g == 0 {
		k = 0
		l = C
		n = U
		goto a
	}
	aD = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[107])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if W == 0 {
		goto C
	}
	aF = m.T0[W].(func(*base.Module, int32, int32) int32)(m, g, V)
	a = m.M
	q = aF
D:
	if q == 0 {
		k = g
		l = C
		n = U
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		h = e
		i = q
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		h = e
		i = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = e
	i = q
	goto c
C:
	aG = m.Env.PyObject_GetAttr(m, g, V)
	a = m.M
	q = aG
	goto D
}
func Fn8496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, l, z, r, A, s, B, ae, af, t, C, u, D int32
	var n, ag, ah, ai, aj, ak, E, v, w, F, al, G, H, x, f, g int32
	var am, an, ao, ap, I, aq, J, d, h, ar, K, as, at, c, L, N int32
	var O, P, au, av, aw, ax, i, Q, R, S, e, T, U, V, W, j int32
	var o, ay, az, aA, p, X, Y, q, Z, aa, ab, k int32
	var aB int64
	_, _ = ai, aA
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	aB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 88204
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+98279, b)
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
	Fn8378(m, ab+88102, 561, ab+1789)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 88204
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24710
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+98279, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[110])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto t
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = as
u:
	if c == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+52))
	O = *(*int32)(unsafe.Add(a, uint32(L)+56))
	if O == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto k
	}
	au = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = au
l:
	if i == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		e = i
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if d == 0 {
		k = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		k = e
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
n:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto v
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
w:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if al == 0 {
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
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == 0 {
		j = f
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if an != 0 {
		goto y
	}
	j = f + 1
	goto a
o:
	aj = m.G1
	ak = Fn8419(m, l3, z, b+56, b+72, l2, l, aj+88204)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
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
	ae = m.G1
	af = Fn8419(m, l3, z, b+56, b+72, l2, l, ae+88204)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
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
	ao = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ao == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ap == 0 {
		goto s
	}
	I = f + 4
	if I != 2 {
		f = I
		g = g + 16
		goto x
	}
	goto e
t:
	at = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = at
	goto u
j:
	Fn8364(m, c)
	a = m.M
	S = m.G1
	Fn8378(m, S+88102, 563, S+1789)
	a = m.M
	e = 0
	goto g
k:
	if N == 0 {
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if av != 0 {
		aw = Fn8460(m, c, d)
		a = m.M
		i = aw
		goto l
	}
D:
	ax = Fn8461(m, c, d)
	a = m.M
	i = ax
	goto l
}
func Fn8621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ad, b, D, f, E, p, F, q, G, r, H, s, ae, af, t int32
	var I, u, J, v, K, g, ag, ah, ai, w, aj, ak, L, N, x, y int32
	var al, z, A, c, d, am, an, ao, ap, O, aq, ar, B, P, h, Q int32
	var R, i, S, T, j, U, V, e, k, as, at, au, l, W, X, n int32
	var Y, Z, o, aa, ab, ac int32
	var av, aw int64
	_, _ = ai, au
	C = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == C {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto j
	}
	E = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 60045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24710
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, g+98279, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	ac = m.G1
	Fn8517(m, ac+59974, 247, ac+2022)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 60045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 24710
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+98279, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + y
	goto a
b:
	aq = m.G57
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	B = 0
	Fn8549(m, ar, B, B)
	a = m.M
	P = m.G1
	Fn8517(m, P+59974, 252, P+2022)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h == B {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if i == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if j == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
m:
	L = 3
	N = l2 & L
	if N == L {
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
	if N^z != 3 {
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
		e = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto w
	}
	e = d + 1
	goto a
n:
	w = 0
	aj = m.G1
	ak = Fn8592(m, l3, E, b+64, w, b+80, l2, f, aj+60045, w)
	a = m.M
	if ak < w {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	s = 0
	ae = m.G1
	af = Fn8592(m, l3, E, b+64, s, b+80, l2, f, ae+60045, s)
	a = m.M
	if af < s {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	goto k
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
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
	O = d + 4
	if O != 3 {
		c = c + 16
		d = O
		goto v
	}
	goto b
	goto b
}
func Fn8622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ad, b, D, f, E, p, F, q, G, r, H, s, ae, af, t int32
	var I, u, J, v, K, g, ag, ah, ai, w, aj, ak, L, N, x, y int32
	var al, z, A, c, d, am, an, ao, ap, O, aq, ar, B, P, h, Q int32
	var R, i, S, T, j, U, V, e, k, as, at, au, l, W, X, n int32
	var Y, Z, o, aa, ab, ac int32
	var av, aw int64
	_, _ = ai, au
	C = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == C {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto j
	}
	E = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 59955
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24710
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, g+98279, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	ac = m.G1
	Fn8517(m, ac+59884, 254, ac+2022)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 59955
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 24710
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+98279, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + y
	goto a
b:
	aq = m.G57
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	B = 0
	Fn8549(m, ar, B, B)
	a = m.M
	P = m.G1
	Fn8517(m, P+59884, 263, P+2022)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h == B {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if i == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if j == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
m:
	L = 3
	N = l2 & L
	if N == L {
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
	if N^z != 3 {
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
		e = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto w
	}
	e = d + 1
	goto a
n:
	w = 0
	aj = m.G1
	ak = Fn8592(m, l3, E, b+64, w, b+80, l2, f, aj+59955, w)
	a = m.M
	if ak < w {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	s = 0
	ae = m.G1
	af = Fn8592(m, l3, E, b+64, s, b+80, l2, f, ae+59955, s)
	a = m.M
	if af < s {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	goto k
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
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
	O = d + 4
	if O != 3 {
		c = c + 16
		d = O
		goto v
	}
	goto b
	goto b
}
func Fn8623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ad, b, D, f, E, p, F, q, G, r, H, s, ae, af, t int32
	var I, u, J, v, K, g, ag, ah, ai, w, aj, ak, L, N, x, y int32
	var al, z, A, c, d, am, an, ao, ap, O, aq, ar, B, P, h, Q int32
	var R, i, S, T, j, U, V, e, k, as, at, au, l, W, X, n int32
	var Y, Z, o, aa, ab, ac int32
	var av, aw int64
	_, _ = ai, au
	C = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == C {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto j
	}
	E = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 70936
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24710
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, g+98279, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	ac = m.G1
	Fn8517(m, ac+70762, 265, ac+2022)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 70936
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 24710
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+98279, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + y
	goto a
b:
	aq = m.G57
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	B = 0
	Fn8549(m, ar, B, B)
	a = m.M
	P = m.G1
	Fn8517(m, P+70762, 275, P+2022)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h == B {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if i == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if j == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
m:
	L = 3
	N = l2 & L
	if N == L {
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
	if N^z != 3 {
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
		e = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto w
	}
	e = d + 1
	goto a
n:
	w = 0
	aj = m.G1
	ak = Fn8592(m, l3, E, b+64, w, b+80, l2, f, aj+70936, w)
	a = m.M
	if ak < w {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	s = 0
	ae = m.G1
	af = Fn8592(m, l3, E, b+64, s, b+80, l2, f, ae+70936, s)
	a = m.M
	if af < s {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	goto k
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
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
	O = d + 4
	if O != 3 {
		c = c + 16
		d = O
		goto v
	}
	goto b
	goto b
}
func Fn8624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ad, b, D, f, E, p, F, q, G, r, H, s, ae, af, t int32
	var I, u, J, v, K, g, ag, ah, ai, w, aj, ak, L, N, x, y int32
	var al, z, A, c, d, am, an, ao, ap, O, aq, ar, B, P, h, Q int32
	var R, i, S, T, j, U, V, e, k, as, at, au, l, W, X, n int32
	var Y, Z, o, aa, ab, ac int32
	var av, aw int64
	_, _ = ai, au
	C = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == C {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto j
	}
	E = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 543
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24710
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, g+98279, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	ac = m.G1
	Fn8517(m, ac+479, 277, ac+2022)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 543
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 24710
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+98279, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + y
	goto a
b:
	aq = m.G57
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	B = 0
	Fn8549(m, ar, B, B)
	a = m.M
	P = m.G1
	Fn8517(m, P+479, 285, P+2022)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h == B {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if i == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if j == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
m:
	L = 3
	N = l2 & L
	if N == L {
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
	if N^z != 3 {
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
		e = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto w
	}
	e = d + 1
	goto a
n:
	w = 0
	aj = m.G1
	ak = Fn8592(m, l3, E, b+64, w, b+80, l2, f, aj+543, w)
	a = m.M
	if ak < w {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	s = 0
	ae = m.G1
	af = Fn8592(m, l3, E, b+64, s, b+80, l2, f, ae+543, s)
	a = m.M
	if af < s {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	goto k
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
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
	O = d + 4
	if O != 3 {
		c = c + 16
		d = O
		goto v
	}
	goto b
	goto b
}
func Fn9236(m *base.Module) int32 {
	a := m.M
	var N, b, c, O, P, Q, l, e, R, S, n, f, T, U, o, g int32
	var V, W, p, q, X, r, s, h, Y, Z, t, u, aa, v, w, x int32
	var y, z, ab, i, A, B, C, ac, D, d, j, ad, ae, E, af, F int32
	var ag, G, ah, k, ai, aj, H, I, ak, J, al, am, K, L int32
	N = m.G0
	b = N - 32
	m.G0 = b
	c = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	l = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116]))) = l
	if l == 0 {
		goto a
	}
	e = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	n = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119]))) = n
	if n == 0 {
		goto a
	}
	f = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	o = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121]))) = o
	if o == 0 {
		goto a
	}
	g = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[124])))
	r = m.G5
	s = m.Env.PySlice_New(m, X, r, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[125]))) = s
	if s == 0 {
		goto a
	}
	h = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	t = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[129])))
	v = m.G5
	w = m.Env.PySlice_New(m, v, aa, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[130]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[131]))) = z
	if z == 0 {
		goto a
	}
	ab = m.G1
	i = m.G5
	A = m.Env.PySlice_New(m, i, i, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[132]))) = A
	if A == 0 {
		goto a
	}
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	D = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[133]))) = D
	if D == 0 {
		goto a
	}
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	j = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	E = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135]))) = E
	if E == 0 {
		goto a
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	F = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[136]))) = G
	if G == 0 {
		goto a
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	k = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	H = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139]))) = H
	if H == 0 {
		goto a
	}
	I = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[140]))) = J
	if J == 0 {
		goto a
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	am = m.G1
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[141]))) = K
	if K != 0 {
		L = 0
		goto b
	}
a:
	L = -1
b:
	m.G0 = b + 32
	return L
}
