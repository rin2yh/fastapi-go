//go:build !arm64 && !amd64

package p121

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p120"
	"unsafe"
)

func Fn593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 94662
	aA = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	ae = c + 6331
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
	ag = c + 30434
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, c+123345, b)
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
	Fn388(m, al+94487, 552, al+2422)
	a = m.M
	d = 0
b:
	m.G0 = b + 96
	return d
c:
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	o = Fn594(m, az, l, n)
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
	ao = Fn524(m, l3, l1+l2<<2, b+64, y, b+80, l2, u, an+94662, y)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 94662
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 123923
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, g+123345, b+32)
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
	ae = c + 7301
	goto r
s:
	af = 1
	goto t
u:
	ag = c + 123923
	goto v
}
func Fn686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	av = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 42741
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+123345, b)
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
	Fn388(m, ab+42722, 1822, ab+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 42741
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30434
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+123345, b+32)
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
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[5])))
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
	ak = Fn524(m, l3, C, b+56, x, b+72, l2, k, aj+42741, x)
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
	af = Fn524(m, l3, C, b+56, u, b+72, l2, k, ae+42741, u)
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
	Fn388(m, S+42722, 1824, S+2422)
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
func Fn802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	aA = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 104959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30434
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, j+123345, b)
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
	Fn388(m, aa+104940, 4055, aa+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 104959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30434
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+123345, b+32)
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
	y = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[8])))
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
	g = Fn399(m, aw, b+60, -2147483647)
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
	Fn401(m, g, O, O)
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
	Fn388(m, R+104940, 4056, R+2422)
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
	aj = Fn524(m, l3, A, b+56, u, b+72, l2, i, ai+104959, u)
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
	ae = Fn524(m, l3, A, b+56, r, b+72, l2, i, ad+104959, r)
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
func Fn1098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	av = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 106791
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30434
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+123345, b)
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
	Fn936(m, aa+106771, 74, aa+789)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 106791
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30434
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+123345, b+32)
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
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[11])))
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
	aj = Fn1068(m, l3, A, b+56, b+72, l2, j, ai+106791)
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
	ae = Fn1068(m, l3, A, b+56, b+72, l2, j, ad+106791)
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
	Fn936(m, S+106771, 75, S+789)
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
func Fn1102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn947(m, l0)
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
	Fn1078(m)
	a = m.M
	Fn936(m, az+33520, 90, az+789)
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
	aq = Fn961(m, o, ao, ap)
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
	aR = Fn958(m, V, aQ)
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
	m.Env.PyErr_SetString(m, aF, aD+34336)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 116176
		aG = m.G27
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+11168, d)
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
	aj = Fn943(m, C)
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
func Fn1554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, x, b, y, j, k, p, l, z, A, c, e, B, C, D, f int32
	var q, n, E, g, F, G, H, r, s, t, h, i, u, v, w, d int32
	var I int64
	_, _ = D, H
	o = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	y = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	if l3 == o {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4851
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 123923
	F = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+123345, b)
	a = m.M
a:
	w = m.G1
	Fn1370(m, w+4799, 444, w+2819)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		d = h
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	t = Fn1553(m, l0, c)
	a = m.M
	if c == 0 {
		d = t
		goto b
	}
	h = t
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	E = Fn1553(m, l0, n)
	a = m.M
	h = E
	i = n
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	n = f
	goto f
d:
	l = 0
	z = m.G1
	A = Fn1495(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+4851, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < l {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		n = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 4851
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 123923
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+123345, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
func Fn1586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 50161
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 30434
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, f+123345, b)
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
	Fn1370(m, ag+50147, 733, ag+2819)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 50161
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30434
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+123345, b+32)
	a = m.M
	goto d
c:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	i = Fn1587(m, aB, aC, g, h)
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
	al = Fn1495(m, l3, l1+l2<<2, b+64, x, b+96, l2, u, ak+50161, x)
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
func Fn2962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 61070
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+123345, b)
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
	Fn2373(m, ab+61030, 496, ab+2299)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 61070
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b+32)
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
	Fn2373(m, S+61030, 497, S+2299)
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
	ak = Fn2868(m, l3, z, b+56, b+72, l2, k, aj+61070)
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
	af = Fn2868(m, l3, z, b+56, b+72, l2, k, ae+61070)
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
func Fn3081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aI = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[22])))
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
	an = Fn2868(m, l3, l1+l2<<2, b+64, b+76, B, s, am+21100)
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
	Fn2373(m, ab+21075, 1023, ab+2299)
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
	Fn2373(m, aj+21075, 1022, aj+2299)
	a = m.M
	l = r
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 21100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 123923
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+123345, b+32)
	a = m.M
	goto a
x:
	ar = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[23])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 21100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 123923
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, o+123345, b)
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
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[24])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19374)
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
	m.Env.PyErr_SetString(m, aE, aC+55649)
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
func Fn3527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aE = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[26])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30434
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+123345, b)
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
	Fn3995(m, ac+100301, 660, ac+2329)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30434
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, l+123345, b+32)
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
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[27])))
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
	Fn3995(m, T+100301, S, T+2329)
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
	al = Fn4207(m, l3, x, b+56, b+72, l2, j, ak+103078)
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
	ag = Fn4207(m, l3, x, b+56, b+72, l2, j, af+103078)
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
	L = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[28])))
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
func Fn4968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 93451
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+123345, b)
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
	Fn4905(m, aa+93405, 64, aa+2080)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 93451
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30434
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+123345, b+32)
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
	ai = Fn4952(m, l3, C, b+64, b+80, l2, g, ah+93451)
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
	ad = Fn4952(m, l3, C, b+64, b+80, l2, g, ac+93451)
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
func Fn6204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	aC = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[32])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 56272
	av = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	K = f + 6331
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
	N = f + 30434
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, f+123345, b)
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
	Fn6074(m, Q+56107, 105, Q+1687)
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
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[34])))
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
	I = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[33])))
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
	aj = Fn6186(m, l3, l1+l2<<2, b+56, r, b+72, l2, o, ai+56272, r)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 56272
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 123923
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, h+123345, b+32)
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
	K = f + 7301
	goto s
t:
	L = 1
	goto u
v:
	N = f + 123923
	goto w
k:
	ab = m.G1
	Fn6074(m, ab+56107, 116, ab+1687)
	a = m.M
	g = 0
	goto m
}
func Fn6282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[36])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 75000
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+123345, b)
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
	Fn6236(m, aa+74970, 34, aa+2521)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 75000
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30434
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+123345, b+32)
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
	ai = Fn6276(m, l3, C, b+64, b+80, l2, g, ah+75000)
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
	ad = Fn6276(m, l3, C, b+64, b+80, l2, g, ac+75000)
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
func Fn6283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[36])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 74958
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+123345, b)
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
	Fn6236(m, aa+74928, 48, aa+2521)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 74958
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30434
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+123345, b+32)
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
	ai = Fn6276(m, l3, C, b+64, b+80, l2, g, ah+74958)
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
	ad = Fn6276(m, l3, C, b+64, b+80, l2, g, ac+74958)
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
func Fn6284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[38])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 7138
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+123345, b)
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
	Fn6236(m, aa+7108, 62, aa+2521)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 7138
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30434
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+123345, b+32)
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
	ai = Fn6276(m, l3, C, b+64, b+80, l2, g, ah+7138)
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
	ad = Fn6276(m, l3, C, b+64, b+80, l2, g, ac+7138)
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
func Fn6501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aB = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[40])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 87805
	au = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	J = f + 6331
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
	L = f + 30434
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, f+123345, b)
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
	Fn6319(m, P+87725, 183, P+2770)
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
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[42])))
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
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[41])))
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
	ai = Fn6475(m, l3, l1+l2<<2, b+56, b+72, l2, o, ah+87805)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 87805
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 123923
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, h+123345, b+32)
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
	J = f + 7301
	goto s
t:
	K = 1
	goto u
v:
	L = f + 123923
	goto w
k:
	aa = m.G1
	Fn6319(m, aa+87725, 184, aa+2770)
	a = m.M
	g = 0
	goto m
}
func Fn6655(m *base.Module, l0 int32) {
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
	if aq != ao+4142 {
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
	v = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[43])))
	if 7 < v {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if at != 84 {
		goto v
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[43]))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(ak+947524+v<<2+1188))) = l0
	return
