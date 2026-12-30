//go:build !arm64 && !amd64

package p122

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p121"
	"unsafe"
)

func Fn472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, ad, b, A, r, s, B, t, C, u, D, v, ae, af, E, ag int32
	var F, ah, G, f, ai, w, aj, g, H, x, y, I, z, J, ak, K int32
	var al, L, c, am, N, O, an, ao, ap, d, aq, ar, h, i, P, Q int32
	var j, R, S, k, T, U, V, l, as, at, au, n, W, X, o, Y int32
	var Z, p, aa, ab, ac, e int32
	var av, aw int64
	_, _, _ = am, ap, au
	q = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	A = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == q {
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
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 36243
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 21106
	am = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	N = c + 4536
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if l2 < 2 {
		goto s
	}
	O = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, c+104387, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ac = m.G1
	Fn225(m, ac+36235, 761, ac+2828)
	a = m.M
	e = 0
c:
	m.G0 = b + 96
	return e
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 36243
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	as = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+104387, b+32)
	a = m.M
	goto d
a:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = Fn473(m, aq, ar, d)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		e = h
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		e = h
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		e = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = h
	goto c
i:
	switch l2 + -2 {
	case 0:
		x = q
		goto n
	case 1:
		goto u
	default:
		goto p
	}
j:
	v = 0
	ae = m.G1
	af = Fn351(m, l3, l1+l2<<2, b+64, v, b+80, l2, r, ae+36243, v)
	a = m.M
	if af < v {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E != 0 {
		f = E
		goto v
	}
	ag = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < F {
		goto w
	}
	ah = m.G12
	*(*int32)(unsafe.Add(a, uint32(ah))) = F + 1
w:
	G = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	f = G
v:
	if 1 < uint32(l2) {
		d = f
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ai == 0 {
		V = l2
		goto m
	}
	w = l2 + 1
	if w == 2 {
		d = f
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b+80+w<<2)))
	if aj == 0 {
		V = w
		goto m
	}
	d = f
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	if x != 0 {
		d = x
		goto a
	}
	ak = m.G12
	K = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < K {
		goto C
	}
	al = m.G12
	*(*int32)(unsafe.Add(a, uint32(al))) = K + 1
C:
	L = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	d = L
	goto a
u:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	x = g
	goto n
q:
	N = c + 5039
	goto r
s:
	O = 2
	goto t
}
func Fn477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ab, b, ac, q, r, y, s, ad, ae, e, k, af, ag, ah, l int32
	var z, t, A, ai, u, aj, g, B, n, ak, al, am, C, D, E, an int32
	var ao, ap, F, c, aq, G, ar, H, as, at, d, o, I, au, av, v int32
	var w, J, K, L, N, h, f, O, P, Q, R, S, T, U, V, W int32
	var X, i, p, Y, Z, aa, j int32
	var aw int64
	_, _ = ah, am
	x = 0
	ab = m.G0
	b = ab - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ac = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	if l3 == x {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 8693
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104795
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+104387, b)
	a = m.M
a:
	aa = m.G1
	Fn225(m, aa+8680, 855, aa+2828)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		j = i
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		j = i
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = i
	goto c
b:
	X = m.G1
	Fn225(m, X+8680, 860, X+2828)
	a = m.M
	i = 0
	goto i
d:
	aq = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[5])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if H == 0 {
		goto o
	}
	as = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	d = as
p:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto q
	}
	if 1073741823 < o {
		goto j
	}
	I = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = m.G22
	if au == av {
		goto r
	}
	h = d
	f = 0
	O = b + 60
	P = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	Q = 0
	R = Fn236(m, h, O, P, Q)
	a = m.M
	if f == Q {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if R == 0 {
		goto b
	}
	i = R
	goto i
t:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto u
	}
	an = m.G17
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, E, ao)
	a = m.M
	if ap == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	F = Fn244(m, u)
	a = m.M
	if F == 0 {
		goto b
	}
	c = F
	goto d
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
f:
	A = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	aj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ai, u, aj)
	a = m.M
	if g == 0 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
	c = g
	goto d
g:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	t = l
	goto f
h:
	s = 0
	ad = m.G1
	ae = Fn351(m, l3, l1+l2<<2, b+56, s, b+52, l2, q, ad+8693, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae < s {
		goto v
	}
	if l2 != 0 {
		t = e
		goto f
	}
	if e != 0 {
		t = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 8693
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104795
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+104387, b+32)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
o:
	at = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	d = at
	goto p
q:
	if 1073741823 < o {
		goto b
	}
	W = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
r:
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
	h = v
	f = w
	O = b + 56
	P = 2
	goto s
}
func Fn583(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, ad, b, A, r, s, B, t, C, u, D, v, ae, af, E, ag int32
	var F, ah, G, f, ai, w, aj, g, H, x, y, I, z, J, ak, K int32
	var al, L, c, am, N, O, an, ao, ap, d, aq, ar, h, i, P, Q int32
	var j, R, S, k, T, U, V, l, as, at, au, n, W, X, o, Y int32
	var Z, p, aa, ab, ac, e int32
	var av, aw int64
	_, _, _ = am, ap, au
	q = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	A = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == q {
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
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 39575
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 21106
	am = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	N = c + 4536
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if l2 < 2 {
		goto s
	}
	O = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, c+104387, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ac = m.G1
	Fn702(m, ac+39523, 453, ac+1578)
	a = m.M
	e = 0
c:
	m.G0 = b + 96
	return e
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 39575
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	as = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+104387, b+32)
	a = m.M
	goto d
a:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = Fn868(m, aq, ar, d)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		e = h
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		e = h
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		e = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = h
	goto c
i:
	switch l2 + -2 {
	case 0:
		x = q
		goto n
	case 1:
		goto u
	default:
		goto p
	}
j:
	v = 0
	ae = m.G1
	af = Fn785(m, l3, l1+l2<<2, b+64, v, b+80, l2, r, ae+39575, v)
	a = m.M
	if af < v {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E != 0 {
		f = E
		goto v
	}
	ag = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < F {
		goto w
	}
	ah = m.G12
	*(*int32)(unsafe.Add(a, uint32(ah))) = F + 1
w:
	G = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	f = G
v:
	if 1 < uint32(l2) {
		d = f
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ai == 0 {
		V = l2
		goto m
	}
	w = l2 + 1
	if w == 2 {
		d = f
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b+80+w<<2)))
	if aj == 0 {
		V = w
		goto m
	}
	d = f
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	if x != 0 {
		d = x
		goto a
	}
	ak = m.G12
	K = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < K {
		goto C
	}
	al = m.G12
	*(*int32)(unsafe.Add(a, uint32(al))) = K + 1
C:
	L = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	d = L
	goto a
u:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	x = g
	goto n
q:
	N = c + 5039
	goto r
s:
	O = 2
	goto t
}
func Fn977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, w, Z, j, x, p, y, q, z, aa, ab, r, A, s, B int32
	var k, ac, ad, ae, af, ag, C, t, u, D, ah, E, F, v, c, d int32
	var ai, aj, ak, al, G, am, H, e, f, an, I, ao, ap, J, K, L int32
	var N, O, g, P, Q, R, S, h, l, aq, ar, as, n, T, U, o int32
	var V, W, X, i int32
	var at int64
	_, _ = ae, as
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	at = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+104387, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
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
	X = m.G1
	Fn886(m, X+75305, 96, X+2447)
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
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+104387, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	am = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[10])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(an)+76))
	if I == 0 {
		goto q
	}
	ao = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, H, e)
	a = m.M
	J = ao
r:
	if -1 < J {
		goto s
	}
	K = m.G1
	Fn886(m, K+75305, 97, K+2447)
	a = m.M
	g = 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		i = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = g
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto t
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
u:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto u
	}
	v = E
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = v
	d = b + 72 + v<<2
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		h = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	af = m.G1
	ag = Fn978(m, l3, x, b+56, b+72, l2, j, af+77019)
	a = m.M
	if ag < 0 {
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
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aa = m.G1
	ab = Fn978(m, l3, x, b+56, b+72, l2, j, aa+77019)
	a = m.M
	if ab < 0 {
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
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto v
	}
	goto e
q:
	ap = m.Env.PyObject_SetAttr(m, f, H, e)
	a = m.M
	J = ap
	goto r
s:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		g = L
		goto i
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	g = O
	goto i
}
func Fn1089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, ac, b, z, r, s, A, t, B, u, C, ad, ae, D, af, E int32
	var ag, F, f, ah, v, ai, g, G, w, x, H, y, I, aj, J, ak int32
	var K, c, al, L, N, am, an, ao, d, ap, aq, h, i, O, P, j int32
	var Q, R, k, S, T, U, l, ar, as, at, n, V, W, o, X, Y int32
	var p, Z, aa, ab, e int32
	var au, av int64
	_, _, _ = al, ao, at
	q = 0
	ac = m.G0
	b = ac - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	z = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == q {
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
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 41174
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 21106
	al = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	L = c + 4536
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if l2 < 2 {
		goto s
	}
	N = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, c+104387, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn886(m, ab+41158, 1164, ab+2447)
	a = m.M
	e = 0
c:
	m.G0 = b + 96
	return e
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 41174
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	ar = m.G13
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, l+104387, b+32)
	a = m.M
	goto d
a:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = Fn1090(m, ap, aq, d)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		e = h
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		e = h
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		e = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = h
	goto c
i:
	switch l2 + -2 {
	case 0:
		w = q
		goto n
	case 1:
		goto u
	default:
		goto p
	}
