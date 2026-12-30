//go:build !arm64 && !amd64

package p139

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p138"
	"math"
	"unsafe"
)

func Fn313(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, a, g, d, h, i, j, e, c, k, l int32
	f = m.G0
	a = f - 16
	m.G0 = a
	g = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if d != -1 {
		h = m.G1
		i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+60)))
		if i == 0 {
			j = m.G1
			if d != 0 {
				e = 96299
			} else {
				e = 96284
			}
			c = j + e
		} else {
			c = h + 96264
		}
	} else {
		c = g + 96292
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	k = m.G1
	l = m.Env.PyUnicode_FromFormat(m, k+21904, a)
	b = m.M
	m.G0 = a + 16
	return l
}
func Fn365(m *base.Module, l0 int32) {
	a := m.M
	var ac, ad, ae, af, ag, ah, ai, b, t, u, c, v, w, d, x, y int32
	var e, z, A, f, B, C, g, D, E, h, F, G, i, H, I, j int32
	var J, K, k, L, N, l, O, P, n, Q, R, o, S, T, p, U int32
	var V, q, W, X, r, Y, Z, aj, aa, s, ak, ab, al int32
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+196))
	if ad == 0 {
		goto a
	}
	ae = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ae != 0 {
		goto a
	}
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if ah != af+27 {
		goto a
	}
	ai = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ai != 0 {
		goto r
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto g
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto o
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aj = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[0])))
	if 7 < s {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if ak != 84 {
		goto s
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[0]))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(ab+872340+s<<2+3096))) = l0
	return
r:
	return
s:
	al = *(*int32)(unsafe.Add(a, uint32(aa)+160))
	m.T0[al].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto r
}
func Fn408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, T, b, U, p, q, w, r, V, W, g, k, X, Y, Z, l int32
	var x, c, d, y, aa, ab, ac, z, ad, ae, af, h, s, ag, ah, ai int32
	var aj, e, i, ak, al, am, an, n, ao, ap, aq, A, B, C, D, E int32
	var F, G, H, I, J, K, L, N, O, t, ar, o, u, P, f, Q int32
	var R, S, j int32
	var as int64
	_, _ = Z, aq
	v = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	U = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == v {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 39166
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104833
	ao = m.G12
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+104287, b)
	a = m.M
a:
	S = m.G1
	Fn269(m, S+39149, 103, S+2151)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	if c == 0 {
		j = f
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		j = f
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		j = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = f
	goto c
k:
	if 1073741823 < u {
		f = o
		goto b
	}
	P = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		f = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = o
	goto b
f:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	o = t
	u = ar
	goto k
p:
	O = m.G1
	Fn269(m, O+39149, 107, O+2151)
	a = m.M
	t = C
	goto f
d:
	N = m.G1
	Fn269(m, N+39149, 104, N+2151)
	a = m.M
	f = 0
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
l:
	if E == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F <= 1073741823 {
		goto r
	}
	f = e
	goto b
s:
	C = 0
	D = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if D < C {
		goto p
	}
	E = D
	goto l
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
e:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto d
	}
	y = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	ac = m.Env.PyDict_SetItem(m, d, aa, ab)
	a = m.M
	if ac < 0 {
		goto g
	}
	z = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	ae = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	af = m.Env.PyDict_SetItem(m, d, ad, ae)
	a = m.M
	if af < 0 {
		goto g
	}
	h = m.G1
	s = 0
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	e = Fn256(m, h+679984, s, ag, s, ah, ai, aj)
	a = m.M
	if e == s {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	if i == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	ak = m.G9
	if c == ak {
		goto m
	}
	al = m.G10
	if c == al {
		goto m
	}
	am = m.G5
	if c != am {
		goto s
	}
m:
	an = m.G9
	E = base.B2i32(c == an)
	goto l
i:
	if l2 != 1 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		c = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	c = l
	goto e
j:
	r = 0
	V = m.G1
	W = Fn401(m, l3, l1+l2<<2, b+64, r, b+76, l2, p, V+39166, r)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < r {
		goto t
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 39166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104833
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, k+104287, b+32)
	a = m.M
	goto a
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < w {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = w + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto j
q:
	H = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		t = H
		goto f
	}
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = I + 1
	t = J
	goto f
r:
	G = F + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	o = e
	u = G
	goto k
}
func Fn733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, d, ae, af, x, ag, ah, ai, y, aj, o, ak, f, z, A, al int32
	var am, an, B, ao, ap, C, p, aq, D, ar, as, q, i, E, F, G int32
	var H, I, c, at, au, r, s, J, K, L, N, e, g, O, P, t int32
	var j, Q, R, S, T, U, V, W, av, u, aw, h, X, Y, ax, ay int32
	var az, Z, v, k, aa, ab, b, w, aA, ac, l, n int32
	ad = m.G0
	d = ad - 16
	m.G0 = d
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ae {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
		n = 0
	}
c:
	m.G0 = d + 16
	return n
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn556(m, l0)
	a = m.M
	n = l
	goto c
a:
	w = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aA == w {
		l = w
		goto b
	}
	ac = m.G1
	Fn699(m)
	a = m.M
	Fn543(m, ac+84134, b, ac+1637)
	a = m.M
	l = w
	goto b
d:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G21
	if at == au {
		goto q
	}
	e = 0
	g = c
	O = d + 12
	P = -2147483648
r:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	j = Fn539(m, g, O, P, t)
	a = m.M
	if e == t {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if j != 0 {
		goto s
	}
	b = 591
	goto a
p:
	if l2 != 0 {
		goto t
	}
	b = 594
	goto a
o:
	if l2 != 0 {
		goto u
	}
	b = 593
	goto a
n:
	af = m.G5
	if l2 == af {
		goto v
	}
	x = 588
	if l2 == 0 {
		b = x
		goto a
	}
	ag = m.G1
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+27013)
	a = m.M
	b = x
	goto a
v:
	y = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[11])))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aj, o, ak)
	a = m.M
	if f == 0 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	c = f
	goto d
w:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto i
	}
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_GivenExceptionMatches(m, A, am)
	a = m.M
	if an != 0 {
		goto x
	}
	b = 591
	goto a
i:
	B = Fn546(m, o)
	a = m.M
	if B != 0 {
		c = B
		goto d
	}
	b = 591
	goto a
x:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[13])))
	p = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if D == 0 {
		goto y
	}
	ar = m.T0[D].(func(*base.Module, int32, int32) int32)(m, p, C)
	a = m.M
	q = ar
z:
	if q != 0 {
		goto A
	}
	b = 594
	goto a
y:
	as = m.Env.PyObject_GetAttr(m, p, C)
	a = m.M
	q = as
	goto z
A:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	n = q
	goto c
t:
	G = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		l = G
		goto b
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	l = I
	goto b
q:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
B:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
C:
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
	e = s
	g = r
	O = d + 8
	P = 1
	goto r
s:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	W = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[10])))
	u = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[12])))
	aw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, u, aw)
	a = m.M
	if h == 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		v = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	v = h
l:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	n = v
	goto c
D:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto m
	}
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, Y, ay)
	a = m.M
	if az != 0 {
		goto E
	}
	b = 593
	goto a
m:
	Z = Fn546(m, u)
	a = m.M
	if Z != 0 {
		v = Z
		goto l
	}
	b = 593
	goto a
E:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
}
func Fn1770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, V, b, W, p, q, t, X, Y, g, l, Z, aa, ab, n, u int32
	var d, v, ac, r, ad, i, w, o, ae, af, ag, x, y, z, ah, ai int32
	var aj, A, c, ak, B, al, C, am, an, h, D, E, F, G, H, I int32
	var J, K, ao, ap, L, aq, ar, j, N, O, P, Q, R, as, e, f int32
	var S, T, U, k int32
	var at int64
	_, _ = ab, ag
	s = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	W = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 56287
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104833
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+104287, b)
	a = m.M
a:
	U = m.G1
	Fn1622(m, U+56268, 491, U+2331)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	if f == 0 {
		k = e
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		k = e
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = e
	goto c
i:
	Fn1608(m, Q)
	a = m.M
	Fn1608(m, P)
	a = m.M
	R = m.G1
	Fn1622(m, R+56268, 495, R+2331)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = 0
	f = as
	goto b
j:
	P = 0
	Q = O
	goto i
d:
	O = 0
	goto j
e:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[17])))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if C == 0 {
		goto o
	}
	am = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	h = am
p:
	if h == 0 {
		O = c
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto k
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	F = m.Env.PyObject_IsInstance(m, d, h)
	a = m.M
	if F != -1 {
		goto q
	}
	P = h
	Q = 0
	goto i
r:
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z == 0 {
		goto s
	}
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_GivenExceptionMatches(m, z, ai)
	a = m.M
	if aj == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	A = Fn1634(m, r)
	a = m.M
	if A == 0 {
		goto d
	}
	c = A
	goto e
t:
	if g == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
f:
	v = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
	r = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16])))
	ad = *(*int32)(unsafe.Add(a, uint32(r)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ac, r, ad)
	a = m.M
	if i == 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	c = i
	goto e
g:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	d = n
	goto f
h:
	X = m.G1
	Y = Fn1721(m, l3, l1+l2<<2, b+64, b+76, l2, p, X+56287)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < 0 {
		goto t
	}
	if l2 != 0 {
		d = g
		goto f
	}
	if g != 0 {
		d = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 56287
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104833
	Z = m.G12
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, l+104287, b+32)
	a = m.M
	goto a
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < t {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto h
o:
	an = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	h = an
	goto p
q:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto l
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if F != 0 {
		goto w
	}
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		e = I
		f = d
		goto b
	}
	K = m.G10
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	e = K
	f = d
	goto b
w:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[18])))
	L = m.Env.PyObject_HasAttrWithError(m, d, ap)
	a = m.M
	if L == -1 {
		goto d
	}
	aq = m.G10
	ar = m.G9
	if L != 0 {
		goto x
	}
	j = aq
y:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		e = j
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	e = j
	f = d
	goto b
x:
	j = ar
	goto y
}
func Fn2027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, l, b, aA, aB, L, aC, aD, aE, h, n, aF, aG, N, O, o int32
	var aH, P, p, Q, R, S, aI, d, B, c, aJ, T, aK, C, U, D int32
	var V, W, E, F, X, i, G, Y, Z, aL, aM, aN, j, aa, ab, ac int32
	var ad, ae, af, q, ag, ah, r, ai, aj, k, ak, aO, aP, aQ, H, al int32
	var am, an, s, I, ao, aR, ap, t, aq, ar, as, at, u, v, w, x int32
	var y, z, au, av, e, f, aw, ax, g, J, aS, ay, A, K int32
	az = m.G0
	l = az - 16
	m.G0 = l
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aA {
	case 0:
		goto r
	case 1:
		goto s
	default:
		K = 0
	}
i:
	m.G0 = l + 16
	return K
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1830(m, l0)
	a = m.M
	K = A
	goto i
a:
	J = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aS == J {
		A = J
		goto b
	}
	ay = m.G1
	Fn2002(m)
	a = m.M
	Fn1817(m, ay+16426, g, ay+1609)
	a = m.M
	A = J
	goto b