u:
	return
v:
	au = *(*int32)(unsafe.Add(a, uint32(aj)+160))
	m.T0[au].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto u
}
func Fn6752(m *base.Module, l0 int32, l1 int32) int32 {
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
		av = Fn6758(m, l0, l1)
		a = m.M
		return av
	}
	aw = m.G38
	if T != aw {
		goto c
	}
	ax = Fn6759(m, l0, l1)
	a = m.M
	return ax
J:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G38
	if U == az {
		aA = Fn6760(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G37
	if U != aB {
		goto c
	}
	aC = Fn6761(m, l0, l1)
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
func Fn6999(m *base.Module, l0 int32) {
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
	if aq != ao+4303 {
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
	v = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[44])))
	if 7 < v {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if at != 88 {
		goto v
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[44]))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(ak+948980+v<<2+2100))) = l0
	return
u:
	return
v:
	au = *(*int32)(unsafe.Add(a, uint32(aj)+160))
	m.T0[au].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto u
}
func Fn7917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7752(m, l0)
	a = m.M
	goto h
a:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aU == 0 {
		goto d
	}
	at = m.G1
	Fn7886(m)
	a = m.M
	Fn7739(m, at+73128, j, at+2712)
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
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[45])))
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
	ak = Fn7885(m, l0, o, d+12)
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
	m.Env.PyErr_SetString(m, aA, ay+78268)
	a = m.M
	j = E
	goto a
A:
	aB = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[46])))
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
	aQ = Fn7775(m, X, aP)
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
func Fn8309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	at = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[48])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 55451
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30434
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, g+123345, b)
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
	Fn8197(m, aa+55384, 144, aa+2113)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 55451
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30434
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+123345, b+32)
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
	Fn8230(m, ap, h, h, h)
	a = m.M
	N = m.G1
	Fn8197(m, N+55384, 149, N+2113)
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
	ai = Fn8286(m, l3, C, b+64, b+80, l2, f, ah+55451)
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
	ad = Fn8286(m, l3, C, b+64, b+80, l2, f, ac+55451)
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
func Fn8323(m *base.Module, l0 int32, l1 int32) int32 {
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
		aA = Fn8326(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G38
	if V != aB {
		goto c
	}
	aC = Fn8327(m, l0, l1)
	a = m.M
	return aC
L:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = m.G38
	if W == aE {
		aF = Fn8328(m, l0, l1)
		a = m.M
		return aF
	}
	aG = m.G37
	if W != aG {
		goto c
	}
	aH = Fn8329(m, l0, l1)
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
func Fn8473(m *base.Module, l0 int32, l1 int32) int32 {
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
	av = Fn8480(m, l0, l1)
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
	aA = Fn8482(m, l0, l1)
	a = m.M
	return aA
I:
	aw = m.G38
	if T != aw {
		goto c
	}
	ax = Fn8481(m, l0, l1)
	a = m.M
	return ax
J:
	aB = m.G37
	if U != aB {
		goto c
	}
	aC = Fn8483(m, l0, l1)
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
func Fn8829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aC = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[50])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 94662
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, h+123345, b)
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
	Fn8628(m, ag+94002, 618, ag+775)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 94662
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 30434
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, j+123345, b+32)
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
	an = Fn8752(m, H, b+64, r, b+92, am+94662)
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
	aq = Fn8754(m, l3, b+64, b+80, l2, g, ap+94662, 1)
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
func Fn9381(m *base.Module, l0 int32, l1 int32) int32 {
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
		av = Fn9382(m, l0, l1)
		a = m.M
		return av
	}
	aw = m.G38
	if T != aw {
		goto c
	}
	ax = Fn9383(m, l0, l1)
	a = m.M
	return ax
J:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G38
	if U == az {
		aA = Fn9384(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G37
	if U != aB {
		goto c
	}
	aC = Fn9385(m, l0, l1)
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
func Fn10216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aI = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[51])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 74811
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 123923
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, k+123345, b)
	a = m.M
