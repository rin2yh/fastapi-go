//go:build !arm64 && !amd64

package p143

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p142"
	"math"
	"unsafe"
)

func Fn261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = m.G22
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[0])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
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
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[1])))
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
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[0])))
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
	ag = m.G22
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[0])))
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G23
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G22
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
	V = m.G22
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
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53532)
	a = m.M
	return 0
r:
	aj = m.G23
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G22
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
	ai = m.G22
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
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53532)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+14230)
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
	aG = m.G24
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+53532)
	a = m.M
	return 0
}
func Fn525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 16014
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107899
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, n+107279, b)
	a = m.M
a:
	H = m.G1
	Fn277(m, H+16010, 1007, H+2009)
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
	Fn277(m, N+16010, 1007, N+2009)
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
	p = Fn467(m, aj, ai+35, ak, e, J, J, al)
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
	l = *(*int32)(unsafe.Add(a, uint32(z+912244+A<<2)+3268))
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
	Y = Fn411(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, X+16014, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 16014
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107899
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, i+107279, b+32)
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
func Fn713(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G11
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
	ay = m.G40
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
	aE = m.G19
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+43713, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn716(m, f)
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
	ag = m.G13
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
	af = Fn717(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G9
	if d != ai {
		goto r
	}
	aj = m.G9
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
	ah = Fn717(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G10
	if d != am {
		goto t
	}
	an = m.G10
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
	aw = Fn718(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G40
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
	ax = Fn717(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn870(m *base.Module, l0 int32) {
	a := m.M
	var W, X, Y, Z, aa, ab, ac, b, r, s, c, t, u, d, v, w int32
	var e, x, y, f, z, A, g, B, C, h, D, E, i, F, G, j int32
	var H, I, k, J, K, l, L, N, n, O, P, o, Q, R, p, S int32
	var T, ad, U, q, ae, V, af int32
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+196))
	if X == 0 {
		goto a
	}
	Y = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if Y != 0 {
		goto a
	}
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if ab != Z+300 {
		goto a
	}
	ac = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ac != 0 {
		goto p
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	ad = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[9])))
	if 7 < q {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if ae != 76 {
		goto q
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[9]))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(V+916916+q<<2)+uint32(_consts[10]))) = l0
	return
p:
	return
q:
	af = *(*int32)(unsafe.Add(a, uint32(U)+160))
	m.T0[af].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto p
}
func Fn933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	al = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[11])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 19062
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 107899
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+107279, b)
	a = m.M
a:
	C = m.G1
	Fn780(m, C+19035, 105, C+2244)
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
	Fn746(m, t)
	a = m.M
	Fn746(m, s)
	a = m.M
	Q = m.G1
	Fn780(m, Q+19035, u, Q+2244)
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
	af = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[12])))
	ag = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[13])))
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
	ab = m.G33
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
	W = Fn927(m, l3, l1+l2<<2, b+64, r, b+76, l2, p, V+19062, r)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 19062
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 107899
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+107279, b+32)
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
	ah = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
	ai = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15])))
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
	aj = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[16])))
	ak = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[17])))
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
func Fn1033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[18])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 21821
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107899
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+107279, b)
	a = m.M
a:
	H = m.G1
	Fn780(m, H+21648, 755, H+2244)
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
	Fn780(m, L+21648, 755, L+2244)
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
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	p = Fn939(m, ai, ah+320, aj, e, ak, al, am)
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
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[19])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ab != 76 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9]))) = A
	n = *(*int32)(unsafe.Add(a, uint32(z+916916+A<<2)+uint32(_consts[10])))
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
	X = Fn927(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, W+21821, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 21821
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 107899
	Y = m.G16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+107279, b+32)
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
func Fn1326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = m.G22
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[25])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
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
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[26])))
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
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[25])))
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
	ag = m.G22
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[25])))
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G23
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G22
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
	V = m.G22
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
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53532)
	a = m.M
	return 0
r:
	aj = m.G23
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G22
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
	ai = m.G22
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
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53532)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+14230)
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
	aG = m.G24
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+53532)
	a = m.M
	return 0
}
func Fn1603(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G11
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
	ay = m.G40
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
	aE = m.G19
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+43713, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn1611(m, f)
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
	ag = m.G13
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
	af = Fn1612(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G9
	if d != ai {
		goto r
	}
	aj = m.G9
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
	ah = Fn1612(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G10
	if d != am {
		goto t
	}
	an = m.G10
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
	aw = Fn1613(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G40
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
	ax = Fn1612(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn1671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[27])))
	if B < 1 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != 12 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[27]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+926340+D<<2)+1004))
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
	X = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[27])))
	if X < 1 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay != 12 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[27]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+926340+Z<<2)+1004))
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
func Fn2177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, l, d, h, i, e, j, n, k, o, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 < b {
		goto b
	}
	g = b
c:
	if l1 < 0 {
		goto d
	}
	c = g
e:
	if 0 < c {
		goto f
	}
	l = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
	return d
a:
	return f
f:
	if c != b {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	return l0
b:
	g = l1
	goto c
d:
	c = b + l1
	goto e
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e&32 == 0 {
		goto h
	}
	if e&64 != 0 {
		goto i
	}
	j = 28
j:
	k = l0 + j
k:
	o = m.Env.PyUnicode_FromKindAndData(m, int32(uint32(e)>>2)&7, k, c)
	a = m.M
	f = o
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = n
	goto k
i:
	j = 20
	goto j
}
func Fn2223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[29])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 22761
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107899
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, o+107279, b)
	a = m.M
a:
	G = m.G1
	Fn2071(m, G+22732, 484, G+2406)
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
	Fn2071(m, K+22732, 484, K+2406)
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
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	p = Fn2225(m, ah, ag+1013, ai, e, aj, ak, al)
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
	n = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[30])))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[31])))
	if x < 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aa != 12 {
		goto j
	}
	y = m.G1
	z = x + -1
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[31]))) = z
	g = *(*int32)(unsafe.Add(a, uint32(y+929636+z<<2)+1384))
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
	W = Fn2161(m, l3, l1+l2<<2, b+64, b+76, l2, r, V+22761)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 22761
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107899
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, k+107279, b+32)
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
func Fn2257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = m.G22
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[37])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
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
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[38])))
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
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[37])))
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
	ag = m.G22
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[37])))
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G23
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G22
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
	V = m.G22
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
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53532)
	a = m.M
	return 0
