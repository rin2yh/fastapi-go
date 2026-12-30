//go:build !arm64 && !amd64

package p133

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p132"
	"math"
	"unsafe"
)

func Fn325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G22
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G35
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G36
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+39442, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn328(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G16
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn329(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G23
	if d != ai {
		goto r
	}
	aj = m.G23
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn329(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G18
	if d != am {
		goto t
	}
	an = m.G18
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn330(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G35
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn329(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G29
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[0])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12836)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[0])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G29
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12836)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G30
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G29
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G29
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G28
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+47128)
	a = m.M
	return 0
p:
	aj = m.G30
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G29
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G29
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G28
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+47128)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[1])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+12836)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G28
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+47128)
	a = m.M
	return 0
}
func Fn444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G22
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G35
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G36
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+39442, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn446(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G16
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn447(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G23
	if d != ai {
		goto r
	}
	aj = m.G23
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn447(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G18
	if d != am {
		goto t
	}
	an = m.G18
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn448(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G35
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn447(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, V, b, W, r, s, v, t, X, Y, d, i, Z, aa, ab, j int32
	var w, f, x, k, y, ac, z, A, l, ad, n, ae, af, ag, B, C int32
	var ah, D, E, F, G, H, e, I, ai, o, aj, ak, J, al, p, K int32
	var L, g, N, O, P, Q, R, S, c, q, T, U, h int32
	var am int64
	_, _, _ = ab, ad, ag
	u = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	W = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == u {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 14241
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 99017
	ae = m.G26
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, n+98397, b)
	a = m.M
a:
	H = m.G1
	Fn508(m, H+14237, 1007, H+2099)
	a = m.M
	h = 0
c:
	m.G0 = b + 80
	return h
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		h = c
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		h = c
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		h = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = R
	goto b
d:
	N = m.G1
	Fn508(m, N+14237, 1007, N+2099)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		c = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	Q = 0
	if P != 0 {
		c = Q
		goto b
	}
	R = Q
	S = g
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
m:
	ai = m.G2
	o = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	J = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	p = Fn697(m, aj, ai+136, ak, e, J, J, al)
	a = m.M
	if p == 0 {
		g = e
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L == 0 {
		R = p
		S = e
		goto h
	}
	c = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+152))
	D = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, k, 0)
	a = m.M
	if D != 0 {
		e = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		g = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	g = G
	goto d
n:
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
e:
	x = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if y < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ac != 80 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4]))) = A
	l = *(*int32)(unsafe.Add(a, uint32(z+878996+A<<2)+3268))
	base.MemoryFill(m, l, int32(0), int32(80))
	ad = m.Env.PyObject_Init(m, l, k)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	e = l
	goto i
f:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	f = j
	goto e
g:
	t = 0
	X = m.G1
	Y = Fn641(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, X+14241, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < t {
		goto n
	}
	if l2 != 0 {
		f = d
		goto e
	}
	if d != 0 {
		f = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 14241
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 99017
	Z = m.G26
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, i+98397, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G29
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[9])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12836)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[9])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G29
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12836)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G30
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G29
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G29
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G28
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+47128)
	a = m.M
	return 0
p:
	aj = m.G30
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G29
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G29
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G28
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+47128)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[10])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+12836)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G28
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+47128)
	a = m.M
	return 0
}
func Fn942(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G22
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G35
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G36
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+39442, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn945(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G16
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn946(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G23
	if d != ai {
		goto r
	}
	aj = m.G23
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn946(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G18
	if d != am {
		goto t
	}
	an = m.G18
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn947(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G35
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn946(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn1001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G29
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[11])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12836)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[11])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G29
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12836)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G30
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G29
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G29
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G28
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+47128)
	a = m.M
	return 0
p:
	aj = m.G30
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G29
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G29
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G28
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+47128)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[12])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+12836)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G28
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+47128)
	a = m.M
	return 0
}
func Fn1161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, T, b, U, p, q, w, r, V, W, d, j, X, Y, Z, k int32
	var x, c, aa, ab, y, l, ac, ad, ae, z, A, B, C, e, D, af int32
	var ag, g, E, F, G, H, ah, ai, h, I, J, K, aj, ak, n, L int32
	var N, O, P, s, t, u, Q, f, o, R, S, i int32
	var al int64
	_, _ = Z, ae
	v = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	U = m.G1
	al = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	if l3 == v {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 16854
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 99017
	ac = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+98397, b)
	a = m.M
a:
	C = m.G1
	Fn1009(m, C+16827, 105, C+2354)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		i = f
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		i = f
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		i = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = f
	goto b
d:
	Fn975(m, t)
	a = m.M
	Fn975(m, s)
	a = m.M
	Q = m.G1
	Fn1009(m, Q+16827, u, Q+2354)
	a = m.M
	f = 0
	goto c
i:
	s = O
	t = 0
	u = P
	goto d
e:
	D = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
	ag = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[15])))
	g = m.Env.PyUnicode_Replace(m, e, af, ag, int32(-1))
	a = m.M
	if g != 0 {
		goto n
	}
	s = 0
	t = e
	u = 107
	goto d
o:
	B = m.Env.PyObject_Str(m, c)
	a = m.M
	if B != 0 {
		e = B
		goto e
	}
	O = 0
	P = 107
	goto i
p:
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
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = m.G15
	if aa != ab {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		e = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	e = c
	goto e
g:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	c = k
	goto f
h:
	r = 0
	V = m.G1
	W = Fn1155(m, l3, l1+l2<<2, b+64, r, b+76, l2, p, V+16854, r)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < r {
		goto p
	}
	if l2 != 0 {
		c = d
		goto f
	}
	if d != 0 {
		c = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 16854
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 99017
	X = m.G26
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+98397, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = w + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto h
n:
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
	G = 108
	H = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[16])))
	ai = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[17])))
	h = m.Env.PyUnicode_Replace(m, g, ah, ai, int32(-1))
	a = m.M
	if h == 0 {
		O = g
		P = G
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	K = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[18])))
	ak = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[19])))
	n = m.Env.PyUnicode_Replace(m, h, aj, ak, int32(-1))
	a = m.M
	if n == 0 {
		s = 0
		t = h
		u = G
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		f = n
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		f = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = n
	goto c
}
func Fn1261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, t, W, X, d, j, Y, Z, aa, k int32
	var w, f, x, l, y, ab, z, A, n, ac, o, ad, ae, af, B, C int32
	var ag, D, E, F, G, H, e, I, ah, g, ai, aj, ak, al, am, p int32
	var J, K, h, L, N, O, P, Q, R, c, q, S, T, i int32
	var an int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 19672
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 99017
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+98397, b)
	a = m.M
a:
	H = m.G1
	Fn1009(m, H+19499, 755, H+2354)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		i = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		i = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		i = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn1009(m, L+19499, 755, L+2354)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = h
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = f
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
m:
	ah = m.G2
	g = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	p = Fn1167(m, ai, ah+419, aj, e, ak, al, am)
	a = m.M
	if p == 0 {
		h = e
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K == 0 {
		Q = p
		R = e
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if D != 0 {
		e = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		h = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	h = G
	goto d
n:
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
e:
	x = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[21])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ab != 76 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[22]))) = A
	n = *(*int32)(unsafe.Add(a, uint32(z+883668+A<<2)+uint32(_consts[28])))
	base.MemoryFill(m, n, int32(0), int32(76))
	ac = m.Env.PyObject_Init(m, n, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	e = n
	goto i
f:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	f = k
	goto e
g:
	t = 0
	W = m.G1
	X = Fn1155(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, W+19672, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < t {
		goto n
	}
	if l2 != 0 {
		f = d
		goto e
	}
	if d != 0 {
		f = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 19672
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 99017
	Y = m.G26
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+98397, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn1428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G29
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[29])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12836)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[29])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G29
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12836)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G30
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G29
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G29
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G28
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+47128)
	a = m.M
	return 0
p:
	aj = m.G30
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G29
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G29
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G28
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+47128)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[30])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+12836)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G28
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+47128)
	a = m.M
	return 0
}
func Fn1717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G29
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[31])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12836)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[31])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G29
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12836)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G30
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G29
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G29
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G28
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+47128)
	a = m.M
	return 0
p:
	aj = m.G30
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G29
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G29
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G28
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+47128)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[32])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+12836)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G28
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+47128)
	a = m.M
	return 0
}
func Fn1830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G22
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G35
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G36
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+39442, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn1838(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G16
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn1839(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G23
	if d != ai {
		goto r
	}
	aj = m.G23
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn1839(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G18
	if d != am {
		goto t
	}
	an = m.G18
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn1840(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G35
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn1839(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn1898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, b, f, ai, B, aj, C, D, g, ak, q, al, E, c, am, r int32
	var F, an, d, G, H, l, I, n, o, J, ao, K, ap, aq, ar, s int32
	var L, N, t, u, O, as, P, Q, h, R, at, v, w, x, S, au int32
	var T, y, U, av, V, W, aw, ax, X, ay, Y, Z, i, az, z, aA int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	_, _, _, _ = ak, am, an, az
	ah = m.G0
	b = ah - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto j
	}
i:
	ai = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[33])))
	if B < 1 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != 12 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[33]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+893092+D<<2)+1004))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ak = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-f {
		goto k
	}
	am = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + f
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	an = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	ao = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	K = 4
	ap = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = ar
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	h = m.Env.PyTuple_New(m, f)
	a = m.M
	if h != 0 {
		goto o
	}
	k = 0
b:
	if f < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	at = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if at == R {
		goto r
	}
	v = h + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = au
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = av
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	aw = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if aw != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	ax = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[33])))
	if X < 1 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay != 12 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[33]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+893092+Z<<2)+1004))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	az = m.Env.PyObject_Init(m, i, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	j = i
h:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn2448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, T, b, U, r, s, u, V, W, d, k, X, Y, Z, l, v int32
	var f, w, n, x, aa, y, z, g, ab, o, ac, ad, ae, A, B, af int32
	var C, D, E, F, G, e, H, ag, h, ah, ai, aj, ak, al, p, I int32
	var J, i, K, L, N, O, P, Q, c, q, R, S, j int32
	var am int64
	_, _, _ = Z, ab, ae
	t = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	U = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == t {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 20676
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 99017
	ac = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, o+98397, b)
	a = m.M
a:
	G = m.G1
	Fn2297(m, G+20647, 484, G+2516)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		j = c
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	c = P
	goto b
d:
	K = m.G1
	Fn2297(m, K+20647, 484, K+2516)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		c = 0
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	O = 0
	if N != 0 {
		c = O
		goto b
	}
	P = O
	Q = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
m:
	ag = m.G2
	h = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	p = Fn2450(m, ah, ag+1109, ai, e, aj, ak, al)
	a = m.M
	if p == 0 {
		i = e
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		c = p
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J == 0 {
		P = p
		Q = e
		goto h
	}
	c = p
	goto b
j:
	af = *(*int32)(unsafe.Add(a, uint32(n)+152))
	C = m.T0[af].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if C != 0 {
		e = C
		goto i
	}
	D = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		i = D
		goto d
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = E + 1
	i = F
	goto d
n:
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
e:
	w = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[35])))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[36])))
	if x < 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aa != 12 {
		goto j
	}
	y = m.G1
	z = x + -1
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[36]))) = z
	g = *(*int32)(unsafe.Add(a, uint32(y+896388+z<<2)+1384))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ab = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < v {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	V = m.G1
	W = Fn2386(m, l3, l1+l2<<2, b+64, b+76, l2, r, V+20676)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < 0 {
		goto n
	}
	if l2 != 0 {
		f = d
		goto e
	}
	if d != 0 {
		f = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 20676
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 99017
	X = m.G26
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, k+98397, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < u {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = u + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn3041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, O, b, P, o, p, t, q, Q, R, e, h, S, T, U, i int32
	var u, c, j, d, V, v, W, w, X, k, Y, Z, aa, x, y, ab int32
	var z, l, A, ac, B, ad, C, ae, af, ag, ah, D, E, F, G, r int32
	var H, n, I, J, f, K, L, N, g int32
	var ai int64
	_, _ = U, aa
	s = 0
	O = m.G0
	b = O - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	P = m.G1
	ai = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	if l3 == s {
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
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 40722
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 99017
	Y = m.G26
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+98397, b)
	a = m.M
a:
	N = m.G1
	Fn2814(m, N+40671, 1202, N+3024)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
c:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		g = f
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
	goto b
l:
	J = m.G1
	Fn2814(m, J+40671, 1203, J+3024)
	a = m.M
	if c == 0 {
		g = j
		goto b
	}
	f = j
	goto c
h:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if z < 0 {
		goto m
	}
	if 1073741823 < l {
		goto i
	}
	A = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	ac = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[44])))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ad)+76))
	if C == 0 {
		goto n
	}
	ae = m.G5
	af = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, c, B, ae)
	a = m.M
	D = af
o:
	if 0 <= D {
		goto p
	}
	n = 1204
e:
	I = m.G1
	Fn2814(m, I+40671, n, I+3024)
	a = m.M
	f = 0
	goto c
q:
	ab = m.Env.PyObject_SetAttr(m, c, v, d)
	a = m.M
	z = ab
	goto h
r:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	j = 0
	d = m.Env.PyList_New(m, j)
	a = m.M
	if d == j {
		goto l
	}
	V = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[43])))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(W)+76))
	if w == 0 {
		goto q
	}
	X = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, c, v, d)
	a = m.M
	z = X
	goto h