b:
	ad = m.G1
	Fn10022(m, ad+74632, 127, ad+1738)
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
	C = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[52])))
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
	Fn10022(m, aa+74632, e, aa+1738)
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
	t = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[52])))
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
	ah = Fn10194(m, l3, l1+l2<<2, b+56, b+52, l2, o, ag+74811)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 74811
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 123923
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, i+123345, b+32)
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
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	Q = 142
	aG = m.G6
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	g = Fn10021(m, aH, b+60, -2147483647)
	a = m.M
	if g == P {
		e = Q
		goto a
	}
	R = 0
	Fn10055(m, g, R, R)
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
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[54])))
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
func Fn10427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[56])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 87016
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+123345, b)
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
	Fn10373(m, aa+86981, 167, aa+1558)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 87016
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30434
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+123345, b+32)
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
	ai = Fn10414(m, l3, C, b+64, b+80, l2, g, ah+87016)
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
	ad = Fn10414(m, l3, C, b+64, b+80, l2, g, ac+87016)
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
func Fn10429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[58])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 87439
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+123345, b)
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
	Fn10373(m, aa+87339, 182, aa+1558)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 87439
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30434
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+123345, b+32)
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
	ai = Fn10414(m, l3, C, b+64, b+80, l2, g, ah+87439)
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
	ad = Fn10414(m, l3, C, b+64, b+80, l2, g, ac+87439)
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
func Fn10430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[60])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 6848
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+123345, b)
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
	Fn10373(m, aa+6746, 189, aa+1558)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 6848
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30434
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+123345, b+32)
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
	ai = Fn10414(m, l3, C, b+64, b+80, l2, g, ah+6848)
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
	ad = Fn10414(m, l3, C, b+64, b+80, l2, g, ac+6848)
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
func Fn10610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aA = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[62])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 12258
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+123345, b)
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
	Fn10459(m, ae+12171, 289, ae+1804)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 12258
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30434
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+123345, b+32)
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
	L = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[63])))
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
	an = Fn10565(m, l3, B, b+56, b+72, l2, k, am+12258)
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
	ai = Fn10565(m, l3, B, b+56, b+72, l2, k, ah+12258)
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
	Fn10459(m, V+12171, 290, V+1804)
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
	Fn10459(m, U+12171, 290, U+1804)
	a = m.M
	h = 0
	goto g
}
func Fn10613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aA = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[62])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 12258
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+123345, b)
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
	Fn10459(m, ae+12206, 302, ae+1804)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 12258
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30434
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+123345, b+32)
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
	L = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[63])))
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
	an = Fn10565(m, l3, B, b+56, b+72, l2, k, am+12258)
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
	ai = Fn10565(m, l3, B, b+56, b+72, l2, k, ah+12258)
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
	Fn10459(m, V+12206, 303, V+1804)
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
	Fn10459(m, U+12206, 303, U+1804)
	a = m.M
	h = 0
	goto g
}
func Fn10866(m *base.Module, l0 int32) {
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
	if aq != ao+6673 {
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
	v = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[64])))
	if 7 < v {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if at != 84 {
		goto v
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[64]))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(ak+978324+v<<2+2828))) = l0
	return
u:
	return
v:
	au = *(*int32)(unsafe.Add(a, uint32(aj)+160))
	m.T0[au].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto u
}
func Fn11036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aE = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 53589
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30434
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+123345, b)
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
	Fn10781(m, ac+53335, 838, ac+933)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 53589
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30434
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, l+123345, b+32)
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
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[67])))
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
	Fn10781(m, T+53335, S, T+933)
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
	al = Fn10947(m, l3, x, b+56, b+72, l2, j, ak+53589)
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
	ag = Fn10947(m, l3, x, b+56, b+72, l2, j, af+53589)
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
	L = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[68])))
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
func Fn11058(m *base.Module, l0 int32, l1 int32) int32 {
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
		av = Fn11061(m, l0, l1)
		a = m.M
		return av
	}
	aw = m.G38
	if T != aw {
		goto c
	}
	ax = Fn11062(m, l0, l1)
	a = m.M
	return ax
J:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G38
	if U == az {
		aA = Fn11063(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G37
	if U != aB {
		goto c
	}
	aC = Fn11064(m, l0, l1)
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
func Fn11476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	aF = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[70])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 37492
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+123345, b)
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
	Fn11333(m, af+37448, 113, af+1119)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 37492
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30434
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, n+123345, b+32)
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
	L = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[71])))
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
	Fn11333(m, W+37448, V, W+1119)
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
	ao = Fn11460(m, l3, B, b+56, v, b+72, l2, k, an+37492, v)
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
	aj = Fn11460(m, l3, B, b+56, s, b+72, l2, k, ai+37492, s)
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
	Q = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[72])))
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
func Fn11967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[73])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 57808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 123923
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+123345, b)
	a = m.M
a:
	af = m.G1
	Fn11698(m, af+57794, 1083, af+1714)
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
	Fn11698(m, ac+57794, 1085, ac+1714)
	a = m.M
	g = 0
	goto d
e:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[76])))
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
	p = Fn11686(m, i, P, Q, R)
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
	G = Fn11701(m, v)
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
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[74])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[75])))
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
	aj = Fn11866(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ai+57808, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 57808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+123345, b+32)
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
func Fn11968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[73])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 57900
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 123923
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+123345, b)
	a = m.M
a:
	af = m.G1
	Fn11698(m, af+57886, 1088, af+1714)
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
	Fn11698(m, ac+57886, 1090, ac+1714)
	a = m.M
	g = 0
	goto d
e:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[76])))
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
	p = Fn11686(m, i, P, Q, R)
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
	G = Fn11701(m, v)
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
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[74])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[77])))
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
	aj = Fn11866(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ai+57900, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 57900
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+123345, b+32)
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
func Fn11972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[73])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 57777
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 123923
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+123345, b)
	a = m.M
a:
	af = m.G1
	Fn11698(m, af+57763, 1118, af+1714)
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
	Fn11698(m, ac+57763, 1120, ac+1714)
	a = m.M
	g = 0
	goto d
e:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[78])))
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
	p = Fn11686(m, i, P, Q, R)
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
	G = Fn11701(m, v)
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
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[74])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[75])))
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
	aj = Fn11866(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ai+57777, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 57777
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+123345, b+32)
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
func Fn11973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[73])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 57863
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 123923
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+123345, b)
	a = m.M
a:
	af = m.G1
	Fn11698(m, af+57849, 1123, af+1714)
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
	Fn11698(m, ac+57849, 1125, ac+1714)
	a = m.M
	g = 0
	goto d
e:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[78])))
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
	p = Fn11686(m, i, P, Q, R)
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
	G = Fn11701(m, v)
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
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[74])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[77])))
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
	aj = Fn11866(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ai+57863, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 57863
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+123345, b+32)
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
func Fn12197(m *base.Module, l0 int32, l1 int32) int32 {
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
		aA = Fn12198(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G38
	if V != aB {
		goto c
	}
	aC = Fn12199(m, l0, l1)
	a = m.M
	return aC
L:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = m.G38
	if W == aE {
		aF = Fn12200(m, l0, l1)
		a = m.M
		return aF
	}
	aG = m.G37
	if W != aG {
		goto c
	}
	aH = Fn12201(m, l0, l1)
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
func Fn12276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aI = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[80])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 103078
	ax = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	K = e + 6331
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
	N = e + 30434
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, e+123345, b)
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
	Fn12236(m, Q+99414, 14, Q+874)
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
	Fn12236(m, ac+99414, ab, ac+874)
	a = m.M
	n = aa
	f = 0
	goto k
c:
	aE = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[81])))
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
	am = Fn12277(m, l3, l1+l2<<2, b+56, b+72, l2, q, al+103078)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 123923
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, h+123345, b+32)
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
	K = e + 7301
	goto r
s:
	L = 1
	goto t
u:
	N = e + 123923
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
func Fn12291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aD = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[83])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 22465
	az = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	X = d + 6331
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
	Z = d + 30434
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, d+123345, b)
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
	Fn12236(m, ae+22370, 77, ae+874)
	a = m.M
b:
	m.G0 = b + 96
	return 0
c:
	ax = m.G57
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	Fn12284(m, ay)
	a = m.M
	Q = m.G1
	Fn12236(m, Q+22370, 96, Q+874)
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
	ah = Fn12277(m, l3, l1+l2<<2, b+64, b+80, l2, n, ag+22465)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 22465
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 123923
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, e+123345, b+32)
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
	X = d + 7301
	goto r