r:
	aj = m.G23
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G22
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
	ai = m.G22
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
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53532)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+14230)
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
	aG = m.G24
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+53532)
	a = m.M
	return 0
}
func Fn2423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, Q, b, R, r, s, v, t, S, T, d, j, U, V, W, k int32
	var w, c, X, x, Y, y, Z, l, aa, ab, ac, z, A, ad, e, h int32
	var ae, af, f, B, C, ag, D, ah, E, ai, aj, g, F, G, H, I int32
	var J, n, o, K, L, p, q, N, O, P, i int32
	var ak int64
	_, _ = W, ac
	u = 0
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	R = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 67162
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 107899
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+107279, b)
	a = m.M
a:
	P = m.G1
	Fn2266(m, P+67123, 483, P+777)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
g:
	h = 0
	if e == h {
		n = h
		o = h
		goto c
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[41])))
	f = m.Env.PyNumber_Add(m, e, af)
	a = m.M
	if f != 0 {
		goto m
	}
	n = e
	o = 0
c:
	Fn2243(m, n)
	a = m.M
	Fn2243(m, o)
	a = m.M
	K = m.G1
	Fn2266(m, K+67123, 485, K+777)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		i = h
		goto b
	}
	p = L
	q = h
n:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		i = q
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		i = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = q
	goto b
o:
	ad = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	e = ad
	goto g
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
d:
	X = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[40])))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if y == 0 {
		goto o
	}
	Z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	e = Z
	goto g
e:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	c = k
	goto d
f:
	t = 0
	S = m.G1
	T = Fn2356(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, S+67162, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T < t {
		goto p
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 67162
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 107899
	U = m.G16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, j+107279, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto f
m:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto h
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	ag = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[42])))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if E == 0 {
		goto s
	}
	ai = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	g = ai
t:
	if g != 0 {
		goto u
	}
	n = 0
	o = f
	goto c
s:
	aj = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	g = aj
	goto t
u:
	F = Fn2372(m, f, g)
	a = m.M
	if F == 0 {
		n = g
		o = f
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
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
	p = c
	q = F
	goto n
}
func Fn2805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, t, W, X, d, k, Y, Z, aa, l int32
	var w, f, x, n, y, ab, z, A, g, ac, o, ad, ae, af, B, C int32
	var ag, D, E, F, G, H, e, I, ah, h, ai, aj, ak, al, am, p int32
	var J, K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 16156
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107899
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+107279, b)
	a = m.M
a:
	H = m.G1
	Fn2591(m, H+16133, 1129, H+2886)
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
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn2591(m, L+16133, 1129, L+2886)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	p = Fn2760(m, ai, ah+1307, aj, e, ak, al, am)
	a = m.M
	if p == 0 {
		i = e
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
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		e = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		i = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	i = G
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
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[45])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 12 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[45]))) = A
	g = *(*int32)(unsafe.Add(a, uint32(z+933620+A<<2)+2592))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ac = m.Env.PyObject_Init(m, g, n)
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
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	t = 0
	W = m.G1
	X = Fn2694(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, W+16156, t)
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 16156
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107899
	Y = m.G16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+107279, b+32)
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
func Fn3201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, j, af, i, k, d, x, ag, ah, ai, y, z, aj, ak, A, B int32
	var q, l, C, al, D, r, b, n, e, am, an, E, ao, s, F, t int32
	var G, H, u, v, I, J, ap, aq, ar, K, L, N, O, P, Q, R int32
	var o, S, T, as, w, c, at, U, V, au, av, aw, ax, W, p, X int32
	var Y, ay, Z, az, aa, aA, ab, aB, aC, g, h, aD, ac, f, ad int32
	var aE float64
	_ = ai
	ae = m.G0
	j = ae - 16
	m.G0 = j
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if af != 0 {
		ad = 0
		goto l
	}
	i = 0
	if l2 == i {
		g = i
		h = i
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if d != 0 {
		goto m
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(j))) = x + 99089
	ag = m.G43
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, x+10711, j)
	a = m.M
	y = 0
	g = y
	h = y
b:
	Fn3045(m, h)
	a = m.M
	Fn3045(m, g)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aD == 0 {
		f = i
		goto a
	}
	ac = m.G1
	Fn3168(m)
	a = m.M
	Fn3061(m, ac+37302, 425, ac+1860)
	a = m.M
	f = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3072(m, l0)
	a = m.M
	ad = f
l:
	m.G0 = j + 16
	return ad
m:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = m.G11
	if z == aj {
		goto n
	}
	ak = m.G13
	if z != ak {
		goto o
	}
n:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A <= 1073741823 {
		goto p
	}
	r = 0
	b = d
	n = 0
f:
	e = r
q:
	if n != 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = m.G11
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if am != an {
		goto s
	}
	if E <= e {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(ao+e<<2)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if F < 1073741824 {
		H = F
		u = s
		goto g
	}
	v = s
h:
	Q = e + 1
	R = v
t:
	o = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = R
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
d:
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	w = 0
	c = Fn3182(m, as, w, w)
	a = m.M
	if c == w {
		goto i
	}
	at = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[51])))
	if c != U {
		goto u
	}
	p = 1
e:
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
	if p == 0 {
		e = Q
		goto q
	}
	ay = m.G26
	Z = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < Z {
		goto v
	}
	az = m.G26
	*(*int32)(unsafe.Add(a, uint32(az))) = Z + 1
v:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = m.G26
	if 1073741823 < aa {
		f = aA
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	aB = m.G26
	if ab != 0 {
		f = aB
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aC = m.G26
	f = aC
	goto a
o:
	q = 0
	l = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if l == q {
		g = q
		h = q
		goto b
	}
	C = 0
	al = *(*int32)(unsafe.Add(a, uint32(l)+4))
	D = *(*int32)(unsafe.Add(a, uint32(al)+112))
	if D == C {
		g = C
		h = l
		goto b
	}
	r = -1
	b = l
	n = D
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	B = 0
	r = B
	b = d
	n = B
	goto f
u:
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G27
	if V != au {
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = av & 1
	goto e
i:
	g = 0
	h = b
	goto b
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
k:
	N = m.G14
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		f = N
		goto a
	}
	P = m.G14
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	f = P
	goto a
r:
	I = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if I != 0 {
		Q = e
		R = I
		goto t
	}
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto c
	}
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = Fn3083(m, J, aq)
	a = m.M
	if ar == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
	v = u
	goto h
s:
	if E <= e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+16+e<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		v = t
		goto h
	}
	H = G
	u = t
	goto g
