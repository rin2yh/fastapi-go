//go:build !arm64 && !amd64

package p117

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p116"
	"math"
	"unsafe"
)

func Fn1168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, Z, b, aa, r, s, x, t, ab, ac, c, k, ad, ae, af, l int32
	var y, f, z, n, A, ag, B, C, d, ah, o, ai, aj, ak, D, E int32
	var al, F, G, H, I, J, e, K, am, g, an, ao, ap, aq, ar, h int32
	var L, N, O, as, at, P, Q, R, i, S, T, U, V, u, W, p int32
	var q, X, Y, j int32
	var au, v int64
	_, _, _ = af, ah, ak
	w = 0
	Z = m.G0
	b = Z - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	aa = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 76995
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, o+88888, b)
	a = m.M
a:
	J = m.G1
	Fn956(m, J+76670, 467, J+1451)
	a = m.M
	j = 0
b:
	m.G0 = b + 64
	return j
h:
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		j = q
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		j = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
	goto b
c:
	V = m.G1
	Fn956(m, V+76670, 468, V+1451)
	a = m.M
	u = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W == u {
		j = u
		goto b
	}
	p = W
	q = u
	goto h
d:
	S = m.G1
	Fn956(m, S+22028, 468, S+1451)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
o:
	am = m.G2
	g = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	h = Fn1139(m, an, am+471, ao, e, ap, aq, ar)
	a = m.M
	if h == 0 {
		i = e
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	P = Fn949(m, at, b+60, -2147483647, O)
	a = m.M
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
	if P == 0 {
		goto c
	}
	p = f
	q = P
	goto h
l:
	al = *(*int32)(unsafe.Add(a, uint32(n)+152))
	F = m.T0[al].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if F != 0 {
		e = F
		goto i
	}
	G = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		i = G
		goto d
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	i = I
	goto d
p:
	if c == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
e:
	z = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[1])))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2])))
	if A < 1 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ag != 28 {
		goto l
	}
	B = m.G1
	C = A + -1
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2]))) = C
	d = *(*int32)(unsafe.Add(a, uint32(B+759572+C<<2)+2940))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(d))) = v
	ah = m.Env.PyObject_Init(m, d, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	e = d
	goto i
f:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	f = l
	goto e
g:
	t = 0
	ab = m.G1
	ac = Fn1094(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ab+76995, t)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac < t {
		goto p
	}
	if l2 != 0 {
		f = c
		goto e
	}
	if c != 0 {
		f = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 76995
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, k+88888, b+32)
	a = m.M
	goto a
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto g
}
func Fn2007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 48355
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p + 18628
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, p+88888, c)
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
	m.Env.PyErr_SetString(m, aD, aB+33398)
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
	Fn1783(m, Y+48329, 5014, Y+2303)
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
func Fn2112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, W, b, X, q, r, u, Y, Z, f, i, aa, ab, ac, j, v int32
	var c, ad, w, ae, x, af, k, ag, ah, ai, y, z, aj, e, l, ak int32
	var al, A, n, B, am, C, an, D, ao, ap, d, E, F, G, aq, ar int32
	var o, H, s, I, J, K, L, N, O, P, Q, R, g, S, h, T int32
	var U, V, p int32
	var as int64
	_, _ = ac, ai
	t = 0
	W = m.G0
	b = W - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	X = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	if l3 == t {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 89434
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+88888, b)
	a = m.M
a:
	V = m.G1
	Fn2054(m, V+45625, 90, V+1208)
	a = m.M
	p = 0
d:
	m.G0 = b + 64
	return p
i:
	l = 94
	if e == 0 {
		g = l
		goto b
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[11])))
	A = m.Env.PyObject_HasAttrWithError(m, e, al)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if A == -1 {
		goto n
	}
	if 1073741823 < n {
		goto j
	}
	B = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if A == 0 {
		goto e
	}
	am = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[10])))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if D == 0 {
		goto o
	}
	ao = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = ao
p:
	E = 95
	if d == 0 {
		g = E
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
q:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	o = m.Env.PyObject_VectorcallMethod(m, ar, b+56, int32(-2147483647), G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto f
	}
	s = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		J = s
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto f
	}
	J = I
r:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if o == 0 {
		g = E
		goto b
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
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		h = O
		goto k
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	h = Q
k:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		p = h
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		p = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = h
	goto d
s:
	aj = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	e = aj
	goto i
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
c:
	ad = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[10])))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if x == 0 {
		goto s
	}
	af = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	e = af
	goto i
g:
	if l2 != 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
	c = j
	goto c
h:
	Y = m.G1
	Z = Fn2100(m, l3, l1+l2<<2, b+56, b+52, l2, q, Y+46041)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z < 0 {
		goto t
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 89434
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, i+88888, b+32)
	a = m.M
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = u + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
b:
	S = m.G1
	Fn2054(m, S+45625, g, S+1208)
	a = m.M
	h = 0
	goto k
n:
	if 1073741823 < n {
		g = l
		goto b
	}
	R = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = l
	goto b
o:
	ap = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = ap
	goto p
}
func Fn2119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, W, b, X, q, r, u, Y, Z, f, i, aa, ab, ac, j, v int32
	var c, ad, w, ae, x, af, k, ag, ah, ai, y, z, aj, e, l, ak int32
	var al, A, n, B, am, C, an, D, ao, ap, d, E, F, G, aq, ar int32
	var o, H, s, I, J, K, L, N, O, P, Q, R, g, S, h, T int32
	var U, V, p int32
	var as int64
	_, _ = ac, ai
	t = 0
	W = m.G0
	b = W - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	X = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	if l3 == t {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 89434
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+88888, b)
	a = m.M
a:
	V = m.G1
	Fn2054(m, V+45570, 159, V+1208)
	a = m.M
	p = 0
d:
	m.G0 = b + 64
	return p
i:
	l = 163
	if e == 0 {
		g = l
		goto b
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[11])))
	A = m.Env.PyObject_HasAttrWithError(m, e, al)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if A == -1 {
		goto n
	}
	if 1073741823 < n {
		goto j
	}
	B = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if A == 0 {
		goto e
	}
	am = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[10])))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if D == 0 {
		goto o
	}
	ao = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = ao
p:
	E = 164
	if d == 0 {
		g = E
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
q:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	o = m.Env.PyObject_VectorcallMethod(m, ar, b+56, int32(-2147483647), G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto f
	}
	s = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		J = s
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto f
	}
	J = I
r:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if o == 0 {
		g = E
		goto b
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
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		h = O
		goto k
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	h = Q
k:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		p = h
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		p = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = h
	goto d
s:
	aj = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	e = aj
	goto i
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
c:
	ad = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[10])))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if x == 0 {
		goto s
	}
	af = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	e = af
	goto i
g:
	if l2 != 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
	c = j
	goto c
h:
	Y = m.G1
	Z = Fn2100(m, l3, l1+l2<<2, b+56, b+52, l2, q, Y+46041)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z < 0 {
		goto t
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 89434
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, i+88888, b+32)
	a = m.M
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = u + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
b:
	S = m.G1
	Fn2054(m, S+45570, g, S+1208)
	a = m.M
	h = 0
	goto k
n:
	if 1073741823 < n {
		g = l
		goto b
	}
	R = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = l
	goto b
o:
	ap = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = ap
	goto p
}
func Fn2208(m *base.Module, l0 int32) float64 {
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
	ba = Fn2226(m, l0)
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
func Fn2285(m *base.Module, l0 int32) {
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
	if ah != af+1199 {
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
	s = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[12])))
	if 7 < s {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if ak != 76 {
		goto s
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[12]))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(ab+773492+s<<2+3460))) = l0
	return
r:
	return
s:
	al = *(*int32)(unsafe.Add(a, uint32(aa)+160))
	m.T0[al].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto r
}
func Fn2453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2230(m, l0)
	a = m.M
	D = q
	goto i
a:
	Fn2183(m, i)
	a = m.M
	Fn2183(m, h)
	a = m.M
	C = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aN == C {
		q = C
		goto b
	}
	al = m.G1
	Fn2462(m)
	a = m.M
	Fn2215(m, al+22065, 1424, al+741)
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
	aB = m.G20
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
	aG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[13])))
	z = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[14])))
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
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.Env.PyErr_SetString(m, ar, ap+22475)
	a = m.M
	B = r
	goto f
w:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(k))) = E + 82728
		as = m.G42
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		au = m.Env.PyErr_Format(m, at, E+6390, k)
		a = m.M
		F = 0
		h = F
		i = F
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = m.G20
	if G == av {
		goto x
	}
	aw = m.G21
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
	aD = m.G37
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = Fn2241(m, R, aE)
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
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_GivenExceptionMatches(m, ac, aJ)
	a = m.M
	if aK == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	ad = Fn2218(m, z)
	a = m.M
	if ad != 0 {
		f = ad
		goto l
	}
	goto e
	goto e
}
func Fn2468(m *base.Module, l0 int32, l1 int32) int32 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
	o = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 49855
	ak = m.G19
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, w+48262, b)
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
	Fn2215(m, ac+5599, 1891, ac+741)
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
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_GivenExceptionMatches(m, u, ah)
	a = m.M
	if ai == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
n:
	v = Fn2218(m, o)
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 40323
		an = m.G19
		ao = *(*int32)(unsafe.Add(a, uint32(an)))
		ap = m.Env.PyErr_Format(m, ao, x+48262, b+16)
		a = m.M
		h = c
		f = 0
		goto a
	}
	aq = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[16])))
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
	av = m.G28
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
	i = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[17])))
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
func Fn2601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, D, b, E, l, n, p, F, G, e, h, H, I, J, i, q int32
	var d, K, r, L, s, N, j, O, P, Q, t, u, R, c, S, T int32
	var v, U, w, V, W, X, Y, f, x, y, z, g, A, B, C, k int32
	var Z int64
	_, _ = J, Q
	o = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	E = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	if l3 == o {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 8731
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 89434
	O = m.G13
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+88888, b)
	a = m.M
a:
	C = m.G1
	Fn2503(m, C+8698, 311, C+2152)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if c == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = m.G20
	if S != T {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v <= U>>1 {
		goto m
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V+w<<2)))
	f = W
i:
	if f == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		g = f
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		g = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		k = g
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = g
	goto c
n:
	R = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = R
	goto g
o:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	K = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[19])))
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if s == 0 {
		goto n
	}
	N = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = N
	goto g
e:
	if l2 != 1 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		d = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	d = i
	goto b
f:
	F = m.G1
	G = Fn2558(m, l3, l1+l2<<2, b+64, b+76, l2, l, F+8731)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < 0 {
		goto o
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 8731
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 89434
	H = m.G13
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+88888, b+32)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn2493(m, c)
	a = m.M
	z = m.G1
	Fn2503(m, z+8698, 312, z+2152)
	a = m.M
	g = 0
	goto d
l:
	Y = Fn2603(m, c)
	a = m.M
	f = Y
	goto i
m:
	X = Fn2602(m, c)
	a = m.M
	f = X
	goto i
}
func Fn2958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, b, af, u, v, c, d, j, w, x, k, ag, ah, y, z, A int32
	var l, n, o, B, C, p, D, q, ai, E, F, aj, ak, r, G, s int32
	var H, I, al, am, J, K, L, N, O, P, Q, R, S, t, T, e int32
	var an, ao, ap, aq, U, ar, f, V, W, X, as, Y, at, au, g, av int32
	var aw, ax, h, Z, aa, ab, ac, ad, i int32
	var ay int64
	_, _ = ap, ax
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	af = m.G1
	u = 1
	if u < l2 {
		goto j
	}
	v = u
k:
	c = m.Env.PyTuple_FromArray(m, l1+4, v+-1)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto b
	}
	if d == 0 {
		goto f
	}
	if l2 == 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
l:
	x = 1
	if l2 < x {
		goto n
	}
	k = x
o:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+87)))
	if ah&4 == 0 {
		goto p
	}
	y = 2
	z = l1 + l2<<(uint(y)%32)
	A = k << (uint(y) % 32)
	l = b + 64 + A
	n = 0
q:
	o = n << 2
	B = *(*int32)(unsafe.Add(a, uint32(l3+16+o)))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if C == 0 {
		goto r
	}
	p = l + 4
	D = C
	q = b + 72 + A