f:
	if l2 != 1 {
		goto k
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
g:
	q = 0
	Q = m.G1
	R = Fn2916(m, l3, l1+l2<<2, b+64, q, b+76, l2, o, Q+40722, q)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R < q {
		goto r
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 40722
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	S = m.G26
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+98397, b+32)
	a = m.M
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < t {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = t + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto g
m:
	r = 1203
	if 1073741823 < l {
		n = r
		goto e
	}
	H = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		n = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = r
	goto e
n:
	ag = m.G5
	ah = m.Env.PyObject_SetAttr(m, c, B, ag)
	a = m.M
	D = ah
	goto o
p:
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		f = E
		goto c
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	f = G
	goto c
}
func Fn4245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, U, b, V, q, r, u, W, X, d, i, Y, Z, aa, j, v int32
	var f, w, k, x, ab, y, z, l, ac, n, ad, ae, af, A, B, ag int32
	var C, D, E, F, G, e, H, ah, s, ai, I, aj, o, J, K, g int32
	var L, N, O, P, Q, R, c, p, S, T, h int32
	var ak int64
	_, _, _ = aa, ac, af
	t = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	V = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	if l3 == t {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 46746
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 99017
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, n+98397, b)
	a = m.M
a:
	G = m.G1
	Fn4118(m, G+46726, 32, G+924)
	a = m.M
	h = 0
c:
	m.G0 = b + 80
	return h
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		h = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		h = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		h = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn4118(m, L+46726, 32, L+924)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = g
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
m:
	ah = m.G2
	s = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[48])))
	I = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[49])))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[50])))
	o = Fn4248(m, ah+2132, ai, e, I, I, aj)
	a = m.M
	if o == 0 {
		g = e
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		c = o
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K == 0 {
		Q = o
		R = e
		goto h
	}
	c = o
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+152))
	C = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, k, 0)
	a = m.M
	if C != 0 {
		e = C
		goto i
	}
	D = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		g = D
		goto d
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = E + 1
	g = F
	goto d
n:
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
e:
	w = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[46])))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[47])))
	if x < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ab != 68 {
		goto j
	}
	y = m.G1
	z = x + -1
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[47]))) = z
	l = *(*int32)(unsafe.Add(a, uint32(y+911108+z<<2)+572))
	base.MemoryFill(m, l, int32(0), int32(68))
	ac = m.Env.PyObject_Init(m, l, k)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	e = l
	goto i
f:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	f = j
	goto e
g:
	W = m.G1
	X = Fn4246(m, l3, l1+l2<<2, b+64, b+76, l2, q, W+46746)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		f = d
		goto e
	}
	if d != 0 {
		f = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 46746
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 99017
	Y = m.G26
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, i+98397, b+32)
	a = m.M
	goto a
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = u + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto g
}
func Fn5077(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var X, aI, c, s, b, e, g, Y, Z, o, aa, ab, h, i, ac, t int32
	var ad, d, aJ, aK, aL, aM, ae, aN, af, aO, j, ag, aP, aQ, aR, aS int32
	var ah, u, ai, aj, ak, al, v, p, aT, q, aU, aV, aW, w, x, am int32
	var an, y, ao, ap, aX, aq, ar, r, aY, z, A, B, C, as, D, E int32
	var F, at, G, k, au, H, I, av, aw, J, aZ, l, K, L, N, O int32
	var ax, P, Q, R, ay, S, n, az, T, U, aA, aB, V, a0, a1 int32
	var aC, aD, aE, aF, aG, aH, W, a2, f float64
	X = 0
	aI = m.G0
	c = aI - 48
	m.G0 = c
	s = X - l1
	b = X
g:
	e = l1 + b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(g+-9) < 5 {
		goto d
	}
	if g == 32 {
		goto d
	}
	Y = l1 + l2
	Z = Y + -1
	if uint32(Z) <= uint32(e) {
		h = Y
		goto e
	}
	o = Z
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(aa+-9) < 5 {
		goto i
	}
	if aa != 32 {
		goto j
	}
i:
	ab = o + -1
	if uint32(e) < uint32(ab) {
		o = ab
		goto h
	}
	h = e + 1
e:
	i = h + s - b
	if i < 1 {
		goto a
	}
	ac = base.B2i32(g == 43) | base.B2i32(g == 45)
	t = h - ac + s
	ad = t + -3
	d = l1 + ac + b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aJ + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto k
	default:
	case 27, 59:
		goto l
	case 32, 64:
		goto m
	}
a:
	a2 = Fn5081(m, l0)
	a = m.M
	f = a2
b:
	m.G0 = c + 48
	return f
d:
	b = b + 1
	goto g
j:
	h = o + 1
	goto e
k:
	ah = 1
	if ah < i {
		goto n
	}
	u = ah
o:
	ai = u & 3
	aj = 0
	if i < 4 {
		am = aj
		an = aj
		goto p
	}
	ak = 0
	al = ak
	v = ak
q:
	p = e + v
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 95
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	w = al + base.B2i32(aT != q) + base.B2i32(aU != q) + base.B2i32(aV != q) + base.B2i32(aW != q)
	x = v + 4
	if u&2147483644 != x {
		al = w
		v = x
		goto q
	}
	if ai == 0 {
		r = w
		goto r
	}
	am = w
	an = x
p:
	y = l1 + an + b
	ao = am
	ap = ai
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aq = ao + base.B2i32(aX != 95)
	ar = ap + -1
	if ar != 0 {
		y = y + 1
		ao = aq
		ap = ar
		goto s
	}
	r = aq
r:
	if h-r+s != b {
		goto t
	}
	aF = m.Env.PyOS_string_to_double(m, e, c+44, int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aY != h {
		W = aF
		goto c
	}
	f = aF
	goto b
l:
	if uint32(t-b) < 3 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ae = 223
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	af = base.B2i32(aM&ae == 78) & base.B2i32(aN&ae == 70)
	if ad != b {
		goto f
	}
	if af == 0 {
		goto f
	}
	if g == 45 {
		goto u
	}
	aD = math.Float64frombits(uint64(0x7ff0000000000000))
v:
	f = aD
	goto b
m:
	if ad != b {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aK&223 != 65 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aL&-33&255 != 78 {
		goto a
	}
	if g == 45 {
		goto w
	}
	aC = math.Float64frombits(uint64(0x7ff8000000000000))
x:
	f = aC
	goto b
w:
	aC = math.Float64frombits(uint64(0xfff8000000000000))
	goto x
f:
	if t+-8 != b {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	j = 223
	ag = 73
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	if af&(base.B2i32(aO&j == ag)&base.B2i32(aP&j == 78)&base.B2i32(aQ&j == ag)&base.B2i32(aR&j == 84)&base.B2i32(aS&j == 89)) != 1 {
		goto a
	}
	if g == 45 {
		goto y
	}
	aE = math.Float64frombits(uint64(0x7ff0000000000000))
z:
	f = aE
	goto b
u:
	aD = math.Float64frombits(uint64(0xfff0000000000000))
	goto v
y:
	aE = math.Float64frombits(uint64(0xfff0000000000000))
	goto z
n:
	u = i
	goto o
c:
	if base.F64_ne(W, float64(-1)) != 0 {
		goto a
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		f = float64(-1)
		goto b
	}
	goto a
t:
	if 39 < uint32(r) {
		goto A
	}
	A = e
	C = c
	D = i
	F = 0
	G = 1
	z = A
	B = C
	as = D
	E = F
	at = G
B:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(k)
	au = 95
	H = base.B2i32(k == au) | base.B2i32(k == 46) | base.B2i32(k&223 == 69)
	I = B + base.B2i32(k != au)
	av = as + -1
	if av != 0 {
		A = z + 1
		C = I
		D = av
		F = at&H | E
		G = H
		z = A
		B = C
		as = D
		E = F
		at = G
		goto B
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aw)
	if E|H != 0 {
		goto C
	}
	J = I
D:
	if J == 0 {
		goto a
	}
	aG = m.Env.PyOS_string_to_double(m, c, c+44, int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aZ != J {
		W = aG
		goto c
	}
	f = aG
	goto b
A:
	l = m.Env.PyMem_Malloc(m, r+1)
	a = m.M
	if l == 0 {
		goto a
	}
	L = e
	O = l
	P = i
	R = 0
	S = 1
	K = L
	N = O
	ax = P
	Q = R
	ay = S
E:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(n)
	az = 95
	T = base.B2i32(n == az) | base.B2i32(n == 46) | base.B2i32(n&223 == 69)
	U = N + base.B2i32(n != az)
	aA = ax + -1
	if aA != 0 {
		L = K + 1
		O = U
		P = aA
		R = ay&T | Q
		S = T
		K = L
		N = O
		ax = P
		Q = R
		ay = S
		goto E
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aB)
	if Q|T != 0 {
		goto F
	}
	V = U
G:
	if V != 0 {
		goto H
	}
	m.Env.PyMem_Free(m, l)
	a = m.M
	goto a
C:
	J = aw
	goto D
H:
	aH = m.Env.PyOS_string_to_double(m, l, c+44, int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.Env.PyMem_Free(m, l)
	a = m.M
	if a0 == V {
		f = aH
		goto b
	}
	W = aH
	goto c
F:
	V = aB
	goto G
}
func Fn5088(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G22
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G35
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G36
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+39442, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn5095(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G16
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn5096(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G23
	if d != ai {
		goto r
	}
	aj = m.G23
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn5096(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G18
	if d != am {
		goto t
	}
	an = m.G18
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn5097(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G35
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn5096(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn5252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 3
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G29
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[51])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12836)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[52])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[51])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G29
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[51])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12836)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G30
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G29
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G29
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G28
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+47128)
	a = m.M
	return 0
r:
	aj = m.G30
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G29
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G29
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G28
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+47128)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+12836)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G28
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+47128)
	a = m.M
	return 0
}
func Fn5561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G22
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G35
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G36
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+39442, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn5640(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G16
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn5641(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G23
	if d != ai {
		goto r
	}
	aj = m.G23
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn5641(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G18
	if d != am {
		goto t
	}
	an = m.G18
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn5642(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G35
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn5641(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn5595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, b, f, ai, B, aj, C, D, g, ak, q, al, E, c, am, r int32
	var F, an, d, G, H, l, I, n, o, J, ao, K, ap, aq, ar, s int32
	var L, N, t, u, O, as, P, Q, h, R, at, v, w, x, S, au int32
	var T, y, U, av, V, W, aw, ax, X, ay, Y, Z, i, az, z, aA int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	_, _, _, _ = ak, am, an, az
	ah = m.G0
	b = ah - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto j
	}
i:
	ai = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[53])))
	if B < 1 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != 12 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[53]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+923636+D<<2)+1572))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ak = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-f {
		goto k
	}
	am = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + f
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	an = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	ao = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	K = 4
	ap = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = ar
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	h = m.Env.PyTuple_New(m, f)
	a = m.M
	if h != 0 {
		goto o
	}
	k = 0
b:
	if f < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	at = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if at == R {
		goto r
	}
	v = h + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = au
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = av
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	aw = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if aw != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	ax = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[53])))
	if X < 1 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay != 12 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[53]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+923636+Z<<2)+1572))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	az = m.Env.PyObject_Init(m, i, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	j = i
h:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn5780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, b, n, Q, o, R, S, T, s, U, t, V, u, d, c, e int32
	var f, p, v, W, X, Y, Z, aa, g, w, x, q, ab, ac, ad, ae int32
	var r, y, z, A, B, C, D, E, F, h, af, ag, ah, i, G, H int32
	var j, I, J, k, K, L, N, l int32
	var O, ai, aj int64
	_, _, _ = aa, ae, ah
	P = m.G0
	b = P - 112
	m.G0 = b
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	n = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	ai = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	if l3 == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	if l2 != 0 {
		goto g
	}
	R = m.G1
	S = Fn5760(m, l3, l1+l2<<2, b+64, b+96, 0, o, R+17073)
	a = m.M
	if -1 < S {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	g = T
m:
	if g == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if j == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
d:
	N = m.G1
	Fn5664(m, N+17051, 159, N+1996)
	a = m.M
	l = 0
e:
	m.G0 = b + 112
	return l
g:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + 17073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 26280
	af = m.G26
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, h+98397, b+16)
	a = m.M
	goto a
n:
	r = Fn5781(m, c, e, f, d)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto h
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto j
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		l = r
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		l = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = r
	goto e
f:
	if l2 != 0 {
		goto g
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 17073
	ab = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	ac = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, q+88246, b)
	a = m.M
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s != 0 {
		d = s
		goto o
	}
	U = m.G33
	t = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < t {
		goto p
	}
	V = m.G33
	*(*int32)(unsafe.Add(a, uint32(V))) = t + 1
p:
	u = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	d = u
o:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c != 0 {
		goto q
	}
	p = b + 64
k:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 17073
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	Y = m.G26
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, v+88246, b+48)
	a = m.M
	g = c
	goto m
q:
	e = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if e == 0 {
		p = b + 64 | 4
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if f != 0 {
		goto n
	}
	p = b + 64 | 8
	goto k
}
func Fn5932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G22
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G35
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G36
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+39442, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn6019(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G16
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn6020(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G23
	if d != ai {
		goto r
	}
	aj = m.G23
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn6020(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G18
	if d != am {
		goto t
	}
	an = m.G18
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn6021(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G35
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn6020(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn6627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, h, ak, B, al, C, D, f, am, q, an, E, c, ao, r int32
	var F, ap, d, G, H, l, I, n, o, J, aq, K, ar, as, at, s int32
	var L, N, t, u, O, au, P, Q, i, R, av, v, w, x, S, aw int32
	var T, y, U, ax, V, W, ay, az, X, aA, Y, Z, g, aB, z, aC int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	var ah, ai int64
	_, _, _, _ = am, ao, ap, aB
	aj = m.G0
	b = aj - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 0 {
		goto j
	}
i:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[58])))
	if B < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 20 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[58]))) = D
	f = *(*int32)(unsafe.Add(a, uint32(C+932916+D<<2)+432))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
	am = m.Env.PyObject_Init(m, f, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	e = f
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-h {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + h
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	aq = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	K = 4
	ar = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = at
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	i = m.Env.PyTuple_New(m, h)
	a = m.M
	if i != 0 {
		goto o
	}
	k = 0
b:
	if h < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == R {
		goto r
	}
	v = i + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = aw
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = ax
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	ay = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ay != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	az = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[58])))
	if X < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 20 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[58]))) = Z
	g = *(*int32)(unsafe.Add(a, uint32(Y+932916+Z<<2)+432))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(g))) = ai
	aB = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	j = g
h:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn6861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, b, f, ai, B, aj, C, D, j, ak, q, al, E, c, am, r int32
	var F, an, d, G, H, k, I, l, n, J, ao, K, ap, aq, ar, s int32
	var L, N, t, u, O, as, P, Q, g, R, at, v, w, x, S, au int32
	var T, y, U, av, V, W, aw, ax, X, ay, Y, Z, o, az, z, aA int32
	var aa, h, ab, ac, i, A, ad, p, ae, af, ag, e int32
	_, _, _, _ = ak, am, an, az
	ah = m.G0
	b = ah - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto j
	}