w:
	aw = m.G25
	if V == aw {
		aE = *(*float64)(unsafe.Add(a, uint32(c)+8))
		p = base.F64_eq(aE, float64(0))
		goto e
	}
	ax = m.Env.PyObject_RichCompare(m, c, U, int32(2))
	a = m.M
	W = Fn3167(m, ax)
	a = m.M
	if 0 <= W {
		p = W
		goto e
	}
	g = c
	h = b
	goto b
}
func Fn3300(m *base.Module, l0 int32) {
	a := m.M
	var W, X, Y, Z, aa, ab, ac, b, r, s, c, t, u, d, v, w int32
	var e, x, y, f, z, A, g, B, C, h, D, E, i, F, G, j int32
	var H, I, k, J, K, l, L, N, n, O, P, o, Q, R, p, S int32
	var T, ad, U, q, ae, V, af int32
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+196))
	if X == 0 {
		goto a
	}
	Y = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if Y != 0 {
		goto a
	}
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if ab != Z+1654 {
		goto a
	}
	ac = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ac != 0 {
		goto p
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	ad = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[52])))
	if 7 < q {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if ae != 68 {
		goto q
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[52]))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(V+939508+q<<2+672))) = l0
	return
p:
	return
q:
	af = *(*int32)(unsafe.Add(a, uint32(U)+160))
	m.T0[af].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto p
}
func Fn3548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = m.G22
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[53])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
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
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[54])))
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
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[53])))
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
	ag = m.G22
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[53])))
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G23
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G22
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
	V = m.G22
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
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53532)
	a = m.M
	return 0
r:
	aj = m.G23
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G22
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
	ai = m.G22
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
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53532)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+14230)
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
	aG = m.G24
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+53532)
	a = m.M
	return 0
}
func Fn3722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = m.G22
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[55])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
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
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[56])))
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
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[55])))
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
	ag = m.G22
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[55])))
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G23
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G22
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
	V = m.G22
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
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53532)
	a = m.M
	return 0
r:
	aj = m.G23
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G22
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
	ai = m.G22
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
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53532)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+14230)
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
	aG = m.G24
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+53532)
	a = m.M
	return 0
}
func Fn3999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, t, W, X, d, k, Y, Z, aa, l int32
	var w, f, x, n, y, ab, z, A, g, ac, o, ad, ae, af, B, C int32
	var ag, D, E, F, G, H, e, I, ah, h, ai, aj, ak, al, am, p int32
	var J, K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[57])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 13842
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107899
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+107279, b)
	a = m.M
a:
	H = m.G1
	Fn3811(m, H+13807, 1188, H+1634)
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
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn3811(m, L+13807, 1188, L+1634)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	p = Fn3990(m, ai, ah+2015, aj, e, ak, al, am)
	a = m.M
	if p == 0 {
		i = e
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
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		e = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		i = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	i = G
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
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[58])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[59])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 12 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[59]))) = A
	g = *(*int32)(unsafe.Add(a, uint32(z+943860+A<<2)+2420))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ac = m.Env.PyObject_Init(m, g, n)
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
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	t = 0
	W = m.G1
	X = Fn3972(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, W+13842, t)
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 13842
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107899
	Y = m.G16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+107279, b+32)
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
func Fn4248(m *base.Module, l0 int32) {
	a := m.M
	var W, X, Y, Z, aa, ab, ac, b, r, s, c, t, u, d, v, w int32
	var e, x, y, f, z, A, g, B, C, h, D, E, i, F, G, j int32
	var H, I, k, J, K, l, L, N, n, O, P, o, Q, R, p, S int32
	var T, ad, U, q, ae, V, af int32
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+196))
	if X == 0 {
		goto a
	}
	Y = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if Y != 0 {
		goto a
	}
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if ab != Z+2220 {
		goto a
	}
	ac = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ac != 0 {
		goto p
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	ad = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[65])))
	if 7 < q {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if ae != 68 {
		goto q
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[65]))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(V+947124+q<<2+572))) = l0
	return
p:
	return
q:
	af = *(*int32)(unsafe.Add(a, uint32(U)+160))
	m.T0[af].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto p
}
func Fn4655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = m.G22
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[66])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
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
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[67])))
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
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[66])))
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
	ag = m.G22
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[66])))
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G23
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G22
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
	V = m.G22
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
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53532)
	a = m.M
	return 0
r:
	aj = m.G23
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G22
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
	ai = m.G22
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
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53532)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+14230)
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
	aG = m.G24
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+53532)
	a = m.M
	return 0
}
func Fn5130(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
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
	a2 = Fn5134(m, l0)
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
func Fn5141(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G11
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
	ay = m.G40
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
	aE = m.G19
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+43713, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn5148(m, f)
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
	ag = m.G13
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
	af = Fn5149(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G9
	if d != ai {
		goto r
	}
	aj = m.G9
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
	ah = Fn5149(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G10
	if d != am {
		goto t
	}
	an = m.G10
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
	aw = Fn5150(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G40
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
	ax = Fn5149(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn5306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = m.G22
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[68])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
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
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[69])))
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
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[68])))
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
	ag = m.G22
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[68])))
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G23
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G22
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
	V = m.G22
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
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53532)
	a = m.M
	return 0
r:
	aj = m.G23
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G22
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
	ai = m.G22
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
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53532)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+14230)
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
	aG = m.G24
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+53532)
	a = m.M
	return 0
}
func Fn5607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = m.G22
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[70])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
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
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[71])))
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
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[70])))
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
	ag = m.G22
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[70])))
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G23
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G22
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
	V = m.G22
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
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53532)
	a = m.M
	return 0
r:
	aj = m.G23
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G22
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
	ai = m.G22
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
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53532)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+14230)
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
	aG = m.G24
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+53532)
	a = m.M
	return 0
}
func Fn5616(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G11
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
	ay = m.G40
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
	aE = m.G19
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+43713, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn5696(m, f)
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
	ag = m.G13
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
	af = Fn5697(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G9
	if d != ai {
		goto r
	}
	aj = m.G9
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
	ah = Fn5697(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G10
	if d != am {
		goto t
	}
	an = m.G10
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
	aw = Fn5698(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G40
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
	ax = Fn5697(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn5651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[72])))
	if B < 1 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != 12 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[72]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+959652+D<<2)+1572))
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
	X = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[72])))
	if X < 1 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay != 12 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[72]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+959652+Z<<2)+1572))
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
func Fn5989(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G11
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
	ay = m.G40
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
	aE = m.G19
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+43713, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn6076(m, f)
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
	ag = m.G13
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
	af = Fn6077(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G9
	if d != ai {
		goto r
	}
	aj = m.G9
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
	ah = Fn6077(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G10
	if d != am {
		goto t
	}
	an = m.G10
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
	aw = Fn6078(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G40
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
	ax = Fn6077(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn6235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = m.G22
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[73])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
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
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[74])))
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
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[73])))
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
	ag = m.G22
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[73])))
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G23
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G22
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
	V = m.G22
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
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53532)
	a = m.M
	return 0