s:
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if ai == B {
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
	aj = m.G1
	ak = Fn2841(m, B, b+64, l, b+76, aj+57639)
	a = m.M
	switch ak + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto u
	}
g:
	I = n + 1
	if I != d {
		n = I
		goto q
	}
v:
	if 0 < l2 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = (1 - l2) & 7
	if K == 0 {
		Q = l2
		goto w
	}
	L = K
	N = l2
x:
	if J == 0 {
		goto h
	}
	O = N + 1
	P = L + -1
	if P != 0 {
		L = P
		N = O
		goto x
	}
	Q = O
w:
	if uint32(l2+6) < 7 {
		goto c
	}
	R = Q + -1
y:
	if J == 0 {
		goto h
	}
	S = R + 8
	if S != 0 {
		R = S
		goto y
	}
c:
	aq = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < U {
		goto z
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = U + 1
z:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	as = m.G5
	if 1073741823 < X {
		i = as
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	at = m.G5
	if Y != 0 {
		i = at
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	au = m.G5
	i = au
e:
	m.G0 = b + 80
	return i
j:
	v = l2
	goto k
a:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ad = m.G1
	Fn2755(m, ad+57600, 924, ad+1948)
	a = m.M
	i = 0
	goto e
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 57639
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 89434
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, g+88888, b+32)
	a = m.M
	goto b
f:
	if l2 < 1 {
		goto A
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = T + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	goto c
n:
	k = l2
	goto o
p:
	al = m.G1
	am = Fn2842(m, l3, b+64, b+72, k, d, al+57639, 1)
	a = m.M
	if am < 0 {
		goto b
	}
	goto v
u:
	s = *(*int32)(unsafe.Add(a, uint32(z+o)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	goto g
t:
	r = *(*int32)(unsafe.Add(a, uint32(z+o)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 57639
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 89434
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, e+88888, b)
	a = m.M
	goto a
}
func Fn3770(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, i, e, aj, v, k, q, ak, al, am, an, l, ao, ap, aq, ar int32
	var as, at, B, C, D, j, E, F, b, w, au, av, aw, n, x, G int32
	var ax, ay, az, H, aA, aB, aC, I, aD, J, aE, o, K, L, g, aF int32
	var aG, aH, aI, r, N, O, P, Q, R, aJ, aK, aL, y, S, T, U int32
	var V, s, W, h, z, X, aM, A, Y, Z, t, aa, aN, aO, aP, aQ int32
	var aR, u, ab, ac, ad, f, c, d, ae, af, ag, ah, p int32
	ai = m.G0
	i = ai - 16
	m.G0 = i
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto p
	}
	p = -1
c:
	m.G0 = i + 16
	return p
p:
	aj = m.G1
	v = m.Env.PyObject_GetAttrString(m, l0, aj+79922)
	a = m.M
	if v != 0 {
		j = v
		goto h
	}
	k = 0
	q = -1
	ak = m.G4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_ExceptionMatches(m, al)
	a = m.M
	if am == k {
		c = q
		d = k
		goto b
	}
	an = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	l = m.Env.PyObject_GetAttrString(m, l0, an+68604)
	a = m.M
	if l != 0 {
		goto q
	}
	ao = m.G4
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_ExceptionMatches(m, ap)
	a = m.M
	if aq == 0 {
		c = q
		d = k
		goto b
	}
	ar = m.G1
	as = m.G3
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+79878)
	a = m.M
	c = q
	d = k
b:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if d == 0 {
		p = c
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		p = c
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		p = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = c
	goto c
h:
	E = 0
	F = m.Env.PySequence_GetItem(m, j, E)
	a = m.M
	if F == E {
		goto r
	}
	b = F
	w = 1
s:
	if v != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if av&16 == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aw == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = n & 32
	switch int32(uint32(n)>>2)&7 + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if x == 0 {
		goto v
	}
	if n&64 != 0 {
		goto w
	}
	I = 28
x:
	J = b + I
y:
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	o = aE
e:
	if o != 95 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
	R = m.Env.PySequence_GetItem(m, j, w)
	a = m.M
	if R != 0 {
		b = R
		w = w + 1
		goto s
	}
r:
	aJ = m.G24
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_ExceptionMatches(m, aK)
	a = m.M
	if aL != 0 {
		goto z
	}
	y = 1
j:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	U = 0
	V = -1
	if y != 0 {
		c = V
		d = U
		goto b
	}
	s = m.Env.PyDict_Items(m, e)
	a = m.M
	if s == 0 {
		c = V
		d = U
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if W < 1 {
		goto A
	}
	h = -1
	z = 0
	X = W
B:
	aM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aM+z)))
	if A == 0 {
		f = h
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if Y == 0 {
		f = h
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Z == 0 {
		f = h
		goto a
	}
	t = m.Env.PyUnicode_FromObject(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	if t == 0 {
		f = h
		goto a
	}
	aa = m.Env.PyUnicode_GetLength(m, t)
	a = m.M
	if 0 < aa {
		goto C
	}
	if aa < 0 {
		u = t
		goto l
	}
D:
	ad = X + -1
	if ad != 0 {
		z = z + 4
		X = ad
		goto B
	}
A:
	f = 0
a:
	c = f
	d = s
	goto b
q:
	B = m.Env.PyMapping_Keys(m, l)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto m
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if B == 0 {
		c = q
		d = k
		goto b
	}
	j = B
	goto h
E:
	y = int32(uint32(r) >> 31)
	goto j
d:
	g = m.Env.PyObject_GetAttr(m, l0, b)
	a = m.M
	if g != 0 {
		goto F
	}
	r = -1
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto o
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	if g == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if r != 0 {
		goto E
	}
	goto f
u:
	if x == 0 {
		goto G
	}
	if n&64 != 0 {
		goto H
	}
	H = 28
I:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b+H))))
	o = aA
	goto e
t:
	if x == 0 {
		goto J
	}
	if n&64 != 0 {
		goto K
	}
	G = 28
L:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+G))))
	o = ax
	goto e
J:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	o = az
	goto e
K:
	G = 20
	goto L
G:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	o = aC
	goto e
H:
	H = 20
	goto I
v:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = aD
	goto y
w:
	I = 20
	goto x
F:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = m.G9
	if aF == aG {
		aH = m.Env.PyDict_SetItem(m, e, b, g)
		a = m.M
		r = aH
		goto n
	}
	aI = m.Env.PyObject_SetItem(m, e, b, g)
	a = m.M
	r = aI
	goto n
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	y = 0
	goto j
l:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		f = h
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		f = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = h
	goto a
C:
	aN = m.G1
	m.Env.PyUnicode_InternInPlace(m, i+12)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[21])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = m.Env.PyObject_SetAttr(m, aO, aP, Z)
	a = m.M
	if -1 < aQ {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = aR
	goto l
}
func Fn3869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, Z, b, aa, s, t, y, ab, ac, e, k, ad, ae, af, l, z int32
	var c, f, ag, u, g, ah, A, v, n, ai, aj, ak, B, C, D, w int32
	var E, al, o, h, i, am, an, F, G, H, ao, I, ap, aq, ar, as int32
	var at, p, J, K, L, N, O, j, P, q, Q, R, S, T, U, V int32
	var d, W, X, Y, r int32
	var au int64
	_, _ = af, ak
	x = 0
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	aa = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == x {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 6199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 89434
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+88888, b)
	a = m.M
a:
	Y = m.G1
	Fn3775(m, Y+6192, 36, Y+1996)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
j:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = m.G26
	if am != an {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		j = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
	j = c
k:
	P = *(*int32)(unsafe.Add(a, uint32(f)+92))
	q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	if q == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	if h == 0 {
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
	if i == 0 {
		d = j
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		d = j
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		d = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = j
b:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		r = d
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		r = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = d
	goto d
o:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
p:
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
q:
	al = m.Env.PyException_GetTraceback(m, g)
	a = m.M
	o = g
	h = w
	i = al
	goto j
r:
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
c:
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(f)+92))
	u = ag
s:
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	if g == 0 {
		goto t
	}
	ah = m.G5
	if g != ah {
		goto o
	}
t:
	A = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if A != 0 {
		u = A
		goto s
	}
	v = 0
	o = v
	h = v
	i = v
	goto j
h:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		c = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	c = l
	goto c
i:
	ab = m.G1
	ac = Fn3859(m, l3, l1+l2<<2, b+64, b+76, l2, s, ab+6199)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac < 0 {
		goto r
	}
	if l2 != 0 {
		c = e
		goto c
	}
	if e != 0 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 6199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, k+88888, b+32)
	a = m.M
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto i
n:
	G = m.Env.PyNumber_Long(m, c)
	a = m.M
	if G != 0 {
		j = G
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if H != 0 {
		goto v
	}
	I = 0
w:
	ap = m.G13
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.G38
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = Fn3808(m, I, as, aq)
	a = m.M
	if at == 0 {
		goto x
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+88))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = J
	if p == J {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
y:
	Fn3868(m, f, h, o, i)
	a = m.M
	d = c
	goto b
v:
	ao = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = ao
	goto w
x:
	Fn3868(m, f, h, o, i)
	a = m.M
	O = m.G1
	Fn3775(m, O+6192, 41, O+1996)
	a = m.M
	d = 0
	goto b
}
func Fn3891(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, i, e, aj, v, k, q, ak, al, am, an, l, ao, ap, aq, ar int32
	var as, at, B, C, D, j, E, F, b, w, au, av, aw, n, x, G int32
	var ax, ay, az, H, aA, aB, aC, I, aD, J, aE, o, K, L, g, aF int32
	var aG, aH, aI, r, N, O, P, Q, R, aJ, aK, aL, y, S, T, U int32
	var V, s, W, h, z, X, aM, A, Y, Z, t, aa, aN, aO, aP, aQ int32
	var aR, u, ab, ac, ad, f, c, d, ae, af, ag, ah, p int32
	ai = m.G0
	i = ai - 16
	m.G0 = i
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto p
	}
	p = -1
c:
	m.G0 = i + 16
	return p
p:
	aj = m.G1
	v = m.Env.PyObject_GetAttrString(m, l0, aj+79922)
	a = m.M
	if v != 0 {
		j = v
		goto h
	}
	k = 0
	q = -1
	ak = m.G4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_ExceptionMatches(m, al)
	a = m.M
	if am == k {
		c = q
		d = k
		goto b
	}
	an = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	l = m.Env.PyObject_GetAttrString(m, l0, an+68604)
	a = m.M
	if l != 0 {
		goto q
	}
	ao = m.G4
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_ExceptionMatches(m, ap)
	a = m.M
	if aq == 0 {
		c = q
		d = k
		goto b
	}
	ar = m.G1
	as = m.G3
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+79878)
	a = m.M
	c = q
	d = k
b:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if d == 0 {
		p = c
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		p = c
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		p = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = c
	goto c
h:
	E = 0
	F = m.Env.PySequence_GetItem(m, j, E)
	a = m.M
	if F == E {
		goto r
	}
	b = F
	w = 1
s:
	if v != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if av&16 == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aw == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = n & 32
	switch int32(uint32(n)>>2)&7 + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if x == 0 {
		goto v
	}
	if n&64 != 0 {
		goto w
	}
	I = 28
x:
	J = b + I
y:
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	o = aE
e:
	if o != 95 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
	R = m.Env.PySequence_GetItem(m, j, w)
	a = m.M
	if R != 0 {
		b = R
		w = w + 1
		goto s
	}
r:
	aJ = m.G24
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_ExceptionMatches(m, aK)
	a = m.M
	if aL != 0 {
		goto z
	}
	y = 1
j:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	U = 0
	V = -1
	if y != 0 {
		c = V
		d = U
		goto b
	}
	s = m.Env.PyDict_Items(m, e)
	a = m.M
	if s == 0 {
		c = V
		d = U
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if W < 1 {
		goto A
	}
	h = -1
	z = 0
	X = W
B:
	aM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aM+z)))
	if A == 0 {
		f = h
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if Y == 0 {
		f = h
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Z == 0 {
		f = h
		goto a
	}
	t = m.Env.PyUnicode_FromObject(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	if t == 0 {
		f = h
		goto a
	}
	aa = m.Env.PyUnicode_GetLength(m, t)
	a = m.M
	if 0 < aa {
		goto C
	}
	if aa < 0 {
		u = t
		goto l
	}
D:
	ad = X + -1
	if ad != 0 {
		z = z + 4
		X = ad
		goto B
	}
A:
	f = 0
a:
	c = f
	d = s
	goto b
q:
	B = m.Env.PyMapping_Keys(m, l)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto m
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if B == 0 {
		c = q
		d = k
		goto b
	}
	j = B
	goto h
E:
	y = int32(uint32(r) >> 31)
	goto j
d:
	g = m.Env.PyObject_GetAttr(m, l0, b)
	a = m.M
	if g != 0 {
		goto F
	}
	r = -1
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto o
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	if g == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if r != 0 {
		goto E
	}
	goto f
u:
	if x == 0 {
		goto G
	}
	if n&64 != 0 {
		goto H
	}
	H = 28
I:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b+H))))
	o = aA
	goto e