i:
	ai = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[59])))
	if B < 1 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != 68 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[59]))) = D
	j = *(*int32)(unsafe.Add(a, uint32(C+934468+D<<2)+1164))
	base.MemoryFill(m, j, int32(0), int32(68))
	ak = m.Env.PyObject_Init(m, j, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	e = j
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-f {
		goto k
	}
	am = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + f
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	an = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	k = H
	I = H
m:
	l = d + k
	n = l1 + k
	J = 16
	ao = *(*int32)(unsafe.Add(a, uint32(n+J)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	K = 4
	ap = *(*int32)(unsafe.Add(a, uint32(n+20)))
	*(*int32)(unsafe.Add(a, uint32(l+K))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(n+24)))
	*(*int32)(unsafe.Add(a, uint32(l+8))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(n+28)))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = ar
	s = I + K
	if c&2147483644 != s {
		k = k + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	g = m.Env.PyTuple_New(m, f)
	a = m.M
	if g != 0 {
		goto o
	}
	i = 0
b:
	if f < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = i
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = i
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	at = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if at == R {
		goto r
	}
	v = g + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = au
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = av
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	aw = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if aw != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	ax = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[59])))
	if X < 1 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay != 68 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[59]))) = Z
	o = *(*int32)(unsafe.Add(a, uint32(Y+934468+Z<<2)+1164))
	base.MemoryFill(m, o, int32(0), int32(68))
	az = m.Env.PyObject_Init(m, o, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	h = o
h:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		i = h
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = h
	goto b
g:
	z = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		h = z
		goto h
	}
	h = aa
	goto h
}
func Fn7137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G22
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G35
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G36
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+39442, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn7139(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G16
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn7140(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G23
	if d != ai {
		goto r
	}
	aj = m.G23
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn7140(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G18
	if d != am {
		goto t
	}
	an = m.G18
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn7141(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G35
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn7140(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn7228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G22
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G35
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G36
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+39442, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn7230(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G16
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn7223(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G23
	if d != ai {
		goto r
	}
	aj = m.G23
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn7223(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G18
	if d != am {
		goto t
	}
	an = m.G18
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn7231(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G35
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn7223(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn7563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, f, ak, B, al, C, D, g, am, q, an, E, c, ao, r int32
	var F, ap, d, G, H, l, I, n, o, J, aq, K, ar, as, at, s int32
	var L, N, t, u, O, au, P, Q, h, R, av, v, w, x, S, aw int32
	var T, y, U, ax, V, W, ay, az, X, aA, Y, Z, i, aB, z, aC int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	var ah, ai int64
	_, _, _, _ = am, ao, ap, aB
	aj = m.G0
	b = aj - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto j
	}
i:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[60])))
	if B < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 16 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[60]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+941236+D<<2)+628))
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(g))) = ah
	am = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-f {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + f
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	aq = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	K = 4
	ar = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = at
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	h = m.Env.PyTuple_New(m, f)
	a = m.M
	if h != 0 {
		goto o
	}
	k = 0
b:
	if f < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == R {
		goto r
	}
	v = h + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = aw
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = ax
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	ay = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ay != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	az = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[60])))
	if X < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 16 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[60]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+941236+Z<<2)+628))
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(i))) = ai
	aB = m.Env.PyObject_Init(m, i, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	j = i
h:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn7848(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var X, aI, c, s, b, e, g, Y, Z, o, aa, ab, h, i, ac, t int32
	var ad, d, aJ, aK, aL, aM, ae, aN, af, aO, j, ag, aP, aQ, aR, aS int32
	var ah, u, ai, aj, ak, al, v, p, aT, q, aU, aV, aW, w, x, am int32
	var an, y, ao, ap, aX, aq, ar, r, aY, z, A, B, C, as, D, E int32
	var F, at, G, k, au, H, I, av, aw, J, aZ, l, K, L, N, O int32
	var ax, P, Q, R, ay, S, n, az, T, U, aA, aB, V, a0, a1 int32
	var aC, aD, aE, aF, aG, aH, W, a2, f float64
	X = 0
	aI = m.G0
	c = aI - 48
	m.G0 = c
	s = X - l1
	b = X
g:
	e = l1 + b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(g+-9) < 5 {
		goto d
	}
	if g == 32 {
		goto d
	}
	Y = l1 + l2
	Z = Y + -1
	if uint32(Z) <= uint32(e) {
		h = Y
		goto e
	}
	o = Z
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(aa+-9) < 5 {
		goto i
	}
	if aa != 32 {
		goto j
	}
i:
	ab = o + -1
	if uint32(e) < uint32(ab) {
		o = ab
		goto h
	}
	h = e + 1
e:
	i = h + s - b
	if i < 1 {
		goto a
	}
	ac = base.B2i32(g == 43) | base.B2i32(g == 45)
	t = h - ac + s
	ad = t + -3
	d = l1 + ac + b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aJ + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto k
	default:
	case 27, 59:
		goto l
	case 32, 64:
		goto m
	}
a:
	a2 = Fn7851(m, l0)
	a = m.M
	f = a2
b:
	m.G0 = c + 48
	return f
d:
	b = b + 1
	goto g
j:
	h = o + 1
	goto e
k:
	ah = 1
	if ah < i {
		goto n
	}
	u = ah
o:
	ai = u & 3
	aj = 0
	if i < 4 {
		am = aj
		an = aj
		goto p
	}
	ak = 0
	al = ak
	v = ak
q:
	p = e + v
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 95
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	w = al + base.B2i32(aT != q) + base.B2i32(aU != q) + base.B2i32(aV != q) + base.B2i32(aW != q)
	x = v + 4
	if u&2147483644 != x {
		al = w
		v = x
		goto q
	}
	if ai == 0 {
		r = w
		goto r
	}
	am = w
	an = x
p:
	y = l1 + an + b
	ao = am
	ap = ai
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aq = ao + base.B2i32(aX != 95)
	ar = ap + -1
	if ar != 0 {
		y = y + 1
		ao = aq
		ap = ar
		goto s
	}
	r = aq
r:
	if h-r+s != b {
		goto t
	}
	aF = m.Env.PyOS_string_to_double(m, e, c+44, int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aY != h {
		W = aF
		goto c
	}
	f = aF
	goto b
l:
	if uint32(t-b) < 3 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ae = 223
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	af = base.B2i32(aM&ae == 78) & base.B2i32(aN&ae == 70)
	if ad != b {
		goto f
	}
	if af == 0 {
		goto f
	}
	if g == 45 {
		goto u
	}
	aD = math.Float64frombits(uint64(0x7ff0000000000000))
v:
	f = aD
	goto b
m:
	if ad != b {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aK&223 != 65 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aL&-33&255 != 78 {
		goto a
	}
	if g == 45 {
		goto w
	}
	aC = math.Float64frombits(uint64(0x7ff8000000000000))
x:
	f = aC
	goto b
w:
	aC = math.Float64frombits(uint64(0xfff8000000000000))
	goto x
f:
	if t+-8 != b {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	j = 223
	ag = 73
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	if af&(base.B2i32(aO&j == ag)&base.B2i32(aP&j == 78)&base.B2i32(aQ&j == ag)&base.B2i32(aR&j == 84)&base.B2i32(aS&j == 89)) != 1 {
		goto a
	}
	if g == 45 {
		goto y
	}
	aE = math.Float64frombits(uint64(0x7ff0000000000000))
z:
	f = aE
	goto b
u:
	aD = math.Float64frombits(uint64(0xfff0000000000000))
	goto v
y:
	aE = math.Float64frombits(uint64(0xfff0000000000000))
	goto z
n:
	u = i
	goto o
c:
	if base.F64_ne(W, float64(-1)) != 0 {
		goto a
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		f = float64(-1)
		goto b
	}
	goto a
t:
	if 39 < uint32(r) {
		goto A
	}
	A = e
	C = c
	D = i
	F = 0
	G = 1
	z = A
	B = C
	as = D
	E = F
	at = G
B:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(k)
	au = 95
	H = base.B2i32(k == au) | base.B2i32(k == 46) | base.B2i32(k&223 == 69)
	I = B + base.B2i32(k != au)
	av = as + -1
	if av != 0 {
		A = z + 1
		C = I
		D = av
		F = at&H | E
		G = H
		z = A
		B = C
		as = D
		E = F
		at = G
		goto B
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aw)
	if E|H != 0 {
		goto C
	}
	J = I
D:
	if J == 0 {
		goto a
	}
	aG = m.Env.PyOS_string_to_double(m, c, c+44, int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aZ != J {
		W = aG
		goto c
	}
	f = aG
	goto b
A:
	l = m.Env.PyMem_Malloc(m, r+1)
	a = m.M
	if l == 0 {
		goto a
	}
	L = e
	O = l
	P = i
	R = 0
	S = 1
	K = L
	N = O
	ax = P
	Q = R
	ay = S
E:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(n)
	az = 95
	T = base.B2i32(n == az) | base.B2i32(n == 46) | base.B2i32(n&223 == 69)
	U = N + base.B2i32(n != az)
	aA = ax + -1
	if aA != 0 {
		L = K + 1
		O = U
		P = aA
		R = ay&T | Q
		S = T
		K = L
		N = O
		ax = P
		Q = R
		ay = S
		goto E
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aB)
	if Q|T != 0 {
		goto F
	}
	V = U
G:
	if V != 0 {
		goto H
	}
	m.Env.PyMem_Free(m, l)
	a = m.M
	goto a
C:
	J = aw
	goto D
H:
	aH = m.Env.PyOS_string_to_double(m, l, c+44, int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.Env.PyMem_Free(m, l)
	a = m.M
	if a0 == V {
		f = aH
		goto b
	}
	W = aH
	goto c
F:
	V = aB
	goto G
}
func Fn8104(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, J, r, K, L, N, i, O, P, Q, s, t, u, R, S, v int32
	var T, h, j, U, w, x, V, y, z, e, A, k, l, n, W, X int32
	var o, B, Y, p, Z, aa, ab, C, D, E, ac, ad, ae, af, ag, ah int32
	var ai, F, aj, G, ak, al, am, an, ao, H, ap, aq, ar, as, at, au int32
	var av, aw, q, ax, ay, c, I, b int32
	var az, aA, f, g float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = m.G12
	if d != J {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G12
	if r != K {
		goto h
	}
	az = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	L = m.G33
	if base.F64_eq(aA, az) != 0 {
		goto b
	}
	b = L
a:
	return b
d:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
	return c
f:
	ay = m.G34
	c = ay
	goto d
e:
	ax = m.G33
	if q != 0 {
		c = ax
		goto d
	}
	goto f
b:
	aw = m.G34
	return aw
i:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = au - av
	goto e
c:
	at = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	b = at
	goto a
g:
	S = m.G11
	if d != S {
		goto j
	}
	if l0 == l1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = m.G11
	if v != T {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != j {
		goto l
	}
	e = int32(uint32(h) >> 3)
m:
	if e == 0 {
		goto f
	}
	if e == 1 {
		goto i
	}
	A = e<<2 + 8
	k = l0 + A
	l = l1 + A
	n = e
n:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	o = W - X
	if uint32(n) < 2 {
		q = o
		goto e
	}
	B = -4
	if o == 0 {
		k = k + B
		l = l + B
		n = n + -1
		goto n
	}
	q = o
	goto e
h:
	N = m.G11
	if r != N {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = m.G33
	if base.F64_eq(f, base.F64_convert_i32_s(O*(1-i&3))) != 0 {
		goto b
	}
	b = P
	goto a
o:
	Q = m.G33
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(f)<<1) {
		b = Q
		goto a
	}
	s = i & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto p
	}
	t = m.G33
	if 1 < uint32(s) {
		b = t
		goto a
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		b = t
		goto a
	}
q:
	R = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	return R
p:
	u = m.G33
	if s == 0 {
		b = u
		goto a
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		b = u
		goto a
	}
	goto q
j:
	ad = m.G15
	if d != ad {
		goto r
	}
	if l0 == l1 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = m.G15
	if ae != af {
		goto c
	}
	ag = m.G33
	ah = m.G34
	ai = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	if ai != 0 {
		goto s
	}
	F = ag
t:
	return F
k:
	Y = m.G12
	if v != Y {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = m.G33
	if base.F64_ne(g, base.F64_convert_i32_s(Z*(1-p&3))) != 0 {
		b = aa
		goto a
	}
	goto b
l:
	U = m.G33
	w = 3
	x = h & w
	if x != j&w {
		c = U
		goto d
	}
	V = m.G33
	y = 3
	z = int32(uint32(h) >> (uint(y) % 32))
	if base.B2i32(z-int32(uint32(j)>>(uint(y)%32)) != 0)&base.B2i32(x != 1) != 0 {
		c = V
		goto d
	}
	e = z
	goto m
u:
	ab = m.G33
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(g)<<1) {
		b = ab
		goto a
	}
	C = p & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto v
	}
	D = m.G33
	if 1 < uint32(C) {
		b = D
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		b = D
		goto a
	}
w:
	ac = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	return ac
v:
	E = m.G33
	if C == 0 {
		b = E
		goto a
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		b = E
		goto a
	}
	goto w
r:
	aj = m.G17
	if d != aj {
		goto x
	}
	if l0 == l1 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = m.G17
	if G != ak {
		goto y
	}
	al = Fn8105(m, l0, l1)
	a = m.M
	return al
s:
	F = ah
	goto t
x:
	ao = m.G25
	if d != ao {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = m.G25
	if H != ap {
		goto z
	}
	aq = Fn8107(m, l0, l1)
	a = m.M
	return aq
y:
	am = m.G25
	if G != am {
		goto c
	}
	an = Fn8106(m, l0, l1)
	a = m.M
	return an
z:
	ar = m.G17
	if H != ar {
		goto c
	}
	as = Fn8108(m, l0, l1)
	a = m.M
	return as
}
func Fn8204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, g, ad, j, k, d, v, ae, af, ag, w, x, ah, ai, y, z int32
	var p, l, A, aj, B, q, b, n, e, ak, al, C, am, r, D, s int32
	var E, F, t, u, G, H, an, ao, ap, I, J, K, L, N, O, P int32
	var o, Q, R, aq, c, S, ar, as, at, T, au, U, V, W, av, X int32
	var aw, Y, ax, Z, ay, az, h, i, aA, aa, f, ab int32
	_, _ = ag, at
	ac = m.G0
	g = ac - 32
	m.G0 = g
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ad != 0 {
		ab = 0
		goto k
	}
	j = 0
	if l2 == j {
		h = j
		i = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if d != 0 {
		goto l
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 89567
	ae = m.G50
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, v+9653, g)
	a = m.M
	w = 0
	h = w
	i = w
b:
	Fn7894(m, i)
	a = m.M
	Fn7894(m, h)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aA == 0 {
		f = j
		goto a
	}
	aa = m.G1
	Fn8169(m)
	a = m.M
	Fn7935(m, aa+34517, 812, aa+1860)
	a = m.M
	f = j
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7948(m, l0)
	a = m.M
	ab = f
k:
	m.G0 = g + 32
	return ab
l:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = m.G22
	if x == ah {
		goto m
	}
	ai = m.G16
	if x != ai {
		goto n
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y <= 1073741823 {
		goto o
	}
	q = 0
	b = d
	n = 0
e:
	e = q
p:
	if n != 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = m.G22
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ak != al {
		goto r
	}
	if C <= e {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(am+e<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if D < 1073741824 {
		F = D
		t = r
		goto f
	}
	u = r
g:
	O = e + 1
	P = u
s:
	o = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = P
	if o == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	aq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if c != 0 {
		goto t
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = S + 57900
	ar = m.G9
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, S+59457, g+16)
	a = m.M
u:
	h = 0
	i = b
	goto b
n:
	p = 0
	l = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if l == p {
		h = p
		i = p
		goto b
	}
	A = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	B = *(*int32)(unsafe.Add(a, uint32(aj)+112))
	if B == A {
		h = A
		i = l
		goto b
	}
	q = -1
	b = l
	n = B
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
	z = 0
	q = z
	b = d
	n = z
	goto e
h:
	av = m.G33
	X = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < X {
		goto v
	}
	aw = m.G33
	*(*int32)(unsafe.Add(a, uint32(aw))) = X + 1
v:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = m.G33
	if 1073741823 < Y {
		f = ax
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	ay = m.G33
	if Z != 0 {
		f = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	az = m.G33
	f = az
	goto a
t:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
w:
	au = *(*int32)(unsafe.Add(a, uint32(k)+16))
	U = m.Env.PyObject_IsSubclass(m, au, c)
	a = m.M
	if U != -1 {
		goto x
	}
	h = c
	i = b
	goto b
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	K = m.G34
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		f = K
		goto a
	}
	N = m.G34
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	f = N
	goto a
q:
	G = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if G != 0 {
		O = e
		P = G
		goto s
	}
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto c
	}
	an = m.G37
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = Fn7959(m, H, ao)
	a = m.M
	if ap == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
	u = t
	goto g
r:
	if C <= e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+16+e<<2)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		u = s
		goto g
	}
	F = E
	t = s
	goto f
x:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if U == 0 {
		e = O
		goto p
	}
	goto h
	goto h
}
func Fn8544(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G22
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G35
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G36
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+39442, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn8594(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G16
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn8595(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G23
	if d != ai {
		goto r
	}
	aj = m.G23
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn8595(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G18
	if d != am {
		goto t
	}
	an = m.G18
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn8596(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G35
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn8595(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn8661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, b, f, ai, B, aj, C, D, j, ak, q, al, E, c, am, r int32
	var F, an, d, G, H, k, I, l, n, J, ao, K, ap, aq, ar, s int32
	var L, N, t, u, O, as, P, Q, g, R, at, v, w, x, S, au int32
	var T, y, U, av, V, W, aw, ax, X, ay, Y, Z, o, az, z, aA int32
	var aa, h, ab, ac, i, A, ad, p, ae, af, ag, e int32
	_, _, _, _ = ak, am, an, az
	ah = m.G0
	b = ah - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto j
	}
i:
	ai = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[61])))
	if B < 1 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != 80 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[61]))) = D
	j = *(*int32)(unsafe.Add(a, uint32(C+949940+D<<2)+728))
	base.MemoryFill(m, j, int32(0), int32(80))
	ak = m.Env.PyObject_Init(m, j, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	e = j
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-f {
		goto k
	}
	am = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + f
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	an = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	k = H
	I = H
m:
	l = d + k
	n = l1 + k
	J = 16
	ao = *(*int32)(unsafe.Add(a, uint32(n+J)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	K = 4
	ap = *(*int32)(unsafe.Add(a, uint32(n+20)))
	*(*int32)(unsafe.Add(a, uint32(l+K))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(n+24)))
	*(*int32)(unsafe.Add(a, uint32(l+8))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(n+28)))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = ar
	s = I + K
	if c&2147483644 != s {
		k = k + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	g = m.Env.PyTuple_New(m, f)
	a = m.M
	if g != 0 {
		goto o
	}
	i = 0
b:
	if f < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = i
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = i
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	at = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if at == R {
		goto r
	}
	v = g + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = au
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = av
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	aw = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if aw != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	ax = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[61])))
	if X < 1 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay != 80 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[61]))) = Z
	o = *(*int32)(unsafe.Add(a, uint32(Y+949940+Z<<2)+728))
	base.MemoryFill(m, o, int32(0), int32(80))
	az = m.Env.PyObject_Init(m, o, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	h = o
h:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		i = h
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = h
	goto b
g:
	z = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		h = z
		goto h
	}
	h = aa
	goto h
}
func Fn8714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, v, S, T, U, V, w, W, g, n, x, o, y, z, A int32
	var B, h, p, C, q, r, s, X, Y, t, D, Z, u, E, aa, F int32
	var G, ab, ac, ad, H, I, ae, af, J, ag, ah, ai, aj, ak, K, al int32
	var am, an, ao, c, ap, aq, ar, as, at, j, L, N, au, av, d, aw int32
	var ax, ay, az, aA, k, O, P, i, Q, l, b int32
	var aB, aC, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G12
	if f != R {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G12
	if v != S {
		goto j
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_lt(aB, aC) == 0 {
		goto b
	}
	return 1
a:
	return b
d:
	return int32(uint32(l) >> 31)
e:
	if i == 0 {
		b = p
		goto a
	}
	if g&2 != 0 {
		goto k
	}
	Q = i
l:
	l = Q
	goto d
b:
	return 0
f:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if d != 0 {
		goto m
	}
	return -1
n:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = au - av
	goto e
c:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if c != 0 {
		goto o
	}
	return -1
i:
	V = m.G11
	if f != V {
		goto p
	}
	if l0 == l1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G11
	if w != W {
		goto q
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != n {
		goto r
	}
	h = int32(uint32(g) >> 3)
s:
	p = 0
	if h == p {
		b = p
		goto a
	}
	if h == 1 {
		goto n
	}
	C = h<<2 + 8
	q = l0 + C
	r = l1 + C
	s = h
t:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	t = X - Y
	if uint32(s) < 2 {
		i = t
		goto e
	}
	D = -4
	if t == 0 {
		q = q + D
		r = r + D
		s = s + -1
		goto t
	}
	i = t
	goto e
j:
	T = m.G11
	if v != T {
		goto c
	}
	U = Fn8715(m, l0, l1)
	a = m.M
	return U
p:
	ab = m.G15
	if f != ab {
		goto u
	}
	if l0 == l1 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = m.G15
	if ac != ad {
		goto c
	}
	H = -1
	I = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if I != H {
		goto v
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae != 0 {
		b = H
		goto a
	}
v:
	return int32(uint32(I) >> 31)
q:
	Z = m.G12
	if w != Z {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(u) {
		goto w
	}
	E = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_gt(e, base.F64_convert_i32_s(aa*(E-u&3))) != 0 {
		b = E
		goto a
	}
	goto b
r:
	x = 3
	o = g & x
	y = n & x
	if !(uint32(o) <= uint32(y)) {
		l = -1
		goto d
	}
	if !(uint32(y) <= uint32(o)) {
		l = 1
		goto d
	}
	z = 3
	A = int32(uint32(g) >> (uint(z) % 32))
	B = (A - int32(uint32(n)>>(uint(z)%32))) * (1 - o)
	if B != 0 {
		l = B
		goto d
	}
	h = A
	goto s
w:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto x
	}
	if base.F64_gt(e, float64(0)) == 0 {
		goto b
	}
	return 1
x:
	F = u & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto y
	}
	G = 1
	if uint32(G) < uint32(F) {
		b = G
		goto a
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
y:
	if F == 0 {
		goto b
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
u:
	af = m.G17
	if f != af {
		goto z
	}
	if l0 == l1 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G17
	if J != ag {
		goto A
	}
	ah = Fn8716(m, l0, l1)
	a = m.M
	return ah
z:
	ak = m.G25
	if f != ak {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G25
	if K != al {
		goto B
	}
	am = Fn8718(m, l0, l1)
	a = m.M
	return am
A:
	ai = m.G25
	if J != ai {
		goto c
	}
	aj = Fn8717(m, l0, l1)
	a = m.M
	return aj
B:
	an = m.G17
	if K != an {
		goto c
	}
	ao = Fn8719(m, l0, l1)
	a = m.M
	return ao
o:
	ap = m.G33
	if c == ap {
		goto g
	}
	aq = m.G34
	if c == aq {
		goto g
	}
	ar = m.G5
	if c != ar {
		goto C
	}
g:
	as = m.G33
	j = base.B2i32(c == as)
D:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		b = j
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = j
	goto a
C:
	at = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = at
	goto D
m:
	aw = m.G33
	if d == aw {
		goto h
	}
	ax = m.G34
	if d == ax {
		goto h
	}
	ay = m.G5
	if d != ay {
		goto E
	}
h:
	az = m.G33
	k = base.B2i32(d == az)
F:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		b = k
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return k
E:
	aA = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	k = aA
	goto F
k:
	Q = 0 - i
	goto l
}
func Fn8879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, R, b, S, k, l, t, T, U, e, V, n, u, W, o, v int32
	var f, X, w, x, Y, Z, aa, y, z, p, A, h, q, d, ab, ac int32
	var r, ad, c, B, C, D, ae, af, E, F, G, H, ag, ah, ai, I int32
	var J, K, i, L, N, g, O, P, Q, j int32
	var aj int64
	_, _ = aa, ai
	s = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	S = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	if l3 == s {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k <= -1 {
		goto a
	}
	if k == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 37799
	X = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	if -1 < l2 {
		goto l
	}
	w = f + 7679
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	if -1 < l2 {
		goto n
	}
	x = f + 26280
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	Y = m.G26
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, f+98397, b)
	a = m.M
a:
	Q = m.G1
	Fn8772(m, Q+37770, 43, Q+3194)
	a = m.M
	j = 0
d:
	m.G0 = b + 64
	return j
b:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	r = 0
	ad = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[64])))
	c = Fn8769(m, ad, r, r)
	a = m.M
	if c != 0 {
		goto p
	}
	B = m.G1
	Fn8772(m, B+37770, 44, B+3194)
	a = m.M
	g = r
e:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		j = g
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = g
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	d = h
	goto b
q:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= A {
		d = p
		goto b
	}
	h = p
	q = A
	goto f
r:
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
g:
	switch l2 {
	case 0:
		goto s
	case 1:
		goto q
	default:
		goto k
	}
h:
	T = m.G1
	U = Fn8873(m, l3, l1+l2<<2, b+48, b+44, l2, k, T+37799)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if U < 0 {
		goto r
	}
	if e != 0 {
		d = e
		goto b
	}
	V = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[63])))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if u < 1073741824 {
		h = n
		q = u
		goto f
	}
	d = n
	goto b
j:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < t {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = t + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	goto h
s:
	W = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[63])))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if v < 1073741824 {
		h = o
		q = v
		goto f
	}
	d = o
	goto b
l:
	w = f + 7019
	goto m
n:
	x = f + 99017
	goto o
p:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
u:
	D = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if D == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	E = m.Env.PyObject_VectorcallMethod(m, af, b+48, int32(-2147483645), int32(0))
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if E == 0 {
		goto c
	}
	i = E
w:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		g = i
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		g = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = i
	goto e
c:
	K = m.G1
	Fn8772(m, K+37770, 45, K+3194)
	a = m.M
	i = 0
	goto w
v:
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 63328
	ag = m.G9
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, H+59457, b+32)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
}
func Fn9341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, d, b, al, am, an, ao, ap, e, B, aq, ar, as, j, at, au int32
	var C, D, k, av, E, l, F, G, H, aw, f, s, c, ax, I, ay int32
	var t, J, u, K, L, v, w, N, g, x, O, P, az, aA, aB, h int32
	var Q, R, S, T, U, V, y, W, X, n, Y, Z, i, aa, ab, aC int32
	var aD, ac, ad, ae, o, af, ag, p, q, ah, ai, z, aE, aj, r, A int32
	_ = as
	ak = m.G0
	d = ak - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch al {
	case 0:
		goto p
	case 1:
		goto q
	default:
		A = 0
	}
h:
	m.G0 = d + 16
	return A
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9116(m, l0)
	a = m.M
	A = r
	goto h
a:
	z = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aE == z {
		r = z
		goto b
	}
	aj = m.G1
	Fn9311(m)
	a = m.M
	Fn9099(m, aj+34517, 1402, aj+1117)
	a = m.M
	r = z
	goto b
i:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
d:
	if p == 0 {
		goto a
	}
	q = p
	goto i
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	if n == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
r:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	ac = m.Env.PyObject_VectorcallMethod(m, aD, d+8, int32(-2147483647), ab)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if ac == 0 {
		p = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	A = ac
	goto h
c:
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
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		r = S
		goto b
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	r = U
	goto b
m:
	O = m.T0[x].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if O != 0 {
		V = N
		y = g
		W = O
		X = x
		goto j
	}
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		h = g
		goto c
	}
	az = m.G37
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = Fn9127(m, P, aA)
	a = m.M
	if aB == 0 {
		p = g
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	h = g
	goto c
g:
	ax = m.G22
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != ax {
		goto s
	}
	if I <= f {
		h = c
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(ay+f<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if J < 1073741824 {
		L = J
		v = t
		goto n
	}
	w = t
o:
	V = f + 1
	y = c
	W = w
	X = 0
	goto j
q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	if l2 == F {
		p = l
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if H != 0 {
		N = G
		g = l
		x = H
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = G
	s = aw
	c = l
	goto g
p:
	am = m.G5
	if l2 == am {
		goto t
	}
	if l2 == 0 {
		goto a
	}
	an = m.G1
	ao = m.G26
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+35711)
	a = m.M
	goto a
t:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		B = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = B + 89567
		aq = m.G50
		ar = *(*int32)(unsafe.Add(a, uint32(aq)))
		as = m.Env.PyErr_Format(m, ar, B+9653, d)
		a = m.M
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = m.G22
	if j == at {
		goto u
	}
	au = m.G16
	if j != au {
		goto v
	}
u:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		f = C
		s = j
		c = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
	f = C
	s = j
	c = e
	goto g
v:
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	E = *(*int32)(unsafe.Add(a, uint32(av)+112))
	if E == 0 {
		q = k
		goto i
	}
	N = -1
	g = k
	x = E
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
	w = v
	goto o
s:
	if I <= f {
		h = c
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+f<<2+16)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		w = u
		goto o
	}
	L = K
	v = u
	goto n
}
func Fn9466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, e, s, u, v, w, k, x, aa, y, z, f, ab, ac, A, B int32
	var C, D, c, E, g, l, n, o, p, ad, b, ae, F, q, G, H int32
	var I, J, K, L, af, ag, N, ah, ai, aj, h, O, t, P, Q, ak int32
	var al, R, r, S, T, i, U, d, V, W, j int32
	var X, Y int64
	_, _ = ab, al
	Z = m.G0
	e = Z - 16
	m.G0 = e
	if l2 == 0 {
		goto e
	}
	s = 0
	u = m.Env.PyDict_Size(m, l2)
	a = m.M
	if u < s {
		j = s
		goto a
	}
	if u == 0 {
		goto e
	}
	Fn9467(m, l2)
	a = m.M
	j = s
a:
	m.G0 = e + 16
	return j
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < v {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
l:
	w = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[67])))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[68])))
	if x < 1 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aa != 16 {
		goto f
	}
	y = m.G1
	z = x + -1
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[68]))) = z
	f = *(*int32)(unsafe.Add(a, uint32(y+974308+z<<2)+1644))
	X = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(f))) = X
	ab = m.Env.PyObject_Init(m, f, k)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < E {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
n:
	g = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	p = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	b = m.Env.X_PyObject_GC_New(m, ad)
	a = m.M
	if b == 0 {
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	ae = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae + 5070
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
o:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(q)
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	if n == q {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if o == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < H {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = H + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	if l == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	if p == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < J {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = J + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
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
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ag)
	N = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	if af == N {
		goto p
	}
	ah = m.G1
	ai = m.G39
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+51096)
	a = m.M
	i = b
b:
	Fn9353(m, i)
	a = m.M
	U = m.G1
	Fn9379(m, U+37593, 181, U+2242)
	a = m.M
	d = 0
d:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < V {
		j = d
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	if W != 0 {
		j = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	j = d
	goto a
p:
	ak = m.G5
	al = Fn9396(m, b, ak, e+12)
	a = m.M
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(R)
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r == R {
		i = b
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		d = r
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		d = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = r
	goto d
c:
	O = m.G1
	Fn9379(m, O+32588, 181, O+2242)
	a = m.M
	t = 0
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		i = t
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		i = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = t
	goto b
f:
	ac = *(*int32)(unsafe.Add(a, uint32(k)+152))
	A = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, k, 0)
	a = m.M
	if A != 0 {
		c = A
		goto m
	}
	B = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
		h = B
		goto c
	}
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(D))) = C + 1
	h = D
	goto c
}
func Fn9650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 3
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G29
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[74])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12836)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[75])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[74])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G29
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[74])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12836)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G30
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G29
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G29
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G28
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+47128)
	a = m.M
	return 0
r:
	aj = m.G30
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G29
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G29
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G28
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+47128)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+12836)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G28
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+47128)
	a = m.M
	return 0
}
func Fn9698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 7
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G29
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[76])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12836)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[77])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[76])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G29
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[76])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12836)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G30
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G29
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G29
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G28
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+47128)
	a = m.M
	return 0
r:
	aj = m.G30
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G29
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G29
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G28
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+47128)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+12836)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G28
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+47128)
	a = m.M
	return 0
}
func Fn9750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, t, S, l, n, u, o, v, T, U, w, V, x, W, y int32
	var p, X, e, Y, Z, aa, f, z, A, g, B, q, r, C, ab, D int32
	var ac, E, c, ad, s, F, ae, af, h, i, G, H, I, J, d, ag int32
	var K, L, N, ah, ai, aj, j, O, P, Q, k int32
	var ak int64
	_, _, _ = aa, ag, aj
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	t = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ak = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 37145
	ag = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto m
	}
	K = d + 7019
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	if l2 < 1 {
		goto o
	}
	L = 2
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	if l2 < 1 {
		goto q
	}
	N = d + 26280
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	ah = m.G26
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, d+98397, b)
	a = m.M
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	Q = m.G1
	Fn9687(m, Q+37075, 48, Q+3170)
	a = m.M
	k = 0
e:
	m.G0 = b + 80
	return k
b:
	ad = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[77])))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		h = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[77])))
	h = af
s:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		k = h
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		k = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = h
	goto e
g:
	switch l2 + -1 {
	case 0:
		q = 0
		goto j
	case 1:
		goto t
	default:
		goto l
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
h:
	T = m.G1
	U = Fn9743(m, l3, l1+l2<<2, b+56, b+72, l2, l, T+37145)
	a = m.M
	if U < 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w != 0 {
		p = w
		goto u
	}
	V = m.G5
	x = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < x {
		goto v
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = x + 1
v:
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	p = y
u:
	if l2 != 0 {
		c = p
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X != 0 {
		c = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 37145
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 99017
	Y = m.G26
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, e+98397, b+32)
	a = m.M
	goto c
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < v {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = v + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	goto h
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto i
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	if q != 0 {
		c = q
		goto b
	}
	ab = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < D {
		goto z
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = D + 1
z:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	c = E
	goto b
t:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	q = g
	goto j
m:
	K = d + 7679
	goto n
o:
	L = 1
	goto p
q:
	N = d + 99017
	goto r
}
func Fn9752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, t, S, l, n, u, o, v, T, U, w, V, x, W, y int32
	var p, X, e, Y, Z, aa, f, z, A, g, B, q, r, C, ab, D int32
	var ac, E, c, ad, s, F, ae, af, h, i, G, H, I, J, d, ag int32
	var K, L, N, ah, ai, aj, j, O, P, Q, k int32
	var ak int64
	_, _, _ = aa, ag, aj
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	t = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ak = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 37145
	ag = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto m
	}
	K = d + 7019
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	if l2 < 1 {
		goto o
	}
	L = 2
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	if l2 < 1 {
		goto q
	}
	N = d + 26280
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	ah = m.G26
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, d+98397, b)
	a = m.M
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	Q = m.G1
	Fn9687(m, Q+37036, 71, Q+3170)
	a = m.M
	k = 0
e:
	m.G0 = b + 80
	return k
b:
	ad = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[77])))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		h = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[77])))
	h = af
s:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		k = h
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		k = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = h
	goto e
g:
	switch l2 + -1 {
	case 0:
		q = 0
		goto j
	case 1:
		goto t
	default:
		goto l
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
h:
	T = m.G1
	U = Fn9743(m, l3, l1+l2<<2, b+56, b+72, l2, l, T+37145)
	a = m.M
	if U < 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w != 0 {
		p = w
		goto u
	}
	V = m.G5
	x = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < x {
		goto v
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = x + 1
v:
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	p = y
u:
	if l2 != 0 {
		c = p
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X != 0 {
		c = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 37145
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 99017
	Y = m.G26
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, e+98397, b+32)
	a = m.M
	goto c
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < v {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = v + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	goto h
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto i
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	if q != 0 {
		c = q
		goto b
	}
	ab = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < D {
		goto z
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = D + 1
z:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	c = E
	goto b
t:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	q = g
	goto j
m:
	K = d + 7679
	goto n
o:
	L = 1
	goto p
q:
	N = d + 99017
	goto r
}
func Fn10109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, u, S, v, n, o, w, p, x, q, T, U, y, f, z int32
	var r, V, g, W, X, Y, h, A, B, i, C, s, t, D, j, E int32
	var c, Z, F, aa, k, G, H, ab, I, ac, J, ad, ae, d, af, K int32
	var L, N, ag, ah, ai, l, O, P, Q, e int32
	var aj int64
	_, _, _ = Y, af, ai
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 18547
	af = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto m
	}
	K = d + 7019
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	if l2 < 1 {
		goto o
	}
	L = 2
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	if l2 < 1 {
		goto q
	}
	N = d + 26280
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, d+98397, b)
	a = m.M
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	Q = m.G1
	Fn9809(m, Q+18452, 793, Q+3661)
	a = m.M
	e = 0
b:
	m.G0 = b + 80
	return e
c:
	Z = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < F {
		goto s
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = F + 1
s:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	ab = m.G5
	if c == 0 {
		e = ab
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = m.G5
	if 1073741823 < I {
		e = ac
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	ad = m.G5
	if J != 0 {
		e = ad
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = m.G5
	e = ae
	goto b
g:
	switch l2 + -1 {
	case 0:
		s = 0
		goto j
	case 1:
		goto t
	default:
		goto l
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
h:
	q = 0
	T = m.G1
	U = Fn9997(m, l3, l1+l2<<2, b+56, q, b+72, l2, n, T+18547, q)
	a = m.M
	if U < q {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y != 0 {
		r = y
		goto u
	}
	f = *(*int32)(unsafe.Add(a, uint32(v)+8))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	r = f
u:
	if l2 != 0 {
		c = r
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V != 0 {
		c = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 18547
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 99017
	W = m.G26
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, g+98397, b+32)
	a = m.M
	goto d
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	goto h
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	if s != 0 {
		c = s
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(v)+8))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	c = j
	goto c
t:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	s = i
	goto j
m:
	K = d + 7679
	goto n
o:
	L = 1
	goto p
q:
	N = d + 99017
	goto r
}
func Fn10188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, b, f, ai, B, aj, C, D, g, ak, q, al, E, c, am, r int32
	var F, an, d, G, H, l, I, n, o, J, ao, K, ap, aq, ar, s int32
	var L, N, t, u, O, as, P, Q, h, R, at, v, w, x, S, au int32
	var T, y, U, av, V, W, aw, ax, X, ay, Y, Z, i, az, z, aA int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	_, _, _, _ = ak, am, an, az
	ah = m.G0
	b = ah - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto j
	}
i:
	ai = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[82])))
	if B < 1 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != 12 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[82]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+981732+D<<2)+680))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ak = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-f {
		goto k
	}
	am = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + f
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	an = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	ao = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	K = 4
	ap = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = ar
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	h = m.Env.PyTuple_New(m, f)
	a = m.M
	if h != 0 {
		goto o
	}
	k = 0
b:
	if f < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	at = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if at == R {
		goto r
	}
	v = h + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = au
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = av
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	aw = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if aw != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	ax = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[82])))
	if X < 1 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay != 12 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[82]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+981732+Z<<2)+680))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	az = m.Env.PyObject_Init(m, i, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	j = i
h:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn10244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G22
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G35
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G36
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+39442, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn10246(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G16
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn10247(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G23
	if d != ai {
		goto r
	}
	aj = m.G23
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn10247(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G18
	if d != am {
		goto t
	}
	an = m.G18
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn10248(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G35
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn10247(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn10281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, b, f, ai, B, aj, C, D, g, ak, q, al, E, c, am, r int32
	var F, an, d, G, H, l, I, n, o, J, ao, K, ap, aq, ar, s int32
	var L, N, t, u, O, as, P, Q, h, R, at, v, w, x, S, au int32
	var T, y, U, av, V, W, aw, ax, X, ay, Y, Z, i, az, z, aA int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	_, _, _, _ = ak, am, an, az
	ah = m.G0
	b = ah - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto j
	}
i:
	ai = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[83])))
	if B < 1 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != 12 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[83]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+982500+D<<2)+364))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ak = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-f {
		goto k
	}
	am = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + f
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	an = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	ao = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	K = 4
	ap = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = ar
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	h = m.Env.PyTuple_New(m, f)
	a = m.M
	if h != 0 {
		goto o
	}
	k = 0