j:
	ad = m.G1
	ae = Fn978(m, l3, l1+l2<<2, b+64, b+80, l2, r, ad+41174)
	a = m.M
	if ae < 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D != 0 {
		f = D
		goto v
	}
	af = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < E {
		goto w
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = E + 1
w:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	f = F
v:
	if 1 < uint32(l2) {
		d = f
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ah == 0 {
		U = l2
		goto m
	}
	v = l2 + 1
	if v == 2 {
		d = f
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+80+v<<2)))
	if ai == 0 {
		U = v
		goto m
	}
	d = f
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	if w != 0 {
		d = w
		goto a
	}
	aj = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < J {
		goto C
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = J + 1
C:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	d = K
	goto a
u:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	w = g
	goto n
q:
	L = c + 5039
	goto r
s:
	N = 2
	goto t
}
func Fn1118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, V, b, W, p, q, t, X, Y, e, h, Z, aa, ab, i, u int32
	var c, v, w, ac, ad, f, x, y, r, d, j, z, ae, af, A, k int32
	var B, ag, l, ah, ai, aj, C, D, ak, al, E, n, F, G, H, am int32
	var I, J, K, L, N, O, P, Q, R, g, S, T, U, o int32
	var an int64
	_, _ = ab, aj
	s = 0
	V = m.G0
	b = V - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	W = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	if l3 == s {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 98132
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104795
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+104387, b)
	a = m.M
a:
	U = m.G1
	Fn886(m, U+98114, 1417, U+2447)
	a = m.M
	o = 0
e:
	m.G0 = b + 64
	return o
f:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		o = g
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = g
	goto e
c:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		g = P
		goto f
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	g = R
	goto f
b:
	L = m.G1
	Fn886(m, L+98114, 1418, L+2447)
	a = m.M
	g = 0
	goto f
j:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto b
k:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto b
	}
	K = d
	goto j
l:
	am = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= am {
		goto c
	}
	goto k
q:
	if 1073741823 < j {
		goto b
	}
	H = j + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H == 0 {
		K = f
		goto j
	}
	goto b
r:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	E = 0
	n = m.Env.PyObject_VectorcallMethod(m, al, b+56, int32(-2147483646), E)
	a = m.M
	if n == E {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
s:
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
d:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
t:
	w = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, ad, b+56, int32(-2147483646), int32(0))
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto m
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if f == 0 {
		goto b
	}
	r = 0
	d = Fn896(m, f, r, r)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == r {
		goto q
	}
	if 1073741823 < j {
		goto n
	}
	z = j + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = m.G37
	if ae != af {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A <= k {
		goto l
	}
	if k <= A>>1 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k + 1
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ag+k<<2))) = d
	goto c
g:
	if l2 != 1 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	c = i
	goto d
h:
	X = m.G1
	Y = Fn978(m, l3, l1+l2<<2, b+56, b+52, l2, p, X+98132)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y < 0 {
		goto s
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 98132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104795
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, h+104387, b+32)
	a = m.M
	goto a
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < t {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto h
}
func Fn1166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, U, b, V, p, q, t, W, X, d, i, Y, Z, aa, j, u int32
	var c, v, w, ab, ac, e, x, y, z, k, ad, ae, af, A, B, r int32
	var g, l, C, D, ag, ah, n, E, F, G, H, I, J, K, L, N int32
	var O, h, P, Q, f, R, S, T, o int32
	var ai int64
	_, _ = aa, af
	s = 0
	U = m.G0
	b = U - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	V = m.G1
	ai = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == s {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 98104
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104795
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, k+104387, b)
	a = m.M
a:
	T = m.G1
	Fn886(m, T+98086, 1679, T+2447)
	a = m.M
	o = 0
d:
	m.G0 = b + 64
	return o
b:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		o = f
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		o = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = f
	goto d
o:
	r = 0
	g = Fn896(m, e, r, r)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == r {
		goto p
	}
	if 1073741823 < l {
		goto g
	}
	C = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, ah, b+56, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if n == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		h = I
		goto j
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	h = K
j:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		f = h
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		f = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = h
	goto b
s:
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
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
t:
	w = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, ac, b+56, int32(-2147483646), int32(0))
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto k
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if e != 0 {
		goto o
	}
	z = m.G1
	Fn886(m, z+98086, 1680, z+2447)
	a = m.M
	f = 0
	goto b
e:
	if l2 != 1 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto c
f:
	W = m.G1
	X = Fn978(m, l3, l1+l2<<2, b+56, b+52, l2, p, W+98104)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X < 0 {
		goto s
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 98104
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104795
	Y = m.G13
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, i+104387, b+32)
	a = m.M
	goto a
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < t {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto f
r:
	O = m.G1
	Fn886(m, O+98086, 1681, O+2447)
	a = m.M
	h = 0
	goto j
p:
	if 1073741823 < l {
		goto l
	}
	L = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	N = m.G1
	Fn886(m, N+98086, 1680, N+2447)
	a = m.M
	f = 0
	goto b
}
func Fn1911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, ac, b, z, r, s, A, t, B, u, C, ad, ae, D, af, E int32
	var ag, F, f, ah, v, ai, g, G, w, x, H, y, I, aj, J, ak int32
	var K, c, al, L, N, am, an, ao, d, ap, aq, h, i, O, P, j int32
	var Q, R, k, S, T, U, l, ar, as, at, n, V, W, o, X, Y int32
	var p, Z, aa, ab, e int32
	var au, av int64
	_, _, _ = al, ao, at
	q = 0
	ac = m.G0
	b = ac - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	z = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == q {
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
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 55621
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 21106
	al = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	L = c + 4536
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if l2 < 2 {
		goto s
	}
	N = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, c+104387, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn1782(m, ab+55419, 429, ab+798)
	a = m.M
	e = 0
c:
	m.G0 = b + 96
	return e
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 55621
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	ar = m.G13
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, l+104387, b+32)
	a = m.M
	goto d
a:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = Fn1912(m, ap, aq, d)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		e = h
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		e = h
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		e = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = h
	goto c
i:
	switch l2 + -2 {
	case 0:
		w = q
		goto n
	case 1:
		goto u
	default:
		goto p
	}
j:
	ad = m.G1
	ae = Fn1884(m, l3, l1+l2<<2, b+64, b+80, l2, r, ad+55621)
	a = m.M
	if ae < 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D != 0 {
		f = D
		goto v
	}
	af = m.G12
	E = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < E {
		goto w
	}
	ag = m.G12
	*(*int32)(unsafe.Add(a, uint32(ag))) = E + 1
w:
	F = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	f = F
v:
	if 1 < uint32(l2) {
		d = f
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ah == 0 {
		U = l2
		goto m
	}
	v = l2 + 1
	if v == 2 {
		d = f
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+80+v<<2)))
	if ai == 0 {
		U = v
		goto m
	}
	d = f
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	if w != 0 {
		d = w
		goto a
	}
	aj = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < J {
		goto C
	}
	ak = m.G12
	*(*int32)(unsafe.Add(a, uint32(ak))) = J + 1
C:
	K = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	d = K
	goto a
u:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	w = g
	goto n
q:
	L = c + 5039
	goto r
s:
	N = 2
	goto t
}
func Fn2279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, w, Z, j, x, p, y, q, z, aa, ab, r, A, s, B int32
	var k, ac, ad, ae, af, ag, C, t, u, D, ah, E, F, v, c, d int32
	var ai, aj, ak, al, G, am, H, e, f, an, I, ao, ap, J, K, L int32
	var N, O, g, P, Q, R, S, h, l, aq, ar, as, n, T, U, o int32
	var V, W, X, i int32
	var at int64
	_, _ = ae, as
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	at = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+104387, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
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
	X = m.G1
	Fn2171(m, X+76664, 103, X+1602)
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
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+104387, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	am = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[22])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(an)+76))
	if I == 0 {
		goto q
	}
	ao = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, H, e)
	a = m.M
	J = ao
r:
	if -1 < J {
		goto s
	}
	K = m.G1
	Fn2171(m, K+76664, 104, K+1602)
	a = m.M
	g = 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		i = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = g
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto t
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
u:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto u
	}
	v = E
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = v
	d = b + 72 + v<<2
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		h = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	af = m.G1
	ag = Fn2280(m, l3, x, b+56, b+72, l2, j, af+77019)
	a = m.M
	if ag < 0 {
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
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aa = m.G1
	ab = Fn2280(m, l3, x, b+56, b+72, l2, j, aa+77019)
	a = m.M
	if ab < 0 {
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
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto v
	}
	goto e
q:
	ap = m.Env.PyObject_SetAttr(m, f, H, e)
	a = m.M
	J = ap
	goto r
s:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		g = L
		goto i
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	g = O
	goto i
}
func Fn2686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, w, X, i, x, p, y, q, z, Y, Z, r, A, s, B int32
	var j, aa, ab, ac, ad, ae, C, t, u, D, af, E, F, v, d, e int32
	var ag, ah, ai, aj, G, c, H, I, ak, al, f, J, K, L, N, O int32
	var k, P, Q, g, l, am, an, ao, n, R, S, o, T, U, V, h int32
	var ap int64
	_, _ = ac, ao
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	ap = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 71131
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	V = m.G1
	Fn2460(m, V+70940, 445, V+2690)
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
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 71131
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, l+104387, b+32)
	a = m.M
	goto c
o:
	g = d + 2
	goto a
p:
	g = d + 3
	goto a
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, al, b+56, int32(-2147483647), I)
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
	if f != 0 {
		goto r
	}
	L = m.G1
	Fn2460(m, L+70940, 445, L+2690)
	a = m.M
r:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		h = f
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		h = f
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		h = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = f
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if af == 0 {
		g = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag == 0 {
		g = d
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ah != 0 {
		goto v
	}
	g = d + 1
	goto a
l:
	ad = m.G1
	ae = Fn2662(m, l3, x, b+56, b+72, l2, i, ad+71131)
	a = m.M
	if ae < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	Y = m.G1
	Z = Fn2662(m, l3, x, b+56, b+72, l2, i, Y+71131)
	a = m.M
	if Z < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ai = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ai == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aj == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 97489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn2460(m, U+97311, 447, U+2690)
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 97489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn2460(m, K+97311, 447, K+2690)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn2662(m, l3, x, b+56, b+72, l2, j, ac+97489)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn2662(m, l3, x, b+56, b+72, l2, j, X+97489)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 98926
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn2460(m, U+98875, 456, U+2690)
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 98926
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn2460(m, K+98875, 456, K+2690)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn2662(m, l3, x, b+56, b+72, l2, j, ac+98926)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn2662(m, l3, x, b+56, b+72, l2, j, X+98926)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 98060
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn2460(m, U+98009, 457, U+2690)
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 98060
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn2460(m, K+98009, 457, K+2690)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn2662(m, l3, x, b+56, b+72, l2, j, ac+98060)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn2662(m, l3, x, b+56, b+72, l2, j, X+98060)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, w, X, i, x, p, y, q, z, Y, Z, r, A, s, B int32
	var j, aa, ab, ac, ad, ae, C, t, u, D, af, E, F, v, d, e int32
	var ag, ah, ai, aj, G, c, H, I, ak, al, f, J, K, L, N, O int32
	var k, P, Q, g, l, am, an, ao, n, R, S, o, T, U, V, h int32
	var ap int64
	_, _ = ac, ao
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	ap = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 93236
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	V = m.G1
	Fn2460(m, V+93185, 464, V+2690)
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
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 93236
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, l+104387, b+32)
	a = m.M
	goto c
o:
	g = d + 2
	goto a
p:
	g = d + 3
	goto a
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, al, b+56, int32(-2147483647), I)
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
	if f != 0 {
		goto r
	}
	L = m.G1
	Fn2460(m, L+93185, 464, L+2690)
	a = m.M
r:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		h = f
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		h = f
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		h = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = f
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if af == 0 {
		g = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag == 0 {
		g = d
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ah != 0 {
		goto v
	}
	g = d + 1
	goto a
l:
	ad = m.G1
	ae = Fn2662(m, l3, x, b+56, b+72, l2, i, ad+93236)
	a = m.M
	if ae < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	Y = m.G1
	Z = Fn2662(m, l3, x, b+56, b+72, l2, i, Y+93236)
	a = m.M
	if Z < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ai = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ai == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aj == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 92546
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn2460(m, U+92495, 465, U+2690)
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 92546
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn2460(m, K+92495, 465, K+2690)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn2662(m, l3, x, b+56, b+72, l2, j, ac+92546)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn2662(m, l3, x, b+56, b+72, l2, j, X+92546)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 99334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn2460(m, U+99283, 466, U+2690)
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 99334
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn2460(m, K+99283, 466, K+2690)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn2662(m, l3, x, b+56, b+72, l2, j, ac+99334)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn2662(m, l3, x, b+56, b+72, l2, j, X+99334)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 98805
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn2460(m, U+98754, 467, U+2690)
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 98805
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn2460(m, K+98754, 467, K+2690)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn2662(m, l3, x, b+56, b+72, l2, j, ac+98805)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn2662(m, l3, x, b+56, b+72, l2, j, X+98805)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 97937
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn2460(m, U+97886, 468, U+2690)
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 97937
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn2460(m, K+97886, 468, K+2690)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn2662(m, l3, x, b+56, b+72, l2, j, ac+97937)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn2662(m, l3, x, b+56, b+72, l2, j, X+97937)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 96947
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn2460(m, U+96896, 469, U+2690)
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 96947
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn2460(m, K+96896, 469, K+2690)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn2662(m, l3, x, b+56, b+72, l2, j, ac+96947)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn2662(m, l3, x, b+56, b+72, l2, j, X+96947)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 95949
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn2460(m, U+95898, 470, U+2690)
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 95949
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn2460(m, K+95898, 470, K+2690)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn2662(m, l3, x, b+56, b+72, l2, j, ac+95949)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn2662(m, l3, x, b+56, b+72, l2, j, X+95949)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 97877
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn2460(m, U+97826, 478, U+2690)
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 97877
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn2460(m, K+97826, 478, K+2690)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn2662(m, l3, x, b+56, b+72, l2, j, ac+97877)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn2662(m, l3, x, b+56, b+72, l2, j, X+97877)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, w, X, i, x, p, y, q, z, Y, Z, r, A, s, B int32
	var j, aa, ab, ac, ad, ae, C, t, u, D, af, E, F, v, d, e int32
	var ag, ah, ai, aj, G, c, H, I, ak, al, f, J, K, L, N, O int32
	var k, P, Q, g, l, am, an, ao, n, R, S, o, T, U, V, h int32
	var ap int64
	_, _ = ac, ao
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	ap = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 96887
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	V = m.G1
	Fn2460(m, V+96836, 479, V+2690)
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
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 96887
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, l+104387, b+32)
	a = m.M
	goto c
o:
	g = d + 2
	goto a
p:
	g = d + 3
	goto a
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, al, b+56, int32(-2147483647), I)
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
	if f != 0 {
		goto r
	}
	L = m.G1
	Fn2460(m, L+96836, 479, L+2690)
	a = m.M
r:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		h = f
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		h = f
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		h = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = f
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if af == 0 {
		g = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag == 0 {
		g = d
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ah != 0 {
		goto v
	}
	g = d + 1
	goto a
l:
	ad = m.G1
	ae = Fn2662(m, l3, x, b+56, b+72, l2, i, ad+96887)
	a = m.M
	if ae < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	Y = m.G1
	Z = Fn2662(m, l3, x, b+56, b+72, l2, i, Y+96887)
	a = m.M
	if Z < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ai = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ai == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aj == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 95889
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn2460(m, U+95838, 483, U+2690)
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 95889
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn2460(m, K+95838, 483, K+2690)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn2662(m, l3, x, b+56, b+72, l2, j, ac+95889)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn2662(m, l3, x, b+56, b+72, l2, j, X+95889)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 92363
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn2460(m, U+92312, 488, U+2690)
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 92363
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn2460(m, K+92312, 488, K+2690)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn2662(m, l3, x, b+56, b+72, l2, j, ac+92363)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn2662(m, l3, x, b+56, b+72, l2, j, X+92363)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 93476
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn2460(m, U+93425, 516, U+2690)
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 93476
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn2460(m, K+93425, 516, K+2690)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn2662(m, l3, x, b+56, b+72, l2, j, ac+93476)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn2662(m, l3, x, b+56, b+72, l2, j, X+93476)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 92933
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn2460(m, U+92882, 517, U+2690)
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 92933
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn2460(m, K+92882, 517, K+2690)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn2662(m, l3, x, b+56, b+72, l2, j, ac+92933)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn2662(m, l3, x, b+56, b+72, l2, j, X+92933)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 92243
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn2460(m, U+92192, 518, U+2690)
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 92243
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn2460(m, K+92192, 518, K+2690)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn2662(m, l3, x, b+56, b+72, l2, j, ac+92243)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn2662(m, l3, x, b+56, b+72, l2, j, X+92243)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, x, Y, i, y, q, z, r, A, Z, aa, s, B, t, C int32
	var j, ab, ac, ad, ae, af, D, u, v, E, ag, F, G, w, d, e int32
	var ah, ai, aj, ak, H, c, I, al, am, an, J, ao, ap, aq, K, L int32
	var N, f, k, O, P, l, Q, R, g, n, ar, as, at, o, S, T int32
	var p, U, V, W, h int32
	var au int64
	_, _ = ad, at
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	au = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto i
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto j
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 97624
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, j+104387, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	W = m.G1
	Fn2460(m, W+97556, 1847, W+2690)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 97624
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	ar = m.G13
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+104387, b+32)
	a = m.M
	goto c
o:
	g = d + 2
	goto a
p:
	g = d + 3
	goto a
b:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto g
	}
	I = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[35])))
	am = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[36])))
	an = m.Env.PyDict_SetItem(m, c, al, am)
	a = m.M
	if an < 0 {
		goto q
	}
	J = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[37])))
	ap = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[38])))
	aq = m.Env.PyDict_SetItem(m, c, ao, ap)
	a = m.M
	if -1 < aq {
		f = c
		goto r
	}
q:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	N = m.G1
	Fn2460(m, N+97556, 1847, N+2690)
	a = m.M
	f = 0
r:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		h = f
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		h = f
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		h = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = f
	goto e
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto s
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
t:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if ag == 0 {
		g = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto t
	}
	w = F
s:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = w
	e = b + 72 + w<<2
u:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if ah == 0 {
		g = d
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ai != 0 {
		goto v
	}
	g = d + 1
	goto a
l:
	ae = m.G1
	af = Fn2662(m, l3, y, b+56, b+72, l2, i, ae+97624)
	a = m.M
	if af < 0 {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	Z = m.G1
	aa = Fn2662(m, l3, y, b+56, b+72, l2, i, Z+97624)
	a = m.M
	if aa < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto j
v:
	aj = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aj == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ak == 0 {
		goto p
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, x, Y, i, y, q, z, r, A, Z, aa, s, B, t, C int32
	var j, ab, ac, ad, ae, af, D, u, v, E, ag, F, G, w, d, e int32
	var ah, ai, aj, ak, H, c, I, al, am, an, J, ao, ap, aq, K, L int32
	var N, f, k, O, P, l, Q, R, g, n, ar, as, at, o, S, T int32
	var p, U, V, W, h int32
	var au int64
	_, _ = ad, at
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	au = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto i
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto j
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 96636
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, j+104387, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	W = m.G1
	Fn2460(m, W+96569, 1930, W+2690)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 96636
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	ar = m.G13
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+104387, b+32)
	a = m.M
	goto c
o:
	g = d + 2
	goto a
p:
	g = d + 3
	goto a
b:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto g
	}
	I = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[35])))
	am = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[36])))
	an = m.Env.PyDict_SetItem(m, c, al, am)
	a = m.M
	if an < 0 {
		goto q
	}
	J = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[37])))
	ap = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[39])))
	aq = m.Env.PyDict_SetItem(m, c, ao, ap)
	a = m.M
	if -1 < aq {
		f = c
		goto r
	}
q:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	N = m.G1
	Fn2460(m, N+96569, 1930, N+2690)
	a = m.M
	f = 0
r:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		h = f
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		h = f
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		h = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = f
	goto e
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto s
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
t:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if ag == 0 {
		g = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto t
	}
	w = F
s:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = w
	e = b + 72 + w<<2
u:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if ah == 0 {
		g = d
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ai != 0 {
		goto v
	}
	g = d + 1
	goto a
l:
	ae = m.G1
	af = Fn2662(m, l3, y, b+56, b+72, l2, i, ae+96636)
	a = m.M
	if af < 0 {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	Z = m.G1
	aa = Fn2662(m, l3, y, b+56, b+72, l2, i, Z+96636)
	a = m.M
	if aa < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto j
v:
	aj = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aj == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ak == 0 {
		goto p
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, ac, b, z, r, s, A, t, B, u, C, ad, ae, D, af, E int32
	var ag, F, f, ah, v, ai, g, G, w, x, H, y, I, aj, J, ak int32
	var K, c, al, L, N, am, an, ao, d, ap, aq, h, i, O, P, j int32
	var Q, R, k, S, T, U, l, ar, as, at, n, V, W, o, X, Y int32
	var p, Z, aa, ab, e int32
	var au, av int64
	_, _, _ = al, ao, at
	q = 0
	ac = m.G0
	b = ac - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	z = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == q {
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
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 61640
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 21106
	al = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	L = c + 4536
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if l2 < 2 {
		goto s
	}
	N = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, c+104387, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn2460(m, ab+61589, 2112, ab+2690)
	a = m.M
	e = 0
c:
	m.G0 = b + 96
	return e
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 61640
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	ar = m.G13
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, l+104387, b+32)
	a = m.M
	goto d
a:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = Fn2856(m, ap, aq, d)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		e = h
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		e = h
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		e = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = h
	goto c
i:
	switch l2 + -2 {
	case 0:
		w = q
		goto n
	case 1:
		goto u
	default:
		goto p
	}
j:
	ad = m.G1
	ae = Fn2662(m, l3, l1+l2<<2, b+64, b+80, l2, r, ad+61640)
	a = m.M
	if ae < 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D != 0 {
		f = D
		goto v
	}
	af = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < E {
		goto w
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = E + 1
w:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	f = F
v:
	if 1 < uint32(l2) {
		d = f
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ah == 0 {
		U = l2
		goto m
	}
	v = l2 + 1
	if v == 2 {
		d = f
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+80+v<<2)))
	if ai == 0 {
		U = v
		goto m
	}
	d = f
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	if w != 0 {
		d = w
		goto a
	}
	aj = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < J {
		goto C
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = J + 1
C:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	d = K
	goto a
u:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	w = g
	goto n
q:
	L = c + 5039
	goto r
s:
	N = 2
	goto t
}
func Fn2870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, ac, b, z, r, s, A, t, B, u, C, ad, ae, D, af, E int32
	var ag, F, f, ah, v, ai, g, G, w, x, H, y, I, aj, J, ak int32
	var K, c, al, L, N, am, an, ao, d, ap, aq, h, i, O, P, j int32
	var Q, R, k, S, T, U, l, ar, as, at, n, V, W, o, X, Y int32
	var p, Z, aa, ab, e int32
	var au, av int64
	_, _, _ = al, ao, at
	q = 0
	ac = m.G0
	b = ac - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	z = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == q {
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
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 70538
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 21106
	al = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	L = c + 4536
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if l2 < 2 {
		goto s
	}
	N = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, c+104387, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn2460(m, ab+70487, 2189, ab+2690)
	a = m.M
	e = 0
c:
	m.G0 = b + 96
	return e
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 70538
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	ar = m.G13
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, l+104387, b+32)
	a = m.M
	goto d
a:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = Fn2871(m, ap, aq, d)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		e = h
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		e = h
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		e = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = h
	goto c
i:
	switch l2 + -2 {
	case 0:
		w = q
		goto n
	case 1:
		goto u
	default:
		goto p
	}
j:
	ad = m.G1
	ae = Fn2662(m, l3, l1+l2<<2, b+64, b+80, l2, r, ad+70538)
	a = m.M
	if ae < 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D != 0 {
		f = D
		goto v
	}
	af = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < E {
		goto w
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = E + 1
w:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	f = F
v:
	if 1 < uint32(l2) {
		d = f
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ah == 0 {
		U = l2
		goto m
	}
	v = l2 + 1
	if v == 2 {
		d = f
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+80+v<<2)))
	if ai == 0 {
		U = v
		goto m
	}
	d = f
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	if w != 0 {
		d = w
		goto a
	}
	aj = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < J {
		goto C
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = J + 1
C:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	d = K
	goto a
u:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	w = g
	goto n
q:
	L = c + 5039
	goto r
s:
	N = 2
	goto t
}
func Fn4171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, Z, b, aa, q, r, z, s, ab, ac, f, n, ad, ae, af, o int32
	var A, d, B, ag, t, ah, h, C, p, ai, aj, ak, D, E, F, al int32
	var am, an, G, e, H, ao, u, ap, i, I, J, aq, ar, as, K, g int32
	var v, at, au, L, av, aw, ax, N, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, O, c, P, Q, R, S, T, w, U, x, V, j, k, W int32
	var X, Y, l int32
	var aI int64
	_, _ = af, ak
	y = 0
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	aa = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == y {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 52920
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104795
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, p+104387, b)
	a = m.M
a:
	Y = m.G1
	Fn4108(m, Y+52894, 91, Y+1242)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
d:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		l = j
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		l = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = j
	goto c
e:
	Fn4087(m, w)
	a = m.M
	U = m.G1
	Fn4108(m, U+52894, 92, U+1242)
	a = m.M
	x = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == x {
		l = x
		goto c
	}
	j = x
	k = V
	goto d
j:
	w = 0
	goto e
f:
	H = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[43])))
	u = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[45])))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ao, u, ap)
	a = m.M
	if i == 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		g = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	g = i
k:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(v)+84))
	au = m.G47
	L = m.G12
	if v == au {
		c = L
		goto b
	}
	if at&100663296 != 0 {
		c = L
		goto b
	}
	av = m.G12
	aw = m.G47
	ax = m.Env.PyType_IsSubtype(m, v, aw)
	a = m.M
	if ax != 0 {
		c = av
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = m.G48
	az = m.G12
	if N == ay {
		c = az
		goto b
	}
	aA = m.G12
	aB = m.G48
	aC = m.Env.PyType_IsSubtype(m, N, aB)
	a = m.M
	if aC != 0 {
		c = aA
		goto b
	}
	aD = m.G12
	aE = m.Env.PyObject_IsInstance(m, d, e)
	a = m.M
	if aE != 0 {
		c = aD
		goto b
	}
	aF = m.G11
	aG = m.G12
	aH = m.Env.PyObject_IsInstance(m, d, g)
	a = m.M
	if aH != 0 {
		goto q
	}
	O = aF
r:
	c = O
b:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		j = c
		k = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	j = c
	k = d
	goto d
s:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto t
	}
	al = m.G17
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_GivenExceptionMatches(m, F, am)
	a = m.M
	if an == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	G = Fn4110(m, t)
	a = m.M
	if G == 0 {
		goto j
	}
	e = G
	goto f
u:
	if f == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	B = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[43])))
	t = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ag, t, ah)
	a = m.M
	if h == 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		e = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	e = h
	goto f
h:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto g
i:
	s = 0
	ab = m.G1
	ac = Fn4159(m, l3, l1+l2<<2, b+64, s, b+76, l2, q, ab+52920, s)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac < s {
		goto u
	}
	if l2 != 0 {
		d = f
		goto g
	}
	if f != 0 {
		d = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 52920
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104795
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, n+104387, b+32)
	a = m.M
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
p:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto x
	}
	aq = m.G17
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_GivenExceptionMatches(m, J, ar)
	a = m.M
	if as == 0 {
		w = e
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	K = Fn4110(m, u)
	a = m.M
	if K == 0 {
		w = e
		goto e
	}
	g = K
	goto k
q:
	O = aG
	goto r
}
func Fn4830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, W, b, X, r, s, x, Y, Z, f, l, aa, ab, ac, n, y int32
	var c, ad, z, ae, A, af, o, ag, ah, ai, B, C, aj, d, j, ak int32
	var D, al, E, am, an, g, F, G, H, I, ao, ap, t, J, aq, ar int32
	var as, K, at, L, au, av, e, u, aw, N, ax, O, ay, az, v, p int32
	var q, P, Q, R, S, h, i, T, U, V, k int32
	var aA int64
	_, _ = ac, ai
	w = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	X = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == w {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 8907
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104795
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, o+104387, b)
	a = m.M
a:
	V = m.G1
	Fn4675(m, V+8849, 231, V+1805)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
h:
	j = 0
	if d == j {
		p = j
		q = j
		goto d
	}
	ak = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[48])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if E == 0 {
		goto n
	}
	am = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	g = am
o:
	if g != 0 {
		goto p
	}
	p = 0
	q = d