r:
	aj = m.G23
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G22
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
	ai = m.G22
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
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53532)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+14230)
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
	aG = m.G24
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+53532)
	a = m.M
	return 0
}
func Fn6693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, t, W, X, d, k, Y, Z, aa, l int32
	var w, f, x, n, y, ab, z, A, g, ac, o, ad, ae, af, B, C int32
	var ag, D, E, F, G, H, e, I, ah, h, ai, aj, ak, al, am, p int32
	var J, K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[75])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 82557
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107899
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+107279, b)
	a = m.M
a:
	H = m.G1
	Fn6255(m, H+82529, 151, H+2714)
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
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn6255(m, L+82529, 151, L+2714)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	p = Fn6695(m, ai, ah+3507, aj, e, ak, al, am)
	a = m.M
	if p == 0 {
		i = e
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
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		e = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		i = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	i = G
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
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[76])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[77])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 12 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[77]))) = A
	g = *(*int32)(unsafe.Add(a, uint32(z+965924+A<<2)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ac = m.Env.PyObject_Init(m, g, n)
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
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	t = 0
	W = m.G1
	X = Fn6687(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, W+82557, t)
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 82557
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107899
	Y = m.G16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+107279, b+32)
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
func Fn6714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, t, W, X, d, k, Y, Z, aa, l int32
	var w, f, x, n, y, ab, z, A, g, ac, o, ad, ae, af, B, C int32
	var ag, D, E, F, G, H, e, I, ah, h, ai, aj, ak, al, am, p int32
	var J, K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[75])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 91482
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107899
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+107279, b)
	a = m.M
a:
	H = m.G1
	Fn6255(m, H+91397, 246, H+2714)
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
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn6255(m, L+91397, 246, L+2714)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	p = Fn6695(m, ai, ah+3512, aj, e, ak, al, am)
	a = m.M
	if p == 0 {
		i = e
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
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		e = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		i = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	i = G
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
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[84])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[85])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 12 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[85]))) = A
	g = *(*int32)(unsafe.Add(a, uint32(z+965924+A<<2)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ac = m.Env.PyObject_Init(m, g, n)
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
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	t = 0
	W = m.G1
	X = Fn6687(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, W+91482, t)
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 91482
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107899
	Y = m.G16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+107279, b+32)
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
func Fn6726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, t, W, X, d, k, Y, Z, aa, l int32
	var w, f, x, n, y, ab, z, A, g, ac, o, ad, ae, af, B, C int32
	var ag, D, E, F, G, H, e, I, ah, h, ai, aj, ak, al, am, p int32
	var J, K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[75])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 91482
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107899
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+107279, b)
	a = m.M
a:
	H = m.G1
	Fn6255(m, H+91449, 310, H+2714)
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
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn6255(m, L+91449, 310, L+2714)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	p = Fn6695(m, ai, ah+3515, aj, e, ak, al, am)
	a = m.M
	if p == 0 {
		i = e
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
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		e = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		i = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	i = G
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
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[90])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[91])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 12 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[91]))) = A
	g = *(*int32)(unsafe.Add(a, uint32(z+965924+A<<2)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ac = m.Env.PyObject_Init(m, g, n)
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
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	t = 0
	W = m.G1
	X = Fn6687(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, W+91482, t)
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 91482
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107899
	Y = m.G16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+107279, b+32)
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
func Fn6885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, N, b, O, l, n, t, o, P, Q, d, i, R, S, T, j int32
	var u, c, U, v, V, k, W, X, Y, w, x, Z, aa, ab, f, p int32
	var y, z, ac, A, ad, ae, af, ag, ah, B, ai, C, aj, g, ak, D int32
	var al, q, E, am, an, F, G, H, I, r, J, e, K, L, h int32
	var ao int64
	_, _ = T, Y
	s = 0
	N = m.G0
	b = N - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	O = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == s {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 205
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 107899
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, k+107279, b)
	a = m.M
a:
	F = m.G1
	Fn6255(m, F+189, 2244, F+2714)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
c:
	if c == 0 {
		h = e
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		h = e
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		h = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
	goto b
g:
	J = m.G1
	Fn6255(m, J+189, r, J+2714)
	a = m.M
	e = 0
	goto c
d:
	G = 2247
	H = m.Env.PyObject_Size(m, c)
	a = m.M
	if H == -1 {
		r = G
		goto g
	}
	I = m.Env.PyLong_FromSsize_t(m, H)
	a = m.M
	if I != 0 {
		e = I
		goto c
	}
	r = G
	goto g
h:
	al = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[97])))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		e = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[97])))
	e = an
	goto c
m:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = m.G33
	if Z != aa {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab != 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = f & 32
	y = int32(uint32(f)>>2) & 7
	if y == 1 {
		goto o
	}
	if y != 2 {
		goto p
	}
	if p == 0 {
		goto q
	}
	if f&64 != 0 {
		goto r
	}
	z = 28
s:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+z))))
	g = ac
e:
	if g != 47 {
		goto d
	}
	goto h
t:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
f:
	U = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[96])))
	if c == v {
		goto h
	}
	V = m.G5
	if c != V {
		goto m
	}
	goto d
i:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		c = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto f
j:
	o = 0
	P = m.G1
	Q = Fn6687(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, P+205, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q < o {
		goto t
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 205
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107899
	R = m.G16
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, i+107279, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto j
n:
	ak = m.Env.PyObject_RichCompare(m, c, v, int32(2))
	a = m.M
	D = Fn6765(m, ak)
	a = m.M
	if D < 0 {
		r = 2245
		goto g
	}
	if D == 0 {
		goto d
	}
	goto h
p:
	if p == 0 {
		goto v
	}
	if f&64 != 0 {
		goto w
	}
	B = 28
x:
	C = c + B
y:
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	g = aj
	goto e
q:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	g = ah
	goto e
o:
	if p == 0 {
		goto z
	}
	if f&64 != 0 {
		goto A
	}
	A = 28
B:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c+A))))
	g = ad
	goto e
r:
	z = 20
	goto s
z:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	g = af
	goto e
A:
	A = 20
	goto B
v:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	C = ai
	goto y