c:
	if f == 0 {
		g = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		g = e
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		g = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = e
	goto a
j:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < au {
		e = x
		f = z
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		e = x
		f = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	e = x
	f = z
	goto c
e:
	if v == 0 {
		e = u
		f = w
		goto c
	}
	x = u
	y = v
	z = w
	goto j
k:
	u = as
	v = at
	w = 0
	goto e
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if r == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ak + 1
t:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aO
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	H = m.Env.PyObject_VectorcallMethod(m, aQ, l+8, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto m
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	an = 460
	if H == 0 {
		as = an
		at = q
		goto k
	}
	s = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if s == 0 {
		u = an
		v = q
		w = H
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ao {
		ap = I
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ao + 1
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ap = aR
u:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = s
	goto i
d:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		A = ac
		goto b
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	A = ae
	goto b
o:
	Y = m.T0[G].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Y != 0 {
		af = X
		q = i
		ag = Y
		ah = G
		goto l
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		j = i
		goto d
	}
	aL = m.G23
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = Fn1842(m, Z, aM)
	a = m.M
	if aN != 0 {
		goto v
	}
	as = 459
	at = i
	goto k
h:
	aJ = m.G32
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B != aJ {
		goto w
	}
	if T <= d {
		j = c
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(aK+d<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if U < 1073741824 {
		W = U
		E = C
		goto p
	}
	F = C
q:
	af = d + 1
	q = c
	ag = F
	ah = 0
	goto l
s:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	if l2 != 0 {
		goto x
	}
	u = 460
	v = p
	w = Q
	goto e
r:
	aB = m.G5
	if l2 == aB {
		goto y
	}
	L = 458
	if l2 == 0 {
		g = L
		goto a
	}
	aC = m.G1
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+27013)
	a = m.M
	g = L
	goto a
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = m.G32
	if n == aF {
		goto z
	}
	aG = m.G31
	if n != aG {
		goto A
	}
z:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		d = N
		B = n
		c = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
	d = N
	B = n
	c = h
	goto h
A:
	o = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if o == 0 {
		g = 459
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	if P != 0 {
		X = -1
		i = o
		G = P
		goto o
	}
	x = 459
	y = o
	z = 0
	goto j
x:
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S != 0 {
		X = R
		i = p
		G = S
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = R
	B = aI
	c = p
	goto h
p:
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
	F = E
	goto q
w:
	if T <= d {
		j = c
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+d<<2+16)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		F = D
		goto q
	}
	W = V
	E = D
	goto p
v:
	m.Env.PyErr_Clear(m)
	a = m.M
	j = i
	goto d
}
func Fn2873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, c, w, p, ak, al, am, h, q, an, ao, ap, aq, r, i, s int32
	var t, x, ar, as, at, y, z, A, B, C, b, e, D, E, F, au int32
	var G, f, g, av, u, H, aw, l, v, I, ax, k, J, K, L, N int32
	var ay, az, aA, O, P, aB, aC, aD, n, o, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, j, af, ag, ah, ai, d int32
	_ = am
	aj = m.G0
	c = aj - 32
	m.G0 = c
	if l2 < 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 57212
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p + 21920
	ak = m.G12
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, p+104287, c)
	a = m.M
	d = w
a:
	m.G0 = c + 32
	return d
n:
	if l3 == 0 {
		goto j
	}
	h = 0
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < h {
		d = h
		goto a
	}
	if q == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if ao&4 != 0 {
		r = q
		goto o
	}
	ap = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if ap == 0 {
		d = h
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	r = aq
o:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		d = h
		goto a
	}
	if r < 1 {
		b = i
		goto c
	}
	s = l1 + l2<<2
	t = l3 + 16
	x = r
p:
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	at = m.Env.PyDict_SetItem(m, i, ar, as)
	a = m.M
	if at <= -1 {
		goto q
	}
	y = 4
	z = x + -1
	if z == 0 {
		b = i
		goto c
	}
	s = s + y
	t = t + y
	x = z
	goto p
k:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto a
c:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto d
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	E = m.Env.PyDict_Size(m, b)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 1
r:
	au = m.Env.PyDict_Size(m, b)
	a = m.M
	if E != au {
		O = D
		P = 0
		goto s
	}
	G = 0
	f = G
	g = G
t:
	av = m.Env.PyDict_Next(m, b, c+20, c+28, c+24)
	a = m.M
	if av == 0 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		l = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = aw
v:
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		k = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = ax
w:
	if g == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	if f == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	ay = m.G5
	if k == ay {
		goto x
	}
	az = m.Env.PyDict_SetItem(m, e, l, k)
	a = m.M
	if az != 0 {
		n = k
		o = l
		goto y
	}
x:
	aA = m.Env.PyDict_Size(m, b)
	a = m.M
	if E == aA {
		f = k
		g = l
		goto t
	}
	O = k
	P = l
s:
	aB = m.G1
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+39568)
	a = m.M
	n = O
	o = P
y:
	if o == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	if n == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	Y = m.G1
	Fn2648(m, Y+57186, 5014, Y+2613)
	a = m.M
	j = 0
b:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		d = j
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		d = j
		goto a
	}
	ah = j
	ai = b
	goto k
j:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C != 0 {
		b = C
		goto c
	}
	d = 0
	goto a
q:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		d = h
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B == 0 {
		ah = h
		ai = i
		goto k
	}
	d = h
	goto a
u:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
m:
	if g == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if f == 0 {
		j = e
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		j = e
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		j = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = e
	goto b
}
func Fn2965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, c, d int32
	var ab, ac, ad, ae, F, af, G, ag, i, H, I, ah, j, J, ai, K int32
	var aj, ak, e, k, al, am, an, l, L, N, n, O, P, Q, f int32
	var ao int64
	_, _ = X, an
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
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
	w = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 51423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21920
	V = m.G12
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+104287, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Q = m.G1
	Fn2920(m, Q+51112, 13, Q+1339)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 51423
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21920
	al = m.G12
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+104287, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto p
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	ah = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = m.G5
	if 1073741823 < J {
		f = ai
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aj = m.G5
	if K != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ak = m.G5
	f = ak
	goto e
j:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == 0 {
		e = s
		goto a
	}
	D = s + 1
	E = C + -1
	if E != 0 {
		s = D
		t = t + 4
		C = E
		goto r
	}
	u = D
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = u
	d = b + 72 + u<<2
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn2966(m, l3, w, b+56, b+72, l2, g, Y+51423)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G1
	U = Fn2966(m, l3, w, b+56, b+72, l2, g, T+51423)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	F = c + 4
	if F != 2 {
		c = F
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn3074(m *base.Module, l0 int32) float64 {
	a := m.M
	var aO, aa, b, aP, ab, j, u, aQ, d, f, g, ac, ad, q, ae, af int32
	var h, i, ag, v, ah, e, aR, aS, aT, aU, ai, aV, aj, aW, k, ak int32
	var aX, aY, aZ, a0, al, w, am, an, ao, ap, x, r, a1, s, a2, a3 int32
	var a4, y, z, aq, ar, A, as, at, a5, au, av, t, a6, B, C, D int32
	var E, aw, F, G, H, ax, I, l, ay, J, K, az, aA, L, a7, n int32
	var N, O, P, Q, aB, R, S, T, aC, U, o, aD, V, W, aE, aF int32
	var X, a8, a9, p, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, Y, Z, ba, c float64
	aO = m.G0
	aa = 64
	b = aO - aa
	m.G0 = b
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aP&aa == 0 {
		goto g
	}
	ab = 0
	j = m.Env.PyUnicode_AsUTF8AndSize(m, l0, b+12)
	a = m.M
	u = ab - j
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = ab
h:
	f = j + d
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(g+-9) < 5 {
		goto d
	}
	if g == 32 {
		goto d
	}
	ac = j + aQ
	ad = ac + -1
	if uint32(ad) <= uint32(f) {
		h = ac
		goto e
	}
	q = ad
i:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(ae+-9) < 5 {
		goto j
	}
	if ae != 32 {
		goto k
	}
j:
	af = q + -1
	if uint32(f) < uint32(af) {
		q = af
		goto i
	}
	h = f + 1
e:
	i = h + u - d
	if i < 1 {
		goto a
	}
	ag = base.B2i32(g == 43) | base.B2i32(g == 45)
	v = h - ag + u
	ah = v + -3
	e = j + ag + d
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch aR + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto l
	default:
	case 27, 59:
		goto m
	case 32, 64:
		goto n
	}
a:
	p = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if p != 0 {
		goto o
	}
	c = float64(-1)
b:
	m.G0 = b + 64
	return c
g:
	ba = Fn3092(m, l0)
	a = m.M
	c = ba
	goto b
d:
	d = d + 1
	goto h
k:
	h = q + 1
	goto e
l:
	al = 1
	if al < i {
		goto p
	}
	w = al
q:
	am = w & 3
	an = 0
	if i < 4 {
		aq = an
		ar = an
		goto r
	}
	ao = 0
	ap = ao
	x = ao
s:
	r = f + x
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = 95
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	y = ap + base.B2i32(a1 != s) + base.B2i32(a2 != s) + base.B2i32(a3 != s) + base.B2i32(a4 != s)
	z = x + 4
	if w&2147483644 != z {
		ap = y
		x = z
		goto s
	}
	if am == 0 {
		t = y
		goto t
	}
	aq = y
	ar = z
r:
	A = j + ar + d
	as = aq
	at = am
u:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	au = as + base.B2i32(a5 != 95)
	av = at + -1
	if av != 0 {
		A = A + 1
		as = au
		at = av
		goto u
	}
	t = au
t:
	if h-t+u != d {
		goto v
	}
	aL = m.Env.PyOS_string_to_double(m, f, b+60, int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a6 != h {
		Y = aL
		goto c
	}
	c = aL
	goto b
m:
	if uint32(v-d) < 3 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	ai = 223
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	aj = base.B2i32(aU&ai == 78) & base.B2i32(aV&ai == 70)
	if ah != d {
		goto f
	}
	if aj == 0 {
		goto f
	}
	if g == 45 {
		goto w
	}
	aJ = math.Float64frombits(uint64(0x7ff0000000000000))
x:
	c = aJ
	goto b
n:
	if ah != d {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if aS&223 != 65 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if aT&-33&255 != 78 {
		goto a
	}
	if g == 45 {
		goto y
	}
	aI = math.Float64frombits(uint64(0x7ff8000000000000))
z:
	c = aI
	goto b
y:
	aI = math.Float64frombits(uint64(0xfff8000000000000))
	goto z
f:
	if v+-8 != d {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	k = 223
	ak = 73
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	if aj&(base.B2i32(aW&k == ak)&base.B2i32(aX&k == 78)&base.B2i32(aY&k == ak)&base.B2i32(aZ&k == 84)&base.B2i32(a0&k == 89)) != 1 {
		goto a
	}
	if g == 45 {
		goto A
	}
	aK = math.Float64frombits(uint64(0x7ff0000000000000))
B:
	c = aK
	goto b
w:
	aJ = math.Float64frombits(uint64(0xfff0000000000000))
	goto x
A:
	aK = math.Float64frombits(uint64(0xfff0000000000000))
	goto B
p:
	w = i
	goto q
c:
	if base.F64_ne(Y, float64(-1)) != 0 {
		goto a
	}
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 != 0 {
		c = float64(-1)
		goto b
	}
	goto a
v:
	if 39 < uint32(t) {
		goto C
	}
	C = f
	E = b + 16
	F = i
	H = 0
	I = 1
	B = C
	D = E
	aw = F
	G = H
	ax = I
D:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(l)
	ay = 95
	J = base.B2i32(l == ay) | base.B2i32(l == 46) | base.B2i32(l&223 == 69)
	K = D + base.B2i32(l != ay)
	az = aw + -1
	if az != 0 {
		C = B + 1
		E = K
		F = az
		H = ax&J | G
		I = J
		B = C
		D = E
		aw = F
		G = H
		ax = I
		goto D
	}
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aA)
	if G|J != 0 {
		goto E
	}
	L = K
F:
	if L == 0 {
		goto a
	}
	aM = m.Env.PyOS_string_to_double(m, b+16, b+60, int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a7 != L {
		Y = aM
		goto c
	}
	c = aM
	goto b
C:
	n = m.Env.PyMem_Malloc(m, t+1)
	a = m.M
	if n == 0 {
		goto a
	}
	O = f
	Q = n
	R = i
	T = 0
	U = 1
	N = O
	P = Q
	aB = R
	S = T
	aC = U
G:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(o)
	aD = 95
	V = base.B2i32(o == aD) | base.B2i32(o == 46) | base.B2i32(o&223 == 69)
	W = P + base.B2i32(o != aD)
	aE = aB + -1
	if aE != 0 {
		O = N + 1
		Q = W
		R = aE
		T = aC&V | S
		U = V
		N = O
		P = Q
		aB = R
		S = T
		aC = U
		goto G
	}
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aF)
	if S|V != 0 {
		goto H
	}
	X = W
I:
	if X != 0 {
		goto J
	}
	m.Env.PyMem_Free(m, n)
	a = m.M
	goto a
E:
	L = aA
	goto F
J:
	aN = m.Env.PyOS_string_to_double(m, n, b+60, int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.Env.PyMem_Free(m, n)
	a = m.M
	if a8 == X {
		c = aN
		goto b
	}
	Y = aN
	goto c
H:
	X = aF
	goto I
o:
	Z = *(*float64)(unsafe.Add(a, uint32(p)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		c = Z
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		c = Z
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = Z
	goto b
}
func Fn3152(m *base.Module, l0 int32) {
	a := m.M
	var ac, ad, ae, af, ag, ah, ai, b, t, u, c, v, w, d, x, y int32
	var e, z, A, f, B, C, g, D, E, h, F, G, i, H, I, j int32
	var J, K, k, L, N, l, O, P, n, Q, R, o, S, T, p, U int32
	var V, q, W, X, r, Y, Z, aj, aa, s, ak, ab, al int32
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+196))
	if ad == 0 {
		goto a
	}
	ae = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ae != 0 {
		goto a
	}
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if ah != af+1695 {
		goto a
	}
	ai = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ai != 0 {
		goto r
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto g
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto o
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aj = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[22])))
	if 7 < s {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if ak != 76 {
		goto s
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[22]))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(ab+901412+s<<2+3460))) = l0
	return
r:
	return
s:
	al = *(*int32)(unsafe.Add(a, uint32(aa)+160))
	m.T0[al].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto r
}
func Fn3188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, c, d int32
	var ab, ac, ad, ae, F, af, G, ag, i, H, I, ah, j, J, ai, K int32
	var aj, ak, e, k, al, am, an, l, L, N, n, O, P, Q, f int32
	var ao int64
	_, _ = X, an
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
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
	w = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 68338
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21920
	V = m.G12
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+104287, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Q = m.G1
	Fn3081(m, Q+68298, 22, Q+843)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 68338
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21920
	al = m.G12
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+104287, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto p
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	ah = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = m.G5
	if 1073741823 < J {
		f = ai
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aj = m.G5
	if K != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ak = m.G5
	f = ak
	goto e
j:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == 0 {
		e = s
		goto a
	}
	D = s + 1
	E = C + -1
	if E != 0 {
		s = D
		t = t + 4
		C = E
		goto r
	}
	u = D
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = u
	d = b + 72 + u<<2
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn3189(m, l3, w, b+56, b+72, l2, g, Y+68338)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G1
	U = Fn3189(m, l3, w, b+56, b+72, l2, g, T+68338)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	F = c + 4
	if F != 2 {
		c = F
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn3320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var am, k, c, an, ao, r, ap, aq, ar, d, E, as, at, au, F, G int32
	var av, aw, H, I, s, l, ax, J, K, t, ay, az, n, b, g, e int32
	var aA, aB, L, aC, u, N, v, O, P, w, x, Q, R, aD, aE, aF int32
	var S, T, U, V, W, y, X, o, Y, Z, aa, aG, z, aH, j, ab int32
	var ac, aI, aJ, aK, ad, f, aL, ae, af, ag, A, ah, aM, ai, p, aj int32
	var ak, B, h, i, C, aN, al, q, D int32
	_ = au
	am = m.G0
	k = am - 16
	m.G0 = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch an {
	case 0:
		goto o
	case 1:
		goto p
	default:
		D = 0
	}
i:
	m.G0 = k + 16
	return D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3096(m, l0)
	a = m.M
	D = q
	goto i
a:
	Fn3049(m, i)
	a = m.M
	Fn3049(m, h)
	a = m.M
	C = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aN == C {
		q = C
		goto b
	}
	al = m.G1
	Fn3329(m)
	a = m.M
	Fn3081(m, al+26603, 1424, al+843)
	a = m.M
	q = C
	goto b
f:
	h = B
	i = 0
	goto a
c:
	e = n
q:
	if g != 0 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = m.G32
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aA != aB {
		goto s
	}
	if L <= e {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(aC+e<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if N < 1073741824 {
		P = N
		w = u
		goto j
	}
	x = u
k:
	y = e + 1
	X = x
t:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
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
	aG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[25])))
	z = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[26])))
	aH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aG, z, aH)
	a = m.M
	if j == 0 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		f = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
	f = j
l:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = m.Env.PySequence_Contains(m, f, aL)
	a = m.M
	if ae < 0 {
		h = f
		i = b
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if ae != 0 {
		e = y
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		ai = A
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = aM
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	D = ai
	goto i
p:
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	if l2 == t {
		h = t
		i = K
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = az
	b = K
	g = ay
	goto c
o:
	ao = m.G5
	if l2 == ao {
		goto w
	}
	r = 0
	if l2 == r {
		B = r
		goto f
	}
	ap = m.G1
	aq = m.G12
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.Env.PyErr_SetString(m, ar, ap+27013)
	a = m.M
	B = r
	goto f
w:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(k))) = E + 97487
		as = m.G38
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		au = m.Env.PyErr_Format(m, at, E+7505, k)
		a = m.M
		F = 0
		h = F
		i = F
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = m.G32
	if G == av {
		goto x
	}
	aw = m.G31
	if G != aw {
		goto y
	}
x:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if H <= 1073741823 {
		goto z
	}
	n = 0
	b = d
	g = 0
	goto c
y:
	s = 0
	l = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if l == s {
		B = s
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ax)+112))
	if J == 0 {
		h = s
		i = l
		goto a
	}
	n = -1
	b = l
	g = J
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	I = 0
	n = I
	b = d
	g = I
	goto c
e:
	h = 0
	i = b
	goto a
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		q = U
		goto b
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	q = W
	goto b
r:
	Q = m.T0[g].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if Q != 0 {
		y = e
		X = Q
		goto t
	}
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto d
	}
	aD = m.G23
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = Fn3107(m, R, aE)
	a = m.M
	if aF == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
	x = w
	goto k
s:
	if L <= e {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+16+e<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		x = v
		goto k
	}
	P = O
	w = v
	goto j
u:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto A
	}
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_GivenExceptionMatches(m, ac, aJ)
	a = m.M
	if aK == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	ad = Fn3084(m, z)
	a = m.M
	if ad != 0 {
		f = ad
		goto l
	}
	goto e
	goto e
}
func Fn3335(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, s, j, ae, o, af, k, t, u, ag, ah, ai, v, c, aj int32
	var w, ak, al, am, l, x, an, ao, ap, aq, y, ar, z, as, at, d int32
	var au, av, p, q, A, B, C, D, g, e, E, F, aw, ax, ay, i int32
	var G, H, I, J, K, L, N, O, P, Q, n, R, S, T, U, V int32
	var W, X, h, f, Y, Z, aa, ab, ac, r int32
	_, _ = am, ap
	ad = m.G0
	b = ad - 48
	m.G0 = b
	s = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ae = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[25])))
	o = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[27])))
	af = *(*int32)(unsafe.Add(a, uint32(o)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ae, o, af)
	a = m.M
	if k == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < t {
		c = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
	c = k
e:
	aj = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if aj != 0 {
		goto m
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 58785
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, w+57119, b)
	a = m.M
	h = c
	f = 0
a:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if f == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	ac = m.G1
	Fn3081(m, ac+6538, 1891, ac+843)
	a = m.M
	r = 0
g:
	m.G0 = b + 48
	return r
l:
	u = m.Env.PyErr_Occurred(m)
	a = m.M
	if u == 0 {
		goto n
	}
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_GivenExceptionMatches(m, u, ah)
	a = m.M
	if ai == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
n:
	v = Fn3084(m, o)
	a = m.M
	if v == 0 {
		goto b
	}
	c = v
	goto e
m:
	l = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if l == 0 {
		x = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 47858
		an = m.G13
		ao = *(*int32)(unsafe.Add(a, uint32(an)))
		ap = m.Env.PyErr_Format(m, ao, x+57119, b+16)
		a = m.M
		h = c
		f = 0
		goto a
	}
	aq = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[28])))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if z == 0 {
		goto o
	}
	as = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l, y)
	a = m.M
	d = as
p:
	if d != 0 {
		goto q
	}
	h = c
	f = 0
	goto a
o:
	at = m.Env.PyObject_GetAttr(m, l, y)
	a = m.M
	d = at
	goto p
q:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = m.G21
	if au == av {
		goto r
	}
	g = c
	e = 0
	E = b + 32 | 4
	F = -2147483646
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	ay = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[29])))
	if i == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = G + 1
u:
	H = m.Env.PyObject_Vectorcall(m, g, E, F, i)
	a = m.M
	if e == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto h
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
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
	if H == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = H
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
d:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		r = T
		goto g
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	r = V
	goto g
r:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
v:
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
w:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto k
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	g = p
	e = q
	E = b + 32
	F = 3
	goto s
t:
	if e == 0 {
		h = g
		f = d
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		h = g
		f = d
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		h = g
		f = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = g
	f = d
	goto a
}
func Fn5039(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[30])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G22
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 46668
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn5055(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G24
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn5043(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[30])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 8338
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 46696
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G24
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G23
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G18
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G18
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G18
	c = base.B2i32(d == av)
	goto a
s:
	ad = 8370
	goto t
}
func Fn5048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, ax, ay, E, az, aA, aB, aC, F, c, G, aD, d, aE, aF int32
	var aG, aH, H, aI, I, r, J, s, t, K, L, u, N, aJ, h, O int32
	var v, w, P, aK, Q, x, f, aL, aM, aN, n, y, R, z, S, aO int32
	var T, A, U, aP, V, i, B, aQ, C, aR, W, X, Y, o, Z, aa int32
	var aS, ab, aT, ac, aU, aV, aW, ad, aX, aY, aZ, j, ae, af, a0, ag int32
	var ah, p, ai, aj, g, ak, al, a1, D, q, am, an, a2, a3, k, ao int32
	var ap, aq, ar, as, at, l, au, av, e int32
	_, _ = aZ, a3
	aw = m.G0
	b = aw - 32
	m.G0 = b
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ay)
	if ax == 0 {
		goto q
	}
	E = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[30])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = m.G22
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aA == az {
		goto r
	}
	F = 46668
s:
	m.Env.PyErr_SetString(m, aC, E+F)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
t:
	aD = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	if l1 == d {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < aF {
		goto g
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aG&64 == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if -1 < H {
		goto k
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aI&64 == 0 {
		goto k
	}
	I = 1
	if l1 == d {
		h = I
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= J {
		goto w
	}
	O = 0
x:
	C = O
l:
	if C == 0 {
		goto y
	}
u:
	aR = Fn5055(m, c)
	a = m.M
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
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == Y {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if 0 <= aR {
		goto f
	}
z:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	au = Fn5043(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if au != 1 {
		goto A
	}
	e = av
	goto a
r:
	F = 46696
	goto s
f:
	Fn5057(m, l1, l2, l3, 0)
	a = m.M
	goto z
y:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[30])))
	if ab != aT {
		goto B
	}
	ac = Fn5048(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	g = ac
e:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto C
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a1)
	e = g
	goto a
g:
	aQ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aQ
	goto l
k:
	if H&67108864 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto D
	}
	B = 0
o:
	C = B
	goto l
b:
	O = h
	goto x
v:
	u = l1
E:
	if u == 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if N != d {
		u = N
		goto E
	}
	h = I
	goto b
w:
	s = r + 16
	t = J + -1
G:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	L = base.B2i32(K == d)
	if K == d {
		h = L
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto G
	}
	h = L
	goto b
F:
	aJ = m.G18
	h = base.B2i32(d == aJ)
	goto b
D:
	w = d + 16
	P = v
H:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aK {
		goto I
	}
	Q = P + -1
	if Q != 0 {
		w = w + 4
		P = Q
		goto H
	}
	x = 0
J:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if -1 < aM {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aN&64 == 0 {
		goto c
	}
	n = 1
	if l1 == f {
		i = n
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if R < 1 {
		goto c
	}
	z = y + 16
	S = R
L:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if aO == f {
		i = n
		goto d
	}
	T = S + -1
	if T == 0 {
		goto c
	}
	z = z + 4
	S = T
	goto L
I:
	B = 1
	goto o
d:
	B = i
	goto o
M:
	i = 0
	goto d
c:
	V = x + 1
	if V != v {
		x = V
		goto J
	}
	goto M
K:
	A = l1
N:
	if A == 0 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if U != f {
		A = U
		goto N
	}
	i = n
	goto d
O:
	aP = m.G18
	if f == aP {
		i = n
		goto d
	}
	goto c
P:
	Fn5044(m, l0)
	a = m.M
	goto f
B:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[31])))
	if ab == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn5048(m, aW, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		g = ad
		goto e
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[32])))
	aZ = m.Env.PyObject_GetOptionalAttr(m, c, aY, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto P
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	e = ag
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto R
	}
	ah = 1