t:
	if x == 0 {
		goto J
	}
	if n&64 != 0 {
		goto K
	}
	G = 28
L:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+G))))
	o = ax
	goto e
J:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	o = az
	goto e
K:
	G = 20
	goto L
G:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	o = aC
	goto e
H:
	H = 20
	goto I
v:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = aD
	goto y
w:
	I = 20
	goto x
F:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = m.G9
	if aF == aG {
		aH = m.Env.PyDict_SetItem(m, e, b, g)
		a = m.M
		r = aH
		goto n
	}
	aI = m.Env.PyObject_SetItem(m, e, b, g)
	a = m.M
	r = aI
	goto n
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	y = 0
	goto j
l:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		f = h
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		f = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = h
	goto a
C:
	aN = m.G1
	m.Env.PyUnicode_InternInPlace(m, i+12)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[23])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = m.Env.PyObject_SetAttr(m, aO, aP, Z)
	a = m.M
	if -1 < aQ {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = aR
	goto l
}
func Fn3973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, N, b, O, o, p, r, P, Q, g, j, R, S, T, k, s int32
	var d, t, u, U, V, c, v, w, W, X, Y, Z, l, aa, ab, ac int32
	var x, y, z, A, h, B, C, D, ad, ae, f, E, F, i, G, H int32
	var I, e, J, K, L, n int32
	var af int64
	_, _ = T, ac
	q = 0
	N = m.G0
	b = N - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	O = m.G1
	af = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	if l3 == q {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 62335
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 89434
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+88888, b)
	a = m.M
b:
	L = m.G1
	Fn3895(m, L+62314, 82, L+820)
	a = m.M
	n = 0
e:
	m.G0 = b + 64
	return n
a:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		n = e
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		n = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = e
	goto e
c:
	I = m.G1
	Fn3895(m, I+62314, 82, I+820)
	a = m.M
	e = 0
	goto a
o:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == 0 {
		goto p
	}
	if 1073741823 < h {
		goto i
	}
	B = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
q:
	D = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, ae, b+56, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 1
	if i == 1073741823 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if i != 0 {
		e = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = f
	goto a
r:
	z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if z < 0 {
		goto o
	}
	A = z
	goto h
s:
	if g == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
t:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, V, b+56, int32(-2147483647), u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto k
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto c
	}
	W = m.G11
	if c == W {
		goto l
	}
	X = m.G12
	if c == X {
		goto l
	}
	Y = m.G5
	if c != Y {
		goto r
	}
l:
	Z = m.G11
	A = base.B2i32(c == Z)
	goto h
f:
	if l2 != 1 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		d = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	d = k
	goto d
g:
	P = m.G1
	Q = Fn3974(m, l3, l1+l2<<2, b+56, b+52, l2, o, P+62335)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q < 0 {
		goto s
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 62335
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 89434
	R = m.G13
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, j+88888, b+32)
	a = m.M
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < r {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = r + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto g
p:
	if 1073741823 < h {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	goto a
}
func Fn3979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, N, b, O, o, p, r, P, Q, g, j, R, S, T, k, s int32
	var d, t, u, U, V, c, v, w, W, X, Y, Z, l, aa, ab, ac int32
	var x, y, z, A, h, B, C, D, ad, ae, f, E, F, i, G, H int32
	var I, e, J, K, L, n int32
	var af int64
	_, _ = T, ac
	q = 0
	N = m.G0
	b = N - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	O = m.G1
	af = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	if l3 == q {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 82712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 89434
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+88888, b)
	a = m.M
b:
	L = m.G1
	Fn3895(m, L+82649, 87, L+820)
	a = m.M
	n = 0
e:
	m.G0 = b + 64
	return n
a:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		n = e
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		n = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = e
	goto e
c:
	I = m.G1
	Fn3895(m, I+82649, 87, I+820)
	a = m.M
	e = 0
	goto a
o:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == 0 {
		goto p
	}
	if 1073741823 < h {
		goto i
	}
	B = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
q:
	D = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, ae, b+56, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 1
	if i == 1073741823 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if i != 0 {
		e = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = f
	goto a
r:
	z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if z < 0 {
		goto o
	}
	A = z
	goto h
s:
	if g == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
t:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, V, b+56, int32(-2147483647), u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto k
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto c
	}
	W = m.G11
	if c == W {
		goto l
	}
	X = m.G12
	if c == X {
		goto l
	}
	Y = m.G5
	if c != Y {
		goto r
	}
l:
	Z = m.G11
	A = base.B2i32(c == Z)
	goto h
f:
	if l2 != 1 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		d = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	d = k
	goto d
g:
	P = m.G1
	Q = Fn3974(m, l3, l1+l2<<2, b+56, b+52, l2, o, P+82712)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q < 0 {
		goto s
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 82712
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 89434
	R = m.G13
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, j+88888, b+32)
	a = m.M
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < r {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = r + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto g
p:
	if 1073741823 < h {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	goto a
}
func Fn3980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, N, b, O, o, p, r, P, Q, g, j, R, S, T, k, s int32
	var d, t, u, U, V, c, v, w, W, X, Y, Z, l, aa, ab, ac int32
	var x, y, z, A, h, B, C, D, ad, ae, f, E, F, i, G, H int32
	var I, e, J, K, L, n int32
	var af int64
	_, _ = T, ac
	q = 0
	N = m.G0
	b = N - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	O = m.G1
	af = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	if l3 == q {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 82219
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 89434
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+88888, b)
	a = m.M
b:
	L = m.G1
	Fn3895(m, L+82168, 92, L+820)
	a = m.M
	n = 0
e:
	m.G0 = b + 64
	return n
a:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		n = e
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		n = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = e
	goto e
c:
	I = m.G1
	Fn3895(m, I+82168, 92, I+820)
	a = m.M
	e = 0
	goto a
o:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == 0 {
		goto p
	}
	if 1073741823 < h {
		goto i
	}
	B = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
q:
	D = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, ae, b+56, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 1
	if i == 1073741823 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if i != 0 {
		e = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = f
	goto a
r:
	z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if z < 0 {
		goto o
	}
	A = z
	goto h
s:
	if g == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
t:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, V, b+56, int32(-2147483647), u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto k
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto c
	}
	W = m.G11
	if c == W {
		goto l
	}
	X = m.G12
	if c == X {
		goto l
	}
	Y = m.G5
	if c != Y {
		goto r
	}
l:
	Z = m.G11
	A = base.B2i32(c == Z)
	goto h
f:
	if l2 != 1 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		d = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	d = k
	goto d
g:
	P = m.G1
	Q = Fn3974(m, l3, l1+l2<<2, b+56, b+52, l2, o, P+82219)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q < 0 {
		goto s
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 82219
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 89434
	R = m.G13
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, j+88888, b+32)
	a = m.M
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < r {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = r + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto g
p:
	if 1073741823 < h {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	goto a
}
func Fn3981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, N, b, O, o, p, r, P, Q, g, j, R, S, T, k, s int32
	var d, t, u, U, V, c, v, w, W, X, Y, Z, l, aa, ab, ac int32
	var x, y, z, A, h, B, C, D, ad, ae, f, E, F, i, G, H int32
	var I, e, J, K, L, n int32
	var af int64
	_, _ = T, ac
	q = 0
	N = m.G0
	b = N - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	O = m.G1
	af = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	if l3 == q {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 82116
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 89434
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+88888, b)
	a = m.M
b:
	L = m.G1
	Fn3895(m, L+82078, 97, L+820)
	a = m.M
	n = 0
e:
	m.G0 = b + 64
	return n
a:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		n = e
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		n = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = e
	goto e
c:
	I = m.G1
	Fn3895(m, I+82078, 97, I+820)
	a = m.M
	e = 0
	goto a
o:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == 0 {
		goto p
	}
	if 1073741823 < h {
		goto i
	}
	B = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
q:
	D = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, ae, b+56, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 1
	if i == 1073741823 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if i != 0 {
		e = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = f
	goto a
r:
	z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if z < 0 {
		goto o
	}
	A = z
	goto h
s:
	if g == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
t:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, V, b+56, int32(-2147483647), u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto k
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto c
	}
	W = m.G11
	if c == W {
		goto l
	}
	X = m.G12
	if c == X {
		goto l
	}
	Y = m.G5
	if c != Y {
		goto r
	}
l:
	Z = m.G11
	A = base.B2i32(c == Z)
	goto h
f:
	if l2 != 1 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		d = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	d = k
	goto d
g:
	P = m.G1
	Q = Fn3974(m, l3, l1+l2<<2, b+56, b+52, l2, o, P+82116)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q < 0 {
		goto s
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 82116
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 89434
	R = m.G13
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, j+88888, b+32)
	a = m.M
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < r {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = r + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto g
p:
	if 1073741823 < h {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	goto a
}
func Fn4177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	az = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[31])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = m.G38
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aA == az {
		goto r
	}
	F = 39158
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
	aD = m.G39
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
	aR = Fn4184(m, c)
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
	au = Fn4172(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if au != 1 {
		goto A
	}
	e = av
	goto a
r:
	F = 39186
	goto s
f:
	Fn4186(m, l1, l2, l3, 0)
	a = m.M
	goto z
y:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[31])))
	if ab != aT {
		goto B
	}
	ac = Fn4177(m, c, l1, l2, l3)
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
	Fn4173(m, l0)
	a = m.M
	goto f
B:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[32])))
	if ab == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn4177(m, aW, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		g = ad
		goto e
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[33])))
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
	p = Fn4180(m, j, b|4, ah+base.B2i32(l3 != 0)|-2147483648)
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
	a3 = Fn4185(m, a2, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = 0
	ap = Fn4172(m, l0, k, b+28, ao)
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
	Fn4175(m, ap, at, 0)
	a = m.M
	e = as
	goto a
A:
	Fn4175(m, au, av, 0)
	a = m.M
	e = l
	goto a
}
func Fn4321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[34])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G38
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto r
	}
	F = 39158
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
	aE = m.G39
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
	aS = Fn4327(m, c)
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
	av = Fn4316(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if av != 1 {
		goto A
	}
	e = aw
	goto a
r:
	F = 39186
	goto s
f:
	Fn4329(m, l1, l2, l3)
	a = m.M
	goto z
y:
	aT = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[34])))
	if ab != aU {
		goto B
	}
	ac = Fn4321(m, c, l1, l2, l3)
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
	Fn4317(m, l0)
	a = m.M
	goto f
B:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[35])))
	if ab == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn4321(m, aX, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		g = ad
		goto e
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[36])))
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
	p = Fn4294(m, j, b|4, ah+base.B2i32(l3 != ai)|-2147483648, ai)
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
	a4 = Fn4328(m, a3, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = 0
	aq = Fn4316(m, l0, k, b+28, ap)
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
	Fn4319(m, aq, au, 0)
	a = m.M
	e = at
	goto a
A:
	Fn4319(m, av, aw, 0)
	a = m.M
	e = l
	goto a
}
func Fn4593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, v, U, g, w, o, x, p, y, V, W, q, z, r, A int32
	var h, X, Y, Z, aa, ab, B, s, t, C, ac, D, E, u, c, d int32
	var ad, ae, af, ag, F, ah, ai, e, G, H, I, i, J, K, j, L int32
	var N, f, k, aj, ak, al, l, O, P, n, Q, R, S int32
	var am int64
	_, _ = Z, al
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	am = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	if l3 == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto i
	}
	w = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 5591
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 18628
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+88888, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	S = m.G1
	Fn4549(m, S+5485, 13, S+1018)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 5591
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 18628
	aj = m.G13
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+88888, b+32)
	a = m.M
	goto c