d:
	Fn4641(m, q)
	a = m.M
	Fn4641(m, p)
	a = m.M
	P = m.G1
	Fn4675(m, P+8849, 232, P+1805)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q != 0 {
		h = Q
		i = j
		goto c
	}
	k = j
	goto b
q:
	aj = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	d = aj
	goto h
r:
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
	ad = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[47])))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if A == 0 {
		goto q
	}
	af = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	d = af
	goto h
f:
	if l2 != 1 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	c = n
	goto e
g:
	Y = m.G1
	Z = Fn4803(m, l3, l1+l2<<2, b+64, b+76, l2, r, Y+8907)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 8907
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104795
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+104387, b+32)
	a = m.M
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
c:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		k = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		k = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = i
	goto b
u:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	h = c
	i = v
	goto c
n:
	an = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	g = an
	goto o
p:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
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
	ao = m.G5
	if g != ao {
		goto v
	}
	ap = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[49])))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		h = c
		i = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[49])))
	h = c
	i = ar
	goto c
v:
	as = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[47])))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if L == 0 {
		goto w
	}
	au = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	e = au
x:
	u = 0
	if e == u {
		p = u
		q = u
		goto d
	}
	aw = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[48])))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if O == 0 {
		goto y
	}
	ay = m.T0[O].(func(*base.Module, int32, int32) int32)(m, e, N)
	a = m.M
	v = ay
z:
	if v != 0 {
		goto u
	}
	p = e
	q = 0
	goto d
w:
	av = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	e = av
	goto x
y:
	az = m.Env.PyObject_GetAttr(m, e, N)
	a = m.M
	v = az
	goto z
}
func Fn5451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, ac, b, s, t, c, u, o, p, v, w, ad, ae, x, af, y int32
	var ag, z, e, A, ah, B, ai, C, f, g, D, aj, ak, al, am, an int32
	var q, ao, ap, aq, ar, h, E, F, as, G, at, i, H, I, J, K int32
	var L, N, O, P, Q, au, R, av, aw, j, ax, ay, az, k, S, T int32
	var l, U, V, n, W, X, Y, Z, aa, d int32
	var ab, aA, aB int64
	_, _, _ = an, ar, az
	r = 0
	ac = m.G0
	b = ac - 96
	m.G0 = b
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	s = 1
	if s < l2 {
		goto n
	}
	t = s
o:
	c = m.Env.PyTuple_FromArray(m, l1+4, t+-1)
	a = m.M
	if c == 0 {
		d = r
		goto a
	}
	u = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	if l3 == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto h
	}
	if l2 == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	w = 0
	ad = m.G1
	ae = Fn5429(m, l3, l1+l2<<2, b+64, b+80|4, w, o, ad+31740)
	a = m.M
	if ae < w {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x != 0 {
		e = x
		goto q
	}
	af = m.G49
	y = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < y {
		goto r
	}
	ag = m.G49
	*(*int32)(unsafe.Add(a, uint32(ag))) = y + 1
r:
	z = m.G49
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	e = z
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A != 0 {
		f = A
		goto s
	}
	ah = m.G49
	B = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < B {
		goto t
	}
	ai = m.G49
	*(*int32)(unsafe.Add(a, uint32(ai))) = B + 1
t:
	C = m.G49
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	f = C
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if g != 0 {
		goto u
	}
	D = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D + 31740
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, D+91793, b+48)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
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
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= Y {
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
	aa = m.G1
	Fn5325(m, aa+31709, 378, aa+878)
	a = m.M
	d = r
a:
	m.G0 = b + 96
	return d
n:
	t = l2
	goto o
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 31740
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104795
	ax = m.G13
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, j+104387, b)
	a = m.M
	goto b
u:
	as = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < G {
		goto v
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = G + 1
v:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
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
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	au = m.G5
	if 1073741824 <= Q {
		d = au
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	av = m.G5
	if R != 0 {
		d = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aw = m.G5
	d = aw
	goto a
h:
	if l2 < 1 {
		goto i
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 31740
	ao = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	ap = m.G13
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+91793, b+32)
	a = m.M
	goto c
}
func Fn5683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, ac, b, ad, p, q, v, ae, af, f, k, ag, ah, ai, l, w int32
	var c, aj, x, ak, y, al, n, am, an, ao, z, A, ap, d, B, C int32
	var aq, D, ar, E, as, at, h, F, G, H, I, au, av, o, aw, J int32
	var ax, ay, e, K, az, L, aA, N, aB, aC, i, O, P, aD, Q, aE int32
	var aF, r, s, R, S, T, U, V, W, X, Y, j, g, Z, aa, ab int32
	var t int32
	var aG int64
	_, _ = ai, ao
	u = 0
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	ad = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == u {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 53263
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104795
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, n+104387, b)
	a = m.M
a:
	ab = m.G1
	Fn5516(m, ab+53223, 321, ab+2659)
	a = m.M
	t = 0
g:
	m.G0 = b + 80
	return t
h:
	B = 0
	C = 323
	if d == B {
		s = C
		goto c
	}
	aq = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[55])))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if E == 0 {
		goto o
	}
	as = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	h = as
p:
	if h != 0 {
		goto q
	}
	T = 0
	U = d
	V = C
r:
	Fn5484(m, U)
	a = m.M
	Fn5484(m, T)
	a = m.M
	W = m.G1
	Fn5516(m, W+53223, V, W+2659)
	a = m.M
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == X {
		t = B
		goto g
	}
	j = X
	g = Y
b:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	t = j
	goto g
s:
	ap = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	d = ap
	goto h
t:
	if f == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	aj = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[54])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if y == 0 {
		goto s
	}
	al = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	d = al
	goto h
e:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	c = l
	goto d
f:
	ae = m.G1
	af = Fn5653(m, l3, l1+l2<<2, b+64, b+76, l2, p, ae+53263)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af < 0 {
		goto t
	}
	if l2 != 0 {
		c = f
		goto d
	}
	if f != 0 {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 53263
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104795
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+104387, b+32)
	a = m.M
	goto a
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto f
j:
	T = R
	U = 0
	V = S
	goto r
c:
	R = 0
	S = s
	goto j
o:
	at = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	h = at
	goto p
q:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if h == au {
		goto w
	}
	aw = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[54])))
	if o == 0 {
		goto x
	}
	ax = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	e = ax
y:
	K = 324
	if e == 0 {
		s = K
		goto c
	}
	az = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[55])))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if N == 0 {
		goto z
	}
	aB = m.T0[N].(func(*base.Module, int32, int32) int32)(m, e, L)
	a = m.M
	i = aB
A:
	if i == 0 {
		R = e
		S = K
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		j = i
		g = c
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		j = i
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = i
	g = c
	goto b
w:
	aD = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[56])))
	if o == 0 {
		goto B
	}
	aE = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	r = aE
C:
	if r != 0 {
		j = r
		g = c
		goto b
	}
	s = 326
	goto c
x:
	ay = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	e = ay
	goto y
z:
	aC = m.Env.PyObject_GetAttr(m, e, L)
	a = m.M
	i = aC
	goto A
B:
	aF = m.Env.PyObject_GetAttr(m, c, Q)
	a = m.M
	r = aF
	goto C
}
func Fn5741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, w, X, j, x, p, y, q, z, Y, Z, r, A, s, B int32
	var k, aa, ab, ac, ad, ae, C, t, u, D, af, E, F, v, d, e int32
	var ag, ah, ai, aj, G, f, c, H, I, ak, al, g, J, K, L, N int32
	var O, P, Q, h, l, am, an, ao, n, R, S, o, T, U, V, i int32
	var ap int64
	_, _ = ac, ao
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	w = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	ap = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 62429
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	V = m.G1
	Fn5516(m, V+62389, 953, V+2659)
	a = m.M
	i = 0
e:
	m.G0 = b + 80
	return i
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if n == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 62429
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	I = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, al, b+64, int32(-2147483645), int32(0))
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
	if g != 0 {
		goto r
	}
	L = m.G1
	Fn5516(m, L+62389, 964, L+2659)
	a = m.M
r:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 0 {
		i = g
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		i = g
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 56 + l2<<2
	D = C
t:
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if af == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 56 + v<<2
u:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag == 0 {
		h = d
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ah != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ad = m.G1
	ae = Fn5653(m, l3, x, b+64, b+56, l2, j, ad+62429)
	a = m.M
	if ae < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	Y = m.G1
	Z = Fn5653(m, l3, x, b+64, b+56, l2, j, Y+62429)
	a = m.M
	if Z < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	goto h
v:
	ai = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ai == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aj == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn5745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, w, X, j, x, p, y, q, z, Y, Z, r, A, s, B int32
	var k, aa, ab, ac, ad, ae, C, t, u, D, af, E, F, v, d, e int32
	var ag, ah, ai, aj, G, f, c, H, I, ak, al, g, J, K, L, N int32
	var O, P, Q, h, l, am, an, ao, n, R, S, o, T, U, V, i int32
	var ap int64
	_, _ = ac, ao
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	w = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	ap = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 69012
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	V = m.G1
	Fn5516(m, V+68972, 1029, V+2659)
	a = m.M
	i = 0
e:
	m.G0 = b + 80
	return i
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if n == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 69012
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	I = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, al, b+64, int32(-2147483645), int32(0))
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
	if g != 0 {
		goto r
	}
	L = m.G1
	Fn5516(m, L+68972, 1040, L+2659)
	a = m.M
r:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 0 {
		i = g
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		i = g
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 56 + l2<<2
	D = C
t:
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if af == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 56 + v<<2
u:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag == 0 {
		h = d
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ah != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ad = m.G1
	ae = Fn5653(m, l3, x, b+64, b+56, l2, j, ad+69012)
	a = m.M
	if ae < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	Y = m.G1
	Z = Fn5653(m, l3, x, b+64, b+56, l2, j, Y+69012)
	a = m.M
	if Z < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	goto h
v:
	ai = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ai == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aj == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn5754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 60684
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn5516(m, U+60644, 1127, U+2659)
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 60684
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn5516(m, K+60644, 1136, K+2659)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn5653(m, l3, x, b+56, b+72, l2, j, ac+60684)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn5653(m, l3, x, b+56, b+72, l2, j, X+60684)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn5755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 60505
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn5516(m, U+60465, 1138, U+2659)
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 60505
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn5516(m, K+60465, 1147, K+2659)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn5653(m, l3, x, b+56, b+72, l2, j, ac+60505)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn5653(m, l3, x, b+56, b+72, l2, j, X+60505)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn5758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 61405
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn5516(m, U+61365, 1169, U+2659)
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 61405
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn5516(m, K+61365, 1178, K+2659)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn5653(m, l3, x, b+56, b+72, l2, j, ac+61405)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn5653(m, l3, x, b+56, b+72, l2, j, X+61405)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn5759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 60963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn5516(m, U+60923, 1180, U+2659)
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 60963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn5516(m, K+60923, 1189, K+2659)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn5653(m, l3, x, b+56, b+72, l2, j, ac+60963)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn5653(m, l3, x, b+56, b+72, l2, j, X+60963)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn5760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 61153
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn5516(m, U+61113, 1191, U+2659)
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 61153
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn5516(m, K+61113, 1200, K+2659)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn5653(m, l3, x, b+56, b+72, l2, j, ac+61153)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn5653(m, l3, x, b+56, b+72, l2, j, X+61153)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn5761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, j, x, p, y, q, z, X, Y, r, A, s, B int32
	var k, Z, aa, ab, ac, ad, C, t, u, D, ae, E, F, v, d, e int32
	var af, ag, ah, ai, G, f, c, H, aj, ak, g, I, J, K, L, N int32
	var O, P, h, l, al, am, an, n, Q, R, o, S, T, U, i int32
	var ao int64
	_, _ = ab, an
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 63087
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn5516(m, U+63047, 1202, U+2659)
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 63087
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b+32)
	a = m.M
	goto c
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	K = m.G1
	Fn5516(m, K+63047, 1211, K+2659)
	a = m.M
r:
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
	if f == 0 {
		i = g
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		i = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == 0 {
		h = t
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
		goto b
	}
	d = v
	e = b + 72 + v<<2
u:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		h = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ag != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	ac = m.G1
	ad = Fn5653(m, l3, x, b+56, b+72, l2, j, ac+63087)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
g:
	if l2 != 2 {
		goto n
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
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn5653(m, l3, x, b+56, b+72, l2, j, X+63087)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ai == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn5812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, x, Y, i, y, q, z, r, A, Z, aa, s, B, t, C int32
	var j, ab, ac, ad, ae, af, D, u, v, E, ag, F, G, w, d, e int32
	var ah, ai, aj, ak, H, c, I, al, am, an, J, ao, ap, aq, K, L int32
	var N, f, k, O, P, l, Q, R, g, n, ar, as, at, o, S, T int32
	var p, U, V, W, h int32
	var au int64
	_, _ = ad, at
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	au = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto i
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto j
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 70294
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, j+104387, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	W = m.G1
	Fn5516(m, W+70254, 2282, W+2659)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 70294
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	ar = m.G13
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+104387, b+32)
	a = m.M
	goto c
o:
	g = d + 2
	goto a
p:
	g = d + 3
	goto a
b:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto g
	}
	I = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	am = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[65])))
	an = m.Env.PyDict_SetItem(m, c, al, am)
	a = m.M
	if an < 0 {
		goto q
	}
	J = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[66])))
	ap = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[67])))
	aq = m.Env.PyDict_SetItem(m, c, ao, ap)
	a = m.M
	if -1 < aq {
		f = c
		goto r
	}
q:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	N = m.G1
	Fn5516(m, N+70254, 2291, N+2659)
	a = m.M
	f = 0
r:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		h = f
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		h = f
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		h = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = f
	goto e
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto s
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
t:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if ag == 0 {
		g = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto t
	}
	w = F
s:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = w
	e = b + 72 + w<<2
u:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if ah == 0 {
		g = d
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ai != 0 {
		goto v
	}
	g = d + 1
	goto a
l:
	ae = m.G1
	af = Fn5653(m, l3, y, b+56, b+72, l2, i, ae+70294)
	a = m.M
	if af < 0 {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	Z = m.G1
	aa = Fn5653(m, l3, y, b+56, b+72, l2, i, Z+70294)
	a = m.M
	if aa < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto j
v:
	aj = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aj == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ak == 0 {
		goto p
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn5860(m *base.Module, l0 int32) int32 {
	a := m.M
	var af, i, ag, ah, ai, aj, l, z, A, B, ak, q, al, k, C, D int32
	var am, an, ao, E, b, F, c, ap, r, G, aq, ar, H, as, s, I int32
	var at, au, J, K, av, L, aw, ax, t, N, ay, az, aA, aB, u, O int32
	var d, P, Q, R, S, v, aC, T, U, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, n, V, aO, o, w, W, e, X, aP, aQ, Y, aR int32
	var Z, p, aa, ab, ac, aS, x, ad, aT, aU, y, f, g, h, ae, j int32
	af = m.G0
	i = af - 16
	m.G0 = i
	ag = m.G12
	if l0 == ag {
		goto d
	}
	ah = m.G11
	if l0 == ah {
		goto d
	}
	ai = m.G5
	if l0 != ai {
		goto l
	}
d:
	aj = m.G12
	A = base.B2i32(l0 == aj)
m:
	if A == 0 {
		goto n
	}
	B = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[69])))
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[70])))
	al = *(*int32)(unsafe.Add(a, uint32(q)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ak, q, al)
	a = m.M
	if k == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		b = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = C + 1
	b = k
e:
	F = 0
	c = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if c != 0 {
		goto p
	}
	f = F
	g = 0
	h = b
a:
	Fn5484(m, h)
	a = m.M
	Fn5484(m, g)
	a = m.M
	Fn5484(m, f)
	a = m.M
	ae = m.G1
	Fn5516(m, ae+5168, 2926, ae+2659)
	a = m.M
	j = 0
b:
	m.G0 = i + 16
	return j
l:
	l = 0
	z = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if z < l {
		f = l
		g = l
		h = l
		goto a
	}
	A = z
	goto m
f:
	y = 0
	f = y
	g = y
	h = y
	goto a
n:
	aS = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[68])))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ad {
		j = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ad + 1
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[68])))
	j = aU
	goto b
o:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto q
	}
	am = m.G17
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, D, an)
	a = m.M
	if ao == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	E = Fn5519(m, q)
	a = m.M
	if E == 0 {
		goto f
	}
	b = E
	goto e
p:
	ap = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[71])))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[71])))
	H = ar
r:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	as = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[72])))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[72])))
	J = au
s:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < K {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = K + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(av)+64))
	if L == 0 {
		goto u
	}
	aw = m.G1
	ax = m.Env.Py_EnterRecursiveCall(m, aw+8445)
	a = m.M
	if ax != 0 {
		f = F
		g = c
		h = b
		goto a
	}
	t = 0
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, b, c, t)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		d = N
		goto g
	}
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay != 0 {
		f = t
		g = c
		h = b
		goto a
	}
	az = m.G1
	aA = m.G18
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.Env.PyErr_SetString(m, aB, az+40250)
	a = m.M
	f = t
	g = c
	h = b
	goto a
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = m.G25
	if v != aC {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T <= 1073741823 {
		goto w
	}
	e = d
c:
	X = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	Y = 4
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = Fn5688(m, i+Y, 3, aR+Y, Z<<25>>31+int32(uint32(Z)>>2)&7)
	a = m.M
	if p != 0 {
		goto x
	}
	aa = 0
	f = aa
	g = e
	h = aa
	goto a
u:
	u = 0
	O = m.Env.PyObject_Call(m, b, c, u)
	a = m.M
	if O == u {
		f = u
		g = c
		h = b
		goto a
	}
	d = O
	goto g
j:
	if 1073741823 < w {
		e = o
		goto c
	}
	W = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		e = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = o
	goto c
v:
	aD = m.G24
	if v != aD {
		goto y
	}
	aE = m.G24
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+44))
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	n = aG
k:
	if n != 0 {
		goto z
	}
	V = 0
	f = d
	g = V
	h = V
	goto a
w:
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	o = d
	w = U
	goto j
y:
	aH = m.G23
	if v == aH {
		aI = m.G23
		aJ = *(*int32)(unsafe.Add(a, uint32(aI)+44))
		aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		n = aK
		goto k
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[75])))
	aN = m.Env.PyObject_Format(m, d, aM)
	a = m.M
	n = aN
	goto k
z:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	o = n
	w = aO
	goto j
x:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		j = p
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		j = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = p
	goto b
}
func Fn6552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, w, Z, j, x, p, y, q, z, aa, ab, r, A, s, B int32
	var k, ac, ad, ae, af, ag, C, t, u, D, ah, E, F, v, c, d int32
	var ai, aj, ak, al, G, am, H, e, f, an, I, ao, ap, J, K, L int32
	var N, O, g, P, Q, R, S, h, l, aq, ar, as, n, T, U, o int32
	var V, W, X, i int32
	var at int64
	_, _ = ae, as
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	at = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+104387, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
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
	X = m.G1
	Fn6406(m, X+76326, 1550, X+1553)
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
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+104387, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	am = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[78])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(an)+76))
	if I == 0 {
		goto q
	}
	ao = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, H, e)
	a = m.M
	J = ao
