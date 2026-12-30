//go:build !arm64 && !amd64

package p121

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p120"
	"unsafe"
)

func Fn372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, X, b, Y, o, p, t, q, Z, aa, f, j, ab, ac, ad, k int32
	var u, d, ae, e, v, af, w, ag, x, ah, l, ai, aj, ak, y, z int32
	var al, c, am, A, r, an, B, ao, ap, h, C, D, aq, ar, g, E int32
	var F, G, H, I, as, J, K, at, au, av, aw, L, N, O, P, Q int32
	var R, S, T, i, U, V, W, n int32
	var ax int64
	_, _, _ = ad, ak, aw
	s = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	Y = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	if l3 == s {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 82333
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 104795
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+104387, b+16)
	a = m.M
b:
	W = m.G1
	Fn225(m, W+81411, 77, W+2828)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
g:
	if c == 0 {
		goto h
	}
	am = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[3])))
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(r)+4))
	B = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if B == 0 {
		goto q
	}
	ao = m.T0[B].(func(*base.Module, int32, int32) int32)(m, r, A)
	a = m.M
	h = ao
r:
	if h == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	g = m.Env.PyObject_VectorcallMethod(m, ar, b+72, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if g == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	as = m.G25
	if I != as {
		goto s
	}
	i = g
l:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		n = i
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		n = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = i
	goto d
t:
	al = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	c = al
	goto g
u:
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
c:
	ae = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[1])))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
v:
	af = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2])))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	if x == 0 {
		goto t
	}
	ah = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	c = ah
	goto g
e:
	if l2 != 1 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		d = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
	d = k
	goto c
f:
	q = 0
	Z = m.G1
	aa = Fn351(m, l3, l1+l2<<2, b+72, q, b+68, l2, o, Z+82333, q)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa < q {
		goto u
	}
	if l2 != 0 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j + 82333
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j + 104795
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, j+104387, b+48)
	a = m.M
	goto b
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < t {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = t + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	goto f
a:
	T = m.G1
	Fn225(m, T+81411, 78, T+2828)
	a = m.M
	i = 0
	goto l
m:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto a
h:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if c == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto a
	}
	S = c
	goto m
q:
	ap = m.Env.PyObject_GetAttr(m, r, A)
	a = m.M
	h = ap
	goto r
s:
	J = m.G5
	if g == J {
		i = J
		goto l
	}
	K = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 21491
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	au = m.G13
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, K+21069, b)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N == 0 {
		S = g
		goto m
	}
	goto a
	goto a
}
func Fn383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 79946
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104795
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+104387, b)
	a = m.M
a:
	aa = m.G1
	Fn225(m, aa+79929, 193, aa+2828)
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
	Fn225(m, X+79929, 196, X+2828)
	a = m.M
	i = 0
	goto i
d:
	aq = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[7])))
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
	ai = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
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
	ae = Fn351(m, l3, l1+l2<<2, b+56, s, b+52, l2, q, ad+79946, s)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 79946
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
func Fn462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, w, ac, p, q, x, r, ad, ae, y, af, z, ag, A, s int32
	var ah, i, ai, aj, ak, j, B, C, t, D, al, E, am, F, f, c int32
	var u, G, v, an, e, H, ao, ap, d, I, J, K, L, aq, N, ar int32
	var O, as, k, at, au, av, l, P, Q, R, aw, h, n, S, T, U int32
	var V, W, g, X, Y, Z, aa, o int32
	var ax int64
	_, _ = ak, av
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ax = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	if l3 == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 14687
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, k+104387, b)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	R = m.G1
	Fn225(m, R+14673, 734, R+2828)
	a = m.M
	o = 0
f:
	m.G0 = b + 80
	return o
c:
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
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		o = g
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		o = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = g
	goto f
a:
	W = m.G1
	Fn225(m, W+14673, 736, W+2828)
	a = m.M
	g = 0
	goto c
k:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto a
q:
	if 1073741823 < v {
		goto a
	}
	U = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto a
	}
	V = c
	goto k
l:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto r
	}
	if 1073741823 < n {
		g = h
		goto c
	}
	S = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		g = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = h
	goto c
s:
	aw = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	h = aw
	goto l
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		v = u
		goto t
	}
	G = u + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	v = G
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	an = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[10])))
	if e == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
u:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[11])))
	d = m.Env.PyObject_VectorcallMethod(m, ap, b+56, int32(-2147483647), e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto m
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if d == 0 {
		goto a
	}
	aq = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[12])))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if O == 0 {
		goto s
	}
	as = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	h = as
	goto l
h:
	if l2 != 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	al = m.G12
	E = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < E {
		goto w
	}
	am = m.G12
	*(*int32)(unsafe.Add(a, uint32(am))) = E + 1
w:
	F = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	f = F
	goto g
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	r = 0
	ad = m.G1
	ae = Fn351(m, l3, l1+l2<<2, b+56, r, b+72, l2, p, ad+14687, r)
	a = m.M
	if ae < r {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y != 0 {
		s = y
		goto x
	}
	af = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < z {
		goto y
	}
	ag = m.G12
	*(*int32)(unsafe.Add(a, uint32(ag))) = z + 1
y:
	A = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	s = A
x:
	if l2 != 0 {
		f = s
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah != 0 {
		f = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 14687
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104795
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, i+104387, b+32)
	a = m.M
	goto d
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	goto i
r:
	if 1073741823 < n {
		goto a
	}
	T = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T == 0 {
		V = d
		goto k
	}
	goto a
	goto a
}
func Fn463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, w, ac, p, q, x, r, ad, ae, y, af, z, ag, A, s int32
	var ah, i, ai, aj, ak, j, B, C, t, D, al, E, am, F, f, c int32
	var u, G, v, an, e, H, ao, ap, d, I, J, K, L, aq, N, ar int32
	var O, as, k, at, au, av, l, P, Q, R, aw, h, n, S, T, U int32
	var V, W, g, X, Y, Z, aa, o int32
	var ax int64
	_, _ = ak, av
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ax = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	if l3 == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 14717
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, k+104387, b)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	R = m.G1
	Fn225(m, R+14703, 738, R+2828)
	a = m.M
	o = 0
f:
	m.G0 = b + 80
	return o
c:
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
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		o = g
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		o = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = g
	goto f
a:
	W = m.G1
	Fn225(m, W+14703, 740, W+2828)
	a = m.M
	g = 0
	goto c
k:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto a
q:
	if 1073741823 < v {
		goto a
	}
	U = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto a
	}
	V = c
	goto k
l:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto r
	}
	if 1073741823 < n {
		g = h
		goto c
	}
	S = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		g = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = h
	goto c
s:
	aw = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	h = aw
	goto l
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		v = u
		goto t
	}
	G = u + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	v = G
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	an = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[10])))
	if e == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
u:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[11])))
	d = m.Env.PyObject_VectorcallMethod(m, ap, b+56, int32(-2147483647), e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto m
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if d == 0 {
		goto a
	}
	aq = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[13])))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if O == 0 {
		goto s
	}
	as = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	h = as
	goto l
h:
	if l2 != 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	al = m.G12
	E = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < E {
		goto w
	}
	am = m.G12
	*(*int32)(unsafe.Add(a, uint32(am))) = E + 1
w:
	F = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	f = F
	goto g
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	r = 0
	ad = m.G1
	ae = Fn351(m, l3, l1+l2<<2, b+56, r, b+72, l2, p, ad+14717, r)
	a = m.M
	if ae < r {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y != 0 {
		s = y
		goto x
	}
	af = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < z {
		goto y
	}
	ag = m.G12
	*(*int32)(unsafe.Add(a, uint32(ag))) = z + 1
y:
	A = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	s = A
x:
	if l2 != 0 {
		f = s
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah != 0 {
		f = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 14717
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104795
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, i+104387, b+32)
	a = m.M
	goto d
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	goto i
r:
	if 1073741823 < n {
		goto a
	}
	T = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T == 0 {
		V = d
		goto k
	}
	goto a
	goto a
}
func Fn464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, w, ac, p, q, x, r, ad, ae, y, af, z, ag, A, s int32
	var ah, i, ai, aj, ak, j, B, C, t, D, al, E, am, F, f, c int32
	var u, G, v, an, e, H, ao, ap, d, I, J, K, L, aq, N, ar int32
	var O, as, k, at, au, av, l, P, Q, R, aw, h, n, S, T, U int32
	var V, W, g, X, Y, Z, aa, o int32
	var ax int64
	_, _ = ak, av
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ax = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	if l3 == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 16827
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, k+104387, b)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	R = m.G1
	Fn225(m, R+16813, 743, R+2828)
	a = m.M
	o = 0
f:
	m.G0 = b + 80
	return o
c:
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
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		o = g
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		o = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = g
	goto f
a:
	W = m.G1
	Fn225(m, W+16813, 745, W+2828)
	a = m.M
	g = 0
	goto c
k:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto a
q:
	if 1073741823 < v {
		goto a
	}
	U = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto a
	}
	V = c
	goto k
l:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto r
	}
	if 1073741823 < n {
		g = h
		goto c
	}
	S = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		g = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = h
	goto c
s:
	aw = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	h = aw
	goto l
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		v = u
		goto t
	}
	G = u + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	v = G
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	an = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[10])))
	if e == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
u:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[11])))
	d = m.Env.PyObject_VectorcallMethod(m, ap, b+56, int32(-2147483647), e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto m
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if d == 0 {
		goto a
	}
	aq = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[14])))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if O == 0 {
		goto s
	}
	as = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	h = as
	goto l
h:
	if l2 != 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	al = m.G12
	E = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < E {
		goto w
	}
	am = m.G12
	*(*int32)(unsafe.Add(a, uint32(am))) = E + 1