S:
	p = Fn5051(m, j, b|4, ah+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		g = p
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		g = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = p
	goto e
R:
	ah = 2
	goto S
C:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a3 = Fn5056(m, a2, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = 0
	ap = Fn5043(m, l0, k, b+28, ao)
	a = m.M
	if k == ao {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ap == 1 {
		e = at
		goto a
	}
	Fn5046(m, ap, at, 0)
	a = m.M
	e = as
	goto a
A:
	Fn5046(m, au, av, 0)
	a = m.M
	e = l
	goto a
}
func Fn5055(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[30])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[31])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn5039(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn5039(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[33])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn5051(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn5144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, O, j, P, Q, R, S, T, U, o, p, V, q, r, s int32
	var t, W, X, Y, Z, u, aa, ab, h, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, d, ap, k, aq, ar, as, at, au, l, v int32
	var w, av, aw, ax, ay, az, aA, n, x, y, b, aB, z, aC, aD, aE int32
	var aF, aG, aH, A, B, aI, C, D, g, E, F, aJ, G, aK, H, I int32
	var aL, aM, i, J, K, L, f, c int32
	_, _ = ao, au
	N = m.G0
	e = N - 32
	m.G0 = e
	O = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[30])))
	if j != P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = m.G6
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+3386)
	a = m.M
	c = -1
a:
	m.G0 = e + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	c = 1
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto e
	}
	W = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = W
c:
	if d != 0 {
		goto l
	}
	Fn5146(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn5040(m, l1, U, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if q == 0 {
		f = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	f = l1
	goto b
d:
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[30])))
	if z != aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		goto o
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+3386)
	a = m.M
	g = -1
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		L = g
		goto g
	}
	c = g
	goto a
e:
	X = m.G73
	if j != X {
		goto h
	}
	Y = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+25)))
	if Z&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[34])))
	h = m.Env.PyObject_VectorcallMethod(m, ab, e+28, int32(-2147483647), int32(0))
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	ac = m.G4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_ExceptionMatches(m, ad)
	a = m.M
	if ae == 0 {
		d = h
		goto c
	}
	af = m.G1
	ag = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[34])))
	ai = m.Env.PyObject_HasAttr(m, l1, ah)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ag)
	a = m.M
	if ai != 0 {
		d = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = m.G1
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+39823, e+16)
	a = m.M
	c = -1
	goto a
l:
	ap = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ar = m.G1
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+104627, e)
	a = m.M
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = l
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
p:
	av = m.G74
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[30])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+57801)
	a = m.M
	n = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = L
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+112))
	G = m.T0[aJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if H == 0 {
		f = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	f = b
	goto b
o:
	aH = m.G5
	A = Fn5040(m, b, aH, l2)
	a = m.M
	if A != 1 {
		g = A
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if C == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
r:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = Fn5056(m, aL, l2)
	a = m.M
	if aM != 0 {
		goto t
	}
	i = 0
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = i
		goto a
	}
	L = i
	goto g
t:
	i = -1
	goto u
}
func Fn5380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[35])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G22
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 46668
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn5395(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G24
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn5384(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[35])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 8338
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 46696
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G24
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G23
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G18
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G18
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G18
	c = base.B2i32(d == av)
	goto a
s:
	ad = 8370
	goto t
}
func Fn5389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, ay, az, E, aA, aB, aC, aD, F, c, G, aE, d, aF, aG int32
	var aH, aI, H, aJ, I, r, J, s, t, K, L, u, N, aK, h, O int32
	var v, w, P, aL, Q, x, f, aM, aN, aO, n, y, R, z, S, aP int32
	var T, A, U, aQ, V, i, B, aR, C, aS, W, X, Y, o, Z, aa int32
	var aT, ab, aU, ac, aV, aW, aX, ad, aY, aZ, a0, j, ae, af, a1, ag int32
	var ah, ai, p, aj, ak, g, al, am, a2, D, q, an, ao, a3, a4, k int32
	var ap, aq, ar, as, at, au, l, av, aw, e int32
	_, _ = a0, a4
	ax = m.G0
	b = ax - 32
	m.G0 = b
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(az)
	if ay == 0 {
		goto q
	}
	E = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[35])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G22
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto r
	}
	F = 46668
s:
	m.Env.PyErr_SetString(m, aD, E+F)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
t:
	aE = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	if l1 == d {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto g
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aH&64 == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < H {
		goto k
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aJ&64 == 0 {
		goto k
	}
	I = 1
	if l1 == d {
		h = I
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= J {
		goto w
	}
	O = 0
x:
	C = O
l:
	if C == 0 {
		goto y
	}
u:
	aS = Fn5395(m, c)
	a = m.M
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
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == Y {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if 0 <= aS {
		goto f
	}
z:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	av = Fn5384(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if av != 1 {
		goto A
	}
	e = aw
	goto a
r:
	F = 46696
	goto s
f:
	Fn5397(m, l1, l2, l3)
	a = m.M
	goto z
y:
	aT = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[35])))
	if ab != aU {
		goto B
	}
	ac = Fn5389(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	g = ac
e:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto C
	}
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a2)
	e = g
	goto a
g:
	aR = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aR
	goto l
k:
	if H&67108864 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto D
	}
	B = 0
o:
	C = B
	goto l
b:
	O = h
	goto x
v:
	u = l1
E:
	if u == 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if N != d {
		u = N
		goto E
	}
	h = I
	goto b
w:
	s = r + 16
	t = J + -1
G:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	L = base.B2i32(K == d)
	if K == d {
		h = L
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto G
	}
	h = L
	goto b
F:
	aK = m.G18
	h = base.B2i32(d == aK)
	goto b
D:
	w = d + 16
	P = v
H:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aL {
		goto I
	}
	Q = P + -1
	if Q != 0 {
		w = w + 4
		P = Q
		goto H
	}
	x = 0
J:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if -1 < aN {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aO&64 == 0 {
		goto c
	}
	n = 1
	if l1 == f {
		i = n
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if R < 1 {
		goto c
	}
	z = y + 16
	S = R
L:
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if aP == f {
		i = n
		goto d
	}
	T = S + -1
	if T == 0 {
		goto c
	}
	z = z + 4
	S = T
	goto L
I:
	B = 1
	goto o
d:
	B = i
	goto o
M:
	i = 0
	goto d
c:
	V = x + 1
	if V != v {
		x = V
		goto J
	}
	goto M
K:
	A = l1
N:
	if A == 0 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if U != f {
		A = U
		goto N
	}
	i = n
	goto d
O:
	aQ = m.G18
	if f == aQ {
		i = n
		goto d
	}
	goto c
P:
	Fn5385(m, l0)
	a = m.M
	goto f
B:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[36])))
	if ab == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn5389(m, aX, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		g = ad
		goto e
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[37])))
	a0 = m.Env.PyObject_GetOptionalAttr(m, c, aZ, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto P
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	e = ag
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto R
	}
	ah = 1
S:
	ai = 0
	p = Fn5362(m, j, b|4, ah+base.B2i32(l3 != ai)|-2147483648, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		g = p
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		g = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = p
	goto e
R:
	ah = 2
	goto S
C:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	a3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a4 = Fn5396(m, a3, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = 0
	aq = Fn5384(m, l0, k, b+28, ap)
	a = m.M
	if k == ap {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aq == 1 {
		e = au
		goto a
	}
	Fn5387(m, aq, au, 0)
	a = m.M
	e = at
	goto a
A:
	Fn5387(m, av, aw, 0)
	a = m.M
	e = l
	goto a
}
func Fn5395(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, z, j, A, B, C, k, D, e, f, l, n, E, F, G int32
	var d, i, H, o, p, q, r, s, t, g, h, u, v, c, w, x int32
	_ = G
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	z = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[35])))
	if j == A {
		goto d
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[36])))
	if j != C {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn5380(m, D, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	w = -1
	if c == w {
		goto f
	}
	x = 0
g:
	return x
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		c = h
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	s = Fn5380(m, l0, b+4)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == 0 {
		c = s
		goto a
	}
	g = t
	h = s
	goto b
e:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[38])))
	G = m.Env.PyObject_GetOptionalAttr(m, l0, F, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = 0
	p = Fn5362(m, d, b+8|4, -2147483648, o)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if p != 0 {
		g = p
		h = o
		goto b
	}
	c = -1
	goto a
f:
	x = w
	goto g
}
func Fn5506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[39])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G22
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 46668
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn5521(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G24
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn5510(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[39])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 8338
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 46696
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G24
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G23
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G18
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G18
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G18
	c = base.B2i32(d == av)
	goto a
s:
	ad = 8370
	goto t
}
func Fn5521(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[40])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn5506(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn5506(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[41])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn5485(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn5595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, O, j, P, Q, R, S, T, U, o, p, V, q, r, s int32
	var t, W, X, Y, Z, u, aa, ab, h, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, d, ap, k, aq, ar, as, at, au, l, v int32
	var w, av, aw, ax, ay, az, aA, n, x, y, b, aB, z, aC, aD, aE int32
	var aF, aG, aH, A, B, aI, C, D, g, E, F, aJ, G, aK, H, I int32
	var aL, aM, i, J, K, L, f, c int32
	_, _ = ao, au
	N = m.G0
	e = N - 32
	m.G0 = e
	O = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[39])))
	if j != P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = m.G6
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+3386)
	a = m.M
	c = -1
a:
	m.G0 = e + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	c = 1
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto e
	}
	W = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = W
c:
	if d != 0 {
		goto l
	}
	Fn5597(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn5507(m, l1, U, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if q == 0 {
		f = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	f = l1
	goto b
d:
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[39])))
	if z != aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		goto o
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+3386)
	a = m.M
	g = -1
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		L = g
		goto g
	}
	c = g
	goto a
e:
	X = m.G73
	if j != X {
		goto h
	}
	Y = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+25)))
	if Z&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[42])))
	h = m.Env.PyObject_VectorcallMethod(m, ab, e+28, int32(-2147483647), int32(0))
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	ac = m.G4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_ExceptionMatches(m, ad)
	a = m.M
	if ae == 0 {
		d = h
		goto c
	}
	af = m.G1
	ag = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[42])))
	ai = m.Env.PyObject_HasAttr(m, l1, ah)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ag)
	a = m.M
	if ai != 0 {
		d = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = m.G1
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+39823, e+16)
	a = m.M
	c = -1
	goto a
l:
	ap = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ar = m.G1
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+104627, e)
	a = m.M
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = l
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
p:
	av = m.G74
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[39])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+57801)
	a = m.M
	n = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = L
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+112))
	G = m.T0[aJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if H == 0 {
		f = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	f = b
	goto b
o:
	aH = m.G5
	A = Fn5507(m, b, aH, l2)
	a = m.M
	if A != 1 {
		g = A
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if C == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
r:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = Fn5522(m, aL, l2)
	a = m.M
	if aM != 0 {
		goto t
	}
	i = 0
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = i
		goto a
	}
	L = i
	goto g
t:
	i = -1
	goto u
}
func Fn5853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, w, V, h, x, p, y, q, z, W, X, r, A, s, B int32
	var i, Y, Z, aa, ab, ac, C, t, u, D, ad, E, F, v, d, e int32
	var ae, af, ag, ah, G, c, ai, aj, H, I, J, f, j, K, L, N int32
	var O, g, k, ak, al, am, l, P, Q, n, R, S, T, o int32
	var an int64
	_, _ = aa, am
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	an = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	if l3 == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto b
	}
	if h == 0 {
		goto i
	}
	x = l1 + l2<<2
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 47106
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 21920
	Y = m.G12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, i+104287, b)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	T = m.G1
	Fn5798(m, T+46938, 39, T+1149)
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
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 47106
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21920
	ak = m.G12
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+104287, b+32)
	a = m.M
	goto b
o:
	g = d + 2
	goto a
p:
	g = d + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G27
	if ai != aj {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		f = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
	f = c
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto h
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		o = f
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		o = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = f
	goto f
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto r
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
s:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if ad == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto s
	}
	v = E
r:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = v
	e = b + 72 + v<<2
t:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae == 0 {
		g = d
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if af != 0 {
		goto u
	}
	g = d + 1
	goto a
l:
	ab = m.G1
	ac = Fn5843(m, l3, x, b+56, b+72, l2, h, ab+47106)
	a = m.M
	if ac < 0 {
		goto b
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto d
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	W = m.G1
	X = Fn5843(m, l3, x, b+56, b+72, l2, h, W+47106)
	a = m.M
	if X < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto j
u:
	ag = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ag == 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ah == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto t
	}
	goto d
q:
	I = m.Env.PyObject_Str(m, c)
	a = m.M
	if I != 0 {
		f = I
		goto g
	}
	J = m.G1
	Fn5798(m, J+46938, 40, J+1149)
	a = m.M
	f = 0
	goto g
}
func Fn5854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, w, V, h, x, p, y, q, z, W, X, r, A, s, B int32
	var i, Y, Z, aa, ab, ac, C, t, u, D, ad, E, F, v, d, e int32
	var ae, af, ag, ah, G, c, ai, aj, H, I, J, f, j, K, L, N int32
	var O, g, k, ak, al, am, l, P, Q, n, R, S, T, o int32
	var an int64
	_, _ = aa, am
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	an = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	if l3 == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto b
	}
	if h == 0 {
		goto i
	}
	x = l1 + l2<<2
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 6530
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 21920
	Y = m.G12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, i+104287, b)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	T = m.G1
	Fn5798(m, T+6247, 46, T+1149)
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
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 6530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21920
	ak = m.G12
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+104287, b+32)
	a = m.M
	goto b
o:
	g = d + 2
	goto a
p:
	g = d + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G28
	if ai != aj {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		f = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
	f = c
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto h
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		o = f
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		o = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = f
	goto f
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto r
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
s:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if ad == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto s
	}
	v = E
r:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = v
	e = b + 72 + v<<2
t:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae == 0 {
		g = d
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if af != 0 {
		goto u
	}
	g = d + 1
	goto a
l:
	ab = m.G1
	ac = Fn5843(m, l3, x, b+56, b+72, l2, h, ab+6530)
	a = m.M
	if ac < 0 {
		goto b
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto d
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	W = m.G1
	X = Fn5843(m, l3, x, b+56, b+72, l2, h, W+6530)
	a = m.M
	if X < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto j
u:
	ag = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ag == 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ah == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto t
	}
	goto d
q:
	I = m.Env.PyNumber_Long(m, c)
	a = m.M
	if I != 0 {
		f = I
		goto g
	}
	J = m.G1
	Fn5798(m, J+6247, 47, J+1149)
	a = m.M
	f = 0
	goto g
}
func Fn5869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, w, V, h, x, p, y, q, z, W, X, r, A, s, B int32
	var i, Y, Z, aa, ab, ac, C, t, u, D, ad, E, F, v, d, e int32
	var ae, af, ag, ah, G, c, ai, aj, H, I, J, f, j, K, L, N int32
	var O, g, k, ak, al, am, l, P, Q, n, R, S, T, o int32
	var an int64
	_, _ = aa, am
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	an = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	if l3 == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto b
	}
	if h == 0 {
		goto i
	}
	x = l1 + l2<<2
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 47106
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 21920
	Y = m.G12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, i+104287, b)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	T = m.G1
	Fn5798(m, T+47030, 75, T+1149)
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
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 47106
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21920
	ak = m.G12
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+104287, b+32)
	a = m.M
	goto b
o:
	g = d + 2
	goto a
p:
	g = d + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G27
	if ai != aj {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		f = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
	f = c
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto h
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		o = f
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		o = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = f
	goto f
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto r
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
s:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if ad == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto s
	}
	v = E
r:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = v
	e = b + 72 + v<<2
t:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae == 0 {
		g = d
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if af != 0 {
		goto u
	}
	g = d + 1
	goto a
l:
	ab = m.G1
	ac = Fn5843(m, l3, x, b+56, b+72, l2, h, ab+47106)
	a = m.M
	if ac < 0 {
		goto b
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto d
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	W = m.G1
	X = Fn5843(m, l3, x, b+56, b+72, l2, h, W+47106)
	a = m.M
	if X < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto j
u:
	ag = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ag == 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ah == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto t
	}
	goto d
q:
	I = m.Env.PyObject_Str(m, c)
	a = m.M
	if I != 0 {
		f = I
		goto g
	}
	J = m.G1
	Fn5798(m, J+47030, 76, J+1149)
	a = m.M
	f = 0
	goto g
}
func Fn5924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, az, aA, F, aB, aC, aD, aE, G, c, H, aF, d, aG, aH int32
	var aI, aJ, I, aK, J, r, K, s, t, L, N, u, O, aL, h, P int32
	var v, w, Q, aM, R, x, f, aN, aO, aP, n, y, S, z, T, aQ int32
	var U, A, V, aR, W, i, B, aS, C, aT, X, Y, Z, o, aa, ab int32
	var ac, D, aU, aV, ad, aW, aX, aY, ae, aZ, a0, a1, j, af, ag, a2 int32
	var ah, ai, aj, p, ak, al, g, am, an, a3, E, q, ao, ap, a4, a5 int32
	var k, aq, ar, as, at, au, av, l, aw, ax, e int32
	_, _ = a1, a5
	ay = m.G0
	b = ay - 32
	m.G0 = b
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aA)
	if az == 0 {
		goto q
	}
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[45])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = m.G22
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aC == aB {
		goto r
	}
	G = 46668