r:
	if -1 < J {
		goto s
	}
	K = m.G1
	Fn6406(m, K+76326, 1551, K+1553)
	a = m.M
	g = 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		i = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = g
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto t
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
u:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto u
	}
	v = E
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = v
	d = b + 72 + v<<2
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		h = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	af = m.G1
	ag = Fn6510(m, l3, x, b+56, b+72, l2, j, af+77019)
	a = m.M
	if ag < 0 {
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
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aa = m.G1
	ab = Fn6510(m, l3, x, b+56, b+72, l2, j, aa+77019)
	a = m.M
	if ab < 0 {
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
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto v
	}
	goto e
q:
	ap = m.Env.PyObject_SetAttr(m, f, H, e)
	a = m.M
	J = ap
	goto r
s:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		g = L
		goto i
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	g = O
	goto i
}
func Fn6579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aa, b, ab, q, r, w, ac, ad, d, l, ae, af, ag, n, x int32
	var g, y, ah, s, ai, h, z, o, aj, ak, al, A, B, C, am, an int32
	var ao, D, c, ap, E, aq, F, ar, as, e, at, au, t, u, G, H int32
	var I, J, f, i, K, L, N, O, P, Q, R, S, T, U, V, W int32
	var j, p, X, Y, Z, k int32
	var av int64
	_, _ = ag, al
	v = 0
	aa = m.G0
	b = aa - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	ab = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	if l3 == v {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 3455
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104795
	aj = m.G13
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+104387, b)
	a = m.M
a:
	Z = m.G1
	Fn6406(m, Z+3394, 1898, Z+1553)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		k = j
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		k = j
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = j
	goto c
b:
	W = m.G1
	Fn6406(m, W+3394, 1899, W+1553)
	a = m.M
	j = 0
	goto i
d:
	ap = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[78])))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if F == 0 {
		goto o
	}
	ar = m.T0[F].(func(*base.Module, int32, int32) int32)(m, g, E)
	a = m.M
	e = ar
p:
	if e == 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G22
	if at == au {
		goto r
	}
	f = 0
	i = c
	K = b + 60
	L = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	N = Fn6392(m, i, K, L)
	a = m.M
	if f == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if N == 0 {
		goto b
	}
	j = N
	goto i
t:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto u
	}
	am = m.G17
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, C, an)
	a = m.M
	if ao == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	D = Fn6409(m, s)
	a = m.M
	if D == 0 {
		goto b
	}
	c = D
	goto d
v:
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
	ah = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[80])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[81])))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ah, s, ai)
	a = m.M
	if h == 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
	c = h
	goto d
g:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	g = n
	goto f
h:
	ac = m.G1
	ad = Fn6510(m, l3, l1+l2<<2, b+56, b+52, l2, q, ac+3455)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ad < 0 {
		goto v
	}
	if l2 != 0 {
		g = d
		goto f
	}
	if d != 0 {
		g = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 3455
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104795
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+104387, b+32)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
o:
	as = m.Env.PyObject_GetAttr(m, g, E)
	a = m.M
	e = as
	goto p
q:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
r:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
y:
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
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
	f = u
	i = t
	K = b + 56
	L = 2
	goto s
}
func Fn7188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, W, b, X, r, s, x, Y, Z, f, l, aa, ab, ac, n, y int32
	var c, ad, z, ae, A, af, o, ag, ah, ai, B, C, aj, d, j, ak int32
	var D, al, E, am, an, g, F, G, H, I, ao, ap, t, J, aq, ar int32
	var as, K, at, L, au, av, e, u, aw, N, ax, O, ay, az, v, p int32
	var q, P, Q, R, S, h, i, T, U, V, k int32
	var aA int64
	_, _ = ac, ai
	w = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	X = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == w {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 8907
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104795
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, o+104387, b)
	a = m.M
a:
	V = m.G1
	Fn7028(m, V+8883, 188, V+1830)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
h:
	j = 0
	if d == j {
		p = j
		q = j
		goto d
	}
	ak = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[84])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if E == 0 {
		goto n
	}
	am = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	g = am
o:
	if g != 0 {
		goto p
	}
	p = 0
	q = d
d:
	Fn6994(m, q)
	a = m.M
	Fn6994(m, p)
	a = m.M
	P = m.G1
	Fn7028(m, P+8883, 189, P+1830)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q != 0 {
		h = Q
		i = j
		goto c
	}
	k = j
	goto b
q:
	aj = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	d = aj
	goto h
r:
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
	ad = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[83])))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if A == 0 {
		goto q
	}
	af = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	d = af
	goto h
f:
	if l2 != 1 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	c = n
	goto e
g:
	Y = m.G1
	Z = Fn7161(m, l3, l1+l2<<2, b+64, b+76, l2, r, Y+8907)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 8907
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104795
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+104387, b+32)
	a = m.M
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
c:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		k = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		k = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = i
	goto b
u:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	h = c
	i = v
	goto c
n:
	an = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	g = an
	goto o
p:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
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
	ao = m.G5
	if g != ao {
		goto v
	}
	ap = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[85])))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		h = c
		i = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[85])))
	h = c
	i = ar
	goto c
v:
	as = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[83])))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if L == 0 {
		goto w
	}
	au = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	e = au
x:
	u = 0
	if e == u {
		p = u
		q = u
		goto d
	}
	aw = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[84])))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if O == 0 {
		goto y
	}
	ay = m.T0[O].(func(*base.Module, int32, int32) int32)(m, e, N)
	a = m.M
	v = ay
z:
	if v != 0 {
		goto u
	}
	p = e
	q = 0
	goto d
w:
	av = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	e = av
	goto x
y:
	az = m.Env.PyObject_GetAttr(m, e, N)
	a = m.M
	v = az
	goto z
}
func Fn7920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b, y, ab, j, z, p, A, q, B, r, ac, ad, s, C, t int32
	var D, k, ae, af, ag, u, ah, ai, E, v, w, F, aj, G, H, x int32
	var c, d, ak, al, am, an, I, ao, J, e, f, ap, K, aq, ar, L int32
	var N, O, P, Q, g, R, S, T, U, h, l, as, at, au, n, V int32
	var W, o, X, Y, Z, i int32
	var av int64
	_, _ = ag, au
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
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
	z = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+104387, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Z = m.G1
	Fn7795(m, Z+76414, 141, Z+1337)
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
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	as = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+104387, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	ao = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[88])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+76))
	if K == 0 {
		goto q
	}
	aq = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, f, J, e)
	a = m.M
	L = aq
r:
	if -1 < L {
		goto s
	}
	N = m.G1
	Fn7795(m, N+76414, 142, N+1337)
	a = m.M
	g = 0
i:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		i = g
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		i = g
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto t
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
u:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto u
	}
	x = G
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = x
	d = b + 72 + x<<2
v:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak == 0 {
		h = c
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if al != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	u = 0
	ah = m.G1
	ai = Fn7900(m, l3, z, b+56, u, b+72, l2, j, ah+77019, u)
	a = m.M
	if ai < u {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	ac = m.G1
	ad = Fn7900(m, l3, z, b+56, r, b+72, l2, j, ac+77019, r)
	a = m.M
	if ad < r {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	am = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if am == 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if an == 0 {
		goto p
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto v
	}
	goto e
q:
	ar = m.Env.PyObject_SetAttr(m, f, J, e)
	a = m.M
	L = ar
	goto r
s:
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		g = O
		goto i
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	g = Q
	goto i
}
func Fn7945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b, y, ab, j, z, p, A, q, B, r, ac, ad, s, C, t int32
	var D, k, ae, af, ag, u, ah, ai, E, v, w, F, aj, G, H, x int32
	var c, d, ak, al, am, an, I, ao, J, e, f, ap, K, aq, ar, L int32
	var N, O, P, Q, g, R, S, T, U, h, l, as, at, au, n, V int32
	var W, o, X, Y, Z, i int32
	var av int64
	_, _ = ag, au
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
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
	z = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+104387, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Z = m.G1
	Fn7795(m, Z+76467, 278, Z+1337)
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
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	as = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+104387, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	ao = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[91])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+76))
	if K == 0 {
		goto q
	}
	aq = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, f, J, e)
	a = m.M
	L = aq
r:
	if -1 < L {
		goto s
	}
	N = m.G1
	Fn7795(m, N+76467, 279, N+1337)
	a = m.M
	g = 0
i:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		i = g
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		i = g
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto t
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
u:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto u
	}
	x = G
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = x
	d = b + 72 + x<<2
v:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak == 0 {
		h = c
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if al != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	u = 0
	ah = m.G1
	ai = Fn7900(m, l3, z, b+56, u, b+72, l2, j, ah+77019, u)
	a = m.M
	if ai < u {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	ac = m.G1
	ad = Fn7900(m, l3, z, b+56, r, b+72, l2, j, ac+77019, r)
	a = m.M
	if ad < r {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	am = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if am == 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if an == 0 {
		goto p
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto v
	}
	goto e
q:
	ar = m.Env.PyObject_SetAttr(m, f, J, e)
	a = m.M
	L = ar
	goto r
s:
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		g = O
		goto i
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	g = Q
	goto i
}
func Fn8085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aa, b, ab, q, r, z, ac, ad, e, i, ae, af, ag, j, A int32
	var c, ah, B, ai, C, aj, k, ak, al, am, D, E, an, l, d, ao int32
	var s, F, ap, aq, G, H, t, ar, as, u, I, J, g, at, v, K int32
	var au, av, L, w, N, n, O, P, Q, f, R, S, T, U, V, x int32
	var W, o, p, X, Y, Z, h int32
	var aw int64
	_, _ = ag, am
	y = 0
	aa = m.G0
	b = aa - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ab = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	if l3 == y {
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 79860
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104795
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+104387, b)
	a = m.M
a:
	Z = m.G1
	Fn7978(m, Z+79598, 41, Z+1015)
	a = m.M
	h = 0
c:
	m.G0 = b + 64
	return h
h:
	if l == 0 {
		goto b
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		n = l
		goto i
	}
	ao = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[93])))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		G = s
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[93])))
	G = aq
o:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
p:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	u = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483647), t)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto j
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if u == 0 {
		f = t
		goto d
	}
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		n = u
		goto i
	}
	at = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[95])))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		L = v
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[95])))
	L = av
q:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	w = m.Env.PyList_New(m, int32(2))
	a = m.M
	if w == 0 {
		f = g
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(N))) = d
	o = w
	p = c
r:
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		h = o
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		h = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = o
	goto c
s:
	an = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	l = an
	goto h
t:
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
e:
	ah = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[93])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	if C == 0 {
		goto s
	}
	aj = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	l = aj
	goto h
f:
	if l2 != 1 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	c = j
	goto e
g:
	ac = m.G1
	ad = Fn8079(m, l3, l1+l2<<2, b+56, b+52, l2, q, ac+79860)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ad < 0 {
		goto t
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 79860
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104795
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, i+104387, b+32)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto g
b:
	V = m.G1
	Fn7978(m, V+79598, 42, V+1015)
	a = m.M
	x = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W == x {
		h = x
		goto c
	}
	o = x
	p = W
	goto r
d:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if f == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
i:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	Q = 0
	if d == Q {
		goto b
	}
	f = Q
	goto d
}
func Fn8876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, ad, b, A, r, s, B, t, C, u, D, v, ae, af, E, ag int32
	var F, ah, G, f, ai, w, aj, g, H, x, y, I, z, J, ak, K int32
	var al, L, c, am, N, O, an, ao, ap, d, aq, ar, h, i, P, Q int32
	var j, R, S, k, T, U, V, l, as, at, au, n, W, X, o, Y int32
	var Z, p, aa, ab, ac, e int32
	var av, aw int64
	_, _, _ = am, ap, au
	q = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	A = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == q {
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
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 40689
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 21106
	am = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	N = c + 4536
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if l2 < 2 {
		goto s
	}
	O = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, c+104387, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ac = m.G1
	Fn8637(m, ac+40672, 1053, ac+2181)
	a = m.M
	e = 0
c:
	m.G0 = b + 96
	return e
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 40689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	as = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+104387, b+32)
	a = m.M
	goto d
a:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = Fn8877(m, aq, ar, d)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		e = h
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		e = h
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		e = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = h
	goto c
i:
	switch l2 + -2 {
	case 0:
		x = q
		goto n
	case 1:
		goto u
	default:
		goto p
	}
j:
	v = 0
	ae = m.G1
	af = Fn8768(m, l3, l1+l2<<2, b+64, v, b+80, l2, r, ae+40689, v)
	a = m.M
	if af < v {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E != 0 {
		f = E
		goto v
	}
	ag = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < F {
		goto w
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = F + 1
w:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	f = G
v:
	if 1 < uint32(l2) {
		d = f
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ai == 0 {
		V = l2
		goto m
	}
	w = l2 + 1
	if w == 2 {
		d = f
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b+80+w<<2)))
	if aj == 0 {
		V = w
		goto m
	}
	d = f
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	if x != 0 {
		d = x
		goto a
	}
	ak = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < K {
		goto C
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = K + 1
C:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	d = L
	goto a
u:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	x = g
	goto n
q:
	N = c + 5039
	goto r
s:
	O = 2
	goto t
}
func Fn9426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, p, b, az, aA, y, aB, aC, aD, d, K, aE, aF, aG, L, q int32
	var aH, aI, N, O, z, r, aJ, P, s, A, Q, R, aK, e, B, c int32
	var aL, S, aM, C, T, D, U, V, E, F, W, h, G, X, Y, aN int32
	var aO, aP, Z, aa, f, ab, t, ac, ad, ae, aQ, H, aR, n, af, ag int32
	var aS, aT, aU, ah, i, ai, aj, ak, al, am, g, aV, an, ao, ap, j int32
	var aW, aq, aX, ar, as, at, au, aY, u, v, av, aw, o, I, k, l int32
	var w, aZ, ax, x, J int32
	_ = aG
	ay = m.G0
	p = ay - 16
	m.G0 = p
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch az {
	case 0:
		goto r
	case 1:
		goto s
	default:
		J = 0
	}
k:
	m.G0 = p + 16
	return J
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9248(m, l0)
	a = m.M
	J = x
	goto k
a:
	Fn9202(m, l)
	a = m.M
	w = 0
	Fn9202(m, w)
	a = m.M
	Fn9202(m, k)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aZ == w {
		x = w
		goto c
	}
	ax = m.G1
	Fn9428(m)
	a = m.M
	Fn9234(m, ax+29050, 872, ax+2736)
	a = m.M
	x = w
	goto c
e:
	k = I
	l = 0
	goto a
b:
	k = 0
	l = o
	goto a
f:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = m.Env.PyObject_IsInstance(m, aV, g)
	a = m.M
	if an == -1 {
		k = g
		l = f
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if an == 0 {
		goto t
	}
	aW = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[100])))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if ar == 0 {
		goto u
	}
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, j, aq)
	a = m.M
	if as == 0 {
		o = f
		goto b
	}
	u = as
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	J = u
	goto k
d:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto m
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		x = ak
		goto c
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	x = am
	goto c
v:
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	if t == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	ae = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[98])))
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[99])))
	aR = *(*int32)(unsafe.Add(a, uint32(H)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, H, aR)
	a = m.M
	if n == 0 {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		g = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	g = n
	goto f
o:
	X = m.T0[G].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if X != 0 {
		Z = W
		aa = X
		f = h
		ab = G
		goto n
	}
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		i = h
		goto d
	}
	aN = m.G27
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = Fn9259(m, Y, aO)
	a = m.M
	if aP != 0 {
		goto v
	}
	o = h
	goto b
j:
	aL = m.G37
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B != aL {
		goto x
	}
	if S <= e {
		i = c
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(aM+e<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if T < 1073741824 {
		V = T
		E = C
		goto p
	}
	F = C
q:
	Z = e + 1
	aa = F
	f = c
	ab = 0
	goto n
s:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	if l2 == A {
		k = A
		l = s
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R != 0 {
		W = Q
		h = s
		G = R
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = Q
	B = aK
	c = s
	goto j
r:
	aA = m.G5
	if l2 == aA {
		goto y
	}
	y = 0
	if l2 == y {
		I = y
		goto e
	}
	aB = m.G1
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+29677)
	a = m.M
	I = y
	goto e
y:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(p))) = K + 99464
		aE = m.G35
		aF = *(*int32)(unsafe.Add(a, uint32(aE)))
		aG = m.Env.PyErr_Format(m, aF, K+5851, p)
		a = m.M
		L = 0
		k = L
		l = L
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = m.G37
	if q == aH {
		goto z
	}
	aI = m.G32
	if q != aI {
		goto A
	}
z:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		e = N
		B = q
		c = d
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
	e = N
	B = q
	c = d
	goto j
A:
	z = 0
	r = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if r == z {
		I = z
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aJ)+112))
	if P == 0 {
		k = z
		l = r
		goto a
	}
	W = -1
	h = r
	G = P
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
	F = E
	goto q
x:
	if S <= e {
		i = c
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+e<<2+16)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		F = D
		goto q
	}
	V = U
	E = D
	goto p
w:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto B
	}
	aS = m.G17
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, ag, aT)
	a = m.M
	if aU == 0 {
		o = f
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	ah = Fn9237(m, H)
	a = m.M
	if ah == 0 {
		o = f
		goto b
	}
	g = ah
	goto f
t:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		u = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = au + 1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = aY
	goto g
u:
	at = m.Env.PyObject_GetAttr(m, j, aq)
	a = m.M
	if at == 0 {
		o = f
		goto b
	}
	u = at
	goto g
}
func Fn9455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, w, Z, j, x, p, y, q, z, aa, ab, r, A, s, B int32
	var k, ac, ad, ae, af, ag, C, t, u, D, ah, E, F, v, c, d int32
	var ai, aj, ak, al, G, am, H, e, f, an, I, ao, ap, J, K, L int32
	var N, O, g, P, Q, R, S, h, l, aq, ar, as, n, T, U, o int32
	var V, W, X, i int32
	var at int64
	_, _ = ae, as
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	at = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+104387, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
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
	X = m.G1
	Fn9234(m, X+76587, 1162, X+2736)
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
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+104387, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	am = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[103])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(an)+76))
	if I == 0 {
		goto q
	}
	ao = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, H, e)
	a = m.M
	J = ao
r:
	if -1 < J {
		goto s
	}
	K = m.G1
	Fn9234(m, K+76587, 1163, K+2736)
	a = m.M
	g = 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		i = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = g
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto t
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
u:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto u
	}
	v = E
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = v
	d = b + 72 + v<<2
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		h = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	af = m.G1
	ag = Fn9374(m, l3, x, b+56, b+72, l2, j, af+77019)
	a = m.M
	if ag < 0 {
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
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aa = m.G1
	ab = Fn9374(m, l3, x, b+56, b+72, l2, j, aa+77019)
	a = m.M
	if ab < 0 {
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
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto v
	}
	goto e
q:
	ap = m.Env.PyObject_SetAttr(m, f, H, e)
	a = m.M
	J = ap
	goto r
s:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		g = L
		goto i
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	g = O
	goto i
}