w:
	F = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	f = F
	goto g
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	r = 0
	ad = m.G1
	ae = Fn351(m, l3, l1+l2<<2, b+56, r, b+72, l2, p, ad+16827, r)
	a = m.M
	if ae < r {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y != 0 {
		s = y
		goto x
	}
	af = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < z {
		goto y
	}
	ag = m.G12
	*(*int32)(unsafe.Add(a, uint32(ag))) = z + 1
y:
	A = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	s = A
x:
	if l2 != 0 {
		f = s
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah != 0 {
		f = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 16827
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104795
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, i+104387, b+32)
	a = m.M
	goto d
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	goto i
r:
	if 1073741823 < n {
		goto a
	}
	T = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T == 0 {
		V = d
		goto k
	}
	goto a
	goto a
}
func Fn806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ae, b, af, s, t, y, u, ag, ah, e, n, ai, aj, ak, o int32
	var z, c, A, B, al, am, d, C, D, E, p, F, an, G, H, f int32
	var ao, q, ap, aq, ar, I, J, as, K, L, N, O, P, g, Q, at int32
	var j, au, av, aw, ax, ay, r, R, S, T, U, k, V, W, X, Y int32
	var Z, aa, v, ab, h, i, ac, ad, l int32
	var az, w int64
	_, _, _ = ak, ao, ar
	x = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	af = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == x {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 32474
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 104795
	ap = m.G13
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+104387, b)
	a = m.M
a:
	P = m.G1
	Fn702(m, P+32447, 72, P+1578)
	a = m.M
	l = 0
b:
	m.G0 = b + 64
	return l
c:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		l = i
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		l = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = i
	goto b
d:
	aa = m.G1
	Fn702(m, aa+32447, 74, aa+1578)
	a = m.M
	v = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab == v {
		l = v
		goto b
	}
	h = ab
	i = v
	goto c
e:
	V = m.G1
	Fn702(m, V+27079, 74, V+1578)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
p:
	at = m.G2
	j = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	r = Fn808(m, au, at+290, av, g, aw, ax, ay)
	a = m.M
	if r == 0 {
		k = g
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		h = c
		i = r
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		h = c
		i = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = c
	i = r
	goto c
l:
	as = *(*int32)(unsafe.Add(a, uint32(p)+152))
	K = m.T0[as].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if K != 0 {
		g = K
		goto j
	}
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		k = L
		goto e
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	k = O
	goto e
q:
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
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
r:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, am, b+56, int32(-2147483647), B)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto m
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d == 0 {
		goto d
	}
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[17])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[18])))
	if F < 1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if an != 28 {
		goto l
	}
	G = m.G1
	H = F + -1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[18]))) = H
	f = *(*int32)(unsafe.Add(a, uint32(G+787972+H<<2)+1504))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	w = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(f))) = w
	ao = m.Env.PyObject_Init(m, f, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	g = f
	goto j
g:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto f
h:
	u = 0
	ag = m.G1
	ah = Fn785(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, ag+32474, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah < u {
		goto q
	}
	if l2 != 0 {
		c = e
		goto f
	}
	if e != 0 {
		c = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 32474
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104795
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+104387, b+32)
	a = m.M
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
}
func Fn862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, ad, b, z, q, r, A, s, B, t, C, u, ae, af, D, ag int32
	var E, ah, F, e, ai, v, aj, f, G, w, x, H, g, I, ak, J int32
	var al, K, c, am, L, N, an, ao, ap, h, aq, d, i, ar, as, y int32
	var O, P, Q, j, R, S, T, U, V, k, at, au, av, l, W, X int32
	var n, Y, Z, o, aa, ab, ac int32
	var aw, ax int64
	_, _, _ = am, ap, av
	p = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	z = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	if l3 == p {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 35683
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 21106
	am = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto r
	}
	L = c + 4536
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if l2 < 2 {
		goto t
	}
	N = 3
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, c+104387, b)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	ac = m.G1
	Fn702(m, ac+35631, 408, ac+1578)
	a = m.M
f:
	m.G0 = b + 96
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 35683
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21106
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, k+104387, b+32)
	a = m.M
	goto c
n:
	ar = m.G9
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	y = 0
	Fn735(m, as, y, y)
	a = m.M
	O = m.G1
	Fn702(m, O+35631, 414, O+1578)
	a = m.M
	if d == y {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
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
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
b:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = aq
	i = h
	goto n
i:
	switch l2 + -2 {
	case 0:
		w = p
		goto o
	case 1:
		goto v
	default:
		goto q
	}
j:
	u = 0
	ae = m.G1
	af = Fn785(m, l3, l1+l2<<2, b+64, u, b+80, l2, q, ae+35683, u)
	a = m.M
	if af < u {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D != 0 {
		e = D
		goto w
	}
	ag = m.G11
	E = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < E {
		goto x
	}
	ah = m.G11
	*(*int32)(unsafe.Add(a, uint32(ah))) = E + 1
x:
	F = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	e = F
w:
	if 1 < uint32(l2) {
		h = e
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ai == 0 {
		V = l2
		goto m
	}
	v = l2 + 1
	if v == 2 {
		h = e
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b+80+v<<2)))
	if aj == 0 {
		V = v
		goto m
	}
	h = e
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	goto j
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	if w != 0 {
		d = g
		i = w
		goto n
	}
	ak = m.G11
	J = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < J {
		goto D
	}
	al = m.G11
	*(*int32)(unsafe.Add(a, uint32(al))) = J + 1
D:
	K = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	h = K
	goto b
v:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	w = f
	goto o
r:
	L = c + 5039
	goto s
t:
	N = 2
	goto u
}
func Fn889(m *base.Module, l0 int32) int32 {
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
	e = Fn895(m, k, i+12, -2147483647)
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
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+52156)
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
func Fn997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, e, am, t, an, u, v, w, ao, x, y int32
	var ap, aq, z, ar, A, B, as, at, C, au, D, E, av, aw, F, G int32
	var ax, H, ay, I, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, b int32
	var aM, aN, K, f, aO, L, g, aP float64
	_, _ = ak, aJ
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G23
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G23
	if d != P {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, aN))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	al = m.G24
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G24
	if e != am {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = an * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G24
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G23
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aO))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G34
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G34
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G34
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto t
	}
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ac)
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+104640, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aK = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aK
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	ax = m.G34
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G34
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G34
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G34
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto v
	}
	aB = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+104640, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G23
	if e != at {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = au * (1 - C&3)
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto y
	}
	b = l1
	goto a
h:
	ar = m.G24
	A = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	as = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = as
	goto a
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto z
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ao * (1 - w&3)
	if x != 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto B
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
A:
	ap = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ap
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aP))
	a = m.M
	b = aw
	goto a
x:
	g = base.F64_convert_i32_s(D)
	goto g
w:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
u:
	aL = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aL
	goto a
}
func Fn1082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 19866
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+104387, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn886(m, aa+19850, 1031, aa+2447)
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
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 19866
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+104387, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn1083(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn978(m, l3, D, b+64, b+80, l2, j, ah+19866)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn978(m, l3, D, b+64, b+80, l2, j, ac+19866)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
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
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn1085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 14746
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+104387, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn886(m, aa+14730, 1078, aa+2447)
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
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 14746
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+104387, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn1086(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn978(m, l3, D, b+64, b+80, l2, j, ah+14746)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn978(m, l3, D, b+64, b+80, l2, j, ac+14746)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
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
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn1147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, X, b, Y, p, q, s, Z, aa, f, i, ab, ac, ad, j, t int32
	var c, u, v, ae, af, e, w, x, y, k, ag, ah, ai, z, A, aj int32
	var ak, B, C, d, al, am, D, l, E, an, ao, ap, F, n, G, H int32
	var aq, I, J, K, L, N, O, P, Q, R, h, S, T, g, U, V int32
	var W, o int32
	var ar int64
	_, _ = ad, ai
	r = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	Y = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	if l3 == r {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 52024
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104795
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+104387, b)
	a = m.M
a:
	W = m.G1
	Fn886(m, W+52006, 1568, W+2447)
	a = m.M
	o = 0
e:
	m.G0 = b + 64
	return o
b:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		o = g
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = g
	goto e
r:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = m.G32
	if aj != ak {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		d = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	d = e
h:
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = m.G37
	if al != am {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D <= l {
		goto i
	}
	if l <= D>>1 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l + 1
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(an+l<<2))) = d
c:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		h = P
		goto k
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	h = R
k:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		g = h
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		g = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = h
	goto b
v:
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
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
w:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, af, b+56, int32(-2147483647), v)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto l
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if e != 0 {
		goto r
	}
	y = m.G1
	Fn886(m, y+52006, 1569, y+2447)
	a = m.M
	g = 0
	goto b
f:
	if l2 != 1 {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		c = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	c = j
	goto d
g:
	Z = m.G1
	aa = Fn978(m, l3, l1+l2<<2, b+56, b+52, l2, p, Z+52024)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aa < 0 {
		goto v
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 52024
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104795
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, i+104387, b+32)
	a = m.M
	goto a
p:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < s {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto g
m:
	h = 0
	goto k
y:
	L = m.G1
	Fn886(m, L+52006, 1570, L+2447)
	a = m.M
	goto m
s:
	C = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if C == 0 {
		goto y
	}
	d = C
	goto h
n:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto o
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	K = m.G1
	Fn886(m, K+52006, 1570, K+2447)
	a = m.M
	goto m
i:
	aq = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aq {
		goto c
	}
	goto n
t:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	F = 0
	n = m.Env.PyObject_VectorcallMethod(m, ap, b+56, int32(-2147483646), F)
	a = m.M
	if n == F {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
}
func Fn1155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, X, b, Y, p, q, s, Z, aa, f, i, ab, ac, ad, j, t int32
	var c, u, v, ae, af, e, w, x, y, k, ag, ah, ai, z, A, aj int32
	var ak, B, C, d, al, am, D, l, E, an, ao, ap, F, n, G, H int32
	var aq, I, J, K, L, N, O, P, Q, R, h, S, T, g, U, V int32
	var W, o int32
	var ar int64
	_, _ = ad, ai
	r = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	Y = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	if l3 == r {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 7377
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104795
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+104387, b)
	a = m.M
a:
	W = m.G1
	Fn886(m, W+7359, 1601, W+2447)
	a = m.M
	o = 0
e:
	m.G0 = b + 64
	return o
b:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		o = g
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = g
	goto e
r:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = m.G48
	if aj != ak {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		d = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	d = e
h:
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = m.G37
	if al != am {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D <= l {
		goto i
	}
	if l <= D>>1 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l + 1
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(an+l<<2))) = d
c:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		h = P
		goto k
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	h = R
k:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		g = h
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		g = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = h
	goto b
v:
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
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
w:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, af, b+56, int32(-2147483647), v)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto l
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if e != 0 {
		goto r
	}
	y = m.G1
	Fn886(m, y+7359, 1602, y+2447)
	a = m.M
	g = 0
	goto b
f:
	if l2 != 1 {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		c = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	c = j
	goto d
g:
	Z = m.G1
	aa = Fn978(m, l3, l1+l2<<2, b+56, b+52, l2, p, Z+7377)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aa < 0 {
		goto v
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 7377
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104795
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, i+104387, b+32)
	a = m.M
	goto a
p:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < s {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto g
m:
	h = 0
	goto k
y:
	L = m.G1
	Fn886(m, L+7359, 1603, L+2447)
	a = m.M
	goto m
s:
	C = m.Env.PyFrozenSet_New(m, e)
	a = m.M
	if C == 0 {
		goto y
	}
	d = C
	goto h
n:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto o
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	K = m.G1
	Fn886(m, K+7359, 1603, K+2447)
	a = m.M
	goto m
i:
	aq = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aq {
		goto c
	}
	goto n
t:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	F = 0
	n = m.Env.PyObject_VectorcallMethod(m, ap, b+56, int32(-2147483646), F)
	a = m.M
	if n == F {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
}
func Fn1186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ab, b, ac, s, t, x, ad, ae, g, o, af, ag, ah, p, y int32
	var k, ai, z, aj, A, ak, q, al, am, an, B, C, ao, c, ap, aq int32
	var D, ar, E, as, at, au, av, d, aw, ax, F, ay, G, az, aA, aB int32
	var aC, e, l, u, v, aD, H, I, J, K, L, N, O, P, h, i int32
	var j, Q, R, S, T, U, V, W, X, f, r, Y, Z, aa, n int32
	var aE int64
	_, _ = ah, an
	w = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	ac = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	if l3 == w {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 39724
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 104795
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, q+104387, b)
	a = m.M
a:
	aa = m.G1
	Fn886(m, aa+39706, 1828, aa+2447)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
i:
	if c == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = m.G37
	if ap != aq {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D <= ar>>1 {
		goto s
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = *(*int32)(unsafe.Add(a, uint32(as+E<<2)))
	d = at
j:
	if d != 0 {
		goto t
	}
	u = 0
	v = 1830
k:
	L = u
	N = 0
	O = v
u:
	P = m.G1
	Fn886(m, P+39706, O, P+2447)
	a = m.M
	h = L
	i = N
	j = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if h == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	if i == 0 {
		f = j
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		f = j
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		f = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = j
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		n = f
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		n = f
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		n = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	n = f
	goto b
v:
	ao = m.Env.PyObject_GetAttr(m, k, z)
	a = m.M
	c = ao
	goto i
w:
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
f:
	ai = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[32])))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	A = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if A == 0 {
		goto v
	}
	ak = m.T0[A].(func(*base.Module, int32, int32) int32)(m, k, z)
	a = m.M
	c = ak
	goto i
g:
	if l2 != 1 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	k = p
	goto f
h:
	ad = m.G1
	ae = Fn978(m, l3, l1+l2<<2, b+64, b+76, l2, s, ad+39724)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae < 0 {
		goto w
	}
	if l2 != 0 {
		k = g
		goto f
	}
	if g != 0 {
		k = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 39724
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 104795
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+104387, b+32)
	a = m.M
	goto a
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto h
q:
	K = m.G1
	Fn886(m, K+39706, 1829, K+2447)
	a = m.M
	f = 0
	goto c
r:
	av = Fn1099(m, c)
	a = m.M
	d = av
	goto j
s:
	au = Fn1098(m, c)
	a = m.M
	d = au
	goto j
z:
	aD = m.Env.PyObject_SetItem(m, l, e, d)
	a = m.M
	if 0 <= aD {
		goto A
	}
	L = e
	N = l
	O = 1833
	goto u
t:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = m.G37
	if aw != ax {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F <= ay>>1 {
		goto C
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(az+G<<2)))
	e = aA
n:
	if e != 0 {
		goto D
	}
	u = 0
	v = 1831
	goto k
B:
	aC = Fn1099(m, c)
	a = m.M
	e = aC
	goto n
C:
	aB = Fn1098(m, c)
	a = m.M
	e = aB
	goto n
D:
	l = Fn896(m, c, -1, 1)
	a = m.M
	if l != 0 {
		goto z
	}
	u = e
	v = 1832
	goto k
A:
	H = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		h = e
		i = l
		j = H
		goto l
	}
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = I + 1
	h = e
	i = l
	j = J
	goto l
}
func Fn2048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 54217
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+104387, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn1960(m, aa+54149, 321, aa+2131)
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
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 54217
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+104387, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn2049(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn2001(m, l3, D, b+64, b+80, l2, j, ah+54217)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn2001(m, l3, D, b+64, b+80, l2, j, ac+54217)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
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
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn2338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, T, b, U, p, q, s, V, W, g, j, X, Y, Z, k, t int32
	var c, u, v, aa, ab, d, w, x, ac, ad, ae, af, l, ag, ah, ai int32
	var y, z, A, B, h, C, D, E, aj, ak, e, F, G, al, am, an int32
	var ao, H, I, J, K, ap, aq, i, L, n, N, O, P, f, Q, R int32
	var S, o int32
	var ar int64
	_, _ = Z, ai
	r = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	U = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	if l3 == r {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 51029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104795
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+104387, b)
	a = m.M
b:
	S = m.G1
	Fn2171(m, S+51002, 867, S+1602)
	a = m.M
	o = 0
e:
	m.G0 = b + 64
	return o
a:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		o = f
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		o = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = f
	goto e
c:
	P = m.G1
	Fn2171(m, P+51002, 868, P+1602)
	a = m.M
	f = 0
	goto a
h:
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
i:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if B == 0 {
		goto r
	}
	if 1073741823 < h {
		goto j
	}
	C = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
s:
	E = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if e == 0 {
		goto c
	}
	al = m.G12
	if e == al {
		goto l
	}
	am = m.G11
	if e == am {
		goto l
	}
	an = m.G5
	if e != an {
		goto t
	}
l:
	ao = m.G12
	I = base.B2i32(e == ao)
u:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto m
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	ap = m.G12
	aq = m.G11
	if I != 0 {
		goto v
	}
	i = ap
w:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	f = i
	goto a
x:
	A = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if A < 0 {
		n = d
		goto h
	}
	B = A
	goto i
y:
	if g == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
z:
	v = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ab, b+56, int32(-2147483646), int32(0))
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto n
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if d == 0 {
		goto c
	}
	ac = m.G12
	if d == ac {
		goto o
	}
	ad = m.G11
	if d == ad {
		goto o
	}
	ae = m.G5
	if d != ae {
		goto x
	}
o:
	af = m.G12
	B = base.B2i32(d == af)
	goto i
f:
	if l2 != 1 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < t {
		c = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
	c = k
	goto d
g:
	V = m.G1
	W = Fn2280(m, l3, l1+l2<<2, b+56, b+52, l2, p, V+51029)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W < 0 {
		goto y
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 51029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104795
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+104387, b+32)
	a = m.M
	goto b
p:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < s {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto g
t:
	H = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if H < 0 {
		n = e
		goto h
	}
	I = H
	goto u
r:
	if 1073741823 < h {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
	if h == 1073741823 {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		f = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = d
	goto a
v:
	i = aq
	goto w
}
func Fn2667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ab, b, ac, x, y, A, ad, ae, g, r, af, ag, ah, s, B int32
	var k, C, t, D, ai, E, F, l, aj, u, ak, al, am, G, H, an int32
	var I, J, K, L, N, O, d, P, v, c, Q, ao, ap, aq, R, ar int32
	var as, at, S, au, av, aw, n, T, ax, ay, az, aA, e, o, p, U int32
	var V, i, j, W, f, h, X, Y, w, Z, aa, q int32
	var aB int64
	_, _, _ = ah, aj, am
	z = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	ac = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	if l3 == z {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 34157
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 104795
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, u+104387, b)
	a = m.M
a:
	O = m.G1
	Fn2460(m, O+34121, 175, O+2690)
	a = m.M
	q = 0
d:
	m.G0 = b + 80
	return q
c:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = f
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Z {
		q = f
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aa
	if aa != 0 {
		q = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = f
	goto d
b:
	W = m.G1
	Fn2460(m, W+34121, j, W+2690)
	a = m.M
	f = 0
	h = i
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
o:
	v = 178
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		i = d
		j = v
		goto b
	}
	Q = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[42])))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[43])))
	aq = m.Env.PyDict_SetItem(m, c, ao, ap)
	a = m.M
	if aq < 0 {
		goto e
	}
	R = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[44])))
	as = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[45])))
	at = m.Env.PyDict_SetItem(m, c, ar, as)
	a = m.M
	if at < 0 {
		goto e
	}
	S = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[46])))
	av = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[47])))
	aw = m.Env.PyDict_SetItem(m, c, au, av)
	a = m.M
	if aw < 0 {
		goto e
	}
	n = m.G1
	T = 0
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[48])))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[49])))
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[50])))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[51])))
	e = Fn2448(m, n+681980, T, ax, d, ay, az, aA)
	a = m.M
	if e == T {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = c
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= p {
		f = e
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		f = e
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		f = e
		h = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	h = d
	goto c
l:
	an = *(*int32)(unsafe.Add(a, uint32(t)+152))
	I = m.T0[an].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if I != 0 {
		d = I
		goto k
	}
	J = 175
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		i = K
		j = J
		goto b
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	i = N
	j = J
	goto b
p:
	if g == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
g:
	C = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[40])))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[41])))
	if D < 1 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if ai != 12 {
		goto l
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[41]))) = F
	l = *(*int32)(unsafe.Add(a, uint32(E+805924+F<<2)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	aj = m.Env.PyObject_Init(m, l, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	d = l
	goto k
h:
	if l2 != 1 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	k = s
	goto g
i:
	ad = m.G1
	ae = Fn2662(m, l3, l1+l2<<2, b+64, b+76, l2, x, ad+34157)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae < 0 {
		goto p
	}
	if l2 != 0 {
		k = g
		goto g
	}
	if g != 0 {
		k = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 34157
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104795
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, r+104387, b+32)
	a = m.M
	goto a
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < A {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = A + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto i
e:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		i = d
		j = v
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		i = d
		j = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = d
	j = v
	goto b
}
func Fn2668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, x, aa, i, y, q, z, r, A, ab, ac, s, B, t, C int32
	var j, ad, ae, af, ag, ah, D, u, v, E, ai, F, G, w, d, e int32
	var aj, ak, al, am, H, an, c, I, ao, ap, aq, J, K, ar, as, L int32
	var N, O, P, f, k, Q, R, l, S, T, g, n, at, au, av, o int32
	var U, V, p, W, X, Y, h int32
	var aw int64
	_, _, _ = af, aq, av
	Z = m.G0
	b = Z - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	x = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	aw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto h
	}
	y = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 34474
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 21106
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, j+104387, b+16)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	Y = m.G1
	Fn2460(m, Y+34178, 178, Y+2690)
	a = m.M
	h = 0
d:
	m.G0 = b + 96
	return h
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n + 34474
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n + 21106
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, n+104387, b+48)
	a = m.M
	goto b