o:
	f = c + 2
	goto a
p:
	f = c + 3
	goto a
b:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ah = m.G59
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	e = Fn4542(m, ai, b+60, -2147483648)
	a = m.M
	if e == 0 {
		goto g
	}
	Fn4595(m, e, 0)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	I = m.G1
	Fn4549(m, I+5485, 14, I+1018)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
k:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if ac == 0 {
		f = s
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
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		f = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	f = c + 1
	goto a
l:
	aa = m.G1
	ab = Fn4594(m, l3, w, b+56, b+72, l2, g, aa+5591)
	a = m.M
	if ab < 0 {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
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
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	V = m.G1
	W = Fn4594(m, l3, w, b+56, b+72, l2, g, V+5591)
	a = m.M
	if W < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto j
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto p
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
func Fn4600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, v, U, g, w, o, x, p, y, V, W, q, z, r, A int32
	var h, X, Y, Z, aa, ab, B, s, t, C, ac, D, E, u, c, d int32
	var ad, ae, af, ag, F, ah, ai, e, G, H, I, i, J, K, j, L int32
	var N, f, k, aj, ak, al, l, O, P, n, Q, R, S int32
	var am int64
	_, _ = Z, al
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	am = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	if l3 == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto i
	}
	w = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 39596
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 18628
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+88888, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	S = m.G1
	Fn4549(m, S+39565, 16, S+1018)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 39596
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 18628
	aj = m.G13
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+88888, b+32)
	a = m.M
	goto c
o:
	f = c + 2
	goto a
p:
	f = c + 3
	goto a
b:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ah = m.G59
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	e = Fn4542(m, ai, b+60, -2147483648)
	a = m.M
	if e == 0 {
		goto g
	}
	Fn4595(m, e, 0)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	I = m.G1
	Fn4549(m, I+39565, 17, I+1018)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
k:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if ac == 0 {
		f = s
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
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		f = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	f = c + 1
	goto a
l:
	aa = m.G1
	ab = Fn4594(m, l3, w, b+56, b+72, l2, g, aa+39596)
	a = m.M
	if ab < 0 {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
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
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	V = m.G1
	W = Fn4594(m, l3, w, b+56, b+72, l2, g, V+39596)
	a = m.M
	if W < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto j
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto p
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
func Fn4603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	V = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	an = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[38])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 5591
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 18628
	Y = m.G13
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, i+88888, b)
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
	Fn4549(m, T+5354, 36, T+1018)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 5591
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 18628
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+88888, b+32)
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
	aj = m.G10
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
	ac = Fn4594(m, l3, x, b+56, b+72, l2, h, ab+5591)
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
	X = Fn4594(m, l3, x, b+56, b+72, l2, h, W+5591)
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
	Fn4549(m, J+5354, 37, J+1018)
	a = m.M
	f = 0
	goto g
}
func Fn4604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	V = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	an = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[38])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 39596
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 18628
	Y = m.G13
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, i+88888, b)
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
	Fn4549(m, T+39428, 39, T+1018)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 39596
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 18628
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+88888, b+32)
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
	aj = m.G10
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
	ac = Fn4594(m, l3, x, b+56, b+72, l2, h, ab+39596)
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
	X = Fn4594(m, l3, x, b+56, b+72, l2, h, W+39596)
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
	Fn4549(m, J+39428, 40, J+1018)
	a = m.M
	f = 0
	goto g
}
func Fn4605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	V = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	an = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[38])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 5591
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 18628
	Y = m.G13
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, i+88888, b)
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
	Fn4549(m, T+5308, 46, T+1018)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 5591
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 18628
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+88888, b+32)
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
	aj = m.G26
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
	ac = Fn4594(m, l3, x, b+56, b+72, l2, h, ab+5591)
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
	X = Fn4594(m, l3, x, b+56, b+72, l2, h, W+5591)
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
	Fn4549(m, J+5308, 47, J+1018)
	a = m.M
	f = 0
	goto g
}
func Fn4620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	V = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	an = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[38])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 39596
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 18628
	Y = m.G13
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, i+88888, b)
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
	Fn4549(m, T+39520, 75, T+1018)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 39596
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 18628
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+88888, b+32)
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
	aj = m.G10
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
	ac = Fn4594(m, l3, x, b+56, b+72, l2, h, ab+39596)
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
	X = Fn4594(m, l3, x, b+56, b+72, l2, h, W+39596)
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
	Fn4549(m, J+39520, 76, J+1018)
	a = m.M
	f = 0
	goto g
}
func Fn4666(m *base.Module, l0 int32, l1 int32) int32 {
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
	ai = m.G38
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 39158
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
	ak = Fn4681(m, e)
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
	al = m.G39
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn4670(m, l0, H, l1, I)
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
	ad = 7148
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 39186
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
	ao = m.G39
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G37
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
	ad = 7180
	goto t
}
func Fn4675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[39])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = m.G38
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aC == aB {
		goto r
	}
	G = 39158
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
	aF = m.G39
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
	aT = Fn4681(m, c)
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
	aw = Fn4670(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if aw != 1 {
		goto A
	}
	e = ax
	goto a
r:
	G = 39186
	goto s
f:
	Fn4683(m, l1, l2, l3)
	a = m.M
	goto z
y:
	ac = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[40])))
	if D == aU {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[39])))
	if D != aV {
		goto C
	}
B:
	ad = Fn4675(m, c, l1, l2, l3)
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
	Fn4671(m, l0)
	a = m.M
	goto f
C:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[41])))
	if D == aX {
		aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn4675(m, aY, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		g = ae
		goto e
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[42])))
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
	p = Fn4644(m, j, b|4, ai+base.B2i32(l3 != aj)|-2147483648, aj)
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
	a5 = Fn4682(m, a4, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = 0
	ar = Fn4670(m, l0, k, b+28, aq)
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
	Fn4673(m, ar, av, 0)
	a = m.M
	e = au
	goto a
A:
	Fn4673(m, aw, ax, 0)
	a = m.M
	e = l
	goto a
}
func Fn4681(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, b, w, h, x, y, z, A, B, C, D, j, E, e, f, k int32
	var l, F, G, H, d, i, I, n, o, p, q, c, g, r, s, t int32
	var u int32
	_ = H
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	w = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[40])))
	if h != x {
		z = m.G1
		A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[39])))
		if h != A {
			C = m.G1
			D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[41])))
			if h != D {
				F = m.G1
				G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[43])))
				H = m.Env.PyObject_GetOptionalAttr(m, l0, G, b+8)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if d != 0 {
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
					n = 0
					o = Fn4644(m, d, b+8|4, -2147483648, n)
					a = m.M
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
					p = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
					if o != 0 {
						c = n
					} else {
						c = -1
					}
				} else {
					i = 0
					I = m.Env.PyErr_Occurred(m)
					a = m.M
					if I == i {
						c = i
					} else {
						m.Env.PyErr_WriteUnraisable(m, l0)
						a = m.M
						c = i
					}
				}
			} else {
				j = 0
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
				E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				e = Fn4666(m, E, b+8)
				a = m.M
				f = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if f == j {
					c = e
				} else {
					k = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < k {
						c = e
					} else {
						l = k + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = l
						if l != 0 {
							c = e
						} else {
							m.Env.X_Py_Dealloc(m, f)
							a = m.M
							c = e
						}
					}
				}
			}
		} else {
			B = Fn4666(m, l0, b+4)
			a = m.M
			c = B
		}
	} else {
		y = Fn4666(m, l0, b+4)
		a = m.M
		c = y
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = s
			if s != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	t = -1
	if c == t {
		u = t
	} else {
		u = 0
	}
	return u
}
func Fn5044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	az = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[44])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = m.G38
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aA == az {
		goto r
	}
	F = 39158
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
	aD = m.G39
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
	aR = Fn5049(m, c)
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
	au = Fn5039(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if au != 1 {
		goto A
	}
	e = av
	goto a
r:
	F = 39186
	goto s
f:
	Fn5051(m, l1, l2, l3, 0)
	a = m.M
	goto z
y:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[44])))
	if ab != aT {
		goto B
	}
	ac = Fn5044(m, c, l1, l2, l3)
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
	Fn5040(m, l0)
	a = m.M
	goto f
B:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[45])))
	if ab == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn5044(m, aW, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		g = ad
		goto e
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[46])))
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
	p = Fn5017(m, j, b|4, ah+base.B2i32(l3 != 0)|-2147483648)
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
	a3 = Fn5050(m, a2, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = 0
	ap = Fn5039(m, l0, k, b+28, ao)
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
	Fn5042(m, ap, at, 0)
	a = m.M
	e = as
	goto a
A:
	Fn5042(m, au, av, 0)
	a = m.M
	e = l
	goto a
}
func Fn5078(m *base.Module, l0 int32) {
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
	if ah != af+2682 {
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
	s = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[47])))
	if 7 < s {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if ak != 80 {
		goto s
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[47]))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(ab+798356+s<<2+1148))) = l0
	return
r:
	return
s:
	al = *(*int32)(unsafe.Add(a, uint32(aa)+160))
	m.T0[al].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto r
}
func Fn5121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, W, b, X, p, q, s, Y, Z, d, i, aa, ab, ac, j, t int32
	var c, u, v, w, ad, x, ae, k, af, ag, ah, y, z, ai, A, B int32
	var aj, e, ak, C, al, D, am, an, E, F, G, ao, f, ap, H, aq int32
	var I, ar, as, J, K, L, N, O, P, l, n, Q, R, g, S, h int32
	var T, U, V, o int32
	var at int64
	_, _ = ac, ah
	r = 0
	W = m.G0
	b = W - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	X = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	if l3 == r {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 5750
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 89434
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+88888, b)
	a = m.M
a:
	V = m.G1
	Fn5010(m, V+5655, 92, V+1176)
	a = m.M
	o = 0
d:
	m.G0 = b + 64
	return o
g:
	B = 0
	if B <= A {
		goto m
	}
	g = 93
b:
	S = m.G1
	Fn5010(m, S+5655, g, S+1176)
	a = m.M
	h = B
h:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		o = h
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		o = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = h
	goto d
n:
	ai = m.Env.PyObject_SetAttr(m, c, w, v)
	a = m.M
	A = ai
	goto g
o:
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49])))
	w = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50])))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ad)+76))
	if x == 0 {
		goto n
	}
	ae = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, c, w, v)
	a = m.M
	A = ae
	goto g
e:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	c = j
	goto c
f:
	Y = m.G1
	Z = Fn5114(m, l3, l1+l2<<2, b+56, b+52, l2, p, Y+5750)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z < 0 {
		goto o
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 5750
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 89434
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, i+88888, b+32)
	a = m.M
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < s {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto f
m:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G41
	e = Fn5017(m, aj, b+60, -2147483648)
	a = m.M
	if e == 0 {
		g = 94
		goto b
	}
	ak = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[51])))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(al)+76))
	if D == 0 {
		goto q
	}
	am = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, c, C, e)
	a = m.M
	E = am
r:
	if 0 <= E {
		goto s
	}
	l = e
	n = 94
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		g = n
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = n
	goto b
q:
	an = m.Env.PyObject_SetAttr(m, c, C, e)
	a = m.M
	E = an
	goto r
s:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ao = m.G41
	f = Fn5017(m, ao, b+60, -2147483648)
	a = m.M
	if f == 0 {
		g = 95
		goto b
	}
	ap = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[52])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aq)+76))
	if I == 0 {
		goto u
	}
	ar = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, c, H, f)
	a = m.M
	J = ar
v:
	if 0 <= J {
		goto w
	}
	l = f
	n = 95
	goto t
u:
	as = m.Env.PyObject_SetAttr(m, c, H, f)
	a = m.M
	J = as
	goto v
w:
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
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		h = N
		goto h
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	h = P
	goto h
}
func Fn5287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	az = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[53])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = m.G38
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aA == az {
		goto r
	}
	F = 39158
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
	aD = m.G39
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
	aR = Fn5293(m, c)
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
	au = Fn5281(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if au != 1 {
		goto A
	}
	e = av
	goto a
r:
	F = 39186
	goto s
f:
	Fn5295(m, l1, l2, l3)
	a = m.M
	goto z
y:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[53])))
	if ab != aT {
		goto B
	}
	ac = Fn5287(m, c, l1, l2, l3)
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
	Fn5282(m, l0)
	a = m.M
	goto f
B:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[54])))
	if ab == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn5287(m, aW, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		g = ad
		goto e
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[55])))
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
	p = Fn5257(m, j, b|4, ah+base.B2i32(l3 != 0)|-2147483648)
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
	a3 = Fn5294(m, a2, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = 0
	ap = Fn5281(m, l0, k, b+28, ao)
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
	Fn5285(m, ap, at, 0)
	a = m.M
	e = as
	goto a
A:
	Fn5285(m, au, av, 0)
	a = m.M
	e = l
	goto a
}
func Fn5579(m *base.Module, l0 int32, l1 int32) int32 {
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
	ai = m.G38
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 39158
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
	ak = Fn5596(m, e)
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
	al = m.G39
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn5583(m, l0, H, l1, I)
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
	ad = 7148
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 39186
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
	ao = m.G39
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G37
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
	ad = 7180
	goto t
}
func Fn5589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[56])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G38
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto r
	}
	G = 39158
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
	aE = m.G39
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
	aS = Fn5596(m, c)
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
	av = Fn5583(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if av != 1 {
		goto A
	}
	e = aw
	goto a
r:
	G = 39186
	goto s
f:
	Fn5598(m, l1, l2, l3)
	a = m.M
	goto z
y:
	ac = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[57])))
	if D == aT {
		goto B
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[56])))
	if D != aU {
		goto C
	}
B:
	ad = Fn5589(m, c, l1, l2, l3)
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
	Fn5584(m, l0)
	a = m.M
	goto f
C:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[58])))
	if D == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn5589(m, aX, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		g = ae
		goto e
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[59])))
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
	p = Fn5592(m, j, b|4, ai+base.B2i32(l3 != 0)|-2147483648)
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
	a4 = Fn5597(m, a3, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = 0
	aq = Fn5583(m, l0, k, b+28, ap)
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
	Fn5587(m, aq, au, 0)
	a = m.M
	e = at
	goto a
A:
	Fn5587(m, av, aw, 0)
	a = m.M
	e = l
	goto a
}
func Fn5596(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, b, v, h, w, x, y, z, A, B, C, j, D, e, f, k int32
	var l, E, F, G, d, i, H, n, o, p, c, g, q, r, s, t int32
	_ = G
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	v = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[57])))
	if h != w {
		y = m.G1
		z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[56])))
		if h != z {
			B = m.G1
			C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[58])))
			if h != C {
				E = m.G1
				F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[60])))
				G = m.Env.PyObject_GetOptionalAttr(m, l0, F, b+8)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if d != 0 {
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
					n = Fn5592(m, d, b+8|4, -2147483648)
					a = m.M
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					o = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < o {
					} else {
						p = o + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = p
						if p != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
					if n != 0 {
						c = 0
					} else {
						c = -1
					}
				} else {
					i = 0
					H = m.Env.PyErr_Occurred(m)
					a = m.M
					if H == i {
						c = i
					} else {
						m.Env.PyErr_WriteUnraisable(m, l0)
						a = m.M
						c = i
					}
				}
			} else {
				j = 0
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
				D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				e = Fn5579(m, D, b+8)
				a = m.M
				f = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if f == j {
					c = e
				} else {
					k = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < k {
						c = e
					} else {
						l = k + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = l
						if l != 0 {
							c = e
						} else {
							m.Env.X_Py_Dealloc(m, f)
							a = m.M
							c = e
						}
					}
				}
			}
		} else {
			A = Fn5579(m, l0, b+4)
			a = m.M
			c = A
		}
	} else {
		x = Fn5579(m, l0, b+4)
		a = m.M
		c = x
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	s = -1
	if c == s {
		t = s
	} else {
		t = 0
	}
	return t
}
func Fn5890(m *base.Module, l0 int32, l1 int32) int32 {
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
	ai = m.G38
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 39158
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
	ak = Fn5906(m, e)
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
	al = m.G39
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn5894(m, l0, H, l1, I)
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
	ad = 7148
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 39186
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
	ao = m.G39
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G37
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
	ad = 7180
	goto t
}
func Fn5900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[61])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G38
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto r
	}
	G = 39158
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
	aE = m.G39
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
	aS = Fn5906(m, c)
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
	av = Fn5894(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if av != 1 {
		goto A
	}
	e = aw
	goto a
r:
	G = 39186
	goto s
f:
	Fn5908(m, l1, l2, l3)
	a = m.M
	goto z
y:
	ac = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[62])))
	if D == aT {
		goto B
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[61])))
	if D != aU {
		goto C
	}
B:
	ad = Fn5900(m, c, l1, l2, l3)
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
	Fn5895(m, l0)
	a = m.M
	goto f
C:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[63])))
	if D == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn5900(m, aX, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		g = ae
		goto e
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[64])))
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
	p = Fn5873(m, j, b|4, ai+base.B2i32(l3 != 0)|-2147483648)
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
	a4 = Fn5907(m, a3, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = 0
	aq = Fn5894(m, l0, k, b+28, ap)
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
	Fn5898(m, aq, au, 0)
	a = m.M
	e = at
	goto a
A:
	Fn5898(m, av, aw, 0)
	a = m.M
	e = l
	goto a
}
func Fn5906(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, b, v, h, w, x, y, z, A, B, C, j, D, e, f, k int32
	var l, E, F, G, d, i, H, n, o, p, c, g, q, r, s, t int32
	_ = G
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	v = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[62])))
	if h != w {
		y = m.G1
		z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[61])))
		if h != z {
			B = m.G1
			C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[63])))
			if h != C {
				E = m.G1
				F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[65])))
				G = m.Env.PyObject_GetOptionalAttr(m, l0, F, b+8)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if d != 0 {
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
					n = Fn5873(m, d, b+8|4, -2147483648)
					a = m.M
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					o = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < o {
					} else {
						p = o + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = p
						if p != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
					if n != 0 {
						c = 0
					} else {
						c = -1
					}
				} else {
					i = 0
					H = m.Env.PyErr_Occurred(m)
					a = m.M
					if H == i {
						c = i
					} else {
						m.Env.PyErr_WriteUnraisable(m, l0)
						a = m.M
						c = i
					}
				}
			} else {
				j = 0
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
				D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				e = Fn5890(m, D, b+8)
				a = m.M
				f = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if f == j {
					c = e
				} else {
					k = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < k {
						c = e
					} else {
						l = k + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = l
						if l != 0 {
							c = e
						} else {
							m.Env.X_Py_Dealloc(m, f)
							a = m.M
							c = e
						}
					}
				}
			}
		} else {
			A = Fn5890(m, l0, b+4)
			a = m.M
			c = A
		}
	} else {
		x = Fn5890(m, l0, b+4)
		a = m.M
		c = x
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	s = -1
	if c == s {
		t = s
	} else {
		t = 0
	}
	return t
}
func Fn6355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[66])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G38
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto r
	}
	F = 39158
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
	aE = m.G39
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
	aS = Fn6361(m, c)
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
	av = Fn6349(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if av != 1 {
		goto A
	}
	e = aw
	goto a
r:
	F = 39186
	goto s
f:
	Fn6363(m, l1, l2, l3)
	a = m.M
	goto z
y:
	aT = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[66])))
	if ab != aU {
		goto B
	}
	ac = Fn6355(m, c, l1, l2, l3)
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
	Fn6350(m, l0)
	a = m.M
	goto f
B:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[67])))
	if ab == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn6355(m, aX, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		g = ad
		goto e
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[68])))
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
	p = Fn6326(m, j, b|4, ah+base.B2i32(l3 != ai)|-2147483648, ai)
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
	a4 = Fn6362(m, a3, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = 0
	aq = Fn6349(m, l0, k, b+28, ap)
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
	Fn6353(m, aq, au, 0)
	a = m.M
	e = at
	goto a
A:
	Fn6353(m, av, aw, 0)
	a = m.M
	e = l
	goto a
}
func Fn6563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, x, Y, g, y, o, z, p, A, q, Z, aa, r, B, s int32
	var C, h, ab, ac, ad, t, ae, af, D, u, v, E, ag, F, G, w int32
	var c, d, ah, ai, aj, ak, H, al, am, I, e, J, K, L, N, i int32
	var O, P, j, Q, R, f, k, an, ao, ap, l, S, T, n, U, V int32
	var W int32
	var aq int64
	_, _ = ad, ap
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 17533
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 18628
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, h+88888, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	W = m.G1
	Fn6328(m, W+17473, 191, W+2057)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 17533
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 18628
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+88888, b+32)
	a = m.M
	goto c
o:
	f = c + 2
	goto a
p:
	f = c + 3
	goto a
b:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	al = m.G59
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	I = 0
	e = Fn6326(m, am, b+60, -2147483648, I)
	a = m.M
	if e == I {
		goto g
	}
	J = 0
	Fn6363(m, e, J, J)
	a = m.M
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
	N = m.G1
	Fn6328(m, N+17473, 192, N+2057)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
r:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if ag == 0 {
		f = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto r
	}
	w = F
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah == 0 {
		f = c
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ai != 0 {
		goto t
	}
	f = c + 1
	goto a
l:
	t = 0
	ae = m.G1
	af = Fn6525(m, l3, y, b+56, t, b+72, l2, g, ae+17533, t)
	a = m.M
	if af < t {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	Z = m.G1
	aa = Fn6525(m, l3, y, b+56, q, b+72, l2, g, Z+17533, q)
	a = m.M
	if aa < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto j
t:
	aj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aj == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ak == 0 {
		goto p
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn7181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6947(m, l0)
	a = m.M
	goto g
a:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aE == 0 {
		goto c
	}
	Fn7141(m, 0)
	a = m.M
	af = m.G1
	Fn6933(m, af+46041, e, af+944)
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
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetString(m, am, ak+48817)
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
	an = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[71])))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[72])))
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < t {
		f = t
		goto b
	}
	v = 0
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[73])))
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < v {
		f = v
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+12))
	au = m.G11
	if g == au {
		goto i
	}
	av = m.G12
	if g == av {
		goto i
	}
	aw = m.G5
	if g != aw {
		goto u
	}
i:
	ax = m.G11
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
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[74])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[75])))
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
	Q = Fn7139(m, l0, i, c+12)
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
	C = B + 812152
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[76])))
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
func Fn7323(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, i, e, aj, v, k, q, ak, al, am, an, l, ao, ap, aq, ar int32
	var as, at, B, C, D, j, E, F, b, w, au, av, aw, n, x, G int32
	var ax, ay, az, H, aA, aB, aC, I, aD, J, aE, o, K, L, g, aF int32
	var aG, aH, aI, r, N, O, P, Q, R, aJ, aK, aL, y, S, T, U int32
	var V, s, W, h, z, X, aM, A, Y, Z, t, aa, aN, aO, aP, aQ int32
	var aR, u, ab, ac, ad, f, c, d, ae, af, ag, ah, p int32
	ai = m.G0
	i = ai - 16
	m.G0 = i
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto p
	}
	p = -1
c:
	m.G0 = i + 16
	return p
p:
	aj = m.G1
	v = m.Env.PyObject_GetAttrString(m, l0, aj+79922)
	a = m.M
	if v != 0 {
		j = v
		goto h
	}
	k = 0
	q = -1
	ak = m.G4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_ExceptionMatches(m, al)
	a = m.M
	if am == k {
		c = q
		d = k
		goto b
	}
	an = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	l = m.Env.PyObject_GetAttrString(m, l0, an+68604)
	a = m.M
	if l != 0 {
		goto q
	}
	ao = m.G4
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_ExceptionMatches(m, ap)
	a = m.M
	if aq == 0 {
		c = q
		d = k
		goto b
	}
	ar = m.G1
	as = m.G3
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+79878)
	a = m.M
	c = q
	d = k
b:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if d == 0 {
		p = c
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		p = c
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		p = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = c
	goto c
h:
	E = 0
	F = m.Env.PySequence_GetItem(m, j, E)
	a = m.M
	if F == E {
		goto r
	}
	b = F
	w = 1
s:
	if v != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if av&16 == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aw == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = n & 32
	switch int32(uint32(n)>>2)&7 + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if x == 0 {
		goto v
	}
	if n&64 != 0 {
		goto w
	}
	I = 28
x:
	J = b + I
y:
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	o = aE
e:
	if o != 95 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
	R = m.Env.PySequence_GetItem(m, j, w)
	a = m.M
	if R != 0 {
		b = R
		w = w + 1
		goto s
	}
r:
	aJ = m.G24
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_ExceptionMatches(m, aK)
	a = m.M
	if aL != 0 {
		goto z
	}
	y = 1
j:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	U = 0
	V = -1
	if y != 0 {
		c = V
		d = U
		goto b
	}
	s = m.Env.PyDict_Items(m, e)
	a = m.M
	if s == 0 {
		c = V
		d = U
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if W < 1 {
		goto A
	}
	h = -1
	z = 0
	X = W
B:
	aM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aM+z)))
	if A == 0 {
		f = h
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if Y == 0 {
		f = h
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Z == 0 {
		f = h
		goto a
	}
	t = m.Env.PyUnicode_FromObject(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	if t == 0 {
		f = h
		goto a
	}
	aa = m.Env.PyUnicode_GetLength(m, t)
	a = m.M
	if 0 < aa {
		goto C
	}
	if aa < 0 {
		u = t
		goto l
	}
D:
	ad = X + -1
	if ad != 0 {
		z = z + 4
		X = ad
		goto B
	}
A:
	f = 0
a:
	c = f
	d = s
	goto b
q:
	B = m.Env.PyMapping_Keys(m, l)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto m
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if B == 0 {
		c = q
		d = k
		goto b
	}
	j = B
	goto h
E:
	y = int32(uint32(r) >> 31)
	goto j
d:
	g = m.Env.PyObject_GetAttr(m, l0, b)
	a = m.M
	if g != 0 {
		goto F
	}
	r = -1
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto o
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	if g == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if r != 0 {
		goto E
	}
	goto f
u:
	if x == 0 {
		goto G
	}
	if n&64 != 0 {
		goto H
	}
	H = 28
I:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b+H))))
	o = aA
	goto e
t:
	if x == 0 {
		goto J
	}
	if n&64 != 0 {
		goto K
	}
	G = 28
L:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+G))))
	o = ax
	goto e
J:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	o = az
	goto e
K:
	G = 20
	goto L
G:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	o = aC
	goto e
H:
	H = 20
	goto I
v:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = aD
	goto y
w:
	I = 20
	goto x
F:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = m.G9
	if aF == aG {
		aH = m.Env.PyDict_SetItem(m, e, b, g)
		a = m.M
		r = aH
		goto n
	}
	aI = m.Env.PyObject_SetItem(m, e, b, g)
	a = m.M
	r = aI
	goto n
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	y = 0
	goto j
l:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		f = h
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		f = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = h
	goto a
C:
	aN = m.G1
	m.Env.PyUnicode_InternInPlace(m, i+12)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[77])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = m.Env.PyObject_SetAttr(m, aO, aP, Z)
	a = m.M
	if -1 < aQ {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = aR
	goto l
}
func Fn7662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, c, u, ak, o, al, h, v, w, am, an, ao, x, d, ap, y int32
	var aq, z, ar, as, b, n, A, B, at, p, au, i, C, D, av, aw int32
	var ax, E, e, ay, az, q, r, F, G, H, I, j, f, J, K, L int32
	var k, N, O, P, Q, aA, aB, s, t, R, S, T, U, V, l, g int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	aj = m.G0
	c = aj - 16
	m.G0 = c
	u = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[78])))
	o = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ak, o, al)
	a = m.M
	if h == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		d = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	d = h
e:
	ap = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[80])))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if z == 0 {
		goto n
	}
	ar = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, y)
	a = m.M
	b = ar
o:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		goto p
	}
	if 1073741823 < n {
		goto f
	}
	A = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	B = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[78])))
	p = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[81])))
	au = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, at, p, au)
	a = m.M
	if i == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		e = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
	e = i
g:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = m.G28
	if ay == az {
		goto r
	}
	j = e
	f = 0
	J = c + 12
	K = -2147483648
s:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	k = Fn7493(m, j, J, K)
	a = m.M
	if f == L {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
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
	if k == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = m.G28
	if aA == aB {
		goto t
	}
	V = c + 12
	l = b
	g = 0
	W = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	X = Fn7493(m, l, V, W)
	a = m.M
	if g == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto j
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if X == 0 {
		goto a
	}
	ai = X
v:
	m.G0 = c + 16
	return ai
a:
	ah = m.G1
	Fn7499(m, ah+26096, 366, ah+2191)
	a = m.M
	ai = 0
	goto v
m:
	w = m.Env.PyErr_Occurred(m)
	a = m.M
	if w == 0 {
		goto w
	}
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, w, an)
	a = m.M
	if ao == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	x = Fn7512(m, o)
	a = m.M
	if x == 0 {
		goto a
	}
	d = x
	goto e
n:
	as = m.Env.PyObject_GetAttr(m, d, y)
	a = m.M
	b = as
	goto o
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
p:
	if 1073741823 < n {
		goto a
	}
	ae = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
q:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto x
	}
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, D, aw)
	a = m.M
	if ax == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	E = Fn7512(m, p)
	a = m.M
	if E == 0 {
		goto c
	}
	e = E
	goto g
r:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
y:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
z:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	j = q
	f = r
	J = c + 8
	K = 1
	goto s
t:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < R {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = R + 1
A:
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = S + 1
B:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	V = c + 8
	l = s
	g = t
	W = 2
	goto u
}
func Fn7663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, c, u, ak, o, al, h, v, w, am, an, ao, x, d, ap, y int32
	var aq, z, ar, as, b, n, A, B, at, p, au, i, C, D, av, aw int32
	var ax, E, e, ay, az, q, r, F, G, H, I, j, f, J, K, L int32
	var k, N, O, P, Q, aA, aB, s, t, R, S, T, U, V, l, g int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	aj = m.G0
	c = aj - 16
	m.G0 = c
	u = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[78])))
	o = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ak, o, al)
	a = m.M
	if h == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		d = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	d = h
e:
	ap = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[82])))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if z == 0 {
		goto n
	}
	ar = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, y)
	a = m.M
	b = ar
o:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		goto p
	}
	if 1073741823 < n {
		goto f
	}
	A = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	B = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[78])))
	p = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[81])))
	au = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, at, p, au)
	a = m.M
	if i == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		e = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
	e = i
g:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = m.G28
	if ay == az {
		goto r
	}
	j = e
	f = 0
	J = c + 12
	K = -2147483648
s:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	k = Fn7493(m, j, J, K)
	a = m.M
	if f == L {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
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
	if k == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = m.G28
	if aA == aB {
		goto t
	}
	V = c + 12
	l = b
	g = 0
	W = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	X = Fn7493(m, l, V, W)
	a = m.M
	if g == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto j
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if X == 0 {
		goto a
	}
	ai = X
v:
	m.G0 = c + 16
	return ai
a:
	ah = m.G1
	Fn7499(m, ah+58542, 370, ah+2191)
	a = m.M
	ai = 0
	goto v
m:
	w = m.Env.PyErr_Occurred(m)
	a = m.M
	if w == 0 {
		goto w
	}
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, w, an)
	a = m.M
	if ao == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	x = Fn7512(m, o)
	a = m.M
	if x == 0 {
		goto a
	}
	d = x
	goto e
n:
	as = m.Env.PyObject_GetAttr(m, d, y)
	a = m.M
	b = as
	goto o
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
p:
	if 1073741823 < n {
		goto a
	}
	ae = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
q:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto x
	}
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, D, aw)
	a = m.M
	if ax == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	E = Fn7512(m, p)
	a = m.M
	if E == 0 {
		goto c
	}
	e = E
	goto g
r:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
y:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
z:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	j = q
	f = r
	J = c + 8
	K = 1
	goto s
t:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < R {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = R + 1
A:
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = S + 1
B:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	V = c + 8
	l = s
	g = t
	W = 2
	goto u
}
func Fn8041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, X, b, Y, n, o, s, p, Z, aa, e, g, ab, ac, ad, h int32
	var t, c, ae, u, af, v, ag, i, ah, ai, aj, w, x, ak, d, y int32
	var z, A, al, am, j, B, q, C, D, E, F, G, an, H, ao, I int32
	var ap, aq, ar, as, J, K, L, N, at, O, au, av, P, Q, R, S int32
	var k, T, f, U, V, W, l int32
	var aw int64
	_, _ = ad, aj
	r = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	Y = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	if l3 == r {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto a
	}
	if n == 0 {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 7297
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 89434
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, i+88888, b)
	a = m.M
a:
	W = m.G1
	Fn7925(m, W+7280, 170, W+2114)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
h:
	y = 171
	if d == 0 {
		k = y
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
m:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	j = m.Env.PyObject_VectorcallMethod(m, am, b+56, int32(-2147483647), A)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto e
	}
	q = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		D = q
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto e
	}
	D = C
n:
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if j == 0 {
		k = y
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	an = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[86])))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ao)+76))
	if I == 0 {
		goto o
	}
	ap = m.G5
	aq = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, c, H, ap)
	a = m.M
	J = aq
p:
	if 0 <= J {
		goto q
	}
	k = 172
d:
	T = m.G1
	Fn7925(m, T+7280, k, T+2114)
	a = m.M
	f = 0
j:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		l = f
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		l = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = f
	goto c
r:
	ak = m.Env.PyObject_GetAttr(m, c, u)
	a = m.M
	d = ak
	goto h
s:
	if e == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	ae = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[84])))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if v == 0 {
		goto r
	}
	ag = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, u)
	a = m.M
	d = ag
	goto h
f:
	if l2 != 1 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = t + 1
	c = h
	goto b
g:
	p = 0
	Z = m.G1
	aa = Fn8017(m, l3, l1+l2<<2, b+56, p, b+52, l2, n, Z+7297, p)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aa < p {
		goto s
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 7297
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 89434
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, g+88888, b+32)
	a = m.M
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < s {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = s + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	goto g
o:
	ar = m.G5
	as = m.Env.PyObject_SetAttr(m, c, H, ar)
	a = m.M
	J = as
	goto p
q:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[87])))
	N = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[88])))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(at)+76))
	if O == 0 {
		goto u
	}
	au = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, c, N, L)
	a = m.M
	P = au
v:
	if 0 <= P {
		goto w
	}
	k = 173
	goto d
u:
	av = m.Env.PyObject_SetAttr(m, c, N, L)
	a = m.M
	P = av
	goto v
w:
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		f = Q
		goto j
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	f = S
	goto j
}
func Fn8086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, Y, b, Z, p, q, v, r, aa, ab, d, k, ac, ad, ae, l int32
	var w, c, x, af, y, ag, z, ah, n, ai, aj, ak, A, B, al, e int32
	var s, C, D, E, g, am, an, o, F, G, H, I, J, K, L, N int32
	var O, f, P, Q, R, S, T, t, U, h, i, V, W, X, j int32
	var ao int64
	_, _ = ae, ak
	u = 0
	Y = m.G0
	b = Y - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	Z = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 36476
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 89434
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+88888, b)
	a = m.M
a:
	X = m.G1
	Fn7925(m, X+36456, 433, X+2114)
	a = m.M
	j = 0
b:
	m.G0 = b + 64
	return j
g:
	s = 0
	if e == s {
		f = s
		goto h
	}
	C = m.Env.PyObject_Size(m, e)
	a = m.M
	if C != -1 {
		goto q
	}
	f = e
h:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if f == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	T = m.G1
	Fn7925(m, T+36456, 440, T+2114)
	a = m.M
	t = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U == t {
		j = t
		goto b
	}
	h = t
	i = U
j:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		j = h
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		j = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = h
	goto b
r:
	al = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	e = al
	goto g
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
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
t:
	af = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[89])))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	if z == 0 {
		goto r
	}
	ah = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	e = ah
	goto g
e:
	if l2 != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	c = l
	goto d