s:
	m.Env.PyErr_SetString(m, aE, F+G)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
t:
	aF = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aF)))
	if l1 == d {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if -1 < aH {
		goto g
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aI&64 == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aJ)+84))
	if -1 < I {
		goto k
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aK&64 == 0 {
		goto k
	}
	J = 1
	if l1 == d {
		h = J
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= K {
		goto w
	}
	P = 0
x:
	C = P
l:
	if C == 0 {
		goto y
	}
u:
	aT = Fn5930(m, c)
	a = m.M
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
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == Z {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if 0 <= aT {
		goto f
	}
z:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	aw = Fn5919(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if aw != 1 {
		goto A
	}
	e = ax
	goto a
r:
	G = 46696
	goto s
f:
	Fn5932(m, l1, l2, l3)
	a = m.M
	goto z
y:
	ac = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[46])))
	if D == aU {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[45])))
	if D != aV {
		goto C
	}
B:
	ad = Fn5924(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	g = ad
e:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto D
	}
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a3)
	e = g
	goto a
g:
	aS = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aS
	goto l
k:
	if I&67108864 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto E
	}
	B = 0
o:
	C = B
	goto l
b:
	P = h
	goto x
v:
	u = l1
F:
	if u == 0 {
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if O != d {
		u = O
		goto F
	}
	h = J
	goto b
w:
	s = r + 16
	t = K + -1
H:
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	N = base.B2i32(L == d)
	if L == d {
		h = N
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto H
	}
	h = N
	goto b
G:
	aL = m.G18
	h = base.B2i32(d == aL)
	goto b
E:
	w = d + 16
	Q = v
I:
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aM {
		goto J
	}
	R = Q + -1
	if R != 0 {
		w = w + 4
		Q = R
		goto I
	}
	x = 0
K:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	if -1 < aO {
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aP&64 == 0 {
		goto c
	}
	n = 1
	if l1 == f {
		i = n
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto L
	}
	S = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if S < 1 {
		goto c
	}
	z = y + 16
	T = S
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aQ == f {
		i = n
		goto d
	}
	U = T + -1
	if U == 0 {
		goto c
	}
	z = z + 4
	T = U
	goto M
J:
	B = 1
	goto o
d:
	B = i
	goto o
N:
	i = 0
	goto d
c:
	W = x + 1
	if W != v {
		x = W
		goto K
	}
	goto N
L:
	A = l1
O:
	if A == 0 {
		goto P
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if V != f {
		A = V
		goto O
	}
	i = n
	goto d
P:
	aR = m.G18
	if f == aR {
		i = n
		goto d
	}
	goto c
Q:
	Fn5920(m, l0)
	a = m.M
	goto f
C:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[47])))
	if D == aX {
		aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn5924(m, aY, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		g = ae
		goto e
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[48])))
	a1 = m.Env.PyObject_GetOptionalAttr(m, c, a0, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto Q
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ah)
	e = ah
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto S
	}
	ai = 1
T:
	aj = 0
	p = Fn5893(m, j, b|4, ai+base.B2i32(l3 != aj)|-2147483648, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		g = p
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		g = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = p
	goto e
S:
	ai = 2
	goto T
D:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == E {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	a4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a5 = Fn5931(m, a4, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = 0
	ar = Fn5919(m, l0, k, b+28, aq)
	a = m.M
	if k == aq {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ar == 1 {
		e = av
		goto a
	}
	Fn5922(m, ar, av, 0)
	a = m.M
	e = au
	goto a
A:
	Fn5922(m, aw, ax, 0)
	a = m.M
	e = l
	goto a
}
func Fn6130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, O, j, P, Q, R, S, T, U, o, p, V, q, r, s int32
	var t, W, X, Y, Z, u, aa, ab, h, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, d, ap, k, aq, ar, as, at, au, l, v int32
	var w, av, aw, ax, ay, az, aA, n, x, y, b, aB, z, aC, aD, aE int32
	var aF, aG, aH, A, B, aI, C, D, g, E, F, aJ, G, aK, H, I int32
	var aL, aM, i, J, K, L, f, c int32
	_, _ = ao, au
	N = m.G0
	e = N - 32
	m.G0 = e
	O = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[45])))
	if j != P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = m.G6
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+3386)
	a = m.M
	c = -1
a:
	m.G0 = e + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	c = 1
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto e
	}
	W = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = W
c:
	if d != 0 {
		goto l
	}
	Fn6131(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn5916(m, l1, U, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if q == 0 {
		f = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	f = l1
	goto b
d:
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[45])))
	if z != aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		goto o
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+3386)
	a = m.M
	g = -1
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		L = g
		goto g
	}
	c = g
	goto a
e:
	X = m.G73
	if j != X {
		goto h
	}
	Y = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+25)))
	if Z&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[49])))
	h = m.Env.PyObject_VectorcallMethod(m, ab, e+28, int32(-2147483647), int32(0))
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	ac = m.G4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_ExceptionMatches(m, ad)
	a = m.M
	if ae == 0 {
		d = h
		goto c
	}
	af = m.G1
	ag = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[49])))
	ai = m.Env.PyObject_HasAttr(m, l1, ah)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ag)
	a = m.M
	if ai != 0 {
		d = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = m.G1
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+39823, e+16)
	a = m.M
	c = -1
	goto a
l:
	ap = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ar = m.G1
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+104627, e)
	a = m.M
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = l
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
p:
	av = m.G74
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[45])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+57801)
	a = m.M
	n = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = L
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+112))
	G = m.T0[aJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if H == 0 {
		f = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	f = b
	goto b
o:
	aH = m.G5
	A = Fn5916(m, b, aH, l2)
	a = m.M
	if A != 1 {
		g = A
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if C == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
r:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = Fn5931(m, aL, l2)
	a = m.M
	if aM != 0 {
		goto t
	}
	i = 0
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = i
		goto a
	}
	L = i
	goto g
t:
	i = -1
	goto u
}
func Fn6285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[50])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G22
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 46668
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn6299(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G24
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn6289(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[50])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 8338
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 46696
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G24
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G23
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G18
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G18
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G18
	c = base.B2i32(d == av)
	goto a
s:
	ad = 8370
	goto t
}
func Fn6294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, ax, ay, E, az, aA, aB, aC, F, c, G, aD, d, aE, aF int32
	var aG, aH, H, aI, I, r, J, s, t, K, L, u, N, aJ, h, O int32
	var v, w, P, aK, Q, x, f, aL, aM, aN, n, y, R, z, S, aO int32
	var T, A, U, aP, V, i, B, aQ, C, aR, W, X, Y, o, Z, aa int32
	var aS, ab, aT, ac, aU, aV, aW, ad, aX, aY, aZ, j, ae, af, a0, ag int32
	var ah, p, ai, aj, g, ak, al, a1, D, q, am, an, a2, a3, k, ao int32
	var ap, aq, ar, as, at, l, au, av, e int32
	_, _ = aZ, a3
	aw = m.G0
	b = aw - 32
	m.G0 = b
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ay)
	if ax == 0 {
		goto q
	}
	E = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[50])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = m.G22
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aA == az {
		goto r
	}
	F = 46668
s:
	m.Env.PyErr_SetString(m, aC, E+F)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
t:
	aD = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	if l1 == d {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < aF {
		goto g
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aG&64 == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if -1 < H {
		goto k
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aI&64 == 0 {
		goto k
	}
	I = 1
	if l1 == d {
		h = I
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= J {
		goto w
	}
	O = 0
x:
	C = O
l:
	if C == 0 {
		goto y
	}
u:
	aR = Fn6299(m, c)
	a = m.M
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
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == Y {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if 0 <= aR {
		goto f
	}
z:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	au = Fn6289(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if au != 1 {
		goto A
	}
	e = av
	goto a
r:
	F = 46696
	goto s
f:
	Fn6301(m, l1, l2, l3, 0)
	a = m.M
	goto z
y:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[50])))
	if ab != aT {
		goto B
	}
	ac = Fn6294(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	g = ac
e:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto C
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a1)
	e = g
	goto a
g:
	aQ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aQ
	goto l
k:
	if H&67108864 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto D
	}
	B = 0
o:
	C = B
	goto l
b:
	O = h
	goto x
v:
	u = l1
E:
	if u == 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if N != d {
		u = N
		goto E
	}
	h = I
	goto b
w:
	s = r + 16
	t = J + -1
G:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	L = base.B2i32(K == d)
	if K == d {
		h = L
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto G
	}
	h = L
	goto b
F:
	aJ = m.G18
	h = base.B2i32(d == aJ)
	goto b
D:
	w = d + 16
	P = v
H:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aK {
		goto I
	}
	Q = P + -1
	if Q != 0 {
		w = w + 4
		P = Q
		goto H
	}
	x = 0
J:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if -1 < aM {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aN&64 == 0 {
		goto c
	}
	n = 1
	if l1 == f {
		i = n
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if R < 1 {
		goto c
	}
	z = y + 16
	S = R
L:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if aO == f {
		i = n
		goto d
	}
	T = S + -1
	if T == 0 {
		goto c
	}
	z = z + 4
	S = T
	goto L
I:
	B = 1
	goto o
d:
	B = i
	goto o
M:
	i = 0
	goto d
c:
	V = x + 1
	if V != v {
		x = V
		goto J
	}
	goto M
K:
	A = l1
N:
	if A == 0 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if U != f {
		A = U
		goto N
	}
	i = n
	goto d
O:
	aP = m.G18
	if f == aP {
		i = n
		goto d
	}
	goto c
P:
	Fn6290(m, l0)
	a = m.M
	goto f
B:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[51])))
	if ab == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn6294(m, aW, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		g = ad
		goto e
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[52])))
	aZ = m.Env.PyObject_GetOptionalAttr(m, c, aY, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto P
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	e = ag
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto R
	}
	ah = 1
S:
	p = Fn6267(m, j, b|4, ah+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		g = p
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		g = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = p
	goto e
R:
	ah = 2
	goto S
C:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a3 = Fn6300(m, a2, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = 0
	ap = Fn6289(m, l0, k, b+28, ao)
	a = m.M
	if k == ao {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ap == 1 {
		e = at
		goto a
	}
	Fn6292(m, ap, at, 0)
	a = m.M
	e = as
	goto a
A:
	Fn6292(m, au, av, 0)
	a = m.M
	e = l
	goto a
}
func Fn6299(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[50])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[51])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn6285(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn6285(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[53])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn6267(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn6329(m *base.Module, l0 int32) {
	a := m.M
	var ac, ad, ae, af, ag, ah, ai, b, t, u, c, v, w, d, x, y int32
	var e, z, A, f, B, C, g, D, E, h, F, G, i, H, I, j int32
	var J, K, k, L, N, l, O, P, n, Q, R, o, S, T, p, U int32
	var V, q, W, X, r, Y, Z, aj, aa, s, ak, ab, al int32
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+196))
	if ad == 0 {
		goto a
	}
	ae = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ae != 0 {
		goto a
	}
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if ah != af+3413 {
		goto a
	}
	ai = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ai != 0 {
		goto r
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto g
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto o
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aj = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[54])))
	if 7 < s {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if ak != 80 {
		goto s
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[54]))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(ab+929364+s<<2+1148))) = l0
	return
r:
	return
s:
	al = *(*int32)(unsafe.Add(a, uint32(aa)+160))
	m.T0[al].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto r
}
func Fn6390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, O, j, P, Q, R, S, T, U, o, p, V, q, r, s int32
	var t, W, X, Y, Z, u, aa, ab, h, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, d, ap, k, aq, ar, as, at, au, l, v int32
	var w, av, aw, ax, ay, az, aA, n, x, y, b, aB, z, aC, aD, aE int32
	var aF, aG, aH, A, B, aI, C, D, g, E, F, aJ, G, aK, H, I int32
	var aL, aM, i, J, K, L, f, c int32
	_, _ = ao, au
	N = m.G0
	e = N - 32
	m.G0 = e
	O = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[50])))
	if j != P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = m.G6
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+3386)
	a = m.M
	c = -1
a:
	m.G0 = e + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	c = 1
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto e
	}
	W = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = W
c:
	if d != 0 {
		goto l
	}
	Fn6393(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn6286(m, l1, U, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if q == 0 {
		f = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	f = l1
	goto b
d:
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[50])))
	if z != aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		goto o
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+3386)
	a = m.M
	g = -1
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		L = g
		goto g
	}
	c = g
	goto a
e:
	X = m.G73
	if j != X {
		goto h
	}
	Y = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+25)))
	if Z&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[55])))
	h = m.Env.PyObject_VectorcallMethod(m, ab, e+28, int32(-2147483647), int32(0))
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	ac = m.G4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_ExceptionMatches(m, ad)
	a = m.M
	if ae == 0 {
		d = h
		goto c
	}
	af = m.G1
	ag = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[55])))
	ai = m.Env.PyObject_HasAttr(m, l1, ah)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ag)
	a = m.M
	if ai != 0 {
		d = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = m.G1
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+39823, e+16)
	a = m.M
	c = -1
	goto a
l:
	ap = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ar = m.G1
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+104627, e)
	a = m.M
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = l
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
p:
	av = m.G74
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[50])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+57801)
	a = m.M
	n = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = L
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+112))
	G = m.T0[aJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if H == 0 {
		f = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	f = b
	goto b
o:
	aH = m.G5
	A = Fn6286(m, b, aH, l2)
	a = m.M
	if A != 1 {
		g = A
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if C == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
r:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = Fn6300(m, aL, l2)
	a = m.M
	if aM != 0 {
		goto t
	}
	i = 0
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = i
		goto a
	}
	L = i
	goto g
t:
	i = -1
	goto u
}
func Fn6474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, v, w, c, x, d, k, y, l, z, ac, ad, A, n, o int32
	var B, C, p, D, q, ae, E, F, G, af, ag, r, H, s, I, ah int32
	var J, t, K, u, L, e, ai, aj, ak, al, am, f, N, O, g, P int32
	var Q, R, S, T, an, U, ao, h, V, W, i, X, Y, Z, ap, aa int32
	var aq, ar, j int32
	_ = ak
	ab = m.G0
	b = ab - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	v = 2
	if v < l2 {
		goto l
	}
	w = v
m:
	c = m.Env.PyTuple_FromArray(m, l1+8, w+-2)
	a = m.M
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if l3 == x {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	if uint32(l2) < 2 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+87)))
	if ad&4 == 0 {
		goto p
	}
	A = l1 + l2<<2
	n = 0