w:
	B = 20
	goto x
}
func Fn6907(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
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
	a2 = Fn6910(m, l0)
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
func Fn7511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[98])))
	if B < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 20 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[98]))) = D
	f = *(*int32)(unsafe.Add(a, uint32(C+978388+D<<2)+432))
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
	X = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[98])))
	if X < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 20 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[98]))) = Z
	g = *(*int32)(unsafe.Add(a, uint32(Y+978388+Z<<2)+432))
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
func Fn7697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = m.G22
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[99])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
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
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[100])))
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
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[99])))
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
	ag = m.G22
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[99])))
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G23
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G22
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
	V = m.G22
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
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53532)
	a = m.M
	return 0
r:
	aj = m.G23
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G22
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
	ai = m.G22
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
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53532)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+14230)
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
	aG = m.G24
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+53532)
	a = m.M
	return 0
}
func Fn8023(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G11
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
	ay = m.G40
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
	aE = m.G19
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+43713, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn8025(m, f)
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
	ag = m.G13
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
	af = Fn8026(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G9
	if d != ai {
		goto r
	}
	aj = m.G9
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
	ah = Fn8026(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G10
	if d != am {
		goto t
	}
	an = m.G10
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
	aw = Fn8027(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G40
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
	ax = Fn8026(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn8114(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G11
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
	ay = m.G40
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
	aE = m.G19
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+43713, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn8116(m, f)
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
	ag = m.G13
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
	af = Fn8109(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G9
	if d != ai {
		goto r
	}
	aj = m.G9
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
	ah = Fn8109(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G10
	if d != am {
		goto t
	}
	an = m.G10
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
	aw = Fn8117(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G40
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
	ax = Fn8109(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn8160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = m.G22
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[101])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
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
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[102])))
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
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[101])))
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
	ag = m.G22
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[101])))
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G23
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G22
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
	V = m.G22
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
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53532)
	a = m.M
	return 0
r:
	aj = m.G23
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G22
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
	ai = m.G22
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
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53532)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+14230)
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
	aG = m.G24
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+53532)
	a = m.M
	return 0
}
func Fn8580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[103])))
	if B < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 16 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[103]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+988404+D<<2)+628))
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
	X = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[103])))
	if X < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 16 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[103]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+988404+Z<<2)+628))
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
func Fn8823(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, v, S, T, U, V, w, W, g, n, x, o, y, z, A int32
	var B, h, p, C, q, r, s, X, Y, t, D, Z, u, E, aa, F int32
	var G, c, ab, ac, ad, ae, af, j, H, I, ag, ah, ai, J, K, aj int32
	var ak, L, al, am, an, ao, ap, N, aq, ar, as, at, d, au, av, aw int32
	var ax, ay, k, O, P, az, aA, i, Q, l, b int32
	var aB, aC, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G25
	if f != R {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G25
	if v != S {
		goto i
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_gt(aB, aC) == 0 {
		goto b
	}
	return 1
a:
	return b
d:
	return base.B2i32(0 < l)
e:
	if i == 0 {
		b = p
		goto a
	}
	if g&2 != 0 {
		goto j
	}
	Q = i
k:
	l = Q
	goto d
b:
	return 0
l:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = az - aA
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if d != 0 {
		goto m
	}
	return -1
h:
	V = m.G27
	if f != V {
		goto n
	}
	if l0 == l1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G27
	if w != W {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != n {
		goto p
	}
	h = int32(uint32(g) >> 3)
q:
	p = 0
	if h == p {
		b = p
		goto a
	}
	if h == 1 {
		goto l
	}
	C = h<<2 + 8
	q = l0 + C
	r = l1 + C
	s = h
r:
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
		goto r
	}
	i = t
	goto e
i:
	T = m.G27
	if v != T {
		goto c
	}
	U = Fn8828(m, l0, l1)
	a = m.M
	return U
n:
	ag = m.G33
	if f != ag {
		goto s
	}
	if l0 == l1 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = m.G33
	if ah != ai {
		goto c
	}
	J = -1
	K = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if K != J {
		goto t
	}
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj != 0 {
		b = J
		goto a
	}
t:
	return base.B2i32(0 < K)
o:
	Z = m.G25
	if w != Z {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(u) {
		goto u
	}
	E = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_lt(e, base.F64_convert_i32_s(aa*(E-u&3))) != 0 {
		b = E
		goto a
	}
	goto b
p:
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
	goto q
u:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto v
	}
	if base.F64_lt(e, float64(0)) == 0 {
		goto b
	}
	return 1
v:
	F = u & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto w
	}
	G = 1
	if uint32(G) < uint32(F) {
		goto b
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		b = G
		goto a
	}
x:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if c != 0 {
		goto y
	}
	return -1
w:
	if F == 0 {
		return 1
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto x
y:
	ab = m.G26
	if c == ab {
		goto f
	}
	ac = m.G14
	if c == ac {
		goto f
	}
	ad = m.G5
	if c != ad {
		goto z
	}
f:
	ae = m.G26
	j = base.B2i32(c == ae)
A:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		b = j
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
z:
	af = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = af
	goto A
s:
	ak = m.G42
	if f != ak {
		goto B
	}
	if l0 == l1 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G42
	if L != al {
		goto C
	}
	am = Fn8829(m, l0, l1)
	a = m.M
	return am
B:
	ap = m.G38
	if f != ap {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G38
	if N != aq {
		goto D
	}
	ar = Fn8831(m, l0, l1)
	a = m.M
	return ar
C:
	an = m.G38
	if L != an {
		goto c
	}
	ao = Fn8830(m, l0, l1)
	a = m.M
	return ao
D:
	as = m.G42
	if N != as {
		goto c
	}
	at = Fn8832(m, l0, l1)
	a = m.M
	return at
m:
	au = m.G26
	if d == au {
		goto g
	}
	av = m.G14
	if d == av {
		goto g
	}
	aw = m.G5
	if d != aw {
		goto E
	}
g:
	ax = m.G26
	k = base.B2i32(d == ax)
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
	b = k
	goto a
E:
	ay = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	k = ay
	goto F
j:
	Q = 0 - i
	goto k
}
func Fn8866(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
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
	a2 = Fn8869(m, l0)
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
func Fn8902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, Q, b, R, v, w, y, S, T, d, l, U, V, W, n, z int32
	var c, X, A, Y, B, Z, o, aa, ab, ac, C, D, ad, p, e, ae int32
	var E, af, F, ag, ah, f, q, ai, G, aj, H, ak, al, r, I, g int32
	var s, J, h, i, j, K, L, t, u, N, O, P, k int32
	var am int64
	_, _ = W, ac
	x = 0
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	R = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == x {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 96644
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107899
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, o+107279, b)
	a = m.M
a:
	P = m.G1
	Fn8677(m, P+96522, 1067, P+1614)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
g:
	e = 0
	if p == e {
		h = e
		i = e
		j = e
		goto c
	}
	ae = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[106])))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if F == 0 {
		goto j
	}
	ag = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	f = ag
k:
	q = 0
	if f == q {
		h = q
		i = q
		j = q
		goto c
	}
	ai = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[107])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if H == 0 {
		goto l
	}
	ak = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	r = ak