f:
	r = 0
	aa = m.G1
	ab = Fn8017(m, l3, l1+l2<<2, b+56, r, b+52, l2, p, aa+36476, r)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab < r {
		goto s
	}
	if l2 != 0 {
		c = d
		goto d
	}
	if d != 0 {
		c = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 36476
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+88888, b+32)
	a = m.M
	goto a
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto f
q:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto k
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	g = m.Env.PyLong_FromSsize_t(m, C)
	a = m.M
	if g == 0 {
		f = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	o = m.Env.PyObject_VectorcallMethod(m, an, b+56, int32(-2147483646), int32(0))
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto l
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto m
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if o == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		goto n
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	if K != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		h = L
		i = c
		goto j
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	h = O
	i = c
	goto j
}
func Fn8133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 58494
	aj = m.G19
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, x+48262, d)
	a = m.M
r:
	Z = m.G1
	Fn7925(m, Z+27732, 931, Z+2114)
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
	ao = m.Env.Py_EnterRecursiveCall(m, an+9520)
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
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+36487)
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
	Fn7925(m, Y+27732, 931, Y+2114)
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
	at = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[91])))
	p = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[92])))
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
	az = m.G28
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
	O = Fn7937(m, k, L, N)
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
	Fn7925(m, T+27732, 932, T+2114)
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
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, F, aw)
	a = m.M
	if ax == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	G = Fn7944(m, p)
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
func Fn8140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, Z, b, aa, r, s, z, t, ab, ac, d, k, ad, ae, af, l int32
	var A, u, B, ag, v, ah, h, C, n, ai, aj, ak, D, E, F, al int32
	var am, an, G, c, ao, ap, w, x, H, I, J, K, L, g, i, N int32
	var O, e, P, Q, R, S, o, p, T, U, V, f, q, W, X, Y int32
	var j int32
	var aq int64
	_, _ = af, ak
	y = 0
	Z = m.G0
	b = Z - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	aa = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 49260
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 89434
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+88888, b)
	a = m.M
a:
	Y = m.G1
	Fn7925(m, Y+49250, 991, Y+2114)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		j = f
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		j = f
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		j = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = f
	goto c
b:
	V = m.G1
	Fn7925(m, V+49250, 992, V+2114)
	a = m.M
	f = 0
	goto d
e:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = m.G28
	if ao == ap {
		goto n
	}
	L = b + 60
	g = 0
	i = c
	N = -2147483648
o:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	e = Fn7937(m, i, L, N)
	a = m.M
	if g == O {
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
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if e == 0 {
		goto b
	}
	o = m.Env.PyNumber_Remainder(m, u, e)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto p
	}
	if 1073741823 < p {
		f = o
		goto d
	}
	T = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		f = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = o
	goto d
q:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto r
	}
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_GivenExceptionMatches(m, F, am)
	a = m.M
	if an == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
r:
	G = Fn7944(m, v)
	a = m.M
	if G == 0 {
		goto b
	}
	c = G
	goto e
s:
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
g:
	B = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[91])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[94])))
	ah = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ag, v, ah)
	a = m.M
	if h == 0 {
		goto q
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
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	u = l
	goto g
i:
	t = 0
	ab = m.G1
	ac = Fn8017(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ab+49260, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac < t {
		goto s
	}
	if l2 != 0 {
		u = d
		goto g
	}
	if d != 0 {
		u = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 49260
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, k+88888, b+32)
	a = m.M
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
n:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
v:
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
w:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	L = b + 56
	g = x
	i = w
	N = 1
	goto o
p:
	if 1073741823 < p {
		goto b
	}
	U = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
}
func Fn8162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, W, b, X, p, q, z, r, Y, Z, e, j, aa, ab, ac, k int32
	var A, d, s, ad, ae, c, B, l, af, ag, ah, C, D, t, E, u int32
	var ai, aj, v, ak, al, f, F, am, an, n, G, H, I, J, K, L int32
	var ao, N, ap, O, aq, ar, w, x, P, h, Q, o, R, S, g, T int32
	var U, V, i int32
	var as int64
	_, _ = ac, ah
	y = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	X = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == y {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 31537
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 89434
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+88888, b)
	a = m.M
a:
	V = m.G1
	Fn7925(m, V+31520, 1350, V+2114)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
c:
	if d == 0 {
		i = g
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		i = g
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		i = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = g
	goto b
m:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		u = t
		goto n
	}
	E = t + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	u = E
n:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ai = m.G44
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	v = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	f = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[98])))
	if f == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
p:
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[99])))
	n = m.Env.PyObject_VectorcallMethod(m, an, b+64, int32(-2147483645), f)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if n != 0 {
		goto q
	}
	h = 1357
d:
	Q = m.G1
	Fn7925(m, Q+31520, h, Q+2114)
	a = m.M
	o = 0
r:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		g = o
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		g = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = o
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
e:
	s = 0
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[95])))
	c = Fn7921(m, ae, s, s)
	a = m.M
	if c != 0 {
		goto m
	}
	B = m.G1
	Fn7925(m, B+31520, 1356, B+2114)
	a = m.M
	g = s
	goto c
f:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		d = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A + 1
	d = k
	goto e
g:
	r = 0
	Y = m.G1
	Z = Fn8017(m, l3, l1+l2<<2, b+64, r, b+60, l2, p, Y+31537, r)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z < r {
		goto s
	}
	if l2 != 0 {
		d = e
		goto e
	}
	if e != 0 {
		d = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 31537
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 89434
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+88888, b+32)
	a = m.M
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto g
o:
	x = 1357
	if 1073741823 < u {
		h = x
		goto d
	}
	P = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		h = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = x
	goto d
q:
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
	ao = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[100])))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if O == 0 {
		goto u
	}
	aq = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	w = aq
v:
	if w != 0 {
		o = w
		goto r
	}
	h = 1359
	goto d
u:
	ar = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	w = ar
	goto v
}
func Fn8164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, W, b, X, p, q, z, r, Y, Z, e, j, aa, ab, ac, k int32
	var A, d, s, ad, ae, c, B, l, af, ag, ah, C, D, t, E, u int32
	var ai, aj, v, ak, al, f, F, am, an, n, G, H, I, J, K, L int32
	var ao, N, ap, O, aq, ar, w, x, P, h, Q, o, R, S, g, T int32
	var U, V, i int32
	var as int64
	_, _ = ac, ah
	y = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	X = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == y {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 50425
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 89434
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+88888, b)
	a = m.M
a:
	V = m.G1
	Fn7925(m, V+50408, 1372, V+2114)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
c:
	if d == 0 {
		i = g
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		i = g
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		i = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = g
	goto b
m:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		u = t
		goto n
	}
	E = t + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	u = E
n:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ai = m.G44
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	v = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	f = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[98])))
	if f == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
p:
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[99])))
	n = m.Env.PyObject_VectorcallMethod(m, an, b+64, int32(-2147483645), f)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if n != 0 {
		goto q
	}
	h = 1379
d:
	Q = m.G1
	Fn7925(m, Q+50408, h, Q+2114)
	a = m.M
	o = 0
r:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		g = o
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		g = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = o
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
e:
	s = 0
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[95])))
	c = Fn7921(m, ae, s, s)
	a = m.M
	if c != 0 {
		goto m
	}
	B = m.G1
	Fn7925(m, B+50408, 1378, B+2114)
	a = m.M
	g = s
	goto c
f:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		d = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A + 1
	d = k
	goto e
g:
	r = 0
	Y = m.G1
	Z = Fn8017(m, l3, l1+l2<<2, b+64, r, b+60, l2, p, Y+50425, r)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z < r {
		goto s
	}
	if l2 != 0 {
		d = e
		goto e
	}
	if e != 0 {
		d = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 50425
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 89434
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+88888, b+32)
	a = m.M
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto g
o:
	x = 1379
	if 1073741823 < u {
		h = x
		goto d
	}
	P = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		h = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = x
	goto d
q:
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
	ao = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[102])))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if O == 0 {
		goto u
	}
	aq = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	w = aq
v:
	if w != 0 {
		o = w
		goto r
	}
	h = 1381
	goto d
u:
	ar = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	w = ar
	goto v
}
func Fn8783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, X, b, Y, p, q, x, r, Z, aa, d, k, ab, ac, ad, l int32
	var y, s, z, ae, t, af, f, A, n, ag, ah, ai, B, C, D, aj int32
	var ak, al, E, c, am, an, u, v, F, G, H, I, e, g, J, K int32
	var h, L, N, O, P, ao, Q, R, S, T, i, o, U, V, W, j int32
	var ap int64
	_, _ = ad, ai
	w = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	Y = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	if l3 == w {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 16191
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 89434
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+88888, b)
	a = m.M
a:
	W = m.G1
	Fn8555(m, W+16178, 791, W+2168)
	a = m.M
	j = 0
b:
	m.G0 = b + 64
	return j
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		j = i
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		j = i
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		j = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = i
	goto b
c:
	T = m.G1
	Fn8555(m, T+16178, 793, T+2168)
	a = m.M
	i = 0
	goto i
d:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = m.G28
	if am == an {
		goto o
	}
	e = 0
	g = c
	J = b + 60
	K = -2147483647
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	h = Fn8545(m, g, J, K)
	a = m.M
	if e == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	ao = m.G32
	Q = Fn8545(m, ao, b+60, -2147483647)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if Q != 0 {
		i = Q
		goto i
	}
	goto c
q:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto r
	}
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_GivenExceptionMatches(m, D, ak)
	a = m.M
	if al == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
r:
	E = Fn8562(m, t)
	a = m.M
	if E == 0 {
		goto c
	}
	c = E
	goto d
s:
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
f:
	z = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[104])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	af = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, ae, t, af)
	a = m.M
	if f == 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
	c = f
	goto d
g:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	s = l
	goto f
h:
	r = 0
	Z = m.G1
	aa = Fn8685(m, l3, l1+l2<<2, b+56, r, b+52, l2, p, Z+16191, r)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aa < r {
		goto s
	}
	if l2 != 0 {
		s = d
		goto f
	}
	if d != 0 {
		s = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 16191
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, k+88888, b+32)
	a = m.M
	goto a
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto h
o:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
v:
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
w:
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
	e = v
	g = u
	J = b + 56
	K = 2
	goto p
}
func Fn8830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, T, b, U, q, r, v, s, V, W, d, j, X, Y, Z, k int32
	var w, c, x, y, aa, ab, e, z, A, B, l, ac, ad, ae, C, D int32
	var n, g, E, F, G, af, ag, ah, ai, aj, ak, al, t, o, H, h int32
	var I, J, K, L, N, i, O, P, f, Q, R, S, p int32
	var am int64
	_, _, _ = Z, ae, aj
	u = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	U = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 18669
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 89434
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+88888, b+16)
	a = m.M
a:
	S = m.G1
	Fn8555(m, S+18656, 1390, S+2168)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
b:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		p = f
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = f
	goto d
m:
	n = 0
	g = Fn8709(m, e, n, n)
	a = m.M
	if g == n {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+56))
	if F == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if G != 0 {
		goto p
	}
o:
	af = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = m.G1
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+52105, b)
	a = m.M
q:
	h = 0
r:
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
	if h == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	N = m.G1
	Fn8555(m, N+18656, 1394, N+2168)
	a = m.M
	i = 0
i:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		f = i
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		f = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = i
	goto b
s:
	if d == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
t:
	y = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	e = m.Env.PyObject_VectorcallMethod(m, ab, b+72, int32(-2147483646), int32(0))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto j
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if e != 0 {
		goto m
	}
	B = m.G1
	Fn8555(m, B+18656, 1393, B+2168)
	a = m.M
	f = 0
	goto b
f:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		c = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	c = k
	goto c
g:
	s = 0
	V = m.G1
	W = Fn8685(m, l3, l1+l2<<2, b+72, s, b+68, l2, q, V+18669, s)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W < s {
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j + 18669
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j + 89434
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+88888, b+48)
	a = m.M
	goto a
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < v {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = v + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	goto g
n:
	H = m.G1
	Fn8555(m, H+18656, 1394, H+2168)
	a = m.M
	i = n
	goto i
p:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[109])))
	t = m.T0[G].(func(*base.Module, int32, int32) int32)(m, e, al)
	a = m.M
	if t == 0 {
		goto q
	}
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o == 0 {
		h = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = g
	i = o
	goto i
}
func Fn9061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var as, l, c, at, au, u, av, aw, ax, g, G, ay, az, aA, H, n int32
	var aB, aC, I, J, v, o, aD, K, p, w, L, N, aE, h, x, f int32
	var aF, O, aG, y, P, z, Q, R, A, B, S, j, C, T, U, aH int32
	var aI, aJ, V, W, i, X, q, Y, Z, aK, aa, D, aL, ab, aM, aN int32
	var b, aO, ac, aP, ad, aQ, aR, ae, aS, aT, aU, aV, af, ag, ah, ai int32
	var aj, r, ak, al, k, am, an, ao, ap, aq, E, d, e, s, aW, ar int32
	var t, F int32
	_ = aA
	as = m.G0
	l = as - 16
	m.G0 = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch at {
	case 0:
		goto p
	case 1:
		goto q
	default:
		F = 0
	}