q:
	o = n << 2
	B = *(*int32)(unsafe.Add(a, uint32(l3+16+o)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C == 0 {
		goto r
	}
	p = b + 32
	D = C
	q = b + 32
s:
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if ae == B {
		goto t
	}
	E = 4
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F != 0 {
		p = p + E
		D = F
		q = q + E
		goto s
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	G = b + 28
	af = m.G1
	ag = Fn6475(m, B, G, G, b+44, af+93909)
	a = m.M
	switch ag + 1 {
	case 0:
		goto a
	default:
	case 2:
		goto u
	}
i:
	J = n + 1
	if J != d {
		n = J
		goto q
	}
j:
	an = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741824 <= U {
		goto v
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = U + 1
v:
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if h == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if i == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = m.G5
	if 1073741824 <= Z {
		j = ap
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	aq = m.G5
	if aa != 0 {
		j = aq
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = m.G5
	j = ar
d:
	m.G0 = b + 48
	return j
l:
	w = l2
	goto m
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if f == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if g == 0 {
		goto f
	}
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
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= R {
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
	T = m.G1
	Fn6430(m, T+92575, 18, T+2892)
	a = m.M
	j = 0
	goto d
p:
	al = m.G1
	am = Fn6476(m, l3, b+28, b+32, 0, d, al+93909, 1)
	a = m.M
	if -1 < am {
		goto j
	}
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 21920
	ai = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, e+104287, b)
	a = m.M
	goto a
g:
	if l2 < 2 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	goto j
u:
	s = *(*int32)(unsafe.Add(a, uint32(A+o)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
y:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b+32+ah<<2))) = s
	goto i
t:
	r = *(*int32)(unsafe.Add(a, uint32(A+o)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	goto i
}
func Fn6774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[56])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G22
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 46668
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn6790(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G24
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn6778(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[56])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 8338
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 46696
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G24
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G23
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G18
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G18
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G18
	c = base.B2i32(d == av)
	goto a
s:
	ad = 8370
	goto t
}
func Fn6784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, ax, ay, E, az, aA, aB, aC, F, c, G, aD, d, aE, aF int32
	var aG, aH, H, aI, I, r, J, s, t, K, L, u, N, aJ, h, O int32
	var v, w, P, aK, Q, x, f, aL, aM, aN, n, y, R, z, S, aO int32
	var T, A, U, aP, V, i, B, aQ, C, aR, W, X, Y, o, Z, aa int32
	var aS, ab, aT, ac, aU, aV, aW, ad, aX, aY, aZ, j, ae, af, a0, ag int32
	var ah, p, ai, aj, g, ak, al, a1, D, q, am, an, a2, a3, k, ao int32
	var ap, aq, ar, as, at, l, au, av, e int32
	_, _ = aZ, a3
	aw = m.G0
	b = aw - 32
	m.G0 = b
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ay)
	if ax == 0 {
		goto q
	}
	E = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[56])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = m.G22
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aA == az {
		goto r
	}
	F = 46668
s:
	m.Env.PyErr_SetString(m, aC, E+F)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
t:
	aD = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	if l1 == d {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < aF {
		goto g
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aG&64 == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if -1 < H {
		goto k
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aI&64 == 0 {
		goto k
	}
	I = 1
	if l1 == d {
		h = I
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= J {
		goto w
	}
	O = 0
x:
	C = O
l:
	if C == 0 {
		goto y
	}
u:
	aR = Fn6790(m, c)
	a = m.M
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
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == Y {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if 0 <= aR {
		goto f
	}
z:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	au = Fn6778(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if au != 1 {
		goto A
	}
	e = av
	goto a
r:
	F = 46696
	goto s
f:
	Fn6792(m, l1, l2, l3)
	a = m.M
	goto z
y:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[56])))
	if ab != aT {
		goto B
	}
	ac = Fn6784(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	g = ac
e:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto C
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a1)
	e = g
	goto a
g:
	aQ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aQ
	goto l
k:
	if H&67108864 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto D
	}
	B = 0
o:
	C = B
	goto l
b:
	O = h
	goto x
v:
	u = l1
E:
	if u == 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if N != d {
		u = N
		goto E
	}
	h = I
	goto b
w:
	s = r + 16
	t = J + -1
G:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	L = base.B2i32(K == d)
	if K == d {
		h = L
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto G
	}
	h = L
	goto b
F:
	aJ = m.G18
	h = base.B2i32(d == aJ)
	goto b
D:
	w = d + 16
	P = v
H:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aK {
		goto I
	}
	Q = P + -1
	if Q != 0 {
		w = w + 4
		P = Q
		goto H
	}
	x = 0
J:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if -1 < aM {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aN&64 == 0 {
		goto c
	}
	n = 1
	if l1 == f {
		i = n
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if R < 1 {
		goto c
	}
	z = y + 16
	S = R
L:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if aO == f {
		i = n
		goto d
	}
	T = S + -1
	if T == 0 {
		goto c
	}
	z = z + 4
	S = T
	goto L
I:
	B = 1
	goto o
d:
	B = i
	goto o
M:
	i = 0
	goto d
c:
	V = x + 1
	if V != v {
		x = V
		goto J
	}
	goto M
K:
	A = l1
N:
	if A == 0 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if U != f {
		A = U
		goto N
	}
	i = n
	goto d
O:
	aP = m.G18
	if f == aP {
		i = n
		goto d
	}
	goto c
P:
	Fn6779(m, l0)
	a = m.M
	goto f
B:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[57])))
	if ab == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn6784(m, aW, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		g = ad
		goto e
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[58])))
	aZ = m.Env.PyObject_GetOptionalAttr(m, c, aY, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto P
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	e = ag
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto R
	}
	ah = 1
S:
	p = Fn6754(m, j, b|4, ah+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		g = p
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		g = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = p
	goto e
R:
	ah = 2
	goto S
C:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a3 = Fn6791(m, a2, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = 0
	ap = Fn6778(m, l0, k, b+28, ao)
	a = m.M
	if k == ao {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ap == 1 {
		e = at
		goto a
	}
	Fn6782(m, ap, at, 0)
	a = m.M
	e = as
	goto a
A:
	Fn6782(m, au, av, 0)
	a = m.M
	e = l
	goto a
}
func Fn6790(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[56])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[57])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn6774(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn6774(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[59])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn6754(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn6876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, O, j, P, Q, R, S, T, U, o, p, V, q, r, s int32
	var t, W, X, Y, Z, u, aa, ab, h, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, d, ap, k, aq, ar, as, at, au, l, v int32
	var w, av, aw, ax, ay, az, aA, n, x, y, b, aB, z, aC, aD, aE int32
	var aF, aG, aH, A, B, aI, C, D, g, E, F, aJ, G, aK, H, I int32
	var aL, aM, i, J, K, L, f, c int32
	_, _ = ao, au
	N = m.G0
	e = N - 32
	m.G0 = e
	O = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[56])))
	if j != P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = m.G6
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+3386)
	a = m.M
	c = -1
a:
	m.G0 = e + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	c = 1
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto e
	}
	W = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = W
c:
	if d != 0 {
		goto l
	}
	Fn6878(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn6775(m, l1, U, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if q == 0 {
		f = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	f = l1
	goto b
d:
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[56])))
	if z != aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		goto o
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+3386)
	a = m.M
	g = -1
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		L = g
		goto g
	}
	c = g
	goto a
e:
	X = m.G73
	if j != X {
		goto h
	}
	Y = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+25)))
	if Z&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[60])))
	h = m.Env.PyObject_VectorcallMethod(m, ab, e+28, int32(-2147483647), int32(0))
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	ac = m.G4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_ExceptionMatches(m, ad)
	a = m.M
	if ae == 0 {
		d = h
		goto c
	}
	af = m.G1
	ag = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[60])))
	ai = m.Env.PyObject_HasAttr(m, l1, ah)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ag)
	a = m.M
	if ai != 0 {
		d = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = m.G1
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+39823, e+16)
	a = m.M
	c = -1
	goto a
l:
	ap = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ar = m.G1
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+104627, e)
	a = m.M
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = l
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
p:
	av = m.G74
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[56])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+57801)
	a = m.M
	n = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = L
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+112))
	G = m.T0[aJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if H == 0 {
		f = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	f = b
	goto b
o:
	aH = m.G5
	A = Fn6775(m, b, aH, l2)
	a = m.M
	if A != 1 {
		g = A
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if C == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
r:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = Fn6791(m, aL, l2)
	a = m.M
	if aM != 0 {
		goto t
	}
	i = 0
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = i
		goto a
	}
	L = i
	goto g
t:
	i = -1
	goto u
}
func Fn6934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[61])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G22
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 46668
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn6950(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G24
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn6938(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[61])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 8338
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 46696
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G24
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G23
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G18
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G18
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G18
	c = base.B2i32(d == av)
	goto a
s:
	ad = 8370
	goto t
}
func Fn6950(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[61])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[62])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn6934(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn6934(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[63])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn6918(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn7032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, O, j, P, Q, R, S, T, U, o, p, V, q, r, s int32
	var t, W, X, Y, Z, u, aa, ab, h, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, d, ap, k, aq, ar, as, at, au, l, v int32
	var w, av, aw, ax, ay, az, aA, n, x, y, b, aB, z, aC, aD, aE int32
	var aF, aG, aH, A, B, aI, C, D, g, E, F, aJ, G, aK, H, I int32
	var aL, aM, i, J, K, L, f, c int32
	_, _ = ao, au
	N = m.G0
	e = N - 32
	m.G0 = e
	O = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[61])))
	if j != P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = m.G6
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+3386)
	a = m.M
	c = -1
a:
	m.G0 = e + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	c = 1
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto e
	}
	W = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = W
c:
	if d != 0 {
		goto l
	}
	Fn7035(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn6935(m, l1, U, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if q == 0 {
		f = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	f = l1
	goto b
d:
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[61])))
	if z != aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		goto o
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+3386)
	a = m.M
	g = -1
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		L = g
		goto g
	}
	c = g
	goto a
e:
	X = m.G73
	if j != X {
		goto h
	}
	Y = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+25)))
	if Z&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[64])))
	h = m.Env.PyObject_VectorcallMethod(m, ab, e+28, int32(-2147483647), int32(0))
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	ac = m.G4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_ExceptionMatches(m, ad)
	a = m.M
	if ae == 0 {
		d = h
		goto c
	}
	af = m.G1
	ag = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[64])))
	ai = m.Env.PyObject_HasAttr(m, l1, ah)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ag)
	a = m.M
	if ai != 0 {
		d = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = m.G1
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+39823, e+16)
	a = m.M
	c = -1
	goto a
l:
	ap = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ar = m.G1
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+104627, e)
	a = m.M
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = l
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
p:
	av = m.G74
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[61])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+57801)
	a = m.M
	n = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = L
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+112))
	G = m.T0[aJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if H == 0 {
		f = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	f = b
	goto b
o:
	aH = m.G5
	A = Fn6935(m, b, aH, l2)
	a = m.M
	if A != 1 {
		g = A
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if C == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
r:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = Fn6951(m, aL, l2)
	a = m.M
	if aM != 0 {
		goto t
	}
	i = 0
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = i
		goto a
	}
	L = i
	goto g
t:
	i = -1
	goto u
}
func Fn7088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, ay, az, F, aA, aB, aC, aD, G, c, H, aE, d, aF, aG int32
	var aH, aI, I, aJ, J, r, K, s, t, L, N, u, O, aK, h, P int32
	var v, w, Q, aL, R, x, f, aM, aN, aO, n, y, S, z, T, aP int32
	var U, A, V, aQ, W, i, B, aR, C, aS, X, Y, Z, o, aa, ab int32
	var ac, D, aT, aU, ad, aV, aW, aX, ae, aY, aZ, a0, j, af, ag, a1 int32
	var ah, ai, p, aj, ak, g, al, am, a2, E, q, an, ao, a3, a4, k int32
	var ap, aq, ar, as, at, au, l, av, aw, e int32
	_, _ = a0, a4
	ax = m.G0
	b = ax - 32
	m.G0 = b
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(az)
	if ay == 0 {
		goto q
	}
	F = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[65])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G22
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto r
	}
	G = 46668
s:
	m.Env.PyErr_SetString(m, aD, F+G)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
t:
	aE = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	if l1 == d {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto g
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aH&64 == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < I {
		goto k
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aJ&64 == 0 {
		goto k
	}
	J = 1
	if l1 == d {
		h = J
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= K {
		goto w
	}
	P = 0
x:
	C = P
l:
	if C == 0 {
		goto y
	}
u:
	aS = Fn7095(m, c)
	a = m.M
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
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == Z {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if 0 <= aS {
		goto f
	}
z:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	av = Fn7082(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if av != 1 {
		goto A
	}
	e = aw
	goto a
r:
	G = 46696
	goto s
f:
	Fn7097(m, l1, l2, l3)
	a = m.M
	goto z
y:
	ac = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[66])))
	if D == aT {
		goto B
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[65])))
	if D != aU {
		goto C
	}
B:
	ad = Fn7088(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	g = ad
e:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto D
	}
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a2)
	e = g
	goto a
g:
	aR = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aR
	goto l
k:
	if I&67108864 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto E
	}
	B = 0
o:
	C = B
	goto l
b:
	P = h
	goto x
v:
	u = l1
F:
	if u == 0 {
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if O != d {
		u = O
		goto F
	}
	h = J
	goto b
w:
	s = r + 16
	t = K + -1
H:
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	N = base.B2i32(L == d)
	if L == d {
		h = N
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto H
	}
	h = N
	goto b
G:
	aK = m.G18
	h = base.B2i32(d == aK)
	goto b
E:
	w = d + 16
	Q = v
I:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aL {
		goto J
	}
	R = Q + -1
	if R != 0 {
		w = w + 4
		Q = R
		goto I
	}
	x = 0
K:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if -1 < aN {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aO&64 == 0 {
		goto c
	}
	n = 1
	if l1 == f {
		i = n
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto L
	}
	S = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if S < 1 {
		goto c
	}
	z = y + 16
	T = S
M:
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if aP == f {
		i = n
		goto d
	}
	U = T + -1
	if U == 0 {
		goto c
	}
	z = z + 4
	T = U
	goto M
J:
	B = 1
	goto o
d:
	B = i
	goto o
N:
	i = 0
	goto d
c:
	W = x + 1
	if W != v {
		x = W
		goto K
	}
	goto N
L:
	A = l1
O:
	if A == 0 {
		goto P
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if V != f {
		A = V
		goto O
	}
	i = n
	goto d
P:
	aQ = m.G18
	if f == aQ {
		i = n
		goto d
	}
	goto c
Q:
	Fn7083(m, l0)
	a = m.M
	goto f
C:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[67])))
	if D == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn7088(m, aX, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		g = ae
		goto e
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[68])))
	a0 = m.Env.PyObject_GetOptionalAttr(m, c, aZ, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto Q
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ah)
	e = ah
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto S
	}
	ai = 1
T:
	p = Fn7091(m, j, b|4, ai+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		g = p
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		g = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = p
	goto e
S:
	ai = 2
	goto T
D:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == E {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	a3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a4 = Fn7096(m, a3, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = 0
	aq = Fn7082(m, l0, k, b+28, ap)
	a = m.M
	if k == ap {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aq == 1 {
		e = au
		goto a
	}
	Fn7086(m, aq, au, 0)
	a = m.M
	e = at
	goto a
A:
	Fn7086(m, av, aw, 0)
	a = m.M
	e = l
	goto a
}
func Fn7183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, O, j, P, Q, R, S, T, U, o, p, V, q, r, s int32
	var t, W, X, Y, Z, u, aa, ab, h, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, d, ap, k, aq, ar, as, at, au, l, v int32
	var w, av, aw, ax, ay, az, aA, n, x, y, b, aB, z, aC, aD, aE int32
	var aF, aG, aH, A, B, aI, C, D, g, E, F, aJ, G, aK, H, I int32
	var aL, aM, i, J, K, L, f, c int32
	_, _ = ao, au
	N = m.G0
	e = N - 32
	m.G0 = e
	O = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[65])))
	if j != P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = m.G6
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+3386)
	a = m.M
	c = -1
a:
	m.G0 = e + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	c = 1
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto e
	}
	W = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = W
c:
	if d != 0 {
		goto l
	}
	Fn7189(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn7079(m, l1, U, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if q == 0 {
		f = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	f = l1
	goto b
d:
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[65])))
	if z != aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		goto o
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+3386)
	a = m.M
	g = -1
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		L = g
		goto g
	}
	c = g
	goto a
e:
	X = m.G73
	if j != X {
		goto h
	}
	Y = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+25)))
	if Z&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[69])))
	h = m.Env.PyObject_VectorcallMethod(m, ab, e+28, int32(-2147483647), int32(0))
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	ac = m.G4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_ExceptionMatches(m, ad)
	a = m.M
	if ae == 0 {
		d = h
		goto c
	}
	af = m.G1
	ag = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[69])))
	ai = m.Env.PyObject_HasAttr(m, l1, ah)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ag)
	a = m.M
	if ai != 0 {
		d = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = m.G1
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+39823, e+16)
	a = m.M
	c = -1
	goto a
l:
	ap = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ar = m.G1
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+104627, e)
	a = m.M
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = l
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
p:
	av = m.G74
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[65])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+57801)
	a = m.M
	n = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = L
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+112))
	G = m.T0[aJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if H == 0 {
		f = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	f = b
	goto b
o:
	aH = m.G5
	A = Fn7079(m, b, aH, l2)
	a = m.M
	if A != 1 {
		g = A
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if C == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
r:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = Fn7096(m, aL, l2)
	a = m.M
	if aM != 0 {
		goto t
	}
	i = 0
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = i
		goto a
	}
	L = i
	goto g
t:
	i = -1
	goto u
}
func Fn7235(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[70])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G22
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 46668
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn7251(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G24
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn7239(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[70])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 8338
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 46696
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G24
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G23
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G18
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G18
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G18
	c = base.B2i32(d == av)
	goto a
s:
	ad = 8370
	goto t
}
func Fn7244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, ax, ay, E, az, aA, aB, aC, F, c, G, aD, d, aE, aF int32
	var aG, aH, H, aI, I, r, J, s, t, K, L, u, N, aJ, h, O int32
	var v, w, P, aK, Q, x, f, aL, aM, aN, n, y, R, z, S, aO int32
	var T, A, U, aP, V, i, B, aQ, C, aR, W, X, Y, o, Z, aa int32
	var aS, ab, aT, ac, aU, aV, aW, ad, aX, aY, aZ, j, ae, af, a0, ag int32
	var ah, p, ai, aj, g, ak, al, a1, D, q, am, an, a2, a3, k, ao int32
	var ap, aq, ar, as, at, l, au, av, e int32
	_, _ = aZ, a3
	aw = m.G0
	b = aw - 32
	m.G0 = b
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ay)
	if ax == 0 {
		goto q
	}
	E = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[70])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = m.G22
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aA == az {
		goto r
	}
	F = 46668
s:
	m.Env.PyErr_SetString(m, aC, E+F)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
t:
	aD = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	if l1 == d {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < aF {
		goto g
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aG&64 == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if -1 < H {
		goto k
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aI&64 == 0 {
		goto k
	}
	I = 1
	if l1 == d {
		h = I
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= J {
		goto w
	}
	O = 0
x:
	C = O
l:
	if C == 0 {
		goto y
	}
u:
	aR = Fn7251(m, c)
	a = m.M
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
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == Y {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if 0 <= aR {
		goto f
	}
z:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	au = Fn7239(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if au != 1 {
		goto A
	}
	e = av
	goto a
r:
	F = 46696
	goto s
f:
	Fn7253(m, l1, l2, l3)
	a = m.M
	goto z
y:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[70])))
	if ab != aT {
		goto B
	}
	ac = Fn7244(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	g = ac
e:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto C
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a1)
	e = g
	goto a
g:
	aQ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aQ
	goto l
k:
	if H&67108864 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto D
	}
	B = 0
o:
	C = B
	goto l
b:
	O = h
	goto x
v:
	u = l1
E:
	if u == 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if N != d {
		u = N
		goto E
	}
	h = I
	goto b
w:
	s = r + 16
	t = J + -1
G:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	L = base.B2i32(K == d)
	if K == d {
		h = L
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto G
	}
	h = L
	goto b
F:
	aJ = m.G18
	h = base.B2i32(d == aJ)
	goto b
D:
	w = d + 16
	P = v
H:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aK {
		goto I
	}
	Q = P + -1
	if Q != 0 {
		w = w + 4
		P = Q
		goto H
	}
	x = 0
J:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if -1 < aM {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aN&64 == 0 {
		goto c
	}
	n = 1
	if l1 == f {
		i = n
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if R < 1 {
		goto c
	}
	z = y + 16
	S = R
L:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if aO == f {
		i = n
		goto d
	}
	T = S + -1
	if T == 0 {
		goto c
	}
	z = z + 4
	S = T
	goto L
I:
	B = 1
	goto o
d:
	B = i
	goto o
M:
	i = 0
	goto d
c:
	V = x + 1
	if V != v {
		x = V
		goto J
	}
	goto M
K:
	A = l1
N:
	if A == 0 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if U != f {
		A = U
		goto N
	}
	i = n
	goto d
O:
	aP = m.G18
	if f == aP {
		i = n
		goto d
	}
	goto c
P:
	Fn7240(m, l0)
	a = m.M
	goto f
B:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[71])))
	if ab == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn7244(m, aW, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		g = ad
		goto e
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[72])))
	aZ = m.Env.PyObject_GetOptionalAttr(m, c, aY, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto P
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	e = ag
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto R
	}
	ah = 1