p:
	g = d + 2
	goto a
q:
	g = d + 3
	goto a
e:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if c != 0 {
		goto r
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 70777
	ao = m.G14
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, I+50000, b)
	a = m.M
j:
	P = m.G1
	Fn2460(m, P+34178, 179, P+2690)
	a = m.M
	f = 0
s:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		goto g
	}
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if l == 0 {
		h = f
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		h = f
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		h = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = f
	goto d
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto t
	}
	u = l2
	v = b + 88 + l2<<2
	E = D
u:
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if ai == 0 {
		g = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto u
	}
	w = F
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 88 + w<<2
v:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj == 0 {
		g = d
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ak != 0 {
		goto w
	}
	g = d + 1
	goto a
m:
	ag = m.G1
	ah = Fn2662(m, l3, y, b+72, b+88, l2, i, ag+34474)
	a = m.M
	if ah < 0 {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	ab = m.G1
	ac = Fn2662(m, l3, y, b+72, b+88, l2, i, ab+34474)
	a = m.M
	if ac < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	goto i
w:
	al = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if al == 0 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if am == 0 {
		goto q
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto v
	}
	goto e
r:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
B:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	L = m.Env.PyObject_VectorcallMethod(m, as, b+72, int32(-2147483647), K)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if L != 0 {
		f = L
		goto s
	}
	goto j
	goto j
}
func Fn2766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, i, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, j, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, k, e, f, l, O, P, Q, R int32
	var S, T, g, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, h int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto j
	}
	D = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 66561
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, j+104387, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn2460(m, aa+66510, 671, aa+2690)
	a = m.M
	h = 0
e:
	m.G0 = b + 96
	return h
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 66561
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+104387, b+32)
	a = m.M
	goto c
q:
	g = d + 2
	goto a
r:
	g = d + 3
	goto a
s:
	g = l2 + y
	goto a
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn2767(m, e, f)
	a = m.M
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
	if e == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		h = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		h = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		h = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		g = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	g = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn2662(m, l3, D, b+64, b+80, l2, i, ah+66561)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn2662(m, l3, D, b+64, b+80, l2, i, ac+66561)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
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
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn2818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, W, b, X, q, r, v, Y, Z, e, j, aa, ab, ac, k, w int32
	var c, x, y, d, z, ad, ae, af, l, ag, ah, ai, A, B, C, n int32
	var D, aj, ak, al, am, E, an, F, ao, ap, g, aq, ar, h, G, H int32
	var I, J, K, L, N, O, P, Q, R, as, o, s, t, S, f, p int32
	var T, U, V, i int32
	var at int64
	_, _, _, _ = ac, af, ai, al
	u = 0
	W = m.G0
	b = W - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	X = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	if l3 == u {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 29863
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104795
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+104387, b+32)
	a = m.M
a:
	V = m.G1
	Fn2460(m, V+29791, 1346, V+2690)
	a = m.M
	i = 0
c:
	m.G0 = b + 112
	return i
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if p == 0 {
		i = f
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		i = f
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = f
	goto c
h:
	if 1073741823 < s {
		f = o
		goto d
	}
	S = s + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	if S != 0 {
		f = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = o
	goto d
b:
	R = m.G1
	Fn2460(m, R+29791, 1347, R+2690)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	o = 0
	s = as
	t = c
	goto h
n:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
o:
	n = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if n != 0 {
		goto p
	}
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D + 36762
	aj = m.G14
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, D+50000, b+16)
	a = m.M
q:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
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
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
s:
	d = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if d != 0 {
		goto n
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 44986
	ad = m.G14
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, z+50000, b)
	a = m.M
	goto b
f:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	c = k
	goto e
g:
	Y = m.G1
	Z = Fn2662(m, l3, l1+l2<<2, b+96, b+92, l2, q, Y+29863)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Z < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j + 29863
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j + 104795
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+104387, b+64)
	a = m.M
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < v {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = v + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	goto g
p:
	am = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[58])))
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	F = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if F == 0 {
		goto v
	}
	ao = m.T0[F].(func(*base.Module, int32, int32) int32)(m, n, E)
	a = m.M
	g = ao
w:
	if g == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	h = m.Env.PyObject_VectorcallMethod(m, ar, b+96, int32(-2147483645), int32(0))
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto j
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if h == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		f = h
		goto d
	}
	O = N + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	o = h
	s = O
	t = h
	goto h
v:
	ap = m.Env.PyObject_GetAttr(m, n, E)
	a = m.M
	g = ap
	goto w
}
func Fn2827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 61224
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+104387, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn2460(m, aa+61173, 1490, aa+2690)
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
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 61224
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+104387, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn2828(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn2662(m, l3, D, b+64, b+80, l2, j, ah+61224)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn2662(m, l3, D, b+64, b+80, l2, j, ac+61224)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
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
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn2831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 68539
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+104387, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn2460(m, aa+68488, 1632, aa+2690)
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
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 68539
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+104387, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn2832(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn2662(m, l3, D, b+64, b+80, l2, j, ah+68539)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn2662(m, l3, D, b+64, b+80, l2, j, ac+68539)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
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
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn2849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 62125
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+104387, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn2460(m, aa+62074, 1967, aa+2690)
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
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 62125
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+104387, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn2850(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn2662(m, l3, D, b+64, b+80, l2, j, ah+62125)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn2662(m, l3, D, b+64, b+80, l2, j, ac+62125)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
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
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn2875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 70060
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+104387, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn2460(m, aa+70009, 2278, aa+2690)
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
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 70060
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+104387, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn2876(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn2662(m, l3, D, b+64, b+80, l2, j, ah+70060)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn2662(m, l3, D, b+64, b+80, l2, j, ac+70060)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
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
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn3105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ae, b, af, w, x, z, ag, ah, f, l, ai, aj, ak, n, A int32
	var i, B, o, C, al, D, E, g, am, p, an, ao, ap, F, G, aq int32
	var H, I, J, K, L, d, N, q, r, h, s, ar, c, as, O, t int32
	var P, Q, j, R, S, T, U, V, W, X, Y, Z, aa, e, u, ab int32
	var ac, k int32
	var at, v, ad int64
	_, _, _ = ak, am, ap
	y = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	af = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	if l3 == y {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 59613
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104795
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, p+104387, b)
	a = m.M
a:
	L = m.G1
	Fn3004(m, L+59568, 114, L+2604)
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
	Fn3004(m, R+59568, 114, R+2604)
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
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
q:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[71])))
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[72])))
	s = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[73])))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[74])))
	c = m.Env.X_PyObject_GC_New(m, ar)
	a = m.M
	if c == 0 {
		j = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	as = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as + 1596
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
	o = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[69])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[70])))
	if C < 1 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if al != 32 {
		goto m
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[70]))) = E
	g = *(*int32)(unsafe.Add(a, uint32(D+814244+E<<2)+1312))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(g))) = v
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
	ah = Fn3099(m, l3, l1+l2<<2, b+64, b+76, l2, w, ag+59613)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 59613
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104795
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+104387, b+32)
	a = m.M
	goto a
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto h
}
func Fn3603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b, y, ab, l, z, r, A, s, B, ac, ad, t, C, u, D int32
	var n, ae, af, ag, ah, ai, E, v, w, F, aj, G, H, x, d, e int32
	var ak, al, am, an, I, ao, J, h, f, ap, K, aq, ar, c, L, N int32
	var O, as, at, i, P, Q, g, R, S, T, U, j, o, au, av, aw int32
	var p, V, W, q, X, Y, Z, k int32
	var ax int64
	_, _ = ag, aw
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ax = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	if l3 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto g
	}
	z = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 79132
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21106
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, n+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	Z = m.G1
	Fn3507(m, Z+79077, 106, Z+1196)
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
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 79132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	au = m.G13
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+104387, b+32)
	a = m.M
	goto b
q:
	j = d + 2
	goto a
r:
	j = d + 3
	goto a
e:
	ao = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[77])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if K == 0 {
		goto s
	}
	aq = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	c = aq
t:
	if c == 0 {
		goto i
	}
	L = m.Env.PySequence_Contains(m, c, h)
	a = m.M
	if L < 0 {
		goto i
	}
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
	as = m.G11
	at = m.G12
	if L == 1 {
		goto u
	}
	i = as
v:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		g = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 1
	g = i
k:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if h == 0 {
		k = g
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		k = g
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
m:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		j = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto x
	}
	x = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
y:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak == 0 {
		j = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if al != 0 {
		goto z
	}
	j = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn3589(m, l3, z, b+56, b+72, l2, l, ah+79132)
	a = m.M
	if ai < 0 {
		goto b
	}
	goto m
g:
	if l2 != 2 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ac = m.G1
	ad = Fn3589(m, l3, z, b+56, b+72, l2, l, ac+79132)
	a = m.M
	if ad < 0 {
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
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto h
z:
	am = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if an == 0 {
		goto r
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
s:
	ar = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	c = ar
	goto t
i:
	Fn3489(m, c)
	a = m.M
	Q = m.G1
	Fn3507(m, Q+79077, 107, Q+1196)
	a = m.M
	g = 0
	goto k
u:
	i = at
	goto v
}
func Fn4197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, A, ad, l, B, r, C, s, D, t, ae, af, u, E, v int32
	var F, n, ag, ah, ai, w, aj, ak, G, x, y, H, al, I, J, z int32
	var d, e, am, an, ao, ap, K, aq, L, h, f, ar, N, as, at, c int32
	var O, P, Q, au, av, i, R, S, g, T, U, V, W, j, o, aw int32
	var ax, ay, p, X, Y, q, Z, aa, ab, k int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto g
	}
	B = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 57213
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21106
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+104387, b)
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
	Fn4108(m, ab+57176, 191, ab+1242)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 57213
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+104387, b+32)
	a = m.M
	goto b
q:
	j = d + 2
	goto a
r:
	j = d + 3
	goto a
e:
	aq = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[80])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if N == 0 {
		goto s
	}
	as = m.T0[N].(func(*base.Module, int32, int32) int32)(m, f, L)
	a = m.M
	c = as
t:
	if c == 0 {
		goto i
	}
	O = m.Env.PySequence_Contains(m, c, h)
	a = m.M
	if O < 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	au = m.G11
	av = m.G12
	if O == 1 {
		goto u
	}
	i = au
v:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		g = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
	g = i
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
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
m:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto w
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
x:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al == 0 {
		j = x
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
	d = z
	e = b + 72 + z<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		j = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	j = d + 1
	goto a
n:
	w = 0
	aj = m.G1
	ak = Fn4159(m, l3, B, b+56, w, b+72, l2, l, aj+57213, w)
	a = m.M
	if ak < w {
		goto b
	}
	goto m
g:
	if l2 != 2 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ae = m.G1
	af = Fn4159(m, l3, B, b+56, t, b+72, l2, l, ae+57213, t)
	a = m.M
	if af < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto h
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto r
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto y
	}
	goto e
s:
	at = m.Env.PyObject_GetAttr(m, f, L)
	a = m.M
	c = at
	goto t
i:
	Fn4087(m, c)
	a = m.M
	S = m.G1
	Fn4108(m, S+57176, 196, S+1242)
	a = m.M
	g = 0
	goto k
u:
	i = av
	goto v
}
func Fn5120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, b int32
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
	U = *(*int32)(unsafe.Add(a, uint32(l0)+92))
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
	W = *(*int32)(unsafe.Add(a, uint32(l0)+96))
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
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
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
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+104))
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
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+108))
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
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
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
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+116))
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
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+120))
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
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+124))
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
	am = *(*int32)(unsafe.Add(a, uint32(l0)+128))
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
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+132))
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
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+136))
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
	as = *(*int32)(unsafe.Add(a, uint32(l0)+140))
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
	au = *(*int32)(unsafe.Add(a, uint32(l0)+144))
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
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+148))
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
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+152))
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
	b = 0
a:
	return b
}
func Fn5146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, b int32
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
	U = *(*int32)(unsafe.Add(a, uint32(l0)+92))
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
	W = *(*int32)(unsafe.Add(a, uint32(l0)+96))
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
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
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
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+104))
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
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+108))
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
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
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
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+116))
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
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+120))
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
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+124))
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
	am = *(*int32)(unsafe.Add(a, uint32(l0)+128))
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
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+132))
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
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+136))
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
	as = *(*int32)(unsafe.Add(a, uint32(l0)+140))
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
	au = *(*int32)(unsafe.Add(a, uint32(l0)+144))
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
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+148))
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
	b = 0
a:
	return b
}
func Fn5280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, ap, aq, E, ar, as, at, au, F, u, av, G, aw, ax, b, v int32
	var h, H, ay, w, az, i, I, J, aA, aB, aC, K, f, L, N, O int32
	var P, aD, Q, x, aE, R, aF, aG, k, S, l, aH, y, T, aI, aJ int32
	var U, n, V, W, aK, X, z, aL, Y, aM, aN, g, A, Z, aa, aO int32
	var aP, ab, B, aQ, ac, aR, aS, o, ad, p, aT, C, ae, aU, aV, af int32
	var q, ag, ah, ai, aj, ak, r, s, al, am, c, d, e, D, aW, an int32
	var t, ao int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ap {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
		ao = 0
	}
p:
	return ao
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5089(m, l0)
	a = m.M
	ao = t
	goto p
a:
	Fn5034(m, c)
	a = m.M
	Fn5034(m, e)
	a = m.M
	D = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aW == D {
		t = D
		goto b
	}
	an = m.G1
	Fn5255(m)
	a = m.M
	Fn5078(m, an+79860, d, an+1639)
	a = m.M
	t = D
	goto b
f:
	am = 0
	c = am
	d = al
	e = am
	goto a
c:
	c = 0
	d = r
	e = s
	goto a
g:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		t = ai
		goto b
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	t = ak
	goto b
o:
	if l2 != 0 {
		goto g
	}
	al = 1665
	goto f
h:
	aK = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[84])))
	z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if Y == 0 {
		goto q
	}
	aM = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, z, X)
	a = m.M
	g = aM
r:
	A = 0
	if g != 0 {
		goto s
	}
	r = 1664
	s = A
	goto c
n:
	if l2 != 0 {
		goto h
	}
	al = 1663
	goto f
m:
	aq = m.G5
	if l2 == aq {
		goto t
	}
	E = 0
	if l2 == E {
		goto u
	}
	ar = m.G1
	as = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+29677)
	a = m.M
u:
	c = E
	d = 1661
	e = 0
	goto a
t:
	au = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[81])))
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	av = *(*int32)(unsafe.Add(a, uint32(u)+4))
	G = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if G == 0 {
		goto v
	}
	aw = m.T0[G].(func(*base.Module, int32, int32) int32)(m, u, F)
	a = m.M
	b = aw
w:
	v = 1662
	h = 0
	if b == h {
		r = v
		s = h
		goto c
	}
	H = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[82])))
	w = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[83])))
	az = *(*int32)(unsafe.Add(a, uint32(w)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ay, w, az)
	a = m.M
	if i == 0 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		f = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	f = i
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if b == f {
		goto h
	}
	aD = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[81])))
	x = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if R == 0 {
		goto y
	}
	aF = m.T0[R].(func(*base.Module, int32, int32) int32)(m, x, Q)
	a = m.M
	k = aF
z:
	S = 1663
	if k == 0 {
		r = S
		s = h
		goto c
	}
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l != 0 {
		goto A
	}
	c = 0
	d = S
	e = k
	goto a
v:
	ax = m.Env.PyObject_GetAttr(m, u, F)
	a = m.M
	b = ax
	goto w
x:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto B
	}
	aA = m.G17
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_GivenExceptionMatches(m, J, aB)
	a = m.M
	if aC == 0 {
		c = b
		d = v
		e = h
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	K = Fn5081(m, w)
	a = m.M
	if K == 0 {
		c = b
		d = v
		e = h
		goto a
	}
	f = K
	goto i
y:
	aG = m.Env.PyObject_GetAttr(m, x, Q)
	a = m.M
	k = aG
	goto z
A:
	aH = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[81])))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < T {
		U = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = T + 1
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[81])))
	U = aJ
C:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = U
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return l
q:
	aN = m.Env.PyObject_GetAttr(m, z, X)
	a = m.M
	g = aN
	goto r
s:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aO = m.G5
	if g == aO {
		goto g
	}
	aP = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[84])))
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if ac == 0 {
		goto D
	}
	aR = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, B, ab)
	a = m.M
	o = aR
E:
	ad = 1665
	if o == 0 {
		r = ad
		s = A
		goto c
	}
	p = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if p == 0 {
		c = o
		d = ad
		e = A
		goto a
	}
	aT = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[84])))
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ae {
		af = C
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ae + 1
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[84])))
	af = aV
F:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = af
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	return p
D:
	aS = m.Env.PyObject_GetAttr(m, B, ab)
	a = m.M
	o = aS
	goto E
}
func Fn5302(m *base.Module) int32 {
	a := m.M
	var W, b, f, X, Y, q, r, Z, s, t, aa, u, g, ab, ac, v int32
	var h, ad, ae, w, i, af, x, j, ag, ah, y, z, ai, A, c, aj int32
	var ak, al, am, B, e, an, ao, ap, C, D, aq, E, k, ar, as, F int32
	var l, at, au, G, n, av, H, o, aw, ax, I, J, K, p, ay, az int32
	var L, N, aA, O, d, aB, aC, aD, aE, P, Q, aF, R, aG, aH, S int32
	var T, aI, U, V int32
	var aJ, aK, aL int64
	W = m.G0
	b = W - 16
	m.G0 = b
	f = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[89]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[91]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	v = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93]))) = v
	if v == 0 {
		goto a
	}
	h = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95]))) = w
	if w == 0 {
		goto a
	}
	i = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	aJ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(aJ, int64(32))
	x = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98]))) = x
	if x == 0 {
		goto a
	}
	j = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[102]))) = A
	if A == 0 {
		goto a
	}
	c = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	B = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = B
	if B == 0 {
		goto a
	}
	e = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	C = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[110]))) = E
	if E == 0 {
		goto a
	}
	k = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	F = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111]))) = F
	if F == 0 {
		goto a
	}
	l = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114]))) = G
	if G == 0 {
		goto a
	}
	n = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	aK = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	H = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117]))) = H
	if H == 0 {
		goto a
	}
	o = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[121]))) = K
	if K == 0 {
		goto a
	}
	p = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[124]))) = L
	if L == 0 {
		goto a
	}
	N = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	O = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[126]))) = O
	if O == 0 {
		goto a
	}
	d = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	P = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[133]))) = R
	if R == 0 {
		goto a
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = m.G1
	S = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[134]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[135]))) = U
	if U != 0 {
		V = 0
		goto b
	}
a:
	V = -1
b:
	m.G0 = b + 16
	return V
}
func Fn5479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, ab, b, ac, n, o, v, p, w, q, x, ad, ae, af, h, ag int32
	var ah, ai, i, y, z, r, A, s, B, t, C, aj, D, d, e, c int32
	var ak, E, al, j, am, an, ao, k, F, G, l, H, I, J, ap, K int32
	var L, aq, N, ar, O, as, at, P, Q, R, S, T, U, f, V, W int32
	var X, Y, Z, aa, g int32
	var au int64
	_, _ = ai, ao
	u = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	if l3 == u {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto h
	}
	switch l2 + -2 {
	case 0:
		goto i
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, j+104387, b)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if k == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	J = m.G1
	Fn5325(m, J+72934, 895, J+878)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
j:
	L = 0
	if L <= K {
		goto o
	}
	T = 896
p:
	U = m.G1
	Fn5325(m, U+72934, T, U+878)
	a = m.M
	f = L
k:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if e == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if d == 0 {
		g = f
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		g = f
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = f
	goto b
q:
	ap = m.Env.PyObject_SetAttr(m, c, D, e)
	a = m.M
	K = ap
	goto j
g:
	aj = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[137])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ak)+76))
	if E == 0 {
		goto q
	}
	al = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, c, D, e)
	a = m.M
	K = al
	goto j
h:
	if l2 != 3 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	goto g
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if i == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	ad = m.G1
	ae = Fn5429(m, l3, l1+l2<<2, b+56, b+72, l2+-2, n, ad+77019)
	a = m.M
	if ae < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 21106
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, h+104387, b+32)
	a = m.M
	goto c
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < v {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = v + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	goto i
o:
	aq = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[138])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ar)+76))
	if O == 0 {
		goto x
	}
	as = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, c, N, d)
	a = m.M
	P = as
y:
	if 0 <= P {
		goto z
	}
	T = 897
	goto p
x:
	at = m.Env.PyObject_SetAttr(m, c, N, d)
	a = m.M
	P = at
	goto y