m:
	if r != 0 {
		goto n
	}
	I = 0
	h = I
	i = I
	j = f
c:
	Fn8648(m, p)
	a = m.M
	Fn8648(m, j)
	a = m.M
	Fn8648(m, h)
	a = m.M
	Fn8648(m, i)
	a = m.M
	K = m.G1
	Fn8677(m, K+96522, 1068, K+1614)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		k = e
		goto b
	}
	t = L
	u = e
o:
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < N {
		k = u
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = O
	if O != 0 {
		k = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = u
	goto b
p:
	ad = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	p = ad
	goto g
q:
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
d:
	X = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[105])))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if B == 0 {
		goto p
	}
	Z = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	p = Z
	goto g
e:
	if l2 != 1 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	c = n
	goto d
f:
	S = m.G1
	T = Fn8778(m, l3, l1+l2<<2, b+64, b+76, l2, v, S+96644)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T < 0 {
		goto q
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 96644
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107899
	U = m.G16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, l+107279, b+32)
	a = m.M
	goto a
h:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = y + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	t = c
	u = s
	goto o
j:
	ah = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	f = ah
	goto k
l:
	al = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	r = al
	goto m
n:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		h = r
		i = 0
		j = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	s = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if s != 0 {
		goto t
	}
	J = 0
	h = J
	i = g
	j = J
	goto c
}
func Fn9037(m *base.Module, l0 int32) {
	a := m.M
	var W, X, Y, Z, aa, ab, ac, b, r, s, c, t, u, d, v, w int32
	var e, x, y, f, z, A, g, B, C, h, D, E, i, F, G, j int32
	var H, I, k, J, K, l, L, N, n, O, P, o, Q, R, p, S int32
	var T, ad, U, q, ae, V, af int32
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+196))
	if X == 0 {
		goto a
	}
	Y = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if Y != 0 {
		goto a
	}
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if ab != Z+5115 {
		goto a
	}
	ac = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ac != 0 {
		goto p
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	ad = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[108])))
	if 7 < q {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if ae != 80 {
		goto q
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[108]))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(V+991316+q<<2+2724))) = l0
	return
p:
	return
q:
	af = *(*int32)(unsafe.Add(a, uint32(U)+160))
	m.T0[af].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto p
}
func Fn9564(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G11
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
	ay = m.G40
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
	aE = m.G19
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+43713, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn9614(m, f)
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
	ag = m.G13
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
	af = Fn9615(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G9
	if d != ai {
		goto r
	}
	aj = m.G9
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
	ah = Fn9615(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G10
	if d != am {
		goto t
	}
	an = m.G10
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
	aw = Fn9616(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G40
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
	ax = Fn9615(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn9735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, v, S, T, U, V, w, W, g, n, x, o, y, z, A int32
	var B, h, p, C, q, r, s, X, Y, t, D, Z, u, E, aa, F int32
	var G, ab, ac, ad, H, I, ae, af, J, ag, ah, ai, aj, ak, K, al int32
	var am, an, ao, c, ap, aq, ar, as, at, j, L, N, au, av, d, aw int32
	var ax, ay, az, aA, k, O, P, i, Q, l, b int32
	var aB, aC, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G25
	if f != R {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G25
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
	V = m.G27
	if f != V {
		goto p
	}
	if l0 == l1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G27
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
	T = m.G27
	if v != T {
		goto c
	}
	U = Fn9736(m, l0, l1)
	a = m.M
	return U
p:
	ab = m.G33
	if f != ab {
		goto u
	}
	if l0 == l1 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = m.G33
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
	Z = m.G25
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
	af = m.G42
	if f != af {
		goto z
	}
	if l0 == l1 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G42
	if J != ag {
		goto A
	}
	ah = Fn9737(m, l0, l1)
	a = m.M
	return ah
z:
	ak = m.G38
	if f != ak {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G38
	if K != al {
		goto B
	}
	am = Fn9739(m, l0, l1)
	a = m.M
	return am
A:
	ai = m.G38
	if J != ai {
		goto c
	}
	aj = Fn9738(m, l0, l1)
	a = m.M
	return aj
B:
	an = m.G42
	if K != an {
		goto c
	}
	ao = Fn9740(m, l0, l1)
	a = m.M
	return ao
o:
	ap = m.G26
	if c == ap {
		goto g
	}
	aq = m.G14
	if c == aq {
		goto g
	}
	ar = m.G5
	if c != ar {
		goto C
	}
g:
	as = m.G26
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
	aw = m.G26
	if d == aw {
		goto h
	}
	ax = m.G14
	if d == ax {
		goto h
	}
	ay = m.G5
	if d != ay {
		goto E
	}
h:
	az = m.G26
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
func Fn10105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = m.G22
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[109])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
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
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[110])))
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
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[109])))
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
	ag = m.G22
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[109])))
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G23
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G22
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
	V = m.G22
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
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53532)
	a = m.M
	return 0
r:
	aj = m.G23
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G22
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
	ai = m.G22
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
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53532)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+14230)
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
	aG = m.G24
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+53532)
	a = m.M
	return 0
}
func Fn10364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10138(m, l0)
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
	Fn10334(m)
	a = m.M
	Fn10121(m, aj+37302, 1402, aj+1036)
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
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[111])))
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
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = Fn10149(m, P, aA)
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
	ax = m.G11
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
	ao = m.G16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+38944)
	a = m.M
	goto a
t:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		B = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = B + 99089
		aq = m.G43
		ar = *(*int32)(unsafe.Add(a, uint32(aq)))
		as = m.Env.PyErr_Format(m, ar, B+10711, d)
		a = m.M
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = m.G11
	if j == at {
		goto u
	}
	au = m.G13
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
func Fn10490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10491(m, l2)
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
	k = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[112])))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[113])))
	if x < 1 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aa != 16 {
		goto f
	}
	y = m.G1
	z = x + -1
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[113]))) = z
	f = *(*int32)(unsafe.Add(a, uint32(y+1021476+z<<2)+1644))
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
	l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	p = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	b = m.Env.X_PyObject_GC_New(m, ad)
	a = m.M
	if b == 0 {
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	ae = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae + 5913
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
	ai = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+58699)
	a = m.M
	i = b