S:
	p = Fn7247(m, j, b|4, ah+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		g = p
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		g = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = p
	goto e
R:
	ah = 2
	goto S
C:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a3 = Fn7252(m, a2, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = 0
	ap = Fn7239(m, l0, k, b+28, ao)
	a = m.M
	if k == ao {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ap == 1 {
		e = at
		goto a
	}
	Fn7242(m, ap, at, 0)
	a = m.M
	e = as
	goto a
A:
	Fn7242(m, au, av, 0)
	a = m.M
	e = l
	goto a
}
func Fn7251(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[70])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[71])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn7235(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn7235(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[73])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn7247(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn7337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, O, j, P, Q, R, S, T, U, o, p, V, q, r, s int32
	var t, W, X, Y, Z, u, aa, ab, h, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, d, ap, k, aq, ar, as, at, au, l, v int32
	var w, av, aw, ax, ay, az, aA, n, x, y, b, aB, z, aC, aD, aE int32
	var aF, aG, aH, A, B, aI, C, D, g, E, F, aJ, G, aK, H, I int32
	var aL, aM, i, J, K, L, f, c int32
	_, _ = ao, au
	N = m.G0
	e = N - 32
	m.G0 = e
	O = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[70])))
	if j != P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = m.G6
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+3386)
	a = m.M
	c = -1
a:
	m.G0 = e + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	c = 1
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto e
	}
	W = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = W
c:
	if d != 0 {
		goto l
	}
	Fn7339(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn7236(m, l1, U, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if q == 0 {
		f = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	f = l1
	goto b
d:
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[70])))
	if z != aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		goto o
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+3386)
	a = m.M
	g = -1
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		L = g
		goto g
	}
	c = g
	goto a
e:
	X = m.G73
	if j != X {
		goto h
	}
	Y = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+25)))
	if Z&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[74])))
	h = m.Env.PyObject_VectorcallMethod(m, ab, e+28, int32(-2147483647), int32(0))
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	ac = m.G4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_ExceptionMatches(m, ad)
	a = m.M
	if ae == 0 {
		d = h
		goto c
	}
	af = m.G1
	ag = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[74])))
	ai = m.Env.PyObject_HasAttr(m, l1, ah)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ag)
	a = m.M
	if ai != 0 {
		d = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = m.G1
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+39823, e+16)
	a = m.M
	c = -1
	goto a
l:
	ap = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ar = m.G1
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+104627, e)
	a = m.M
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = l
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
p:
	av = m.G74
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[70])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+57801)
	a = m.M
	n = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = L
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+112))
	G = m.T0[aJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if H == 0 {
		f = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	f = b
	goto b
o:
	aH = m.G5
	A = Fn7236(m, b, aH, l2)
	a = m.M
	if A != 1 {
		g = A
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if C == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
r:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = Fn7252(m, aL, l2)
	a = m.M
	if aM != 0 {
		goto t
	}
	i = 0
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = i
		goto a
	}
	L = i
	goto g
t:
	i = -1
	goto u
}
func Fn7401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, ay, az, F, aA, aB, aC, aD, G, c, H, aE, d, aF, aG int32
	var aH, aI, I, aJ, J, r, K, s, t, L, N, u, O, aK, h, P int32
	var v, w, Q, aL, R, x, f, aM, aN, aO, n, y, S, z, T, aP int32
	var U, A, V, aQ, W, i, B, aR, C, aS, X, Y, Z, o, aa, ab int32
	var ac, D, aT, aU, ad, aV, aW, aX, ae, aY, aZ, a0, j, af, ag, a1 int32
	var ah, ai, p, aj, ak, g, al, am, a2, E, q, an, ao, a3, a4, k int32
	var ap, aq, ar, as, at, au, l, av, aw, e int32
	_, _ = a0, a4
	ax = m.G0
	b = ax - 32
	m.G0 = b
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(az)
	if ay == 0 {
		goto q
	}
	F = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[75])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G22
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto r
	}
	G = 46668
s:
	m.Env.PyErr_SetString(m, aD, F+G)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
t:
	aE = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	if l1 == d {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto g
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aH&64 == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < I {
		goto k
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aJ&64 == 0 {
		goto k
	}
	J = 1
	if l1 == d {
		h = J
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= K {
		goto w
	}
	P = 0
x:
	C = P
l:
	if C == 0 {
		goto y
	}
u:
	aS = Fn7407(m, c)
	a = m.M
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
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == Z {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if 0 <= aS {
		goto f
	}
z:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	av = Fn7395(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if av != 1 {
		goto A
	}
	e = aw
	goto a
r:
	G = 46696
	goto s
f:
	Fn7409(m, l1, l2, l3)
	a = m.M
	goto z
y:
	ac = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[76])))
	if D == aT {
		goto B
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[75])))
	if D != aU {
		goto C
	}
B:
	ad = Fn7401(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	g = ad
e:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto D
	}
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a2)
	e = g
	goto a
g:
	aR = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aR
	goto l
k:
	if I&67108864 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto E
	}
	B = 0
o:
	C = B
	goto l
b:
	P = h
	goto x
v:
	u = l1
F:
	if u == 0 {
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if O != d {
		u = O
		goto F
	}
	h = J
	goto b
w:
	s = r + 16
	t = K + -1
H:
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	N = base.B2i32(L == d)
	if L == d {
		h = N
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto H
	}
	h = N
	goto b
G:
	aK = m.G18
	h = base.B2i32(d == aK)
	goto b
E:
	w = d + 16
	Q = v
I:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aL {
		goto J
	}
	R = Q + -1
	if R != 0 {
		w = w + 4
		Q = R
		goto I
	}
	x = 0
K:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if -1 < aN {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aO&64 == 0 {
		goto c
	}
	n = 1
	if l1 == f {
		i = n
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto L
	}
	S = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if S < 1 {
		goto c
	}
	z = y + 16
	T = S
M:
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if aP == f {
		i = n
		goto d
	}
	U = T + -1
	if U == 0 {
		goto c
	}
	z = z + 4
	T = U
	goto M
J:
	B = 1
	goto o
d:
	B = i
	goto o
N:
	i = 0
	goto d
c:
	W = x + 1
	if W != v {
		x = W
		goto K
	}
	goto N
L:
	A = l1
O:
	if A == 0 {
		goto P
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if V != f {
		A = V
		goto O
	}
	i = n
	goto d
P:
	aQ = m.G18
	if f == aQ {
		i = n
		goto d
	}
	goto c
Q:
	Fn7396(m, l0)
	a = m.M
	goto f
C:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[77])))
	if D == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn7401(m, aX, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		g = ae
		goto e
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[78])))
	a0 = m.Env.PyObject_GetOptionalAttr(m, c, aZ, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto Q
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ah)
	e = ah
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto S
	}
	ai = 1
T:
	p = Fn7374(m, j, b|4, ai+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		g = p
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		g = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = p
	goto e
S:
	ai = 2
	goto T
D:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == E {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	a3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a4 = Fn7408(m, a3, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = 0
	aq = Fn7395(m, l0, k, b+28, ap)
	a = m.M
	if k == ap {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aq == 1 {
		e = au
		goto a
	}
	Fn7399(m, aq, au, 0)
	a = m.M
	e = at
	goto a
A:
	Fn7399(m, av, aw, 0)
	a = m.M
	e = l
	goto a
}
func Fn7582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[79])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G22
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 46668
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn7599(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G24
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn7586(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[79])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 8338
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 46696
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G24
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G23
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G18
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G18
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G18
	c = base.B2i32(d == av)
	goto a
s:
	ad = 8370
	goto t
}
func Fn7599(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[79])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[80])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn7582(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn7582(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[81])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn7595(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn7698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[82])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G22
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 46668
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn7715(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G24
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn7702(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[82])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 8338
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 46696
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G24
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G23
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G18
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G18
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G18
	c = base.B2i32(d == av)
	goto a
s:
	ad = 8370
	goto t
}
func Fn7708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, ax, ay, E, az, aA, aB, aC, F, c, G, aD, d, aE, aF int32
	var aG, aH, H, aI, I, r, J, s, t, K, L, u, N, aJ, h, O int32
	var v, w, P, aK, Q, x, f, aL, aM, aN, n, y, R, z, S, aO int32
	var T, A, U, aP, V, i, B, aQ, C, aR, W, X, Y, o, Z, aa int32
	var aS, ab, aT, ac, aU, aV, aW, ad, aX, aY, aZ, j, ae, af, a0, ag int32
	var ah, p, ai, aj, g, ak, al, a1, D, q, am, an, a2, a3, k, ao int32
	var ap, aq, ar, as, at, l, au, av, e int32
	_, _ = aZ, a3
	aw = m.G0
	b = aw - 32
	m.G0 = b
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ay)
	if ax == 0 {
		goto q
	}
	E = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[82])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = m.G22
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aA == az {
		goto r
	}
	F = 46668
s:
	m.Env.PyErr_SetString(m, aC, E+F)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
t:
	aD = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	if l1 == d {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < aF {
		goto g
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aG&64 == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if -1 < H {
		goto k
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aI&64 == 0 {
		goto k
	}
	I = 1
	if l1 == d {
		h = I
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= J {
		goto w
	}
	O = 0
x:
	C = O
l:
	if C == 0 {
		goto y
	}
u:
	aR = Fn7715(m, c)
	a = m.M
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
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == Y {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if 0 <= aR {
		goto f
	}
z:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	au = Fn7702(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if au != 1 {
		goto A
	}
	e = av
	goto a
r:
	F = 46696
	goto s
f:
	Fn7717(m, l1, l2, l3)
	a = m.M
	goto z
y:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[82])))
	if ab != aT {
		goto B
	}
	ac = Fn7708(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	g = ac
e:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto C
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a1)
	e = g
	goto a
g:
	aQ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aQ
	goto l
k:
	if H&67108864 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto D
	}
	B = 0
o:
	C = B
	goto l
b:
	O = h
	goto x
v:
	u = l1
E:
	if u == 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if N != d {
		u = N
		goto E
	}
	h = I
	goto b
w:
	s = r + 16
	t = J + -1
G:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	L = base.B2i32(K == d)
	if K == d {
		h = L
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto G
	}
	h = L
	goto b
F:
	aJ = m.G18
	h = base.B2i32(d == aJ)
	goto b
D:
	w = d + 16
	P = v
H:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aK {
		goto I
	}
	Q = P + -1
	if Q != 0 {
		w = w + 4
		P = Q
		goto H
	}
	x = 0
J:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if -1 < aM {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aN&64 == 0 {
		goto c
	}
	n = 1
	if l1 == f {
		i = n
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if R < 1 {
		goto c
	}
	z = y + 16
	S = R
L:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if aO == f {
		i = n
		goto d
	}
	T = S + -1
	if T == 0 {
		goto c
	}
	z = z + 4
	S = T
	goto L
I:
	B = 1
	goto o
d:
	B = i
	goto o
M:
	i = 0
	goto d
c:
	V = x + 1
	if V != v {
		x = V
		goto J
	}
	goto M
K:
	A = l1
N:
	if A == 0 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if U != f {
		A = U
		goto N
	}
	i = n
	goto d
O:
	aP = m.G18
	if f == aP {
		i = n
		goto d
	}
	goto c
P:
	Fn7703(m, l0)
	a = m.M
	goto f
B:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[83])))
	if ab == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn7708(m, aW, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		g = ad
		goto e
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[84])))
	aZ = m.Env.PyObject_GetOptionalAttr(m, c, aY, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto P
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	e = ag
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto R
	}
	ah = 1
S:
	p = Fn7711(m, j, b|4, ah+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		g = p
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		g = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = p
	goto e
R:
	ah = 2
	goto S
C:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a3 = Fn7716(m, a2, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = 0
	ap = Fn7702(m, l0, k, b+28, ao)
	a = m.M
	if k == ao {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ap == 1 {
		e = at
		goto a
	}
	Fn7706(m, ap, at, 0)
	a = m.M
	e = as
	goto a
A:
	Fn7706(m, au, av, 0)
	a = m.M
	e = l
	goto a
}
func Fn7715(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[82])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn7698(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn7698(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[85])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn7711(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn8030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, T, b, U, q, r, w, s, V, W, e, n, X, Y, Z, o int32
	var x, c, aa, ab, ac, y, ad, z, ae, p, af, ag, ah, A, B, ai int32
	var f, t, aj, ak, C, D, E, al, am, F, an, ao, ap, G, aq, H int32
	var ar, as, d, I, J, at, au, K, av, aw, ax, i, L, N, j, k int32
	var O, u, P, g, h, Q, R, S, l int32
	var ay int64
	_, _ = Z, ah
	v = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	U = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == v {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 45699
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104833
	af = m.G12
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, p+104287, b)
	a = m.M
a:
	S = m.G1
	Fn7816(m, S+45665, 179, S+1028)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
d:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		l = g
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		l = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = g
	goto c
b:
	Fn7793(m, j)
	a = m.M
	O = m.G1
	Fn7816(m, O+45665, k, O+1028)
	a = m.M
	u = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == u {
		l = u
		goto c
	}
	g = u
	h = P
	goto d
h:
	ap = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[88])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if H == 0 {
		goto m
	}
	ar = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	d = ar
n:
	I = 182
	if d != 0 {
		goto o
	}
	j = 0
	k = I
	goto b
i:
	t = 181
	if f != 0 {
		goto p
	}
	j = 0
	k = t
	goto b
q:
	ai = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	f = ai
	goto i
r:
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
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[87])))
	if ab == 0 {
		goto h
	}
	ac = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[88])))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if z == 0 {
		goto q
	}
	ae = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	f = ae
	goto i
f:
	if l2 != 1 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	c = o
	goto e
g:
	s = 0
	V = m.G1
	W = Fn8002(m, l3, l1+l2<<2, b+64, s, b+76, l2, q, V+45699, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < s {
		goto r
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 45699
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104833
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, n+104287, b+32)
	a = m.M
	goto a
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto g
p:
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[89])))
	C = m.Env.PySequence_Contains(m, f, ak)
	a = m.M
	if C < 0 {
		j = f
		k = t
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if C == 1 {
		goto h
	}
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[90])))
	F = 0
	an = m.G40
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	Fn7866(m, ao, am, F)
	a = m.M
	j = F
	k = t
	goto b
m:
	as = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	d = as
	goto n
o:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = m.G11
	au = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[89])))
	if J == at {
		goto u
	}
	av = m.G33
	if J != av {
		goto v
	}
u:
	aw = Fn8014(m, d, K)
	a = m.M
	i = aw
w:
	if i == 0 {
		j = d
		k = I
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		g = i
		h = c
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		g = i
		h = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = i
	h = c
	goto d
v:
	ax = m.Env.PyObject_GetItem(m, d, K)
	a = m.M
	i = ax
	goto w
}
func Fn8031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, T, b, U, q, r, w, s, V, W, e, n, X, Y, Z, o int32
	var x, c, aa, ab, ac, y, ad, z, ae, p, af, ag, ah, A, B, ai int32
	var f, t, aj, ak, C, D, E, al, am, F, an, ao, ap, G, aq, H int32
	var ar, as, d, I, J, at, au, K, av, aw, ax, i, L, N, j, k int32
	var O, u, P, g, h, Q, R, S, l int32
	var ay int64
	_, _ = Z, ah
	v = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	U = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == v {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 32126
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104833
	af = m.G12
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, p+104287, b)
	a = m.M
a:
	S = m.G1
	Fn7816(m, S+32092, 184, S+1028)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
d:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		l = g
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		l = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = g
	goto c
b:
	Fn7793(m, j)
	a = m.M
	O = m.G1
	Fn7816(m, O+32092, k, O+1028)
	a = m.M
	u = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == u {
		l = u
		goto c
	}
	g = u
	h = P
	goto d
h:
	ap = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[88])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if H == 0 {
		goto m
	}
	ar = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	d = ar
n:
	I = 187
	if d != 0 {
		goto o
	}
	j = 0
	k = I
	goto b
i:
	t = 186
	if f != 0 {
		goto p
	}
	j = 0
	k = t
	goto b
q:
	ai = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	f = ai
	goto i
r:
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
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[87])))
	if ab == 0 {
		goto h
	}
	ac = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[88])))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if z == 0 {
		goto q
	}
	ae = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	f = ae
	goto i
f:
	if l2 != 1 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	c = o
	goto e
g:
	s = 0
	V = m.G1
	W = Fn8002(m, l3, l1+l2<<2, b+64, s, b+76, l2, q, V+32126, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < s {
		goto r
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 32126
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104833
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, n+104287, b+32)
	a = m.M
	goto a
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto g
p:
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[91])))
	C = m.Env.PySequence_Contains(m, f, ak)
	a = m.M
	if C < 0 {
		j = f
		k = t
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if C == 1 {
		goto h
	}
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[92])))
	F = 0
	an = m.G40
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	Fn7866(m, ao, am, F)
	a = m.M
	j = F
	k = t
	goto b