z:
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		f = Q
		goto k
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	f = S
	goto k
}
func Fn5655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aq, g, b, ar, as, at, au, av, h, E, aw, ax, ay, F, az, aA int32
	var G, H, k, aB, I, J, t, aC, aD, u, c, i, e, aE, aF, K int32
	var aG, v, L, w, N, O, x, y, P, Q, aH, aI, aJ, R, S, T int32
	var U, V, z, W, l, X, Y, aK, j, Z, aL, aM, aN, A, aa, ab int32
	var ac, ad, aO, aP, aQ, aR, d, ae, af, ag, B, ah, aS, ai, n, aj int32
	var ak, o, p, q, r, al, am, f, an, ao, C, aT, ap, s, D int32
	_, _ = ay, aN
	aq = m.G0
	g = aq - 32
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ar {
	case 0:
		goto r
	case 1:
		goto s
	default:
		D = 0
	}
i:
	m.G0 = g + 32
	return D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5529(m, l0)
	a = m.M
	D = s
	goto i
a:
	C = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aT == C {
		s = C
		goto b
	}
	ap = m.G1
	Fn5667(m)
	a = m.M
	Fn5516(m, ap+29050, 177, ap+2659)
	a = m.M
	s = C
	goto b
c:
	if f == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
j:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		f = q
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		f = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = q
	goto c
e:
	if p == 0 {
		f = o
		goto c
	}
	q = o
	r = p
	goto j
f:
	e = u
t:
	if i != 0 {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = m.G37
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aE != aF {
		goto v
	}
	if K <= e {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(aG+e<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if L < 1073741824 {
		O = L
		x = v
		goto k
	}
	y = v
l:
	z = e + 1
	W = y
w:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	if l == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if j != 0 {
		goto x
	}
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Z + 17397
	aL = m.G14
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, Z+50000, g+16)
	a = m.M
m:
	o = 0
	p = c
	goto e
s:
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	if l2 == t {
		o = t
		p = J
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = aD
	c = J
	i = aC
	goto f
r:
	as = m.G5
	if l2 == as {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	at = m.G1
	au = m.G13
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	m.Env.PyErr_SetString(m, av, at+29677)
	a = m.M
	goto a
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = E + 99464
		aw = m.G35
		ax = *(*int32)(unsafe.Add(a, uint32(aw)))
		ay = m.Env.PyErr_Format(m, ax, E+5851, g)
		a = m.M
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	az = m.G37
	if F == az {
		goto z
	}
	aA = m.G32
	if F != aA {
		goto A
	}
z:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		H = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
	H = 0
B:
	u = 0
	c = h
	i = H
	goto f
A:
	k = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if k == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+112))
	if I != 0 {
		u = -1
		c = k
		i = I
		goto f
	}
	q = 0
	r = k
	goto j
C:
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		ai = B
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ah + 1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = aS
D:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	D = ai
	goto i
d:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		s = T
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	s = V
	goto b
u:
	P = m.T0[i].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if P != 0 {
		z = e
		W = P
		goto w
	}
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto d
	}
	aH = m.G27
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = Fn5540(m, Q, aI)
	a = m.M
	if aJ == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
	y = x
	goto l
v:
	if K <= e {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+16+e<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		y = w
		goto l
	}
	O = N
	x = w
	goto k
x:
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	if ac == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ad == 0 {
		goto o
	}
	aO = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, j, A)
	a = m.M
	d = aO
p:
	if d == 0 {
		goto m
	}
	ae = m.Env.PyObject_Size(m, d)
	a = m.M
	if ae == -1 {
		o = d
		p = c
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if ae != 1 {
		e = z
		goto t
	}
	goto C
o:
	if ab == 0 {
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if aP != 0 {
		aQ = Fn5520(m, j, A)
		a = m.M
		d = aQ
		goto p
	}
E:
	aR = Fn5521(m, j, A)
	a = m.M
	d = aR
	goto p
}
func Fn5850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 36947
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+104387, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn5516(m, aa+36926, 2872, aa+2659)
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
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 36947
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+104387, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn5851(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn5653(m, l3, D, b+64, b+80, l2, j, ah+36947)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn5653(m, l3, D, b+64, b+80, l2, j, ac+36947)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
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
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn5858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 36895
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+104387, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn5516(m, aa+36874, 2912, aa+2659)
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
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 36895
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+104387, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn5859(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn5653(m, l3, D, b+64, b+80, l2, j, ah+36895)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn5653(m, l3, D, b+64, b+80, l2, j, ac+36895)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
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
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn5869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, ab, b, x, p, q, y, r, z, s, A, ac, ad, B, ae, C int32
	var af, D, e, ag, t, ah, f, E, u, v, F, w, G, ai, H, aj int32
	var I, d, ak, J, K, al, am, an, c, ao, L, ap, g, N, O, h int32
	var P, Q, R, aq, S, ar, as, T, i, at, au, av, j, U, V, k int32
	var W, X, l, Y, Z, aa, n int32
	var aw, ax int64
	_, _, _ = ak, an, av
	o = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	x = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	if l3 == o {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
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
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 21106
	ak = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	J = d + 4536
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	if l2 < 2 {
		goto s
	}
	K = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, d+104387, b)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	aa = m.G1
	Fn5516(m, aa+72856, 3081, aa+2659)
	a = m.M
	n = 0
f:
	m.G0 = b + 96
	return n
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 21106
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, i+104387, b+32)
	a = m.M
	goto c
a:
	ao = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < L {
		goto u
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = L + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if g == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if h == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = m.G5
	if 1073741823 < R {
		n = aq
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	ar = m.G5
	if S != 0 {
		n = ar
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	as = m.G5
	n = as
	goto f
i:
	switch l2 + -2 {
	case 0:
		u = o
		goto n
	case 1:
		goto v
	default:
		goto p
	}
j:
	ac = m.G1
	ad = Fn5653(m, l3, l1+l2<<2, b+64, b+80, l2, p, ac+77019)
	a = m.M
	if ad < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B != 0 {
		e = B
		goto w
	}
	ae = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < C {
		goto x
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = C + 1
x:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	e = D
w:
	if 1 < uint32(l2) {
		c = e
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ag == 0 {
		T = l2
		goto m
	}
	t = l2 + 1
	if t == 2 {
		c = e
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+80+t<<2)))
	if ah == 0 {
		T = t
		goto m
	}
	c = e
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	goto j
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	if u != 0 {
		c = u
		goto a
	}
	ai = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < H {
		goto D
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = H + 1
D:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	c = I
	goto a
v:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	u = f
	goto n
q:
	J = d + 5039
	goto r
s:
	K = 2
	goto t
}
func Fn5870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, ab, b, x, p, q, y, r, z, s, A, ac, ad, B, ae, C int32
	var af, D, e, ag, t, ah, f, E, u, v, F, w, G, ai, H, aj int32
	var I, d, ak, J, K, al, am, an, c, ao, L, ap, g, N, O, h int32
	var P, Q, R, aq, S, ar, as, T, i, at, au, av, j, U, V, k int32
	var W, X, l, Y, Z, aa, n int32
	var aw, ax int64
	_, _, _ = ak, an, av
	o = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	x = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	if l3 == o {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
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
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 21106
	ak = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	J = d + 4536
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	if l2 < 2 {
		goto s
	}
	K = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, d+104387, b)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	aa = m.G1
	Fn5516(m, aa+72856, 3087, aa+2659)
	a = m.M
	n = 0
f:
	m.G0 = b + 96
	return n
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 21106
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, i+104387, b+32)
	a = m.M
	goto c
a:
	ao = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < L {
		goto u
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = L + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if g == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if h == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = m.G5
	if 1073741823 < R {
		n = aq
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	ar = m.G5
	if S != 0 {
		n = ar
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	as = m.G5
	n = as
	goto f
i:
	switch l2 + -2 {
	case 0:
		u = o
		goto n
	case 1:
		goto v
	default:
		goto p
	}
j:
	ac = m.G1
	ad = Fn5653(m, l3, l1+l2<<2, b+64, b+80, l2, p, ac+77019)
	a = m.M
	if ad < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B != 0 {
		e = B
		goto w
	}
	ae = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < C {
		goto x
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = C + 1
x:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	e = D
w:
	if 1 < uint32(l2) {
		c = e
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ag == 0 {
		T = l2
		goto m
	}
	t = l2 + 1
	if t == 2 {
		c = e
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+80+t<<2)))
	if ah == 0 {
		T = t
		goto m
	}
	c = e
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	goto j
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	if u != 0 {
		c = u
		goto a
	}
	ai = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < H {
		goto D
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = H + 1
D:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	c = I
	goto a
v:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	u = f
	goto n
q:
	J = d + 5039
	goto r
s:
	K = 2
	goto t
}
func Fn6366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[144])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 80589
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21106
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, n+104387, b)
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
	Fn6248(m, Y+80355, 104, Y+1761)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 80589
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+104387, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[145])))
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
	ah = Fn6352(m, l3, z, b+56, b+72, l2, l, ag+80589)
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
	ac = Fn6352(m, l3, z, b+56, b+72, l2, l, ab+80589)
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
	Fn6228(m, c)
	a = m.M
	P = m.G1
	Fn6248(m, P+80355, 105, P+1761)
	a = m.M
	e = 0
	goto g
k:
	av = m.Env.PyObject_GetAttr(m, c, d)
	a = m.M
	i = av
	goto u
}
func Fn6520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	at = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[146])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 83022
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104795
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, p+104387, b)
	a = m.M
a:
	L = m.G1
	Fn6406(m, L+82832, 736, L+1553)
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
	Fn6406(m, V+82832, 736, V+1553)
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
	q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	c = m.Env.X_PyObject_GC_New(m, ar)
	a = m.M
	if c == 0 {
		j = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	as = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as + 3497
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
	o = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[147])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[148])))
	if C < 1 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if al != 12 {
		goto n
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[148]))) = E
	h = *(*int32)(unsafe.Add(a, uint32(D+849780+E<<2)+uint32(_consts[154])))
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
	ah = Fn6510(m, l3, l1+l2<<2, b+64, b+76, l2, w, ag+83022)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 83022
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104795
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+104387, b+32)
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
func Fn6947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, e, am, t, an, u, v, w, ao, x, y int32
	var ap, aq, z, ar, A, B, as, at, C, au, D, E, av, aw, F, G int32
	var ax, H, ay, I, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, b int32
	var aM, aN, K, f, aO, L, g, aP float64
	_, _ = ak, aJ
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G23
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G23
	if d != P {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, aN))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	al = m.G24
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G24
	if e != am {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = an * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G24
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G23
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aO))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G34
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G34
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G34
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto t
	}
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ac)
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+104640, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aK = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aK
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	ax = m.G34
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G34
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G34
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G34
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto v
	}
	aB = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+104640, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G23
	if e != at {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = au * (1 - C&3)
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto y
	}
	b = l1
	goto a