h:
	m.G0 = l + 16
	return F
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8876(m, l0)
	a = m.M
	F = t
	goto h
a:
	Fn8835(m, e)
	a = m.M
	Fn8835(m, d)
	a = m.M
	s = 0
	Fn8835(m, s)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aW == s {
		t = s
		goto b
	}
	ar = m.G1
	Fn9062(m)
	a = m.M
	Fn8860(m, ar+22065, 526, ar+2241)
	a = m.M
	t = s
	goto b
d:
	d = E
	e = 0
	goto a
c:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		t = ao
		goto b
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	t = aq
	goto b
r:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = j
	goto c
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	if q == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	aK = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[110])))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if ab == 0 {
		goto s
	}
	aM = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, D, aa)
	a = m.M
	b = aM
t:
	if b != 0 {
		goto u
	}
	d = 0
	e = i
	goto a
k:
	T = m.T0[C].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if T != 0 {
		V = S
		W = T
		i = j
		X = C
		goto j
	}
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		k = j
		goto c
	}
	aH = m.G37
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = Fn8887(m, U, aI)
	a = m.M
	if aJ != 0 {
		goto r
	}
	d = 0
	e = j
	goto a
f:
	aF = m.G20
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if x != aF {
		goto v
	}
	if O <= h {
		k = f
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aG+h<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if P < 1073741824 {
		R = P
		A = y
		goto l
	}
	B = y
m:
	V = h + 1
	W = B
	i = f
	X = 0
	goto j
q:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	if l2 == w {
		d = w
		e = p
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if N != 0 {
		S = L
		j = p
		C = N
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = L
	x = aE
	f = p
	goto f
p:
	au = m.G5
	if l2 == au {
		goto w
	}
	u = 0
	if l2 == u {
		E = u
		goto d
	}
	av = m.G1
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+22475)
	a = m.M
	E = u
	goto d
w:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 0 {
		G = m.G1
		*(*int32)(unsafe.Add(a, uint32(l))) = G + 82728
		ay = m.G42
		az = *(*int32)(unsafe.Add(a, uint32(ay)))
		aA = m.Env.PyErr_Format(m, az, G+6390, l)
		a = m.M
		H = 0
		d = H
		e = H
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aB = m.G20
	if n == aB {
		goto x
	}
	aC = m.G21
	if n != aC {
		goto y
	}
x:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		h = I
		x = n
		f = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
	h = I
	x = n
	f = g
	goto f
y:
	v = 0
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o == v {
		E = v
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aD)+112))
	if K == 0 {
		d = v
		e = o
		goto a
	}
	S = -1
	j = o
	C = K
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
	B = A
	goto m
v:
	if O <= h {
		k = f
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f+h<<2+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		B = z
		goto m
	}
	R = Q
	A = z
	goto l
s:
	aN = m.Env.PyObject_GetAttr(m, D, aa)
	a = m.M
	b = aN
	goto t
u:
	aO = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[111])))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aP)+64))
	if ad == 0 {
		goto z
	}
	aQ = m.G1
	aR = m.Env.Py_EnterRecursiveCall(m, aQ+9520)
	a = m.M
	if aR != 0 {
		d = b
		e = i
		goto a
	}
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, b, ac, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ae != 0 {
		ah = ae
		goto n
	}
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS != 0 {
		d = b
		e = i
		goto a
	}
	aT = m.G1
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+36487)
	a = m.M
	d = b
	e = i
	goto a
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	F = ah
	goto h
z:
	af = 0
	ag = m.Env.PyObject_Call(m, b, ac, af)
	a = m.M
	if ag == af {
		d = b
		e = i
		goto a
	}
	ah = ag
	goto n
}
func Fn9163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ao = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[112])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 75472
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 89434
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+88888, b)
	a = m.M
a:
	W = m.G1
	Fn9117(m, W+75391, 80, W+1479)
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
	Fn9117(m, T+75391, 81, T+1479)
	a = m.M
	g = 0
	goto c
e:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = m.G28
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
	o = Fn9115(m, i, I, J)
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
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_GivenExceptionMatches(m, C, ak)
	a = m.M
	if al == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
r:
	D = Fn9126(m, s)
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
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[113])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[114])))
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
	aa = Fn9164(m, l3, l1+l2<<2, b+56, b+52, l2, q, Z+75472)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 75472
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, k+88888, b+32)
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
func Fn9369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ar = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 89434
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, n+88888, b)
	a = m.M
b:
	U = m.G1
	Fn9206(m, U+72892, 135, U+2134)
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
	E = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[117])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[118])))
	v = Fn9204(m, ao, b+60, -2147483647, u)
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
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[119])))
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
	A = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[116])))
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
	Y = Fn9333(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, X+74669, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+88888, b+32)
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
	Fn9206(m, Q+72892, 136, Q+2134)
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
func Fn9386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9217(m, l0)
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
	Fn9382(m)
	a = m.M
	Fn9206(m, V+15220, h, V+2134)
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
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+22475)
	a = m.M
	h = s
	goto a
o:
	ag = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[120])))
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
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[121])))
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
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[122])))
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
	at = Fn9228(m, as, b+12)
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
	Fn9387(m, j)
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
func Fn9406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ar = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 89434
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, n+88888, b)
	a = m.M
b:
	U = m.G1
	Fn9206(m, U+72857, 331, U+2134)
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
	E = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[117])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[118])))
	v = Fn9204(m, ao, b+60, -2147483647, u)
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
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[119])))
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
	A = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[116])))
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
	Y = Fn9333(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, X+74669, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+88888, b+32)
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
	Fn9206(m, Q+72857, 332, Q+2134)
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
func Fn9970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, W, b, X, u, v, y, w, Y, Z, f, j, aa, ab, ac, k int32
	var z, c, ad, A, ae, B, af, l, ag, ah, ai, C, D, aj, d, g int32
	var ak, E, al, F, am, an, h, G, H, I, ao, J, ap, K, aq, ar int32
	var e, as, L, at, N, au, av, n, O, P, o, Q, p, q, r, R int32
	var S, s, t, T, U, V, i int32
	var aw int64
	_, _ = ac, ai
	x = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	X = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == x {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 80450
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 89434
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+88888, b)
	a = m.M
a:
	V = m.G1
	Fn9872(m, V+80358, 93, V+2403)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
g:
	g = 0
	if d == g {
		p = g
		q = g
		r = g
		goto c
	}
	ak = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[125])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if F == 0 {
		goto l
	}
	am = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, E)
	a = m.M
	h = am
m:
	if h != 0 {
		goto n
	}
	G = 0
	p = d
	q = G
	r = G
c:
	Fn9851(m, p)
	a = m.M
	Fn9851(m, q)
	a = m.M
	Fn9851(m, r)
	a = m.M
	R = m.G1
	Fn9872(m, R+80358, 94, R+2403)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		i = g
		goto b
	}
	s = S
	t = g
o:
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < T {
		i = t
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	if U != 0 {
		i = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = t
	goto b
p:
	aj = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	d = aj
	goto g
q:
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	ad = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[124])))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if B == 0 {
		goto p
	}
	af = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	d = af
	goto g
e:
	if l2 != 1 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	c = k
	goto d
f:
	w = 0
	Y = m.G1
	Z = Fn9955(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, Y+80450, w)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < w {
		goto q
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 80450
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 89434
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+88888, b+32)
	a = m.M
	goto a
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = y + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = h
	s = c
	t = o
	goto o
l:
	an = m.Env.PyObject_GetAttr(m, d, E)
	a = m.M
	h = an
	goto m
n:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto h
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	ao = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[124])))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if K == 0 {
		goto u
	}
	aq = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	e = aq
v:
	if e != 0 {
		goto w
	}
	Q = 0
x:
	p = 0
	q = h
	r = Q
	goto c
u:
	ar = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	e = ar
	goto v
w:
	as = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[126])))
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if N == 0 {
		goto y
	}
	au = m.T0[N].(func(*base.Module, int32, int32) int32)(m, e, L)
	a = m.M
	n = au
z:
	if n != 0 {
		goto A
	}
	p = e
	q = h
	r = 0
	goto c
y:
	av = m.Env.PyObject_GetAttr(m, e, L)
	a = m.M
	n = av
	goto z
A:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o != 0 {
		goto t
	}
	Q = n
	goto x
}
func Fn10203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 82728
	af = m.G42
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, y+6390, l)
	a = m.M
	e = 0
a:
	Fn10090(m, e)
	a = m.M
	aa = 0
	Fn10090(m, aa)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aL == aa {
		g = n
		goto b
	}
	ab = m.G1
	Fn10204(m)
	a = m.M
	Fn10105(m, ab+22065, 88, ab+2256)
	a = m.M
	g = n
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10116(m, l0)
	a = m.M
	ac = g
n:
	m.G0 = l + 16
	return ac
o:
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = m.G20
	if z == ai {
		goto p
	}
	aj = m.G21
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
	am = m.G20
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
	at = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[127])))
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
	aG = m.G11
	X = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < X {
		goto x
	}
	aH = m.G11
	*(*int32)(unsafe.Add(a, uint32(aH))) = X + 1
x:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = m.G11
	if 1073741823 < Y {
		g = aI
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aJ = m.G11
	if Z != 0 {
		g = aJ
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aK = m.G11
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
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		g = N
		goto b
	}
	P = m.G12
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
	ao = m.G37
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = Fn10127(m, J, ap)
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
	k = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[127])))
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
	ax = m.G27
	if w == ax {
		goto f
	}
	ay = m.G26
	if w != ay {
		goto B
	}
	if i == k {
		c = h
		goto c
	}
	goto f
B:
	az = m.G10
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
	aB = m.G11
	if d == aB {
		goto l
	}
	aC = m.G12
	if d == aC {
		goto l
	}
	aD = m.G5
	if d != aD {
		goto C
	}
l:
	aE = m.G11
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
func Fn10282(m *base.Module) int32 {
	a := m.M
	var D, b, p, d, i, E, F, G, H, I, q, j, J, K, L, N int32
	var O, r, h, P, Q, R, S, T, U, s, e, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, t, c, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, u, aq, ar, as, at, l, au, av, aw, ax, v, g, ay, az int32
	var aA, aB, aC, aD, aE, aF, w, f, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, x, y, z, n, A, o, B, C, k int32
	var aP, aQ int64
	D = m.G0
	b = D - 128
	m.G0 = b
	p = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		k = p
		goto b
	}
	i = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	G = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	I = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
	q = Fn10296(m, b+28, b+32, G, H, I, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133]))) = q
	if q == 0 {
		goto a
	}
	j = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	r = Fn10296(m, b+24, b+32, L, N, O, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	s = Fn10296(m, b+20, b+32, S, T, U, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142]))) = s
	if s == 0 {
		goto a
	}
	e = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	t = Fn10296(m, b+16, b+32, ac, ad, ae, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152]))) = t
	if t == 0 {
		goto a
	}
	c = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	aP = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = base.I64_rotl(aQ, int64(32))
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	v = Fn10296(m, b+12, b+32, au, av, aw, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173]))) = v
	if v == 0 {
		goto a
	}
	g = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	w = Fn10296(m, b+8, b+32, aD, aE, aF, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181]))) = w
	if w == 0 {
		goto a
	}
	f = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	x = Fn10296(m, b+4, b+32, aM, aN, aO, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189]))) = x
	if x == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		k = 0
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	n = 0
	if z == n {
		C = n
		goto c
	}
	k = n
b:
	m.G0 = b + 128
	return k
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = C
	goto b
a:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		k = p
		goto b
	}
	o = -1
	B = A + o
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		k = o
		goto b
	}
	C = o
	goto c
}