b:
	Fn10376(m, i)
	a = m.M
	U = m.G1
	Fn10402(m, U+41342, 181, U+2132)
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
	al = Fn10419(m, b, ak, e+12)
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
	Fn10402(m, O+35424, 181, O+2132)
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
func Fn10674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = m.G22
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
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
	ag = m.G22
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G23
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G22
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
	V = m.G22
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
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53532)
	a = m.M
	return 0
r:
	aj = m.G23
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G22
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
	ai = m.G22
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
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53532)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+14230)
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
	aG = m.G24
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+53532)
	a = m.M
	return 0
}
func Fn10722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = m.G22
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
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
	ag = m.G22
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G23
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G22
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
	V = m.G22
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
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53532)
	a = m.M
	return 0
r:
	aj = m.G23
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G22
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
	ai = m.G22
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
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53532)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+14230)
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
	aG = m.G24
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+53532)
	a = m.M
	return 0
}
func Fn10774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ak = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[124])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 40570
	ag = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto m
	}
	K = d + 7868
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
	N = d + 29282
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, d+107279, b)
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
	Fn10711(m, Q+40500, 48, Q+3015)
	a = m.M
	k = 0
e:
	m.G0 = b + 80
	return k
b:
	ad = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[122])))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		h = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[122])))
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
	U = Fn10767(m, l3, l1+l2<<2, b+56, b+72, l2, l, T+40570)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 40570
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 107899
	Y = m.G16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, e+107279, b+32)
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
	K = d + 8549
	goto n
o:
	L = 1
	goto p
q:
	N = d + 107899
	goto r
}
func Fn10776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ak = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[124])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 40570
	ag = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto m
	}
	K = d + 7868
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
	N = d + 29282
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, d+107279, b)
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
	Fn10711(m, Q+40461, 71, Q+3015)
	a = m.M
	k = 0
e:
	m.G0 = b + 80
	return k
b:
	ad = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[122])))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		h = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[122])))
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
	U = Fn10767(m, l3, l1+l2<<2, b+56, b+72, l2, l, T+40570)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 40570
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 107899
	Y = m.G16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, e+107279, b+32)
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
	K = d + 8549
	goto n
o:
	L = 1
	goto p
q:
	N = d + 107899
	goto r
}
func Fn10825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = m.G22
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[125])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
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
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[126])))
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
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[125])))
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
	ag = m.G22
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[125])))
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G23
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G22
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
	V = m.G22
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
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53532)
	a = m.M
	return 0
r:
	aj = m.G23
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G22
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
	ai = m.G22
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
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53532)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+14230)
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
	aG = m.G24
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+53532)
	a = m.M
	return 0
}
func Fn11134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[128])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 20725
	af = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto m
	}
	K = d + 7868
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
	N = d + 29282
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, d+107279, b)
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
	Fn10833(m, Q+20630, 793, Q+3421)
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
	U = Fn11022(m, l3, l1+l2<<2, b+56, q, b+72, l2, n, T+20725, q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 20725
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 107899
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, g+107279, b+32)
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
	K = d + 8549
	goto n
o:
	L = 1
	goto p