s:
	Y = 1
	goto t
u:
	Z = d + 123923
	goto v
}
func Fn12309(m *base.Module, l0 int32, l1 int32) int32 {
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
		aA = Fn12316(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G38
	if V != aB {
		goto c
	}
	aC = Fn12317(m, l0, l1)
	a = m.M
	return aC
L:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = m.G38
	if W == aE {
		aF = Fn12318(m, l0, l1)
		a = m.M
		return aF
	}
	aG = m.G37
	if W != aG {
		goto c
	}
	aH = Fn12319(m, l0, l1)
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
func Fn12414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aE = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[85])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 63734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+123345, b)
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
	Fn12346(m, ae+63703, 94, ae+2443)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 63734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30434
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+123345, b+32)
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
	an = Fn12386(m, l3, C, b+56, x, b+72, l2, k, am+63734, x)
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
	ai = Fn12386(m, l3, C, b+56, u, b+72, l2, k, ah+63734, u)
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
	Fn12346(m, V+63703, h, V+2443)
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
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	n = 97
	az = m.G25
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	g = Fn12344(m, aA, b+60, -2147483647)
	a = m.M
	if g == S {
		h = n
		goto b
	}
	Fn12402(m, g)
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
func Fn12506(m *base.Module, l0 int32) {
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
	if aq != ao+7682 {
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
	v = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[87])))
	if 7 < v {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if at != 84 {
		goto v
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[87]))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(ak+991460+v<<2+2524))) = l0
	return
u:
	return
v:
	au = *(*int32)(unsafe.Add(a, uint32(aj)+160))
	m.T0[au].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto u
}
func Fn12974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aG = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[88])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 123923
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, q+123345, b)
	a = m.M
b:
	ah = m.G1
	Fn12914(m, ah+102551, 109, ah+2255)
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
	Fn12914(m, ad+102551, 110, ad+2255)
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
	ax = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[89])))
	w = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[91])))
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
	d = Fn12972(m, c, g, 0)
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
	G = Fn12913(m, v)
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
	ap = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[89])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[90])))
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
	al = Fn12956(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, ak+103078, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 123923
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, o+123345, b+32)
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
	U = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[92])))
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
	K = Fn12913(m, w)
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
func Fn13751(m *base.Module, l0 int32, l1 int32) int32 {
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
		av = Fn13752(m, l0, l1)
		a = m.M
		return av
	}
	aw = m.G38
	if T != aw {
		goto c
	}
	ax = Fn13753(m, l0, l1)
	a = m.M
	return ax
J:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G38
	if U == az {
		aA = Fn13754(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G37
	if U != aB {
		goto c
	}
	aC = Fn13755(m, l0, l1)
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
func Fn14104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	az = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[93])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 52782
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 123923
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+123345, b)
	a = m.M
a:
	aa = m.G1
	Fn13806(m, aa+52742, 184, aa+2798)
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
	C = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[95])))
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
	E = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[96])))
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
	Fn13806(m, W+52742, 188, W+2798)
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
	y = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[94])))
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
	ae = Fn14062(m, l3, l1+l2<<2, b+64, r, b+60, l2, p, ad+52782, r)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 52782
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 123923
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, j+123345, b+32)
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
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[97])))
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
func Fn14380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aE = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[98])))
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
	am = Fn14349(m, l3, l1+l2<<2, b+64, b+76, B, s, al+112403)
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
	O = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[99])))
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
	Fn14299(m, f)
	a = m.M
	Fn14299(m, j)
	a = m.M
	Fn14299(m, i)
	a = m.M
	ab = m.G1
	Fn14309(m, ab+112395, 104, ab+2550)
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
	Fn14309(m, ai+112395, 103, ai+2550)
	a = m.M
	k = r
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 112403
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 123923
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, q+123345, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 112403
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 123923
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+123345, b)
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
	aw = m.Env.Py_EnterRecursiveCall(m, av+19374)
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
	m.Env.PyErr_SetString(m, aA, ay+55649)
	a = m.M
	i = d
	j = v
	goto b
}