h:
	ar = m.G24
	A = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	as = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = as
	goto a
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto z
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ao * (1 - w&3)
	if x != 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto B
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
A:
	ap = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ap
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aP))
	a = m.M
	b = aw
	goto a
x:
	g = base.F64_convert_i32_s(D)
	goto g
w:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
u:
	aL = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aL
	goto a
}
func Fn7484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, A, ac, l, B, r, C, s, D, t, ad, ae, u, E, v int32
	var F, n, af, ag, ah, w, ai, aj, G, x, y, H, ak, I, J, z int32
	var f, g, al, am, an, ao, K, ap, L, d, h, aq, N, ar, as, c int32
	var at, au, av, O, aw, ax, i, P, Q, R, e, S, T, U, V, j int32
	var o, ay, az, aA, p, W, X, q, Y, Z, aa, k int32
	var aB int64
	_, _ = ah, aA
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	aB = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[156])))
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
	B = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 80589
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21106
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, n+104387, b)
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
	Fn7346(m, aa+80126, 262, aa+1454)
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 80589
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+104387, b+32)
	a = m.M
	goto b
q:
	j = f + 2
	goto a
r:
	j = f + 3
	goto a
e:
	ap = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[157])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if N == 0 {
		goto s
	}
	ar = m.T0[N].(func(*base.Module, int32, int32) int32)(m, h, L)
	a = m.M
	c = ar
t:
	if c == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if au&16 == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if O == 0 {
		goto k
	}
	aw = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = aw
u:
	if i == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		e = i
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if d == 0 {
		k = e
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		k = e
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
m:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto v
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
w:
	ak = *(*int32)(unsafe.Add(a, uint32(y)))
	if ak == 0 {
		j = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto w
	}
	z = I
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = z
	g = b + 72 + z<<2
x:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if al == 0 {
		j = f
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if am != 0 {
		goto y
	}
	j = f + 1
	goto a
n:
	w = 0
	ai = m.G1
	aj = Fn7464(m, l3, B, b+56, w, b+72, l2, l, ai+80589, w)
	a = m.M
	if aj < w {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ad = m.G1
	ae = Fn7464(m, l3, B, b+56, t, b+72, l2, l, ad+80589, t)
	a = m.M
	if ae < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	an = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if an == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ao == 0 {
		goto r
	}
	K = f + 4
	if K != 2 {
		f = K
		g = g + 16
		goto x
	}
	goto e
s:
	as = m.Env.PyObject_GetAttr(m, h, L)
	a = m.M
	c = as
	goto t
j:
	Fn7317(m, c)
	a = m.M
	R = m.G1
	Fn7346(m, R+80126, 263, R+1454)
	a = m.M
	e = 0
	goto g
k:
	ax = m.Env.PyObject_GetAttr(m, c, d)
	a = m.M
	i = ax
	goto u
}
func Fn7486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, A, ad, l, B, r, C, s, D, t, ae, af, u, E, v int32
	var F, n, ag, ah, ai, w, aj, ak, G, x, y, H, al, I, J, z int32
	var d, e, am, an, ao, ap, K, aq, L, h, f, ar, N, as, at, c int32
	var O, P, Q, au, av, i, R, S, g, T, U, V, W, j, o, aw int32
	var ax, ay, p, X, Y, q, Z, aa, ab, k int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto g
	}
	B = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 86192
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21106
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+104387, b)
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
	Fn7346(m, ab+86103, 268, ab+1454)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 86192
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+104387, b+32)
	a = m.M
	goto b
q:
	j = d + 2
	goto a
r:
	j = d + 3
	goto a
e:
	aq = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[157])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if N == 0 {
		goto s
	}
	as = m.T0[N].(func(*base.Module, int32, int32) int32)(m, f, L)
	a = m.M
	c = as
t:
	if c == 0 {
		goto i
	}
	O = m.Env.PyObject_IsInstance(m, h, c)
	a = m.M
	if O == -1 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	au = m.G11
	av = m.G12
	if O != 0 {
		goto u
	}
	i = au
v:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		g = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
	g = i
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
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
m:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto w
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
x:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al == 0 {
		j = x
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
	d = z
	e = b + 72 + z<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		j = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	j = d + 1
	goto a
n:
	w = 0
	aj = m.G1
	ak = Fn7464(m, l3, B, b+56, w, b+72, l2, l, aj+86192, w)
	a = m.M
	if ak < w {
		goto b
	}
	goto m
g:
	if l2 != 2 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ae = m.G1
	af = Fn7464(m, l3, B, b+56, t, b+72, l2, l, ae+86192, t)
	a = m.M
	if af < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto h
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto r
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto y
	}
	goto e
s:
	at = m.Env.PyObject_GetAttr(m, f, L)
	a = m.M
	c = at
	goto t
i:
	Fn7317(m, c)
	a = m.M
	S = m.G1
	Fn7346(m, S+86103, 269, S+1454)
	a = m.M
	g = 0
	goto k
u:
	i = av
	goto v
}
func Fn7727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	at = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[161])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+104387, b)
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
	Fn7649(m, ac+75466, 61, ac+1729)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+104387, b+32)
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
	l = Fn7728(m, e, f, g)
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
	ak = Fn7715(m, l3, F, b+64, y, b+80, l2, j, aj+77019, y)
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
	af = Fn7715(m, l3, F, b+64, u, b+80, l2, j, ae+77019, u)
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
func Fn8444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ag, b, ah, w, x, B, y, ai, aj, g, q, ak, al, am, r int32
	var C, c, an, D, ao, E, ap, s, aq, ar, as, F, G, at, d, t int32
	var H, I, au, z, av, k, J, K, aw, ax, ay, L, h, N, O, P int32
	var Q, az, R, aA, S, aB, aC, i, T, U, V, aD, u, aE, aF, v int32
	var aG, aH, l, j, W, X, e, f, Y, Z, aa, ab, ac, n, o, ad int32
	var ae, af, p int32
	var aI int64
	_, _ = am, as
	A = 0
	ag = m.G0
	b = ag - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	ah = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	if l3 == A {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 47989
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104795
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, s+104387, b)
	a = m.M
b:
	af = m.G1
	Fn8287(m, af+47802, 216, af+1665)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
h:
	t = 217
	H = 0
	if d != 0 {
		goto p
	}
	e = 0
	f = t
a:
	Fn8256(m, e)
	a = m.M
	Y = m.G1
	Fn8287(m, Y+47802, f, Y+1665)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z != 0 {
		n = Z
		o = H
		goto d
	}
	p = H
	goto c
q:
	at = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	d = at
	goto h
r:
	if g == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
e:
	an = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[163])))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if E == 0 {
		goto q
	}
	ap = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	d = ap
	goto h
f:
	if l2 != 1 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto e
g:
	y = 0
	ai = m.G1
	aj = Fn8405(m, l3, l1+l2<<2, b+56, y, b+52, l2, w, ai+47989, y)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj < y {
		goto r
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 47989
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104795
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, q+104387, b+32)
	a = m.M
	goto b
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = B + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto g
d:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		p = o
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = o
	goto c
i:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		n = c
		o = aa
		goto d
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	n = c
	o = ac
	goto d
p:
	I = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[164])))
	z = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[165])))
	av = *(*int32)(unsafe.Add(a, uint32(z)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, au, z, av)
	a = m.M
	if k == 0 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		h = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	h = k
j:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if d == h {
		goto i
	}
	az = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[166])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if S == 0 {
		goto v
	}
	aB = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	i = aB
w:
	T = 0
	if i == T {
		e = T
		f = t
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aD = m.G5
	if i == aD {
		goto i
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	v = 218
	aG = m.G26
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	l = Fn8274(m, aH, b+60, -2147483647, u)
	a = m.M
	if l == u {
		e = u
		f = v
		goto a
	}
	j = 0
	Fn8322(m, l, j, j, j)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		e = j
		f = v
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		e = j
		f = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = j
	f = v
	goto a
u:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto x
	}
	aw = m.G17
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_GivenExceptionMatches(m, K, ax)
	a = m.M
	if ay == 0 {
		e = d
		f = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	L = Fn8290(m, z)
	a = m.M
	if L == 0 {
		e = d
		f = t
		goto a
	}
	h = L
	goto j
v:
	aC = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	i = aC
	goto w
}
func Fn8767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, Y, b, Z, t, u, B, v, aa, ab, g, o, ac, ad, ae, p int32
	var C, d, D, E, q, af, ag, ah, F, G, h, ai, aj, c, w, ak int32
	var x, H, I, al, am, an, ao, ap, aq, ar, as, at, au, av, r, aw int32
	var y, J, ax, ay, k, z, K, L, s, az, aA, l, N, O, i, P int32
	var Q, e, f, aB, R, S, T, U, j, V, W, X, n int32
	var aC int64
	_, _ = ae, ah
	A = 0
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	Z = m.G1
	aC = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	if l3 == A {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 49021
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 104795
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, q+104387, b)
	a = m.M
b:
	X = m.G1
	Fn8637(m, X+49004, 98, X+2181)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
e:
	if d == 0 {
		n = j
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		n = j
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		n = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = j
	goto c
n:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		j = S
		goto e
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	j = U
	goto e
a:
	Fn8603(m, e)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn8603(m, aB)
	a = m.M
	R = m.G1
	Fn8637(m, R+49004, f, R+2181)
	a = m.M
	j = D
	goto e
o:
	if E < 2 {
		goto n
	}
	h = 100
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[169])))
	c = Fn8622(m, aj)
	a = m.M
	if c != 0 {
		goto p
	}
	e = 0
	f = h
	goto a
q:
	if g == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	E = m.Env.PyObject_Size(m, d)
	a = m.M
	if E != -1 {
		goto o
	}
	e = 0
	f = 99
	goto a
f:
	if l2 != 1 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		d = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	d = p
	goto d
g:
	v = 0
	aa = m.G1
	ab = Fn8768(m, l3, l1+l2<<2, b+64, v, b+60, l2, t, aa+49021, v)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab < v {
		goto q
	}
	if l2 != 0 {
		d = g
		goto d
	}
	if g != 0 {
		d = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 49021
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 104795
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, o+104387, b+32)
	a = m.M
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < B {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto g
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = m.G25
	if w != ak {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		I = x
		goto t
	}
	H = x + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	I = H
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	y = I
u:
	if 1073741823 < y {
		goto h
	}
	J = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[171])))
	k = Fn8769(m, b+76, ay)
	a = m.M
	if k != 0 {
		goto v
	}
	e = 0
	f = h
	goto a