q:
	N = d + 107899
	goto r
}
func Fn11213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[129])))
	if B < 1 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != 12 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[129]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+1028900+D<<2)+680))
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
	X = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[129])))
	if X < 1 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay != 12 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[129]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+1028900+Z<<2)+680))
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
func Fn11269(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G11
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
	ay = m.G40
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
	aE = m.G19
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+43713, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn11271(m, f)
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
	ag = m.G13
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
	af = Fn11272(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G9
	if d != ai {
		goto r
	}
	aj = m.G9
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
	ah = Fn11272(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G10
	if d != am {
		goto t
	}
	an = m.G10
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
	aw = Fn11273(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G40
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
	ax = Fn11272(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn11661(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G11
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
	ay = m.G40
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
	aE = m.G19
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+43713, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn11664(m, f)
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
	ag = m.G13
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
	af = Fn11665(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G9
	if d != ai {
		goto r
	}
	aj = m.G9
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
	ah = Fn11665(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G10
	if d != am {
		goto t
	}
	an = m.G10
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
	aw = Fn11666(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G40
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
	ax = Fn11665(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn11746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	ak = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[131])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 7191
	ag = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto m
	}
	I = d + 7868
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
	K = d + 29282
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, d+107279, b)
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
	Fn11690(m, O+7114, 67, O+3087)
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
	S = Fn11730(m, l3, l1+l2<<2, b+56, b+72, l2, k, R+7191)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 7191
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 107899
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, e+107279, b+32)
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
	I = d + 8549
	goto n
o:
	J = 1
	goto p
q:
	K = d + 107899
	goto r
}
func Fn11852(m *base.Module) int32 {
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
	B = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[132])))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133])))
	C = m.Env.PyObject_GetOptionalAttr(m, B, l, b+92)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n != 0 {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134]))) = n
		J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
		o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
		K = m.Env.PyObject_GetOptionalAttr(m, J, o, b+92)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(b)+92))
		if p != 0 {
			g = m.G1
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136]))) = p
			S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
			q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
			T = m.Env.PyObject_GetOptionalAttr(m, S, q, b+92)
			a = m.M
			r = *(*int32)(unsafe.Add(a, uint32(b)+92))
			if r != 0 {
				h = m.G1
				*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138]))) = r
				aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
				s = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
				ab = m.Env.PyObject_GetOptionalAttr(m, aa, s, b+92)
				a = m.M
				t = *(*int32)(unsafe.Add(a, uint32(b)+92))
				if t != 0 {
					i = m.G1
					*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140]))) = t
					ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
					u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
					aj = m.Env.PyObject_GetOptionalAttr(m, ai, u, b+92)
					a = m.M
					v = *(*int32)(unsafe.Add(a, uint32(b)+92))
					if v != 0 {
						j = m.G1
						*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[142]))) = v
						aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132])))
						w = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
						ar = m.Env.PyObject_GetOptionalAttr(m, aq, w, b+92)
						a = m.M
						x = *(*int32)(unsafe.Add(a, uint32(b)+92))
						if x != 0 {
							c = m.G1
							ax = m.G11
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144]))) = ax
							e = m.G9
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149]))) = x
							z = c + 1036088
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))) = z
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))) = c + 1036268
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))) = z
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153]))) = c + 1035932
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154]))) = c + 1035784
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
								au = m.G17
								av = *(*int32)(unsafe.Add(a, uint32(au)))
								aw = m.Env.PyErr_Format(m, av, at+78280, b+80)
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
							am = m.G17
							an = *(*int32)(unsafe.Add(a, uint32(am)))
							ao = m.Env.PyErr_Format(m, an, al+78280, b+64)
							a = m.M
						}
						ap = m.G1
						*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[142]))) = 0
						d = -1
					}
				} else {
					ac = m.Env.PyErr_Occurred(m)
					a = m.M
					if ac != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
						ad = m.G1
						ae = m.G17
						af = *(*int32)(unsafe.Add(a, uint32(ae)))
						ag = m.Env.PyErr_Format(m, af, ad+78280, b+48)
						a = m.M
					}
					ah = m.G1
					*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[140]))) = 0
					d = -1
				}
			} else {
				U = m.Env.PyErr_Occurred(m)
				a = m.M
				if U != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
					V = m.G1
					W = m.G17
					X = *(*int32)(unsafe.Add(a, uint32(W)))
					Y = m.Env.PyErr_Format(m, X, V+78280, b+32)
					a = m.M
				}
				Z = m.G1
				*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[138]))) = 0
				d = -1
			}
		} else {
			L = m.Env.PyErr_Occurred(m)
			a = m.M
			if L != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
				N = m.G1
				O = m.G17
				P = *(*int32)(unsafe.Add(a, uint32(O)))
				Q = m.Env.PyErr_Format(m, P, N+78280, b+16)
				a = m.M
			}
			R = m.G1
			*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[136]))) = 0
			d = -1
		}
	} else {
		D = m.Env.PyErr_Occurred(m)
		a = m.M
		if D != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			E = m.G1
			F = m.G17
			G = *(*int32)(unsafe.Add(a, uint32(F)))
			H = m.Env.PyErr_Format(m, G, E+78280, b)
			a = m.M
		}
		I = m.G1
		*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[134]))) = 0
		d = -1
	}
	m.G0 = b + 96
	return d
}
func Fn12108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, v, S, T, U, V, w, W, g, n, x, o, y, z, A int32
	var B, h, p, C, q, r, s, X, Y, t, D, Z, u, E, aa, F int32
	var G, ab, ac, ad, H, I, ae, af, J, ag, ah, ai, aj, ak, K, al int32
	var am, an, ao, c, ap, aq, ar, as, at, j, L, N, au, av, d, aw int32
	var ax, ay, az, aA, k, O, P, i, Q, l, b int32
	var aB, aC, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G25
	if f != R {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G25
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
	V = m.G27
	if f != V {
		goto p
	}
	if l0 == l1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G27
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
	T = m.G27
	if v != T {
		goto c
	}
	U = Fn12110(m, l0, l1)
	a = m.M
	return U
p:
	ab = m.G33
	if f != ab {
		goto u
	}
	if l0 == l1 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = m.G33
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
	Z = m.G25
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
	af = m.G42
	if f != af {
		goto z
	}
	if l0 == l1 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G42
	if J != ag {
		goto A
	}
	ah = Fn12111(m, l0, l1)
	a = m.M
	return ah
z:
	ak = m.G38
	if f != ak {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G38
	if K != al {
		goto B
	}
	am = Fn12113(m, l0, l1)
	a = m.M
	return am
A:
	ai = m.G38
	if J != ai {
		goto c
	}
	aj = Fn12112(m, l0, l1)
	a = m.M
	return aj
B:
	an = m.G42
	if K != an {
		goto c
	}
	ao = Fn12114(m, l0, l1)
	a = m.M
	return ao
o:
	ap = m.G26
	if c == ap {
		goto g
	}
	aq = m.G14
	if c == aq {
		goto g
	}
	ar = m.G5
	if c != ar {
		goto C
	}
g:
	as = m.G26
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
	aw = m.G26
	if d == aw {
		goto h
	}
	ax = m.G14
	if d == ax {
		goto h
	}
	ay = m.G5
	if d != ay {
		goto E
	}
h:
	az = m.G26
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
func Fn12195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ai = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[155])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 95839
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107899
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, p+107279, b)
	a = m.M
a:
	Q = m.G1
	Fn11890(m, Q+95575, 604, Q+1278)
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
	ag = m.G27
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
	Fn11849(m, j)
	a = m.M
	Fn11849(m, i)
	a = m.M
	N = m.G1
	Fn11890(m, N+95575, 605, N+1278)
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
	y = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[156])))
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
	U = Fn12076(m, l3, l1+l2<<2, b+64, b+76, l2, s, T+95839)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 95839
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, n+107279, b+32)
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
func Fn12357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = m.G22
	U = m.G1
	if b == T {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[157])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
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
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[158])))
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
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[157])))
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
	ag = m.G22
	ah = m.G1
	if c == ag {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[157])))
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto t
	}
	return 0
k:
	W = m.G23
	if e == W {
		goto b
	}
	l = b
u:
	if l == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+128))
	X = m.G22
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
	V = m.G22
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
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53532)
	a = m.M
	return 0
r:
	aj = m.G23
	if f == aj {
		goto c
	}
	q = c
w:
	if q == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	ak = m.G22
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
	ai = m.G22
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
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53532)
	a = m.M
	return 0
n:
	aI = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, l3)
	a = m.M
	d = aI
	goto d
o:
	aC = m.G1
	aD = m.Env.Py_EnterRecursiveCall(m, aC+14230)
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
	aG = m.G24
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+53532)
	a = m.M
	return 0
}
func Fn12531(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G11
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
	ay = m.G40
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
	aE = m.G19
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+43713, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn12539(m, f)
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
	ag = m.G13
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
	af = Fn12540(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G9
	if d != ai {
		goto r
	}
	aj = m.G9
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
	ah = Fn12540(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G10
	if d != am {
		goto t
	}
	an = m.G10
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
	aw = Fn12541(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G40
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
	ax = Fn12540(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn12625(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = m.G11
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
	ay = m.G40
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
	aE = m.G19
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+43713, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn12636(m, f)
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
	ag = m.G13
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
	af = Fn12637(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G9
	if d != ai {
		goto r
	}
	aj = m.G9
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
	ah = Fn12637(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G10
	if d != am {
		goto t
	}
	an = m.G10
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
	aw = Fn12638(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G40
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
	ax = Fn12637(m, l0, c)
	a = m.M
	b = ax
	goto a
}