b:
	if f < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	at = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if at == R {
		goto r
	}
	v = h + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = au
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = av
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	aw = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if aw != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	ax = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[83])))
	if X < 1 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay != 12 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[83]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+982500+Z<<2)+364))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	az = m.Env.PyObject_Init(m, i, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	j = i
h:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn10635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G22
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G35
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G36
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+39442, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn10638(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G16
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn10639(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G23
	if d != ai {
		goto r
	}
	aj = m.G23
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn10639(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G18
	if d != am {
		goto t
	}
	an = m.G18
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn10640(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G35
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn10639(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn10720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, b, r, Q, k, l, s, n, t, R, S, u, T, v, U, w int32
	var o, V, e, W, X, Y, f, x, y, g, z, p, q, A, Z, B int32
	var aa, C, c, ab, D, ac, h, E, F, G, ad, H, ae, af, d, ag int32
	var I, J, K, ah, ai, aj, i, L, N, O, j int32
	var ak int64
	_, _, _ = Y, ag, aj
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	r = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	ak = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 6617
	ag = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto m
	}
	I = d + 7019
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	if l2 < 1 {
		goto o
	}
	J = 2
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	if l2 < 1 {
		goto q
	}
	K = d + 26280
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	ah = m.G26
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, d+98397, b)
	a = m.M
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	O = m.G1
	Fn10664(m, O+6540, 67, O+3242)
	a = m.M
	j = 0
e:
	m.G0 = b + 80
	return j
b:
	ab = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < D {
		goto s
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = D + 1
s:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = m.G5
	if 1073741823 < G {
		j = ad
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	ae = m.G5
	if H != 0 {
		j = ae
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	af = m.G5
	j = af
	goto e
g:
	switch l2 + -1 {
	case 0:
		p = 0
		goto j
	case 1:
		goto t
	default:
		goto l
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
h:
	R = m.G1
	S = Fn10704(m, l3, l1+l2<<2, b+56, b+72, l2, k, R+6617)
	a = m.M
	if S < 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u != 0 {
		o = u
		goto u
	}
	T = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < v {
		goto v
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = v + 1
v:
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	o = w
u:
	if l2 != 0 {
		c = o
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V != 0 {
		c = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 6617
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 99017
	W = m.G26
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, e+98397, b+32)
	a = m.M
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	goto h
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < s {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = s + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto i
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	if p != 0 {
		c = p
		goto b
	}
	Z = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < B {
		goto z
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = B + 1
z:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	c = C
	goto b
t:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	p = g
	goto j
m:
	I = d + 7679
	goto n
o:
	J = 1
	goto p
q:
	K = d + 99017
	goto r
}
func Fn10826(m *base.Module) int32 {
	a := m.M
	var A, b, k, B, l, C, n, D, E, F, G, H, I, f, J, o int32
	var K, p, L, N, O, P, Q, R, g, S, q, T, r, U, V, W int32
	var X, Y, Z, h, aa, s, ab, t, ac, ad, ae, af, ag, ah, i, ai int32
	var u, aj, v, ak, al, am, an, ao, ap, j, aq, w, ar, x, y, as int32
	var at, au, av, aw, c, ax, e, z, d int32
	_, _, _, _, _, _, _, _, _, _, _, _ = C, H, K, Q, T, Y, ab, ag, aj, ao, ar, aw
	A = m.G0
	b = A - 96
	m.G0 = b
	k = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	C = m.Env.PyObject_GetOptionalAttr(m, B, l, b+92)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n != 0 {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))) = n
		J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
		o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
		K = m.Env.PyObject_GetOptionalAttr(m, J, o, b+92)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(b)+92))
		if p != 0 {
			g = m.G1
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90]))) = p
			S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
			q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
			T = m.Env.PyObject_GetOptionalAttr(m, S, q, b+92)
			a = m.M
			r = *(*int32)(unsafe.Add(a, uint32(b)+92))
			if r != 0 {
				h = m.G1
				*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92]))) = r
				aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
				s = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
				ab = m.Env.PyObject_GetOptionalAttr(m, aa, s, b+92)
				a = m.M
				t = *(*int32)(unsafe.Add(a, uint32(b)+92))
				if t != 0 {
					i = m.G1
					*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94]))) = t
					ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
					u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
					aj = m.Env.PyObject_GetOptionalAttr(m, ai, u, b+92)
					a = m.M
					v = *(*int32)(unsafe.Add(a, uint32(b)+92))
					if v != 0 {
						j = m.G1
						*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96]))) = v
						aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
						w = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
						ar = m.Env.PyObject_GetOptionalAttr(m, aq, w, b+92)
						a = m.M
						x = *(*int32)(unsafe.Add(a, uint32(b)+92))
						if x != 0 {
							c = m.G1
							ax = m.G22
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))) = ax
							e = m.G23
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103]))) = x
							z = c + 988920
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104]))) = z
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = c + 989100
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))) = z
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))) = c + 988764
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108]))) = c + 988616
							d = 0
						} else {
							y = -1
							as = m.Env.PyErr_Occurred(m)
							a = m.M
							if as != 0 {
								d = y
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
								at = m.G1
								au = m.G9
								av = *(*int32)(unsafe.Add(a, uint32(au)))
								aw = m.Env.PyErr_Format(m, av, at+68755, b+80)
								a = m.M
								d = y
							}
						}
					} else {
						ak = m.Env.PyErr_Occurred(m)
						a = m.M
						if ak != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
							al = m.G1
							am = m.G9
							an = *(*int32)(unsafe.Add(a, uint32(am)))
							ao = m.Env.PyErr_Format(m, an, al+68755, b+64)
							a = m.M
						}
						ap = m.G1
						*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[96]))) = 0
						d = -1
					}
				} else {
					ac = m.Env.PyErr_Occurred(m)
					a = m.M
					if ac != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
						ad = m.G1
						ae = m.G9
						af = *(*int32)(unsafe.Add(a, uint32(ae)))
						ag = m.Env.PyErr_Format(m, af, ad+68755, b+48)
						a = m.M
					}
					ah = m.G1
					*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[94]))) = 0
					d = -1
				}
			} else {
				U = m.Env.PyErr_Occurred(m)
				a = m.M
				if U != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
					V = m.G1
					W = m.G9
					X = *(*int32)(unsafe.Add(a, uint32(W)))
					Y = m.Env.PyErr_Format(m, X, V+68755, b+32)
					a = m.M
				}
				Z = m.G1
				*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[92]))) = 0
				d = -1
			}
		} else {
			L = m.Env.PyErr_Occurred(m)
			a = m.M
			if L != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
				N = m.G1
				O = m.G9
				P = *(*int32)(unsafe.Add(a, uint32(O)))
				Q = m.Env.PyErr_Format(m, P, N+68755, b+16)
				a = m.M
			}
			R = m.G1
			*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[90]))) = 0
			d = -1
		}
	} else {
		D = m.Env.PyErr_Occurred(m)
		a = m.M
		if D != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			E = m.G1
			F = m.G9
			G = *(*int32)(unsafe.Add(a, uint32(F)))
			H = m.Env.PyErr_Format(m, G, E+68755, b)
			a = m.M
		}
		I = m.G1
		*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[88]))) = 0
		d = -1
	}
	m.G0 = b + 96
	return d
}
func Fn11081(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, v, S, T, U, V, w, W, g, n, x, o, y, z, A int32
	var B, h, p, C, q, r, s, X, Y, t, D, Z, u, E, aa, F int32
	var G, ab, ac, ad, H, I, ae, af, J, ag, ah, ai, aj, ak, K, al int32
	var am, an, ao, c, ap, aq, ar, as, at, j, L, N, au, av, d, aw int32
	var ax, ay, az, aA, k, O, P, i, Q, l, b int32
	var aB, aC, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G12
	if f != R {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G12
	if v != S {
		goto j
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_lt(aB, aC) == 0 {
		goto b
	}
	return 1
a:
	return b
d:
	return int32(uint32(l) >> 31)
e:
	if i == 0 {
		b = p
		goto a
	}
	if g&2 != 0 {
		goto k
	}
	Q = i
l:
	l = Q
	goto d
b:
	return 0
f:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if d != 0 {
		goto m
	}
	return -1
n:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = au - av
	goto e
c:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if c != 0 {
		goto o
	}
	return -1
i:
	V = m.G11
	if f != V {
		goto p
	}
	if l0 == l1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G11
	if w != W {
		goto q
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != n {
		goto r
	}
	h = int32(uint32(g) >> 3)
s:
	p = 0
	if h == p {
		b = p
		goto a
	}
	if h == 1 {
		goto n
	}
	C = h<<2 + 8
	q = l0 + C
	r = l1 + C
	s = h
t:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	t = X - Y
	if uint32(s) < 2 {
		i = t
		goto e
	}
	D = -4
	if t == 0 {
		q = q + D
		r = r + D
		s = s + -1
		goto t
	}
	i = t
	goto e
j:
	T = m.G11
	if v != T {
		goto c
	}
	U = Fn11083(m, l0, l1)
	a = m.M
	return U
p:
	ab = m.G15
	if f != ab {
		goto u
	}
	if l0 == l1 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = m.G15
	if ac != ad {
		goto c
	}
	H = -1
	I = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if I != H {
		goto v
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae != 0 {
		b = H
		goto a
	}
v:
	return int32(uint32(I) >> 31)
q:
	Z = m.G12
	if w != Z {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(u) {
		goto w
	}
	E = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_gt(e, base.F64_convert_i32_s(aa*(E-u&3))) != 0 {
		b = E
		goto a
	}
	goto b
r:
	x = 3
	o = g & x
	y = n & x
	if !(uint32(o) <= uint32(y)) {
		l = -1
		goto d
	}
	if !(uint32(y) <= uint32(o)) {
		l = 1
		goto d
	}
	z = 3
	A = int32(uint32(g) >> (uint(z) % 32))
	B = (A - int32(uint32(n)>>(uint(z)%32))) * (1 - o)
	if B != 0 {
		l = B
		goto d
	}
	h = A
	goto s
w:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto x
	}
	if base.F64_gt(e, float64(0)) == 0 {
		goto b
	}
	return 1
x:
	F = u & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto y
	}
	G = 1
	if uint32(G) < uint32(F) {
		b = G
		goto a
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
y:
	if F == 0 {
		goto b
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
u:
	af = m.G17
	if f != af {
		goto z
	}
	if l0 == l1 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G17
	if J != ag {
		goto A
	}
	ah = Fn11084(m, l0, l1)
	a = m.M
	return ah
z:
	ak = m.G25
	if f != ak {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G25
	if K != al {
		goto B
	}
	am = Fn11086(m, l0, l1)
	a = m.M
	return am
A:
	ai = m.G25
	if J != ai {
		goto c
	}
	aj = Fn11085(m, l0, l1)
	a = m.M
	return aj
B:
	an = m.G17
	if K != an {
		goto c
	}
	ao = Fn11087(m, l0, l1)
	a = m.M
	return ao
o:
	ap = m.G33
	if c == ap {
		goto g
	}
	aq = m.G34
	if c == aq {
		goto g
	}
	ar = m.G5
	if c != ar {
		goto C
	}
g:
	as = m.G33
	j = base.B2i32(c == as)
D:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		b = j
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = j
	goto a
C:
	at = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = at
	goto D
m:
	aw = m.G33
	if d == aw {
		goto h
	}
	ax = m.G34
	if d == ax {
		goto h
	}
	ay = m.G5
	if d != ay {
		goto E
	}
h:
	az = m.G33
	k = base.B2i32(d == az)
F:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		b = k
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return k
E:
	aA = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	k = aA
	goto F
k:
	Q = 0 - i
	goto l
}
func Fn11168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, R, b, S, s, t, w, T, U, e, n, V, W, X, o, x int32
	var g, Y, y, Z, z, aa, p, ab, ac, ad, A, B, ae, c, h, af int32
	var ag, C, D, E, ah, u, q, F, d, f, G, H, I, J, K, L int32
	var i, j, N, k, r, O, P, Q, l int32
	var ai int64
	_, _ = X, ad
	v = 0
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	S = m.G1
	ai = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 86363
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 99017
	ab = m.G26
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, p+98397, b)
	a = m.M
a:
	Q = m.G1
	Fn10864(m, Q+86099, 604, Q+1359)
	a = m.M
	l = 0
b:
	m.G0 = b + 80
	return l
h:
	h = 0
	if c == h {
		i = h
		j = h
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = m.G11
	if af != ag {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C <= 1073741823 {
		goto o
	}
	d = c
d:
	f = m.Env.PyNumber_ToBase(m, d, int32(16))
	a = m.M
	if f == 0 {
		i = d
		j = h
		goto c
	}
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
	I = m.Env.PyObject_Hash(m, f)
	a = m.M
	if I != -1 {
		goto p
	}
	i = 0
	j = f
c:
	Fn10823(m, j)
	a = m.M
	Fn10823(m, i)
	a = m.M
	N = m.G1
	Fn10864(m, N+86099, 605, N+1359)
	a = m.M
	k = 0
q:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = k
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		l = k
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = P
	if P != 0 {
		l = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = k
	goto b
r:
	ae = m.Env.PyObject_GetAttr(m, g, y)
	a = m.M
	c = ae
	goto h
s:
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
	Y = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[110])))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	if z == 0 {
		goto r
	}
	aa = m.T0[z].(func(*base.Module, int32, int32) int32)(m, g, y)
	a = m.M
	c = aa
	goto h
f:
	if l2 != 1 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	g = o
	goto e
g:
	T = m.G1
	U = Fn11049(m, l3, l1+l2<<2, b+64, b+76, l2, s, T+86363)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U < 0 {
		goto s
	}
	if l2 != 0 {
		g = e
		goto e
	}
	if e != 0 {
		g = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 86363
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 99017
	V = m.G26
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, n+98397, b+32)
	a = m.M
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
j:
	if 1073741823 < u {
		d = q
		goto d
	}
	F = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		d = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = q
	goto d
n:
	E = m.Env.PyNumber_Long(m, c)
	a = m.M
	if E != 0 {
		goto v
	}
	i = 0
	j = c
	goto c
o:
	D = C + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	u = D
	q = c
	goto j
v:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	u = ah
	q = E
	goto j
p:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	L = m.Env.PyLong_FromSsize_t(m, I)
	a = m.M
	if L != 0 {
		k = L
		goto q
	}
	i = 0
	j = h
	goto c
}
func Fn11170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, J, b, K, s, t, w, L, N, d, g, O, P, Q, h, x int32
	var c, R, y, S, z, T, i, U, V, W, A, B, X, j, e, Y int32
	var C, Z, D, aa, ab, k, u, l, n, o, p, E, F, q, r, G int32
	var H, I, f int32
	var ac int64
	_, _ = Q, W
	v = 0
	J = m.G0
	b = J - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	K = m.G1
	ac = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	if l3 == v {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 87212
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 99017
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, i+98397, b)
	a = m.M
a:
	I = m.G1
	Fn10864(m, I+86940, 610, I+1359)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
g:
	e = 0
	if j == e {
		o = e
		p = e
		goto c
	}
	Y = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[110])))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	if D == 0 {
		goto j
	}
	aa = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	k = aa
k:
	u = 0
	if k == u {
		o = u
		p = u
		goto c
	}
	l = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if l != 0 {
		goto l
	}
	o = 0
	p = k
c:
	Fn10823(m, j)
	a = m.M
	Fn10823(m, p)
	a = m.M
	Fn10823(m, o)
	a = m.M
	E = m.G1
	Fn10864(m, E+86940, 611, E+1359)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		f = e
		goto b
	}
	q = F
	r = e
m:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		f = r
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	if H != 0 {
		f = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = r
	goto b
n:
	X = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	j = X
	goto g
o:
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
	R = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[111])))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(S)+72))
	if z == 0 {
		goto n
	}
	T = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	j = T
	goto g
e:
	if l2 != 1 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	c = h
	goto d
f:
	L = m.G1
	N = Fn11049(m, l3, l1+l2<<2, b+64, b+76, l2, s, L+87212)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N < 0 {
		goto o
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 87212
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 99017
	O = m.G26
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+98397, b+32)
	a = m.M
	goto a
h:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = j
	q = c
	r = n
	goto m
j:
	ab = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	k = ab
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = k
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n != 0 {
		goto r
	}
	o = l
	p = 0
	goto c
}
func Fn11235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, P, b, Q, p, q, u, R, S, e, l, T, U, V, n, v int32
	var d, W, w, X, x, Y, o, Z, aa, ab, y, z, ac, c, g, ad int32
	var A, ae, B, af, ag, f, C, D, E, F, G, H, ah, ai, h, I int32
	var r, s, J, K, i, j, L, N, O, k int32
	var aj int64
	_, _ = V, ab
	t = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	Q = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	if l3 == t {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 68110
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 99017
	Z = m.G26
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, o+98397, b)
	a = m.M
a:
	O = m.G1
	Fn10864(m, O+68053, 1309, O+1359)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
f:
	g = 0
	if c == g {
		r = g
		s = g
		goto g
	}
	ad = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[113])))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if B == 0 {
		goto m
	}
	af = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	f = af
n:
	if f != 0 {
		goto o
	}
	r = 0
	s = c
g:
	Fn10823(m, s)
	a = m.M
	Fn10823(m, r)
	a = m.M
	J = m.G1
	Fn10864(m, J+68053, 1318, J+1359)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		k = g
		goto b
	}
	i = K
	j = g
h:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		k = j
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
p:
	ac = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	c = ac
	goto f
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
c:
	W = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[112])))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if x == 0 {
		goto p
	}
	Y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	c = Y
	goto f
d:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < v {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	d = n
	goto c
e:
	R = m.G1
	S = Fn11049(m, l3, l1+l2<<2, b+64, b+76, l2, p, R+68110)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S < 0 {
		goto q
	}
	if l2 != 0 {
		d = e
		goto c
	}
	if e != 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 68110
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 99017
	T = m.G26
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, l+98397, b+32)
	a = m.M
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < u {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = u + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto e
m:
	ag = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	f = ag
	goto n
o:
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
	E = 0
	F = m.Env.PySequence_Contains(m, f, d)
	a = m.M
	if F < E {
		r = f
		s = E
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ah = m.G34
	ai = m.G33
	if F == 1 {
		goto t
	}
	h = ah
u:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		i = d
		j = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
	i = d
	j = h
	goto h
t:
	h = ai
	goto u
}
func Fn11240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, P, b, Q, p, q, u, R, S, e, l, T, U, V, n, v int32
	var d, W, w, X, x, Y, o, Z, aa, ab, y, z, ac, c, g, ad int32
	var A, ae, B, af, ag, f, C, D, E, F, G, H, ah, ai, h, I int32
	var r, s, J, K, i, j, L, N, O, k int32
	var aj int64
	_, _ = V, ab
	t = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	Q = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	if l3 == t {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 7781
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 99017
	Z = m.G26
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, o+98397, b)
	a = m.M
a:
	O = m.G1
	Fn10864(m, O+7723, 1360, O+1359)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
f:
	g = 0
	if c == g {
		r = g
		s = g
		goto g
	}
	ad = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[114])))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if B == 0 {
		goto m
	}
	af = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	f = af
n:
	if f != 0 {
		goto o
	}
	r = 0
	s = c
g:
	Fn10823(m, s)
	a = m.M
	Fn10823(m, r)
	a = m.M
	J = m.G1
	Fn10864(m, J+7723, 1369, J+1359)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		k = g
		goto b
	}
	i = K
	j = g
h:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		k = j
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
p:
	ac = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	c = ac
	goto f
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
c:
	W = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[112])))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if x == 0 {
		goto p
	}
	Y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	c = Y
	goto f
d:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < v {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	d = n
	goto c
e:
	R = m.G1
	S = Fn11049(m, l3, l1+l2<<2, b+64, b+76, l2, p, R+7781)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S < 0 {
		goto q
	}
	if l2 != 0 {
		d = e
		goto c
	}
	if e != 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 7781
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 99017
	T = m.G26
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, l+98397, b+32)
	a = m.M
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < u {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = u + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto e
m:
	ag = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	f = ag
	goto n
o:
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
	E = 0
	F = m.Env.PySequence_Contains(m, f, d)
	a = m.M
	if F < E {
		r = f
		s = E
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ah = m.G34
	ai = m.G33
	if F == 1 {
		goto t
	}
	h = ah
u:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		i = d
		j = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
	i = d
	j = h
	goto h
t:
	h = ai
	goto u
}
func Fn11242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, P, b, Q, p, q, u, R, S, e, l, T, U, V, n, v int32
	var d, W, w, X, x, Y, o, Z, aa, ab, y, z, ac, c, g, ad int32
	var A, ae, B, af, ag, f, C, D, E, F, G, H, ah, ai, h, I int32
	var r, s, J, K, i, j, L, N, O, k int32
	var aj int64
	_, _ = V, ab
	t = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	Q = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	if l3 == t {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 49576
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 99017
	Z = m.G26
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, o+98397, b)
	a = m.M
a:
	O = m.G1
	Fn10864(m, O+49483, 1382, O+1359)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
f:
	g = 0
	if c == g {
		r = g
		s = g
		goto g
	}
	ad = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[115])))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if B == 0 {
		goto m
	}
	af = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	f = af
n:
	if f != 0 {
		goto o
	}
	r = 0
	s = c
g:
	Fn10823(m, s)
	a = m.M
	Fn10823(m, r)
	a = m.M
	J = m.G1
	Fn10864(m, J+49483, 1390, J+1359)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		k = g
		goto b
	}
	i = K
	j = g
h:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		k = j
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
p:
	ac = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	c = ac
	goto f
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
c:
	W = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[112])))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if x == 0 {
		goto p
	}
	Y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	c = Y
	goto f
d:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < v {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	d = n
	goto c
e:
	R = m.G1
	S = Fn11049(m, l3, l1+l2<<2, b+64, b+76, l2, p, R+49576)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S < 0 {
		goto q
	}
	if l2 != 0 {
		d = e
		goto c
	}
	if e != 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 49576
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 99017
	T = m.G26
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, l+98397, b+32)
	a = m.M
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < u {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = u + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto e
m:
	ag = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	f = ag
	goto n
o:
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
	E = 0
	F = m.Env.PySequence_Contains(m, f, d)
	a = m.M
	if F < E {
		r = f
		s = E
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ah = m.G34
	ai = m.G33
	if F == 1 {
		goto t
	}
	h = ah
u:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		i = d
		j = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
	i = d
	j = h
	goto h
t:
	h = ai
	goto u
}
func Fn11243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, P, b, Q, p, q, u, R, S, e, l, T, U, V, n, v int32
	var d, W, w, X, x, Y, o, Z, aa, ab, y, z, ac, c, g, ad int32
	var A, ae, B, af, ag, f, C, D, E, F, G, H, ah, ai, h, I int32
	var r, s, J, K, i, j, L, N, O, k int32
	var aj int64
	_, _ = V, ab
	t = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	Q = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	if l3 == t {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 48317
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 99017
	Z = m.G26
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, o+98397, b)
	a = m.M
a:
	O = m.G1
	Fn10864(m, O+48258, 1392, O+1359)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
f:
	g = 0
	if c == g {
		r = g
		s = g
		goto g
	}
	ad = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[116])))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if B == 0 {
		goto m
	}
	af = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	f = af
n:
	if f != 0 {
		goto o
	}
	r = 0
	s = c
g:
	Fn10823(m, s)
	a = m.M
	Fn10823(m, r)
	a = m.M
	J = m.G1
	Fn10864(m, J+48258, 1400, J+1359)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		k = g
		goto b
	}
	i = K
	j = g
h:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		k = j
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
p:
	ac = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	c = ac
	goto f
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
c:
	W = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[112])))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if x == 0 {
		goto p
	}
	Y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	c = Y
	goto f
d:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < v {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	d = n
	goto c
e:
	R = m.G1
	S = Fn11049(m, l3, l1+l2<<2, b+64, b+76, l2, p, R+48317)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S < 0 {
		goto q
	}
	if l2 != 0 {
		d = e
		goto c
	}
	if e != 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 48317
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 99017
	T = m.G26
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, l+98397, b+32)
	a = m.M
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < u {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = u + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto e
m:
	ag = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	f = ag
	goto n
o:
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
	E = 0
	F = m.Env.PySequence_Contains(m, f, d)
	a = m.M
	if F < E {
		r = f
		s = E
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ah = m.G34
	ai = m.G33
	if F == 1 {
		goto t
	}
	h = ah
u:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		i = d
		j = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
	i = d
	j = h
	goto h
t:
	h = ai
	goto u
}
func Fn11279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, R, b, S, q, r, v, T, U, e, k, V, W, X, l, w int32
	var c, Y, x, Z, y, aa, n, ab, ac, ad, z, A, ae, f, g, af int32
	var B, ag, C, ah, ai, o, D, d, E, F, G, H, s, I, h, i int32
	var j, J, K, L, p, N, O, P, Q, t int32
	var aj int64
	_, _ = X, ad
	u = 0
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	S = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	if l3 == u {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 86363
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 99017
	ab = m.G26
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, n+98397, b)
	a = m.M
a:
	Q = m.G1
	Fn10864(m, Q+86131, 2006, Q+1359)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
g:
	g = 0
	if f == g {
		h = g
		i = g
		j = g
		goto b
	}
	af = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[117])))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	if C == 0 {
		goto l
	}
	ah = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	o = ah
m:
	if o != 0 {
		goto n
	}
	D = 0
	h = D
	i = D
	j = f
b:
	Fn10823(m, j)
	a = m.M
	Fn10823(m, h)
	a = m.M
	Fn10823(m, i)
	a = m.M
	J = m.G1
	Fn10864(m, J+86131, 2007, J+1359)
	a = m.M
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == K {
		t = g
		goto f
	}
	p = L
	N = K
o:
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	t = N
	goto f
p:
	ae = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	f = ae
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
c:
	Y = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[110])))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	if y == 0 {
		goto p
	}
	aa = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	f = aa
	goto g
d:
	if l2 != 1 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	c = l
	goto c
e:
	T = m.G1
	U = Fn11049(m, l3, l1+l2<<2, b+64, b+76, l2, q, T+86363)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U < 0 {
		goto q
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 86363
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 99017
	V = m.G26
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, k+98397, b+32)
	a = m.M
	goto a
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto e
l:
	ai = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	o = ai
	goto m
n:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		h = o
		i = 0
		j = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	E = m.Env.PyObject_Hash(m, d)
	a = m.M
	if E == -1 {
		F = 0
		h = F
		i = d
		j = F
		goto b
	}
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
	s = 0
	I = m.Env.PyLong_FromSsize_t(m, E)
	a = m.M
	if I != 0 {
		p = c
		N = I
		goto o
	}
	h = s
	i = s
	j = s
	goto b
}
func Fn11288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, P, b, Q, p, q, u, R, S, e, l, T, U, V, n, v int32
	var d, W, w, X, x, Y, o, Z, aa, ab, y, z, ac, c, g, ad int32
	var A, ae, B, af, ag, f, C, D, E, F, G, H, ah, ai, h, I int32
	var r, s, J, K, i, j, L, N, O, k int32
	var aj int64
	_, _ = V, ab
	t = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	Q = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	if l3 == t {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 48389
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 99017
	Z = m.G26
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, o+98397, b)
	a = m.M
a:
	O = m.G1
	Fn10864(m, O+48331, 2078, O+1359)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
f:
	g = 0
	if c == g {
		r = g
		s = g
		goto g
	}
	ad = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[118])))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if B == 0 {
		goto m
	}
	af = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	f = af
n:
	if f != 0 {
		goto o
	}
	r = 0
	s = c
g:
	Fn10823(m, s)
	a = m.M
	Fn10823(m, r)
	a = m.M
	J = m.G1
	Fn10864(m, J+48331, 2090, J+1359)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		k = g
		goto b
	}
	i = K
	j = g
h:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		k = j
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
p:
	ac = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	c = ac
	goto f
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
c:
	W = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[112])))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if x == 0 {
		goto p
	}
	Y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	c = Y
	goto f
d:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < v {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	d = n
	goto c
e:
	R = m.G1
	S = Fn11049(m, l3, l1+l2<<2, b+64, b+76, l2, p, R+48389)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S < 0 {
		goto q
	}
	if l2 != 0 {
		d = e
		goto c
	}
	if e != 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 48389
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 99017
	T = m.G26
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, l+98397, b+32)
	a = m.M
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < u {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = u + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto e
m:
	ag = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	f = ag
	goto n
o:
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
	E = 0
	F = m.Env.PySequence_Contains(m, f, d)
	a = m.M
	if F < E {
		r = f
		s = E
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ah = m.G34
	ai = m.G33
	if F == 1 {
		goto t
	}
	h = ah
u:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		i = d
		j = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
	i = d
	j = h
	goto h
t:
	h = ai
	goto u
}
func Fn11330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 2147483647
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G29
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[119])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12836)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[120])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[119])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G29
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[119])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12836)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G30
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G29
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G29
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G28
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+47128)
	a = m.M
	return 0