s:
	al = m.G24
	if w != al {
		goto w
	}
	am = m.G24
	an = *(*int32)(unsafe.Add(a, uint32(am)+44))
	ao = m.T0[an].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = ao
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	if r == 0 {
		e = c
		f = h
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	y = aw
	goto u
w:
	ap = m.G23
	if w == ap {
		aq = m.G23
		ar = *(*int32)(unsafe.Add(a, uint32(aq)+44))
		as = m.T0[ar].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		r = as
		goto i
	}
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[170])))
	av = m.Env.PyObject_Format(m, c, au)
	a = m.M
	r = av
	goto i
v:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	az = m.G26
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	l = Fn8623(m, aA, b+68, -2147483647, s)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if l == 0 {
		e = s
		f = h
		goto a
	}
	i = 0
	Fn8672(m, l, i, i, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		e = i
		f = h
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		e = i
		f = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = i
	f = h
	goto a
}
func Fn8788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, e, am, t, an, u, v, w, ao, x, y int32
	var ap, aq, z, ar, A, B, as, at, C, au, D, E, av, aw, F, G int32
	var ax, H, ay, I, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, b int32
	var aM, aN, K, f, aO, L, g, aP float64
	_, _ = ak, aJ
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G23
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G23
	if d != P {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, aN))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	al = m.G24
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G24
	if e != am {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = an * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G24
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G23
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aO))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G34
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G34
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G34
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto t
	}
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ac)
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+104640, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aK = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aK
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	ax = m.G34
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G34
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G34
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G34
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto v
	}
	aB = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+104640, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G23
	if e != at {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = au * (1 - C&3)
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto y
	}
	b = l1
	goto a
h:
	ar = m.G24
	A = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	as = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = as
	goto a
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto z
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ao * (1 - w&3)
	if x != 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto B
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
A:
	ap = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ap
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aP))
	a = m.M
	b = aw
	goto a
x:
	g = base.F64_convert_i32_s(D)
	goto g
w:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
u:
	aL = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aL
	goto a
}
func Fn8824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	at = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[173])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 80114
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+104387, b)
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
	Fn8637(m, ac+80087, 374, ac+2181)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 80114
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+104387, b+32)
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
	l = Fn8825(m, e, f, g)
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
	ak = Fn8768(m, l3, F, b+64, y, b+80, l2, j, aj+80114, y)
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
	af = Fn8768(m, l3, F, b+64, u, b+80, l2, j, ae+80114, u)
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
func Fn9048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, e, am, t, an, u, v, w, ao, x, y int32
	var ap, aq, z, ar, A, B, as, at, C, au, D, E, av, aw, F, G int32
	var ax, H, ay, I, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, b int32
	var aM, aN, K, f, aO, L, g, aP float64
	_, _ = ak, aJ
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G23
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G23
	if d != P {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, aN))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	al = m.G24
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G24
	if e != am {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = an * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G24
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G23
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aO))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G34
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G34
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G34
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto t
	}
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ac)
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+104640, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aK = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aK
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	ax = m.G34
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G34
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G34
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G34
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto v
	}
	aB = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+104640, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G23
	if e != at {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = au * (1 - C&3)
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto y
	}
	b = l1
	goto a
h:
	ar = m.G24
	A = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	as = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = as
	goto a
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto z
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ao * (1 - w&3)
	if x != 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto B
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
A:
	ap = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ap
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aP))
	a = m.M
	b = aw
	goto a
x:
	g = base.F64_convert_i32_s(D)
	goto g
w:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
u:
	aL = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aL
	goto a
}
func Fn9088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ac, b, ad, p, q, z, r, ae, af, e, k, ag, ah, ai, l int32
	var A, s, B, aj, t, ak, g, C, n, al, am, an, D, E, F, ao int32
	var ap, aq, G, d, ar, as, u, v, H, I, J, K, f, L, h, N int32
	var w, c, O, P, Q, R, S, at, au, T, U, x, V, W, X, Y int32
	var i, o, Z, aa, ab, j int32
	var av int64
	_, _ = ai, an
	y = 0
	ac = m.G0
	b = ac - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ad = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	if l3 == y {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 39963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104795
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+104387, b)
	a = m.M
a:
	ab = m.G1
	Fn8910(m, ab+39890, 430, ab+1306)
	a = m.M
	j = 0
b:
	m.G0 = b + 64
	return j
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		j = i
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		j = i
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		j = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = i
	goto b
c:
	Y = m.G1
	Fn8910(m, Y+39890, 432, Y+1306)
	a = m.M
	i = 0
	goto j
d:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = m.G22
	if ar == as {
		goto o
	}
	f = 0
	L = b + 60
	h = d
	N = -2147483648
p:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = Fn8906(m, h, L, N, w)
	a = m.M
	if f == w {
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
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if c == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	T = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto f
	}
	x = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		W = x
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V
r:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if T != 0 {
		i = T
		goto j
	}
	goto c
s:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto t
	}
	ao = m.G17
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_GivenExceptionMatches(m, F, ap)
	a = m.M
	if aq == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	G = Fn8913(m, t)
	a = m.M
	if G == 0 {
		goto c
	}
	d = G
	goto d
u:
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
	aj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[175])))
	t = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[176])))
	ak = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aj, t, ak)
	a = m.M
	if g == 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		d = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
	d = g
	goto d
h:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	s = l
	goto g
i:
	r = 0
	ae = m.G1
	af = Fn9038(m, l3, l1+l2<<2, b+56, r, b+52, l2, p, ae+39963, r)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af < r {
		goto u
	}
	if l2 != 0 {
		s = e
		goto g
	}
	if e != 0 {
		s = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 39963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104795
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+104387, b+32)
	a = m.M
	goto a
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto i
o:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
x:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
y:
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
	f = v
	L = b + 56
	h = u
	N = 1
	goto p
}
func Fn9206(m *base.Module) int32 {
	a := m.M
	var N, b, p, O, q, h, P, Q, r, k, R, S, s, d, T, U int32
	var V, W, t, u, X, v, g, Y, Z, aa, w, x, ab, y, e, ac int32
	var ad, ae, af, z, c, ag, ah, ai, aj, ak, al, am, an, A, i, ao int32
	var ap, aq, B, l, ar, as, C, n, at, au, D, j, av, aw, ax, E int32
	var f, ay, az, aA, aB, aC, F, G, aD, H, o, aE, aF, I, aG, aH int32
	var J, aI, aJ, K, L int32
	var aK, aL, aM, aN int64
	N = m.G0
	b = N - 32
	m.G0 = b
	p = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[179]))) = q
	if q == 0 {
		goto a
	}
	h = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	aK = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	r = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183]))) = r
	if r == 0 {
		goto a
	}
	k = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	aL = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aL
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	t = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[190]))) = v
	if v == 0 {
		goto a
	}
	g = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	aM = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	w = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[191]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[193]))) = y
	if y == 0 {
		goto a
	}
	e = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	aN = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	z = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194]))) = z
	if z == 0 {
		goto a
	}
	c = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	A = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[203]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	B = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[207]))) = B
	if B == 0 {
		goto a
	}
	l = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	C = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[208]))) = C
	if C == 0 {
		goto a
	}
	n = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[211]))) = D
	if D == 0 {
		goto a
	}
	j = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	E = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213]))) = E
	if E == 0 {
		goto a
	}
	f = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	F = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[219]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	H = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[221]))) = H
	if H == 0 {
		goto a
	}
	o = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[224]))) = I
	if I == 0 {
		goto a
	}
	aG = m.G11
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = m.G1
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[225]))) = J
	if J == 0 {
		goto a
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = m.G1
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[226]))) = K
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
func Fn9433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9248(m, l0)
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
	Fn9428(m)
	a = m.M
	Fn9234(m, az+29050, 990, az+2736)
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
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[227])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[228])))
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
	aY = m.G22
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
	aq = Fn9244(m, o, ao, ap)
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
	aP = m.G27
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn9259(m, V, aQ)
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
	aN = m.G37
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
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+29677)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 99464
		aG = m.G35
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+5851, d)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G37
	if p == aJ {
		goto z
	}
	aK = m.G32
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
	aU = m.G17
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
	aj = Fn9237(m, C)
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
func Fn9454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aa, b, ab, q, r, x, ac, ad, e, k, ae, af, ag, l, y int32
	var s, z, ah, t, ai, g, A, n, aj, ak, al, B, C, D, am, an int32
	var ao, E, c, ap, F, aq, G, ar, as, d, o, H, at, au, u, v int32
	var I, J, K, L, h, f, N, O, P, av, aw, Q, R, S, T, U int32
	var V, W, i, p, X, Y, Z, j int32
	var ax int64
	_, _ = ag, al
	w = 0
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	ab = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	if l3 == w {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 51293
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104795
	aj = m.G13
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+104387, b)
	a = m.M
a:
	Z = m.G1
	Fn9234(m, Z+51219, 1150, Z+2736)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		j = i
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		j = i
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = i
	goto c
b:
	W = m.G1
	Fn9234(m, W+51219, 1154, W+2736)
	a = m.M
	i = 0
	goto i
d:
	ap = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[231])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if G == 0 {
		goto o
	}
	ar = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	d = ar
p:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto q
	}
	if 1073741823 < o {
		goto j
	}
	H = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = m.G22
	if at == au {
		goto r
	}
	h = d
	f = 0
	N = b + 64 | 4
	O = -2147483645
s:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	P = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	Q = Fn9244(m, h, N, O)
	a = m.M
	if f == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if Q == 0 {
		goto b
	}
	i = Q
	goto i
t:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto u
	}
	am = m.G17
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, D, an)
	a = m.M
	if ao == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	E = Fn9237(m, t)
	a = m.M
	if E == 0 {
		goto b
	}
	c = E
	goto d
v:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
f:
	z = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[227])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[230])))
	ai = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ah, t, ai)
	a = m.M
	if g == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	c = g
	goto d
g:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	s = l
	goto f
h:
	ac = m.G1
	ad = Fn9374(m, l3, l1+l2<<2, b+64, b+60, l2, q, ac+51293)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad < 0 {
		goto v
	}
	if l2 != 0 {
		s = e
		goto f
	}
	if e != 0 {
		s = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 51293
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104795
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+104387, b+32)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto h
o:
	as = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	d = as
	goto p
q:
	if 1073741823 < o {
		goto b
	}
	V = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
r:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
z:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	h = u
	f = v
	N = b + 64
	O = 4
	goto s
}