m:
	as = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	d = as
	goto n
o:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = m.G11
	au = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[91])))
	if J == at {
		goto u
	}
	av = m.G33
	if J != av {
		goto v
	}
u:
	aw = Fn8014(m, d, K)
	a = m.M
	i = aw
w:
	if i == 0 {
		j = d
		k = I
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		g = i
		h = c
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		g = i
		h = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = i
	h = c
	goto d
v:
	ax = m.Env.PyObject_GetItem(m, d, K)
	a = m.M
	i = ax
	goto w
}
func Fn8370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, w, Z, p, q, x, r, y, aa, ab, z, ac, g, A, s int32
	var ad, h, ae, af, ag, i, B, C, j, D, t, u, E, ah, k, F int32
	var e, ai, G, v, aj, H, ak, c, al, I, J, K, am, an, ao, l int32
	var L, N, O, ap, P, Q, R, S, T, d, n, U, V, o, W, X int32
	var f int32
	var aq int64
	_, _, _ = ag, al, ao
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aq = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 80351
	al = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto o
	}
	I = c + 5130
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	if l2 < 1 {
		goto q
	}
	J = 2
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	if l2 < 1 {
		goto s
	}
	K = c + 21920
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, c+104287, b)
	a = m.M
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	O = m.G1
	Fn8105(m, O+76941, 294, O+1715)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
j:
	if -1 < P {
		goto u
	}
	Q = m.G1
	Fn8105(m, Q+76941, 295, Q+1715)
	a = m.M
	d = 0
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		f = d
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		f = d
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = d
	goto b
v:
	ap = m.Env.PyObject_SetAttr(m, v, G, e)
	a = m.M
	P = ap
	goto j
c:
	ai = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[96])))
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aj)+76))
	if H == 0 {
		goto v
	}
	ak = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, v, G, e)
	a = m.M
	P = ak
	goto j
g:
	switch l2 + -1 {
	case 0:
		t = 0
		goto l
	case 1:
		goto w
	default:
		goto n
	}
d:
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
	aa = m.G1
	ab = Fn8316(m, l3, l1+l2<<2, b+56, b+72, l2, p, aa+80351)
	a = m.M
	if ab < 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z != 0 {
		s = z
		goto x
	}
	ac = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[95])))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	s = g
x:
	if l2 != 0 {
		e = s
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad != 0 {
		e = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+104287, b+32)
	a = m.M
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	goto h
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	if t != 0 {
		e = t
		goto c
	}
	ah = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[95])))
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	e = k
	goto c
w:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	t = j
	goto l
o:
	I = c + 5883
	goto p
q:
	J = 1
	goto r
s:
	K = c + 104833
	goto t
u:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		d = R
		goto k
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	d = T
	goto k
}
func Fn8495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[97])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G22
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 46668
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn8511(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G24
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn8499(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[97])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 8338
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 46696
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G24
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G23
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G18
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G18
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G18
	c = base.B2i32(d == av)
	goto a
s:
	ad = 8370
	goto t
}
func Fn8505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, ay, az, E, aA, aB, aC, aD, F, c, G, aE, d, aF, aG int32
	var aH, aI, H, aJ, I, r, J, s, t, K, L, u, N, aK, h, O int32
	var v, w, P, aL, Q, x, f, aM, aN, aO, n, y, R, z, S, aP int32
	var T, A, U, aQ, V, i, B, aR, C, aS, W, X, Y, o, Z, aa int32
	var aT, ab, aU, ac, aV, aW, aX, ad, aY, aZ, a0, j, ae, af, a1, ag int32
	var ah, ai, p, aj, ak, g, al, am, a2, D, q, an, ao, a3, a4, k int32
	var ap, aq, ar, as, at, au, l, av, aw, e int32
	_, _ = a0, a4
	ax = m.G0
	b = ax - 32
	m.G0 = b
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(az)
	if ay == 0 {
		goto q
	}
	E = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[97])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G22
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto r
	}
	F = 46668
s:
	m.Env.PyErr_SetString(m, aD, E+F)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
t:
	aE = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	if l1 == d {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto g
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aH&64 == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < H {
		goto k
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aJ&64 == 0 {
		goto k
	}
	I = 1
	if l1 == d {
		h = I
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= J {
		goto w
	}
	O = 0
x:
	C = O
l:
	if C == 0 {
		goto y
	}
u:
	aS = Fn8511(m, c)
	a = m.M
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
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == Y {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if 0 <= aS {
		goto f
	}
z:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	av = Fn8499(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if av != 1 {
		goto A
	}
	e = aw
	goto a
r:
	F = 46696
	goto s
f:
	Fn8513(m, l1, l2, l3)
	a = m.M
	goto z
y:
	aT = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[97])))
	if ab != aU {
		goto B
	}
	ac = Fn8505(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	g = ac
e:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto C
	}
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a2)
	e = g
	goto a
g:
	aR = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aR
	goto l
k:
	if H&67108864 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto D
	}
	B = 0
o:
	C = B
	goto l
b:
	O = h
	goto x
v:
	u = l1
E:
	if u == 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if N != d {
		u = N
		goto E
	}
	h = I
	goto b
w:
	s = r + 16
	t = J + -1
G:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	L = base.B2i32(K == d)
	if K == d {
		h = L
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto G
	}
	h = L
	goto b
F:
	aK = m.G18
	h = base.B2i32(d == aK)
	goto b
D:
	w = d + 16
	P = v
H:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aL {
		goto I
	}
	Q = P + -1
	if Q != 0 {
		w = w + 4
		P = Q
		goto H
	}
	x = 0
J:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if -1 < aN {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aO&64 == 0 {
		goto c
	}
	n = 1
	if l1 == f {
		i = n
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if R < 1 {
		goto c
	}
	z = y + 16
	S = R
L:
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if aP == f {
		i = n
		goto d
	}
	T = S + -1
	if T == 0 {
		goto c
	}
	z = z + 4
	S = T
	goto L
I:
	B = 1
	goto o
d:
	B = i
	goto o
M:
	i = 0
	goto d
c:
	V = x + 1
	if V != v {
		x = V
		goto J
	}
	goto M
K:
	A = l1
N:
	if A == 0 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if U != f {
		A = U
		goto N
	}
	i = n
	goto d
O:
	aQ = m.G18
	if f == aQ {
		i = n
		goto d
	}
	goto c
P:
	Fn8500(m, l0)
	a = m.M
	goto f
B:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[98])))
	if ab == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn8505(m, aX, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		g = ad
		goto e
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[99])))
	a0 = m.Env.PyObject_GetOptionalAttr(m, c, aZ, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto P
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	e = ag
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto R
	}
	ah = 1
S:
	ai = 0
	p = Fn8476(m, j, b|4, ah+base.B2i32(l3 != ai)|-2147483648, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		g = p
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		g = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = p
	goto e
R:
	ah = 2
	goto S
C:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	a3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a4 = Fn8512(m, a3, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = 0
	aq = Fn8499(m, l0, k, b+28, ap)
	a = m.M
	if k == ap {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aq == 1 {
		e = au
		goto a
	}
	Fn8503(m, aq, au, 0)
	a = m.M
	e = at
	goto a
A:
	Fn8503(m, av, aw, 0)
	a = m.M
	e = l
	goto a
}
func Fn8511(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, z, j, A, B, C, k, D, e, f, l, n, E, F, G int32
	var d, i, H, o, p, q, r, s, t, g, h, u, v, c, w, x int32
	_ = G
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	z = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[97])))
	if j == A {
		goto d
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[98])))
	if j != C {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn8495(m, D, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	w = -1
	if c == w {
		goto f
	}
	x = 0
g:
	return x
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		c = h
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	s = Fn8495(m, l0, b+4)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == 0 {
		c = s
		goto a
	}
	g = t
	h = s
	goto b
e:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[100])))
	G = m.Env.PyObject_GetOptionalAttr(m, l0, F, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = 0
	p = Fn8476(m, d, b+8|4, -2147483648, o)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if p != 0 {
		g = p
		h = o
		goto b
	}
	c = -1
	goto a
f:
	x = w
	goto g
}
func Fn8846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[101])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G22
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 46668
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn8862(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G24
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn8850(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[101])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 8338
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 46696
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G24
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G23
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G18
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G18
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G18
	c = base.B2i32(d == av)
	goto a
s:
	ad = 8370
	goto t
}
func Fn8856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, ax, ay, E, az, aA, aB, aC, F, c, G, aD, d, aE, aF int32
	var aG, aH, H, aI, I, r, J, s, t, K, L, u, N, aJ, h, O int32
	var v, w, P, aK, Q, x, f, aL, aM, aN, n, y, R, z, S, aO int32
	var T, A, U, aP, V, i, B, aQ, C, aR, W, X, Y, o, Z, aa int32
	var aS, ab, aT, ac, aU, aV, aW, ad, aX, aY, aZ, j, ae, af, a0, ag int32
	var ah, p, ai, aj, g, ak, al, a1, D, q, am, an, a2, a3, k, ao int32
	var ap, aq, ar, as, at, l, au, av, e int32
	_, _ = aZ, a3
	aw = m.G0
	b = aw - 32
	m.G0 = b
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ay)
	if ax == 0 {
		goto q
	}
	E = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[101])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = m.G22
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aA == az {
		goto r
	}
	F = 46668
s:
	m.Env.PyErr_SetString(m, aC, E+F)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
t:
	aD = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	if l1 == d {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < aF {
		goto g
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aG&64 == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if -1 < H {
		goto k
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aI&64 == 0 {
		goto k
	}
	I = 1
	if l1 == d {
		h = I
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= J {
		goto w
	}
	O = 0
x:
	C = O
l:
	if C == 0 {
		goto y
	}
u:
	aR = Fn8862(m, c)
	a = m.M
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
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == Y {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if 0 <= aR {
		goto f
	}
z:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	au = Fn8850(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if au != 1 {
		goto A
	}
	e = av
	goto a
r:
	F = 46696
	goto s
f:
	Fn8864(m, l1, l2, l3)
	a = m.M
	goto z
y:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[101])))
	if ab != aT {
		goto B
	}
	ac = Fn8856(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	g = ac
e:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto C
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a1)
	e = g
	goto a
g:
	aQ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aQ
	goto l
k:
	if H&67108864 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto D
	}
	B = 0
o:
	C = B
	goto l
b:
	O = h
	goto x
v:
	u = l1
E:
	if u == 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if N != d {
		u = N
		goto E
	}
	h = I
	goto b
w:
	s = r + 16
	t = J + -1
G:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	L = base.B2i32(K == d)
	if K == d {
		h = L
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto G
	}
	h = L
	goto b
F:
	aJ = m.G18
	h = base.B2i32(d == aJ)
	goto b
D:
	w = d + 16
	P = v
H:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aK {
		goto I
	}
	Q = P + -1
	if Q != 0 {
		w = w + 4
		P = Q
		goto H
	}
	x = 0
J:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if -1 < aM {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aN&64 == 0 {
		goto c
	}
	n = 1
	if l1 == f {
		i = n
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if R < 1 {
		goto c
	}
	z = y + 16
	S = R
L:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if aO == f {
		i = n
		goto d
	}
	T = S + -1
	if T == 0 {
		goto c
	}
	z = z + 4
	S = T
	goto L
I:
	B = 1
	goto o
d:
	B = i
	goto o
M:
	i = 0
	goto d
c:
	V = x + 1
	if V != v {
		x = V
		goto J
	}
	goto M
K:
	A = l1
N:
	if A == 0 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if U != f {
		A = U
		goto N
	}
	i = n
	goto d
O:
	aP = m.G18
	if f == aP {
		i = n
		goto d
	}
	goto c
P:
	Fn8851(m, l0)
	a = m.M
	goto f
B:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[102])))
	if ab == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn8856(m, aW, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		g = ad
		goto e
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[103])))
	aZ = m.Env.PyObject_GetOptionalAttr(m, c, aY, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto P
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	e = ag
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto R
	}
	ah = 1
S:
	p = Fn8834(m, j, b|4, ah+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		g = p
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		g = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = p
	goto e
R:
	ah = 2
	goto S
C:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a3 = Fn8863(m, a2, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = 0
	ap = Fn8850(m, l0, k, b+28, ao)
	a = m.M
	if k == ao {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ap == 1 {
		e = at
		goto a
	}
	Fn8854(m, ap, at, 0)
	a = m.M
	e = as
	goto a
A:
	Fn8854(m, au, av, 0)
	a = m.M
	e = l
	goto a
}
func Fn8862(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[101])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[102])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn8846(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn8846(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[104])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn8834(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn9334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, ah, c, j, ai, aj, r, ak, al, am, d, s, b, t, u, an int32
	var ao, ap, v, aq, ar, as, at, g, au, av, aw, ax, w, x, y, n int32
	var z, A, B, C, D, E, F, G, H, o, ay, az, h, aA, I, J int32
	var aB, aC, i, K, L, N, O, P, Q, R, S, p, T, U, k, V int32
	var W, X, Y, aD, f, Z, aa, ab, ac, l, ad, ae, e, aE, af, aF int32
	var ag int32
	q = 0
	ah = m.G0
	c = ah - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ai {
	case 0:
		goto p
	case 1:
		goto q
	default:
		ag = q
	}
r:
	m.G0 = c + 16
	return ag
g:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = aF
	goto r
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9099(m, l0)
	a = m.M
	goto g
a:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aE == 0 {
		goto c
	}
	Fn9294(m, 0)
	a = m.M
	af = m.G1
	Fn9085(m, af+54610, e, af+1075)
	a = m.M
	goto c
b:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if b == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	l = 187
	if f == 0 {
		e = l
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		e = l
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		e = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = l
	goto a
d:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		goto c
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = Y + 1
	goto c
q:
	if l2 != 0 {
		goto d
	}
	e = 187
	goto a
p:
	aj = m.G5
	if l2 == aj {
		goto s
	}
	r = 186
	if l2 == 0 {
		e = r
		goto a
	}
	ak = m.G1
	al = m.G12
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetString(m, am, ak+57674)
	a = m.M
	e = r
	goto a
s:
	d = *(*int32)(unsafe.Add(a, uint32(j)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
t:
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		f = 0
		goto b
	}
	t = 0
	u = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[105])))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[106])))
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < t {
		f = t
		goto b
	}
	v = 0
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[107])))
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < v {
		f = v
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+12))
	au = m.G9
	if g == au {
		goto i
	}
	av = m.G10
	if g == av {
		goto i
	}
	aw = m.G5
	if g != aw {
		goto u
	}
i:
	ax = m.G9
	y = base.B2i32(g == ax)
v:
	if y == 0 {
		goto w
	}
	n = j + 12
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A < 1073741824 {
		F = z
		G = n
		H = A
		goto j
	}
	o = n
k:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[108])))
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	aA = m.Env.PyDict_SetItem(m, b, az, h)
	a = m.M
	if aA < 0 {
		f = h
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	i = m.Env.PyObject_VectorcallMethod(m, aC, c+4, int32(-2147483646), int32(0))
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
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto n
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	P = 187
	if i == 0 {
		e = P
		goto a
	}
	Q = Fn9292(m, l0, i, c+12)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto o
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if Q == 1 {
		goto x
	}
	if Q != 0 {
		e = P
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
u:
	w = 0
	x = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if x < w {
		f = w
		goto b
	}
	y = x
	goto v
j:
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 1
	o = G
	goto k
w:
	B = m.G1
	C = B + 951624
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[110])))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		o = C
		goto k
	}
	F = D
	G = C
	H = E
	goto j
x:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
}
func Fn10288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, d, l, s, af, ag, ah, t, u, h, v, w, ai, x, aj, ak int32
	var al, b, o, am, y, an, ao, z, ap, aq, ar, as, A, i, B, C int32
	var D, at, p, au, j, E, F, av, aw, ax, G, c, ay, az, q, r int32
	var H, I, J, K, k, L, g, N, O, P, Q, R, S, T, n, U int32
	var V, W, X, Y, Z, e, aa, ab, ac, ad, f int32
	_ = al
	ae = m.G0
	d = ae - 16
	m.G0 = d
	if l2 == 0 {
		goto e
	}
	l = 0
	s = m.Env.PyDict_Size(m, l2)
	a = m.M
	if s < l {
		f = l
		goto a
	}
	if s == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if ag&4 != 0 {
		goto n
	}
	ah = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if ah == 0 {
		f = l
		goto a
	}
n:
	t = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if t == 0 {
		f = l
		goto a
	}
	h = t
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
p:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ai = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ai != 0 {
		goto q
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 68817
	aj = m.G13
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, x+57119, d)
	a = m.M
r:
	Z = m.G1
	Fn10080(m, Z+32644, 931, Z+2360)
	a = m.M
	e = 0
b:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		f = e
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		f = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = e
a:
	m.G0 = d + 16
	return f
e:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u != 0 {
		h = u
		goto o
	}
	f = 0
	goto a