r:
	aj = m.G30
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G29
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G29
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G28
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+47128)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+12836)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G28
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+47128)
	a = m.M
	return 0
}
func Fn11504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G22
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G35
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G36
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+39442, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn11512(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G16
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn11513(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G23
	if d != ai {
		goto r
	}
	aj = m.G23
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn11513(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G18
	if d != am {
		goto t
	}
	an = m.G18
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn11514(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G35
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn11513(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn11598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G22
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G35
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G36
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+39442, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn11609(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G16
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn11610(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G23
	if d != ai {
		goto r
	}
	aj = m.G23
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn11610(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G18
	if d != am {
		goto t
	}
	an = m.G18
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn11611(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G35
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn11610(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn11996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, T, U, e, i, j, r, s, k, t, u, V, v, W, l int32
	var w, X, x, y, z, Y, A, Z, aa, ab, B, ac, ad, ae, af, c int32
	var ag, ah, f, n, o, C, D, p, E, F, ai, G, aj, q, H, ak int32
	var I, J, al, K, am, an, ao, ap, L, aq, ar, as, at, au, N, av int32
	var g, aw, ax, O, P, ay, az, Q, aA, R, aB, aC, aD, S, aE, aF int32
	var aG, aH, aI, d int32
	h = l2 & 3
	if h != 0 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G29
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[121])))
	if b == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i != 0 {
		goto i
	}
	j = b
j:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r != e {
		j = r
		goto j
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y&4 == 0 {
		goto a
	}
	z = 0
	if y&32 != 0 {
		A = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12836)
	a = m.M
	if ab != 0 {
		d = z
		goto d
	}
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if B != 0 {
		d = B
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto m
	}
	return 0
d:
	return d
e:
	if h != 0 {
		goto n
	}
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[122])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if R != 0 {
		goto o
	}
	aB = m.Env.PyObject_Call(m, l0, Q, l3)
	a = m.M
	return aB
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return ay
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if aw&8 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = ax
	goto h
a:
	if l3 != 0 {
		goto e
	}
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[121])))
	if N != av {
		g = N
		goto f
	}
	O = 24
	goto h
g:
	if h != 1 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = m.G29
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[121])))
	if c == f {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if n != 0 {
		goto p
	}
	o = c
q:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if C != f {
		o = C
		goto q
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J&8 == 0 {
		goto a
	}
	if J&32 != 0 {
		K = 0
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12836)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G30
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G29
	if w != X {
		l = w
		goto u
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < 1 {
		g = b
		goto f
	}
	k = i + 16
	t = s
v:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == e {
		goto b
	}
	V = m.G29
	if u == V {
		goto b
	}
	v = t + -1
	if v == 0 {
		goto a
	}
	k = k + 4
	t = v
	goto v
m:
	ad = m.G1
	ae = m.G28
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+47128)
	a = m.M
	return 0
r:
	aj = m.G30
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G29
	if H != ak {
		q = H
		goto w
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D < 1 {
		g = c
		goto f
	}
	p = n + 16
	E = D
x:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == f {
		goto c
	}
	ai = m.G29
	if F == ai {
		goto c
	}
	G = E + -1
	if G == 0 {
		goto a
	}
	p = p + 4
	E = G
	goto x
t:
	L = m.T0[am].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if L != 0 {
		d = L
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G28
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+47128)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+12836)
	a = m.M
	if aD != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, l3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		d = S
		goto d
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE != 0 {
		return 0
	}
	aF = m.G1
	aG = m.G28
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+47128)
	a = m.M
	return 0
}
func Fn12066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, b, r, Q, k, l, s, n, t, R, S, u, T, v, U, w int32
	var o, V, e, W, X, Y, f, x, y, g, z, p, h, A, Z, B int32
	var aa, C, q, ab, d, i, ac, ad, D, E, F, G, H, c, ae, I int32
	var J, K, af, ag, ah, j, L, N, O int32
	var ai int64
	_, _, _ = Y, ae, ah
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	r = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	ai = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 87454
	ae = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto n
	}
	I = c + 7019
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	if l2 < 1 {
		goto p
	}
	J = 2
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	if l2 < 1 {
		goto r
	}
	K = c + 26280
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	af = m.G26
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, c+98397, b)
	a = m.M
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	O = m.G1
	Fn11997(m, O+87441, 213, O+1590)
	a = m.M
d:
	m.G0 = b + 80
	return 0
j:
	ac = m.G58
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	Fn12044(m, ad)
	a = m.M
	D = m.G1
	Fn11997(m, D+87441, 220, D+1590)
	a = m.M
	if d == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = ab
	i = q
	goto j
g:
	switch l2 + -1 {
	case 0:
		p = 0
		goto k
	case 1:
		goto t
	default:
		goto m
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
h:
	R = m.G1
	S = Fn12037(m, l3, l1+l2<<2, b+56, b+72, l2, k, R+87454)
	a = m.M
	if S < 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u != 0 {
		o = u
		goto u
	}
	T = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < v {
		goto v
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = v + 1
v:
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	o = w
u:
	if l2 != 0 {
		q = o
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V != 0 {
		q = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 87454
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 99017
	W = m.G26
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, e+98397, b+32)
	a = m.M
	goto b
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	goto h
l:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < s {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = s + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto i
k:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	if p != 0 {
		d = h
		i = p
		goto j
	}
	Z = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < B {
		goto z
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = B + 1
z:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	q = C
	goto f
t:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	p = g
	goto k
n:
	I = c + 7679
	goto o
p:
	J = 1
	goto q
r:
	K = c + 99017
	goto s
}
func Fn12076(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var X, aI, c, s, b, e, g, Y, Z, o, aa, ab, h, i, ac, t int32
	var ad, d, aJ, aK, aL, aM, ae, aN, af, aO, j, ag, aP, aQ, aR, aS int32
	var ah, u, ai, aj, ak, al, v, p, aT, q, aU, aV, aW, w, x, am int32
	var an, y, ao, ap, aX, aq, ar, r, aY, z, A, B, C, as, D, E int32
	var F, at, G, k, au, H, I, av, aw, J, aZ, l, K, L, N, O int32
	var ax, P, Q, R, ay, S, n, az, T, U, aA, aB, V, a0, a1 int32
	var aC, aD, aE, aF, aG, aH, W, a2, f float64
	X = 0
	aI = m.G0
	c = aI - 48
	m.G0 = c
	s = X - l1
	b = X
g:
	e = l1 + b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(g+-9) < 5 {
		goto d
	}
	if g == 32 {
		goto d
	}
	Y = l1 + l2
	Z = Y + -1
	if uint32(Z) <= uint32(e) {
		h = Y
		goto e
	}
	o = Z
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(aa+-9) < 5 {
		goto i
	}
	if aa != 32 {
		goto j
	}
i:
	ab = o + -1
	if uint32(e) < uint32(ab) {
		o = ab
		goto h
	}
	h = e + 1
e:
	i = h + s - b
	if i < 1 {
		goto a
	}
	ac = base.B2i32(g == 43) | base.B2i32(g == 45)
	t = h - ac + s
	ad = t + -3
	d = l1 + ac + b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aJ + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto k
	default:
	case 27, 59:
		goto l
	case 32, 64:
		goto m
	}
a:
	a2 = Fn12080(m, l0)
	a = m.M
	f = a2
b:
	m.G0 = c + 48
	return f
d:
	b = b + 1
	goto g
j:
	h = o + 1
	goto e
k:
	ah = 1
	if ah < i {
		goto n
	}
	u = ah
o:
	ai = u & 3
	aj = 0
	if i < 4 {
		am = aj
		an = aj
		goto p
	}
	ak = 0
	al = ak
	v = ak
q:
	p = e + v
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 95
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	w = al + base.B2i32(aT != q) + base.B2i32(aU != q) + base.B2i32(aV != q) + base.B2i32(aW != q)
	x = v + 4
	if u&2147483644 != x {
		al = w
		v = x
		goto q
	}
	if ai == 0 {
		r = w
		goto r
	}
	am = w
	an = x
p:
	y = l1 + an + b
	ao = am
	ap = ai
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aq = ao + base.B2i32(aX != 95)
	ar = ap + -1
	if ar != 0 {
		y = y + 1
		ao = aq
		ap = ar
		goto s
	}
	r = aq
r:
	if h-r+s != b {
		goto t
	}
	aF = m.Env.PyOS_string_to_double(m, e, c+44, int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aY != h {
		W = aF
		goto c
	}
	f = aF
	goto b
l:
	if uint32(t-b) < 3 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ae = 223
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	af = base.B2i32(aM&ae == 78) & base.B2i32(aN&ae == 70)
	if ad != b {
		goto f
	}
	if af == 0 {
		goto f
	}
	if g == 45 {
		goto u
	}
	aD = math.Float64frombits(uint64(0x7ff0000000000000))
v:
	f = aD
	goto b
m:
	if ad != b {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aK&223 != 65 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aL&-33&255 != 78 {
		goto a
	}
	if g == 45 {
		goto w
	}
	aC = math.Float64frombits(uint64(0x7ff8000000000000))
x:
	f = aC
	goto b
w:
	aC = math.Float64frombits(uint64(0xfff8000000000000))
	goto x
f:
	if t+-8 != b {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	j = 223
	ag = 73
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	if af&(base.B2i32(aO&j == ag)&base.B2i32(aP&j == 78)&base.B2i32(aQ&j == ag)&base.B2i32(aR&j == 84)&base.B2i32(aS&j == 89)) != 1 {
		goto a
	}
	if g == 45 {
		goto y
	}
	aE = math.Float64frombits(uint64(0x7ff0000000000000))
z:
	f = aE
	goto b
u:
	aD = math.Float64frombits(uint64(0xfff0000000000000))
	goto v
y:
	aE = math.Float64frombits(uint64(0xfff0000000000000))
	goto z
n:
	u = i
	goto o
c:
	if base.F64_ne(W, float64(-1)) != 0 {
		goto a
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		f = float64(-1)
		goto b
	}
	goto a
t:
	if 39 < uint32(r) {
		goto A
	}
	A = e
	C = c
	D = i
	F = 0
	G = 1
	z = A
	B = C
	as = D
	E = F
	at = G
B:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(k)
	au = 95
	H = base.B2i32(k == au) | base.B2i32(k == 46) | base.B2i32(k&223 == 69)
	I = B + base.B2i32(k != au)
	av = as + -1
	if av != 0 {
		A = z + 1
		C = I
		D = av
		F = at&H | E
		G = H
		z = A
		B = C
		as = D
		E = F
		at = G
		goto B
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aw)
	if E|H != 0 {
		goto C
	}
	J = I
D:
	if J == 0 {
		goto a
	}
	aG = m.Env.PyOS_string_to_double(m, c, c+44, int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aZ != J {
		W = aG
		goto c
	}
	f = aG
	goto b
A:
	l = m.Env.PyMem_Malloc(m, r+1)
	a = m.M
	if l == 0 {
		goto a
	}
	L = e
	O = l
	P = i
	R = 0
	S = 1
	K = L
	N = O
	ax = P
	Q = R
	ay = S
E:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(n)
	az = 95
	T = base.B2i32(n == az) | base.B2i32(n == 46) | base.B2i32(n&223 == 69)
	U = N + base.B2i32(n != az)
	aA = ax + -1
	if aA != 0 {
		L = K + 1
		O = U
		P = aA
		R = ay&T | Q
		S = T
		K = L
		N = O
		ax = P
		Q = R
		ay = S
		goto E
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aB)
	if Q|T != 0 {
		goto F
	}
	V = U
G:
	if V != 0 {
		goto H
	}
	m.Env.PyMem_Free(m, l)
	a = m.M
	goto a
C:
	J = aw
	goto D
H:
	aH = m.Env.PyOS_string_to_double(m, l, c+44, int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.Env.PyMem_Free(m, l)
	a = m.M
	if a0 == V {
		f = aH
		goto b
	}
	W = aH
	goto c
F:
	V = aB
	goto G
}
func Fn12160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G22
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G35
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G36
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+39442, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn12259(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G16
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn12260(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G23
	if d != ai {
		goto r
	}
	aj = m.G23
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn12260(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G18
	if d != am {
		goto t
	}
	an = m.G18
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn12261(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G35
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn12260(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn12268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, S, b, T, r, s, v, U, V, d, n, W, X, Y, o, w int32
	var e, Z, x, aa, y, ab, p, ac, ad, ae, z, A, af, c, B, C int32
	var ag, ah, ai, aj, D, E, F, G, t, ak, al, q, am, an, h, i int32
	var H, I, f, g, J, K, L, N, O, j, k, P, Q, R, l int32
	var ao int64
	_, _ = Y, ae
	u = 0
	S = m.G0
	b = S - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	T = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == u {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 62561
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 99017
	ac = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, p+98397, b)
	a = m.M
a:
	R = m.G1
	Fn12152(m, R+62518, 172, R+3385)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
h:
	B = 173
	C = 0
	if c != 0 {
		goto m
	}
	f = 0
	g = B
b:
	Fn12133(m, f)
	a = m.M
	J = m.G1
	Fn12152(m, J+62518, g, J+3385)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K != 0 {
		j = K
		k = C
		goto d
	}
	l = C
	goto c
n:
	af = m.Env.PyObject_GetAttr(m, e, x)
	a = m.M
	c = af
	goto h
o:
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
e:
	Z = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[126])))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	if y == 0 {
		goto n
	}
	ab = m.T0[y].(func(*base.Module, int32, int32) int32)(m, e, x)
	a = m.M
	c = ab
	goto h
f:
	if l2 != 1 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	e = o
	goto e
g:
	U = m.G1
	V = Fn12239(m, l3, l1+l2<<2, b+56, b+52, l2, r, U+62561)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if V < 0 {
		goto o
	}
	if l2 != 0 {
		e = d
		goto e
	}
	if d != 0 {
		e = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 62561
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 99017
	W = m.G26
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, n+98397, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto g
d:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		l = k
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = k
	goto c
r:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		j = e
		k = L
		goto d
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	j = e
	k = O
	goto d
m:
	ag = m.G33
	if c == ag {
		goto i
	}
	ah = m.G34
	if c == ah {
		goto i
	}
	ai = m.G5
	if c != ai {
		goto s
	}
i:
	aj = m.G33
	E = base.B2i32(c == aj)
t:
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
		goto r
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	q = 174
	am = m.G26
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	h = Fn12145(m, an, b+60, -2147483647)
	a = m.M
	if h == t {
		f = t
		g = q
		goto b
	}
	i = 0
	Fn12187(m, h, i, i)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		f = i
		g = q
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		f = i
		g = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = i
	g = q
	goto b
s:
	D = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if D < 0 {
		f = c
		g = B
		goto b
	}
	E = D
	goto t
}