q:
	b = m.Env.PyDict_Copy(m, h)
	a = m.M
	if b == 0 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(w)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	y = *(*int32)(unsafe.Add(a, uint32(am)+64))
	if y == 0 {
		goto s
	}
	an = m.G1
	ao = m.Env.Py_EnterRecursiveCall(m, an+11065)
	a = m.M
	if ao != 0 {
		goto c
	}
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, o, l1, b)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if z != 0 {
		i = z
		goto g
	}
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap != 0 {
		goto c
	}
	aq = m.G1
	ar = m.G19
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+43629)
	a = m.M
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	Y = m.G1
	Fn10080(m, Y+32644, 931, Y+2360)
	a = m.M
	e = 0
	goto b
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	D = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[111])))
	p = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[112])))
	au = *(*int32)(unsafe.Add(a, uint32(p)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, at, p, au)
	a = m.M
	if j == 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		c = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
	c = j
j:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = m.G21
	if ay == az {
		goto u
	}
	k = c
	L = d + 12
	g = 0
	N = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	O = Fn10092(m, k, L, N)
	a = m.M
	if g == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if O != 0 {
		n = O
		goto w
	}
l:
	T = m.G1
	Fn10080(m, T+32644, 932, T+2360)
	a = m.M
	n = 0
w:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		e = n
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		e = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = n
	goto b
s:
	A = m.Env.PyObject_Call(m, o, l1, b)
	a = m.M
	if A == 0 {
		goto c
	}
	i = A
	goto g
t:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto x
	}
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, F, aw)
	a = m.M
	if ax == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	G = Fn10099(m, p)
	a = m.M
	if G == 0 {
		goto l
	}
	c = G
	goto j
u:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
y:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = I + 1
z:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto m
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	k = q
	L = d + 8
	g = r
	N = 2
	goto v
}
func Fn11321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, X, b, Y, q, r, w, Z, aa, d, k, ab, ac, ad, l, x int32
	var e, y, ae, s, af, h, z, n, ag, ah, ai, A, B, C, aj, ak int32
	var al, D, c, am, an, t, u, E, F, G, H, f, i, I, J, K int32
	var o, L, N, O, P, Q, R, S, T, g, p, U, V, W, j int32
	var ao int64
	_, _ = ad, ai
	v = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	Y = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == v {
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 88729
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104833
	ag = m.G12
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+104287, b)
	a = m.M
a:
	W = m.G1
	Fn11275(m, W+88648, 80, W+1668)
	a = m.M
	j = 0
b:
	m.G0 = b + 64
	return j
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		j = g
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		j = g
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		j = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = g
	goto b
d:
	T = m.G1
	Fn11275(m, T+88648, 81, T+1668)
	a = m.M
	g = 0
	goto c
e:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = m.G21
	if am == an {
		goto o
	}
	f = 0
	i = c
	I = b + 60
	J = -2147483648
p:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	o = Fn11273(m, i, I, J)
	a = m.M
	if f == K {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if o == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
	g = e
	goto c
q:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto r
	}
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_GivenExceptionMatches(m, C, ak)
	a = m.M
	if al == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
r:
	D = Fn11284(m, s)
	a = m.M
	if D == 0 {
		goto d
	}
	c = D
	goto e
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
g:
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[114])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[115])))
	af = *(*int32)(unsafe.Add(a, uint32(s)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ae, s, af)
	a = m.M
	if h == 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
	c = h
	goto e
h:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	e = l
	goto g
i:
	Z = m.G1
	aa = Fn11322(m, l3, l1+l2<<2, b+56, b+52, l2, q, Z+88729)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aa < 0 {
		goto s
	}
	if l2 != 0 {
		e = d
		goto g
	}
	if d != 0 {
		e = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 88729
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104833
	ab = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, k+104287, b+32)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto i
o:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
v:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
w:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto l
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	f = u
	i = t
	I = b + 56
	J = 1
	goto p
}
func Fn11528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, V, b, W, r, s, y, t, X, Y, f, k, Z, aa, ab, l int32
	var z, c, ac, A, ad, B, ae, n, af, ag, ah, C, D, ai, d, aj int32
	var E, ak, F, al, am, g, G, H, u, an, ao, v, e, ap, aq, o int32
	var p, I, q, J, K, L, N, O, P, Q, w, R, h, i, S, T int32
	var U, j int32
	var ar int64
	_, _ = ab, ah
	x = 0
	V = m.G0
	b = V - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	W = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	if l3 == x {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104833
	af = m.G12
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, n+104287, b)
	a = m.M
b:
	U = m.G1
	Fn11364(m, U+86002, 135, U+2380)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
i:
	if d == 0 {
		goto a
	}
	aj = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[118])))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if F == 0 {
		goto p
	}
	al = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, E)
	a = m.M
	g = al
q:
	if g == 0 {
		q = d
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[119])))
	v = Fn11362(m, ao, b+60, -2147483647, u)
	a = m.M
	if v == u {
		goto d
	}
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		q = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[120])))
	o = m.Env.PyUnicode_Format(m, aq, e)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto r
	}
	if 1073741823 < p {
		h = o
		i = c
		goto e
	}
	I = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		h = o
		i = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = o
	i = c
e:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		j = h
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = h
	goto c
s:
	ai = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	d = ai
	goto i
t:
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
	ac = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[117])))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if B == 0 {
		goto s
	}
	ae = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	d = ae
	goto i
g:
	if l2 != 1 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	c = l
	goto f
h:
	t = 0
	X = m.G1
	Y = Fn11492(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, X+87816, t)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y < t {
		goto t
	}
	if l2 != 0 {
		c = f
		goto f
	}
	if f != 0 {
		c = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104833
	Z = m.G12
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104287, b+32)
	a = m.M
	goto b
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto h
a:
	Q = m.G1
	Fn11364(m, Q+86002, 136, Q+2380)
	a = m.M
	w = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == w {
		j = w
		goto c
	}
	h = w
	i = R
	goto e
p:
	am = m.Env.PyObject_GetAttr(m, d, E)
	a = m.M
	g = am
	goto q
l:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto a
r:
	if 1073741823 < p {
		goto a
	}
	O = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto a
	}
	P = e
	goto l
d:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N == 0 {
		P = g
		goto l
	}
	goto a
j:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto m
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	if K != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if g == 0 {
		goto a
	}
	goto d
	goto d
}
func Fn11545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, Z, b, aa, ab, ac, s, ad, ae, af, ag, t, n, ah, u, ai int32
	var aj, c, i, v, w, ak, al, d, x, o, y, z, A, B, C, am int32
	var an, g, D, p, E, F, G, ao, H, j, ap, I, e, aq, ar, J int32
	var as, at, k, K, L, au, N, O, f, P, Q, q, R, S, l, T int32
	var U, h, av, V, W, X, aw, ax, Y int32
	r = 0
	Z = m.G0
	b = Z - 16
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ab {
	case 0:
		goto l
	case 1:
		goto m
	default:
		Y = r
	}
n:
	m.G0 = b + 16
	return Y
h:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = ax
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11375(m, l0)
	a = m.M
	goto h
d:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		goto c
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = X + 1
	goto c
a:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if av == 0 {
		goto c
	}
	V = m.G1
	Fn11541(m)
	a = m.M
	Fn11364(m, V+18026, h, V+2380)
	a = m.M
	goto c
m:
	if l2 != 0 {
		goto d
	}
	h = 196
	goto a
l:
	ac = m.G5
	if l2 == ac {
		goto o
	}
	s = 186
	if l2 == 0 {
		h = s
		goto a
	}
	ad = m.G1
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+27013)
	a = m.M
	h = s
	goto a
o:
	ag = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[121])))
	n = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if u == 0 {
		goto p
	}
	ai = m.T0[u].(func(*base.Module, int32, int32) int32)(m, n, t)
	a = m.M
	c = ai
q:
	i = 196
	if c == 0 {
		h = i
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
r:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	d = m.Env.PyObject_VectorcallMethod(m, al, b+4, int32(-2147483647), w)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto e
	}
	o = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		z = o
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto e
	}
	z = y
s:
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if d == 0 {
		h = i
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
t:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	g = m.Env.PyObject_VectorcallMethod(m, an, b+4, int32(-2147483647), C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto f
	}
	p = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		F = p
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto f
	}
	F = E
u:
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if g == 0 {
		h = i
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ao)+108))
	if H == 0 {
		goto v
	}
	j = m.T0[H].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if j != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = -1
b:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if f == 1 {
		goto x
	}
	if f != 0 {
		h = i
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
p:
	aj = m.Env.PyObject_GetAttr(m, n, t)
	a = m.M
	c = aj
	goto q
j:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+112))
	J = m.T0[ar].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	if J != 0 {
		goto y
	}
	as = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	at = Fn11386(m, as, b+12)
	a = m.M
	if at != 0 {
		goto z
	}
	k = 0
A:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= K {
		f = k
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = k
	goto b
v:
	I = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if I != 0 {
		e = I
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = -1
	goto b
w:
	ap = m.Env.PyIter_Check(m, j)
	a = m.M
	if ap != 0 {
		e = j
		goto j
	}
	Fn11546(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = -1
	goto b
y:
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(au)+40))
	if N == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	f = 1
	goto b
z:
	k = -1
	goto A
x:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn11565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, V, b, W, r, s, y, t, X, Y, f, k, Z, aa, ab, l int32
	var z, c, ac, A, ad, B, ae, n, af, ag, ah, C, D, ai, d, aj int32
	var E, ak, F, al, am, g, G, H, u, an, ao, v, e, ap, aq, o int32
	var p, I, q, J, K, L, N, O, P, Q, w, R, h, i, S, T int32
	var U, j int32
	var ar int64
	_, _ = ab, ah
	x = 0
	V = m.G0
	b = V - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	W = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	if l3 == x {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104833
	af = m.G12
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, n+104287, b)
	a = m.M
b:
	U = m.G1
	Fn11364(m, U+85967, 331, U+2380)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
i:
	if d == 0 {
		goto a
	}
	aj = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[118])))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if F == 0 {
		goto p
	}
	al = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, E)
	a = m.M
	g = al
q:
	if g == 0 {
		q = d
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[119])))
	v = Fn11362(m, ao, b+60, -2147483647, u)
	a = m.M
	if v == u {
		goto d
	}
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		q = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[120])))
	o = m.Env.PyUnicode_Format(m, aq, e)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto r
	}
	if 1073741823 < p {
		h = o
		i = c
		goto e
	}
	I = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		h = o
		i = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = o
	i = c
e:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		j = h
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = h
	goto c
s:
	ai = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	d = ai
	goto i
t:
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
	ac = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[117])))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if B == 0 {
		goto s
	}
	ae = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	d = ae
	goto i
g:
	if l2 != 1 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	c = l
	goto f
h:
	t = 0
	X = m.G1
	Y = Fn11492(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, X+87816, t)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y < t {
		goto t
	}
	if l2 != 0 {
		c = f
		goto f
	}
	if f != 0 {
		c = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104833
	Z = m.G12
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+104287, b+32)
	a = m.M
	goto b
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto h
a:
	Q = m.G1
	Fn11364(m, Q+85967, 332, Q+2380)
	a = m.M
	w = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == w {
		j = w
		goto c
	}
	h = w
	i = R
	goto e
p:
	am = m.Env.PyObject_GetAttr(m, d, E)
	a = m.M
	g = am
	goto q
l:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto a
r:
	if 1073741823 < p {
		goto a
	}
	O = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto a
	}
	P = e
	goto l
d:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N == 0 {
		P = g
		goto l
	}
	goto a
j:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto m
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	if K != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if g == 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, l, ae, n, j, f, y, af, ag, ah, z, ai, aj, A, B, C int32
	var o, ak, D, r, b, p, c, al, am, E, an, s, F, t, G, H int32
	var u, v, I, J, ao, ap, aq, K, L, N, O, P, h, Q, q, R int32
	var S, ar, as, at, T, au, k, av, i, aw, w, ax, ay, az, aA, d int32
	var aB, aC, aD, aE, aF, x, U, V, W, aG, X, aH, Y, aI, Z, aJ int32
	var aK, e, aa, aL, ab, g, ac int32
	_ = ah
	ad = m.G0
	l = ad - 16
	m.G0 = l
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ae != 0 {
		ac = 0
		goto n
	}
	n = 0
	if l2 == n {
		e = n
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if f != 0 {
		goto o
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 97487
	af = m.G38
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, y+7505, l)
	a = m.M
	e = 0
a:
	Fn12251(m, e)
	a = m.M
	aa = 0
	Fn12251(m, aa)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aL == aa {
		g = n
		goto b
	}
	ab = m.G1
	Fn12366(m)
	a = m.M
	Fn12266(m, ab+26603, 88, ab+2566)
	a = m.M
	g = n
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn12277(m, l0)
	a = m.M
	ac = g
n:
	m.G0 = l + 16
	return ac
o:
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = m.G32
	if z == ai {
		goto p
	}
	aj = m.G31
	if z != aj {
		goto q
	}
p:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A <= 1073741823 {
		goto r
	}
	r = 0
	b = f
	p = 0
g:
	c = r
c:
	if p != 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = m.G32
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if al != am {
		goto t
	}
	if E <= c {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(an+c<<2)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if F < 1073741824 {
		H = F
		u = s
		goto h
	}
	v = s
i:
	h = c + 1
	Q = v
u:
	q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Q
	if q == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	at = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[124])))
	T = m.Env.PySequence_Contains(m, as, at)
	a = m.M
	if 0 <= T {
		goto v
	}
	e = b
	goto a
q:
	C = 0
	o = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if o == C {
		e = C
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ak)+112))
	if D == 0 {
		e = o
		goto a
	}
	r = -1
	b = o
	p = D
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
	B = 0
	r = B
	b = f
	p = B
	goto g
w:
	aG = m.G9
	X = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < X {
		goto x
	}
	aH = m.G9
	*(*int32)(unsafe.Add(a, uint32(aH))) = X + 1
x:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = m.G9
	if 1073741823 < Y {
		g = aI
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aJ = m.G9
	if Z != 0 {
		g = aJ
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aK = m.G9
	g = aK
	goto b
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		g = N
		goto b
	}
	P = m.G10
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	g = P
	goto b
s:
	I = m.T0[p].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if I != 0 {
		h = c
		Q = I
		goto u
	}
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto d
	}
	ao = m.G23
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = Fn12288(m, J, ap)
	a = m.M
	if aq != 0 {
		goto y
	}
	e = b
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
	v = u
	goto i
t:
	if E <= c {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+16+c<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		v = t
		goto i
	}
	H = G
	u = t
	goto h
y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
v:
	if T != 1 {
		c = h
		goto c
	}
	au = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[124])))
	av = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != av {
		goto z
	}
	aw = m.G5
	if i == aw {
		c = h
		goto c
	}
f:
	d = m.Env.PyObject_RichCompare(m, i, k, int32(3))
	a = m.M
	if d != 0 {
		goto A
	}
	e = b
	goto a
k:
	if W == 0 {
		c = h
		goto c
	}
	goto w
z:
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ax = m.G29
	if w == ax {
		goto f
	}
	ay = m.G28
	if w != ay {
		goto B
	}
	if i == k {
		c = h
		goto c
	}
	goto f
B:
	az = m.G27
	if w != az {
		goto f
	}
	if i == k {
		c = h
		goto c
	}
	aA = m.Env.PyUnicode_Equal(m, i, k)
	a = m.M
	W = base.B2i32(aA == 0)
	goto k
A:
	aB = m.G9
	if d == aB {
		goto l
	}
	aC = m.G10
	if d == aC {
		goto l
	}
	aD = m.G5
	if d != aD {
		goto C
	}
l:
	aE = m.G9
	x = base.B2i32(d == aE)
D:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if 0 <= x {
		W = x
		goto k
	}
	e = b
	goto a
C:
	aF = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	x = aF
	goto D
}
func Fn12703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ag, b, ah, p, q, z, ai, aj, d, r, A, s, B, e, ak int32
	var C, D, al, am, an, E, F, t, G, u, l, h, H, I, ao, v int32
	var ap, i, J, K, aq, ar, as, L, c, at, au, w, x, N, O, P int32
	var Q, f, j, R, S, n, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var g, o, ad, ae, af, k int32
	var av int64
	_ = an
	y = 0
	ag = m.G0
	b = ag - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	ah = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	if l3 == y {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p <= -1 {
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
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 45820
	ak = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	if -1 < l2 {
		goto q
	}
	C = e + 5883
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	if -1 < l2 {
		goto s
	}
	D = e + 21920
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	al = m.G12
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, e+104287, b)
	a = m.M
a:
	af = m.G1
	Fn12602(m, af+45803, 35, af+2276)
	a = m.M
	k = 0
b:
	m.G0 = b + 32
	return k
i:
	I = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[126])))
	v = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[127])))
	ap = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ao, v, ap)
	a = m.M
	if i == 0 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		c = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
	c = i
j:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G21
	if at == au {
		goto v
	}
	f = 0
	j = c
	R = b + 28
	S = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	n = Fn12610(m, j, R, S)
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
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if n == 0 {
		goto e
	}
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
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		g = Z
		goto m
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	g = ab
m:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o == 0 {
		k = g
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		k = g
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		k = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	k = g
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	H = h
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(l))) = u + 1
	h = l
	goto c
x:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= G {
		h = t
		goto c
	}
	u = G
	l = t
	goto f
y:
	if d == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
g:
	switch l2 {
	case 0:
		goto z
	case 1:
		goto x
	default:
		goto p
	}
h:
	ai = m.G1
	aj = Fn12693(m, l3, l1+l2<<2, b+24, b+20, l2, p, ai+45820)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aj < 0 {
		goto y
	}
	if d != 0 {
		H = d
		goto i
	}
	r = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if A < 1073741824 {
		u = A
		l = r
		goto f
	}
	h = r
	goto c
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	goto h
z:
	s = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if B < 1073741824 {
		u = B
		l = s
		goto f
	}
	h = s
	goto c
q:
	C = e + 5130
	goto r
s:
	D = e + 104833
	goto t
e:
	ac = m.G1
	Fn12602(m, ac+45803, 40, ac+2276)
	a = m.M
	g = 0
	goto m
u:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto B
	}
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_GivenExceptionMatches(m, K, ar)
	a = m.M
	if as == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	L = Fn12609(m, v)
	a = m.M
	if L == 0 {
		goto e
	}
	c = L
	goto j
v:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
C:
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
D:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	f = x
	j = w
	R = b + 24
	S = 2
	goto w
}
