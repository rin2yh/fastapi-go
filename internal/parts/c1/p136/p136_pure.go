//go:build !arm64 && !amd64

package p136

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p135"
	"unsafe"
)

func Fn448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ab, b, ac, q, r, y, s, ad, ae, e, k, af, ag, ah, l int32
	var z, t, A, ai, u, aj, g, B, n, ak, al, am, C, D, E, an int32
	var ao, ap, F, c, aq, G, ar, H, as, at, d, o, I, au, av, v int32
	var w, J, K, L, N, h, f, O, P, aw, ax, Q, R, S, T, U int32
	var V, W, X, i, p, Y, Z, aa, j int32
	var ay int64
	_, _ = ah, am
	x = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	ac = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 59530
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107136
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+106516, b)
	a = m.M
a:
	aa = m.G1
	Fn277(m, aa+59526, 340, aa+2009)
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
	Fn277(m, X+59526, 341, X+2009)
	a = m.M
	i = 0
	goto i
d:
	aq = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[3])))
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
	av = m.G32
	if au == av {
		goto r
	}
	h = d
	f = 0
	O = b + 68
	P = -2147483646
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	Q = 0
	R = Fn261(m, h, O, P, Q)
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
	an = m.G20
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, E, ao)
	a = m.M
	if ap == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	F = Fn278(m, u)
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
	ai = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[1])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	t = l
	goto f
h:
	s = 0
	ad = m.G1
	ae = Fn411(m, l3, l1+l2<<2, b+64, s, b+60, l2, q, ad+59530, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 59530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107136
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+106516, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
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
	O = b + 64
	P = 3
	goto s
}
func Fn450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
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
	al = m.G27
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G27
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
	R = m.G27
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
	W = m.G25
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
	Y = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G39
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
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+106916, c)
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
	ax = m.G39
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G39
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G39
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G39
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
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+106916, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G25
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
	ar = m.G27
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
func Fn453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ac, b, ad, q, r, x, s, ae, af, d, l, ag, ah, ai, n int32
	var y, g, z, aj, t, ak, h, A, o, al, am, an, B, C, D, ao int32
	var ap, aq, E, c, ar, F, as, G, at, au, e, av, aw, u, v, H int32
	var I, J, K, f, i, L, N, O, P, Q, R, S, T, U, V, W int32
	var X, Y, j, p, Z, aa, ab, k int32
	var ax int64
	_, _ = ai, an
	w = 0
	ac = m.G0
	b = ac - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	ad = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 72854
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107136
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, o+106516, b)
	a = m.M
a:
	ab = m.G1
	Fn277(m, ab+72838, 395, ab+2009)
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
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		k = j
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = j
	goto c
b:
	Y = m.G1
	Fn277(m, Y+72838, 401, Y+2009)
	a = m.M
	j = 0
	goto i
d:
	ar = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[7])))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if G == 0 {
		goto o
	}
	at = m.T0[G].(func(*base.Module, int32, int32) int32)(m, g, F)
	a = m.M
	e = at
p:
	if e == 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G32
	if av == aw {
		goto r
	}
	f = 0
	i = c
	L = b + 60
	N = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	O = 0
	P = Fn261(m, i, L, N, O)
	a = m.M
	if f == O {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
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
	if P == 0 {
		goto b
	}
	j = P
	goto i
t:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto u
	}
	ao = m.G20
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_GivenExceptionMatches(m, D, ap)
	a = m.M
	if aq == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	E = Fn278(m, t)
	a = m.M
	if E == 0 {
		goto b
	}
	c = E
	goto d
v:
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
	aj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[1])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	ak = *(*int32)(unsafe.Add(a, uint32(t)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aj, t, ak)
	a = m.M
	if h == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
	c = h
	goto d
g:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	g = n
	goto f
h:
	s = 0
	ae = m.G1
	af = Fn411(m, l3, l1+l2<<2, b+56, s, b+52, l2, q, ae+72854, s)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af < s {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 72854
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107136
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+106516, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
o:
	au = m.Env.PyObject_GetAttr(m, g, F)
	a = m.M
	e = au
	goto p
q:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
r:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
y:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
z:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	f = v
	i = u
	L = b + 56
	N = 2
	goto s
}
func Fn534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ac, b, ad, q, r, x, s, ae, af, d, l, ag, ah, ai, n int32
	var y, g, z, aj, t, ak, h, A, o, al, am, an, B, C, D, ao int32
	var ap, aq, E, c, ar, F, as, G, at, au, e, av, aw, u, v, H int32
	var I, J, K, f, i, L, N, O, P, Q, R, S, T, U, V, W int32
	var X, Y, j, p, Z, aa, ab, k int32
	var ax int64
	_, _ = ai, an
	w = 0
	ac = m.G0
	b = ac - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	ad = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 47177
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107136
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, o+106516, b)
	a = m.M
a:
	ab = m.G1
	Fn277(m, ab+47164, 1102, ab+2009)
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
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		k = j
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = j
	goto c
b:
	Y = m.G1
	Fn277(m, Y+47164, 1104, Y+2009)
	a = m.M
	j = 0
	goto i
d:
	ar = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[9])))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if G == 0 {
		goto o
	}
	at = m.T0[G].(func(*base.Module, int32, int32) int32)(m, g, F)
	a = m.M
	e = at
p:
	if e == 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G32
	if av == aw {
		goto r
	}
	f = 0
	i = c
	L = b + 60
	N = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	O = 0
	P = Fn261(m, i, L, N, O)
	a = m.M
	if f == O {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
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
	if P == 0 {
		goto b
	}
	j = P
	goto i
t:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto u
	}
	ao = m.G20
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_GivenExceptionMatches(m, D, ap)
	a = m.M
	if aq == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	E = Fn278(m, t)
	a = m.M
	if E == 0 {
		goto b
	}
	c = E
	goto d
v:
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
	aj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[1])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	ak = *(*int32)(unsafe.Add(a, uint32(t)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aj, t, ak)
	a = m.M
	if h == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
	c = h
	goto d
g:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	g = n
	goto f
h:
	s = 0
	ae = m.G1
	af = Fn411(m, l3, l1+l2<<2, b+56, s, b+52, l2, q, ae+47177, s)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af < s {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 47177
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107136
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+106516, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
o:
	au = m.Env.PyObject_GetAttr(m, g, F)
	a = m.M
	e = au
	goto p
q:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
r:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
y:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
z:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	f = v
	i = u
	L = b + 56
	N = 2
	goto s
}
func Fn720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var av, n, aw, o, F, c, g, G, ax, ay, az, H, aA, aB, I, J int32
	var K, p, L, aC, N, b, q, t, f, aD, aE, O, aF, u, P, v int32
	var Q, R, w, x, S, T, aG, aH, aI, U, V, y, W, r, X, Y int32
	var Z, aJ, z, aK, k, aa, ab, aL, aM, aN, ac, d, A, ad, ae, af int32
	var ag, aO, aP, aQ, aR, e, ah, ai, aS, B, aT, aU, aj, ak, s, C int32
	var D, h, i, j, al, am, an, ao, ap, aq, ar, as, E, aV, at, l int32
	var au int32
	_ = az
	av = m.G0
	n = av - 16
	m.G0 = n
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aw != 0 {
		au = 0
		goto t
	}
	if l2 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = 0
	c = m.Env.PyList_New(m, F)
	a = m.M
	if c == F {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if g != 0 {
		goto u
	}
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 98326
	ax = m.G43
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, G+10539, n)
	a = m.M
	s = 0
d:
	C = s
	D = 0
h:
	h = 0
	i = C
	j = D
i:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if i == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if h == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if j == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a:
	E = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aV == E {
		l = E
		goto b
	}
	at = m.G1
	Fn722(m)
	a = m.M
	Fn619(m, at+37159, 90, at+2155)
	a = m.M
	l = E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn631(m, l0)
	a = m.M
	au = l
t:
	m.G0 = n + 16
	return au
u:
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = m.G11
	if H == aA {
		goto v
	}
	aB = m.G13
	if H != aB {
		goto w
	}
v:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if I <= 1073741823 {
		goto x
	}
	b = g
	q = 0
	t = 0
k:
	f = t
l:
	if q != 0 {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = m.G11
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aD != aE {
		goto z
	}
	if O <= f {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(aF+f<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if P < 1073741824 {
		R = P
		w = u
		goto m
	}
	x = u
n:
	y = f + 1
	W = x
A:
	r = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = W
	if r == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	Z = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[10])))
	z = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[11])))
	aK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, z, aK)
	a = m.M
	if k == 0 {
		goto B
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		d = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
	d = k
o:
	A = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	af = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	if af == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if ag == 0 {
		goto p
	}
	aO = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, d, A)
	a = m.M
	e = aO
q:
	if e != 0 {
		goto C
	}
	h = d
	i = b
	j = 0
	goto i
w:
	K = 0
	p = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if p != 0 {
		goto D
	}
	C = 0
	D = K
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
	J = 0
	b = g
	q = J
	t = J
	goto k
D:
	L = 0
	aC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	if N == L {
		h = L
		i = p
		j = K
		goto i
	}
	b = p
	q = N
	t = -1
	goto k
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		l = c
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		l = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	l = c
	goto b
y:
	S = m.T0[q].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if S != 0 {
		y = f
		W = S
		goto A
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto c
	}
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = Fn642(m, T, aH)
	a = m.M
	if aI == 0 {
		s = b
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
	x = w
	goto n
z:
	if O <= f {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		x = v
		goto n
	}
	R = Q
	w = v
	goto m
B:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto E
	}
	aL = m.G20
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, ab, aM)
	a = m.M
	if aN == 0 {
		s = b
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	ac = Fn622(m, z)
	a = m.M
	if ac == 0 {
		s = b
		goto d
	}
	d = ac
	goto o
p:
	if ae == 0 {
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if aP != 0 {
		aQ = Fn713(m, d, A)
		a = m.M
		e = aQ
		goto q
	}
F:
	aR = Fn714(m, d, A)
	a = m.M
	e = aR
	goto q
C:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(aS <= B) {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = B + 1
		aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(aT+B<<2))) = e
		f = y
		goto l
	}
	aU = m.Env.PyList_Append(m, c, e)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if aU == 0 {
		f = y
		goto l
	}
	C = b
	D = e
	goto h
}
func Fn725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aE, l, b, aF, aG, y, aH, aI, aJ, f, O, aK, aL, aM, n, aN int32
	var aO, P, Q, z, o, R, aP, S, p, A, T, U, aQ, g, B, d int32
	var aR, V, aS, C, W, D, X, Y, E, F, Z, i, G, aa, ab, aT int32
	var aU, aV, ac, ad, h, ae, q, af, ag, ah, aW, H, aX, k, ai, aj int32
	var aY, aZ, a0, ak, c, I, al, am, an, ao, a1, a2, a3, a4, e, ap int32
	var aq, ar, as, at, au, r, av, aw, j, ax, ay, az, aA, aB, s, J int32
	var K, t, aC, u, v, w, L, a5, aD, x, N int32
	_ = aM
	aE = m.G0
	l = aE - 16
	m.G0 = l
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aF {
	case 0:
		goto u
	case 1:
		goto v
	default:
		N = 0
	}
j:
	m.G0 = l + 16
	return N
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn631(m, l0)
	a = m.M
	N = x
	goto j
b:
	Fn598(m, w)
	a = m.M
	Fn598(m, u)
	a = m.M
	Fn598(m, v)
	a = m.M
	L = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a5 == L {
		x = L
		goto a
	}
	aD = m.G1
	Fn722(m)
	a = m.M
	Fn619(m, aD+37159, 93, aD+2155)
	a = m.M
	x = L
	goto a
c:
	aC = 0
	u = aC
	v = t
	w = aC
	goto b
f:
	u = 0
	v = J
	w = K
	goto b
d:
	J = 0
	K = s
	goto f
e:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		x = az
		goto a
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	x = aB
	goto a
w:
	m.Env.PyErr_Clear(m)
	a = m.M
	j = i
	goto e
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	if q == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ah = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[10])))
	H = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[11])))
	aX = *(*int32)(unsafe.Add(a, uint32(H)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aW, H, aX)
	a = m.M
	if k == 0 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		c = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ai + 1
	c = k
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+52))
	an = *(*int32)(unsafe.Add(a, uint32(al)+56))
	if an == 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ao == 0 {
		goto n
	}
	a1 = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	e = a1
o:
	if e != 0 {
		goto y
	}
	u = c
	v = 0
	w = h
	goto b
p:
	aa = m.T0[G].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if aa != 0 {
		ac = Z
		ad = aa
		h = i
		ae = G
		goto l
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		j = i
		goto e
	}
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = Fn642(m, ab, aU)
	a = m.M
	if aV != 0 {
		goto w
	}
	s = i
	goto d
h:
	aR = m.G11
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B != aR {
		goto z
	}
	if V <= g {
		j = d
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(aS+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if W < 1073741824 {
		Y = W
		E = C
		goto q
	}
	F = C
r:
	ac = g + 1
	ad = F
	h = d
	ae = 0
	goto l
v:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	if l2 == A {
		J = A
		K = p
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U != 0 {
		Z = T
		i = p
		G = U
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = T
	B = aQ
	d = p
	goto h
u:
	aG = m.G5
	if l2 == aG {
		goto A
	}
	y = 0
	if l2 == y {
		t = y
		goto c
	}
	aH = m.G1
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+38801)
	a = m.M
	t = y
	goto c
A:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		O = m.G1
		*(*int32)(unsafe.Add(a, uint32(l))) = O + 98326
		aK = m.G43
		aL = *(*int32)(unsafe.Add(a, uint32(aK)))
		aM = m.Env.PyErr_Format(m, aL, O+10539, l)
		a = m.M
		t = 0
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = m.G11
	if n == aN {
		goto B
	}
	aO = m.G13
	if n != aO {
		goto C
	}
B:
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		g = P
		B = n
		d = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
	g = P
	B = n
	d = f
	goto h
C:
	z = 0
	o = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if o == z {
		t = z
		goto c
	}
	R = 0
	aP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aP)+112))
	if S == R {
		u = R
		v = z
		w = o
		goto b
	}
	Z = -1
	i = o
	G = S
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
	F = E
	goto r
z:
	if V <= g {
		j = d
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+g<<2+16)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		F = D
		goto r
	}
	Y = X
	E = D
	goto q
x:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto D
	}
	aY = m.G20
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, aj, aZ)
	a = m.M
	if a0 == 0 {
		s = h
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	ak = Fn622(m, H)
	a = m.M
	if ak == 0 {
		s = h
		goto d
	}
	c = ak
	goto m
n:
	if am == 0 {
		goto E
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if a2 != 0 {
		a3 = Fn713(m, c, I)
		a = m.M
		e = a3
		goto o
	}
E:
	a4 = Fn714(m, c, I)
	a = m.M
	e = a4
	goto o
y:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ar = m.Env.PyObject_Size(m, e)
	a = m.M
	if ar == -1 {
		J = e
		K = h
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	au = m.Env.PyLong_FromSsize_t(m, ar)
	a = m.M
	if au == 0 {
		s = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	N = au
	goto j
}
func Fn1000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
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
	al = m.G27
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G27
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
	R = m.G27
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
	W = m.G25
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
	Y = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G39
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
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+106916, c)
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
	ax = m.G39
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G39
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G39
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G39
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
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+106916, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G25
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
	ar = m.G27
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
func Fn1251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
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
	al = m.G27
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G27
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
	R = m.G27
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
	W = m.G25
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
	Y = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G39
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
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+106916, c)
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
	ax = m.G39
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G39
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G39
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G39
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
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+106916, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G25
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
	ar = m.G27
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
func Fn1282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, af, b, ag, r, s, z, ah, ai, f, l, aj, ak, al, n, A int32
	var g, am, B, an, C, ao, o, ap, aq, ar, D, E, as, c, h, at int32
	var F, au, G, av, aw, H, I, ax, t, J, e, K, L, ay, N, az int32
	var O, aA, aB, d, P, Q, aC, R, aD, S, aE, aF, T, U, aG, u int32
	var V, W, X, Y, Z, aH, aI, aJ, v, w, x, i, j, aa, ab, p int32
	var q, ac, ad, ae, k int32
	var aK int64
	_, _ = al, ar
	y = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ag = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == y {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 62883
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107136
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, o+106516, b)
	a = m.M
a:
	ae = m.G1
	Fn1193(m, ae+62866, 205, ae+2429)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
g:
	h = 0
	if c == h {
		i = h
		j = h
		goto c
	}
	at = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[14])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(au)+64))
	if G == 0 {
		goto q
	}
	av = m.G1
	aw = m.Env.Py_EnterRecursiveCall(m, av+14034)
	a = m.M
	if aw != 0 {
		v = c
		goto h
	}
	H = 0
	I = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, c, F, H)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if I != 0 {
		e = I
		goto i
	}
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax != 0 {
		i = c
		j = H
		goto c
	}
	Z = c
r:
	aH = m.G1
	aI = m.G24
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+53068)
	a = m.M
	v = Z
h:
	w = v
	x = 0
j:
	i = w
	j = x
c:
	Fn1179(m, i)
	a = m.M
	Fn1179(m, j)
	a = m.M
	aa = m.G1
	Fn1193(m, aa+62866, 212, aa+2429)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		k = h
		goto b
	}
	p = ab
	q = h
s:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		k = q
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		k = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = q
	goto b
t:
	as = m.Env.PyObject_GetAttr(m, g, B)
	a = m.M
	c = as
	goto g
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
d:
	am = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[13])))
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if C == 0 {
		goto t
	}
	ao = m.T0[C].(func(*base.Module, int32, int32) int32)(m, g, B)
	a = m.M
	c = ao
	goto g
e:
	if l2 != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto d
f:
	ah = m.G1
	ai = Fn1234(m, l3, l1+l2<<2, b+64, b+76, l2, r, ah+62883)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto u
	}
	if l2 != 0 {
		g = f
		goto d
	}
	if f != 0 {
		g = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 62883
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107136
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+106516, b+32)
	a = m.M
	goto a
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto f
i:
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
	ay = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[13])))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if O == 0 {
		goto x
	}
	aA = m.T0[O].(func(*base.Module, int32, int32) int32)(m, e, N)
	a = m.M
	d = aA
y:
	if d != 0 {
		goto z
	}
	i = 0
	j = e
	goto c
q:
	t = 0
	J = m.Env.PyObject_Call(m, c, F, t)
	a = m.M
	if J == t {
		w = c
		x = t
		goto j
	}
	e = J
	goto i
x:
	aB = m.Env.PyObject_GetAttr(m, e, N)
	a = m.M
	d = aB
	goto y
z:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aC = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[15])))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aD)+64))
	if S == 0 {
		goto A
	}
	aE = m.G1
	aF = m.Env.Py_EnterRecursiveCall(m, aE+14034)
	a = m.M
	if aF != 0 {
		v = d
		goto h
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, d, R, T)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if U != 0 {
		W = U
		goto m
	}
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		Z = d
		goto r
	}
	i = d
	j = T
	goto c
m:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	p = g
	q = W
	goto s
A:
	u = 0
	V = m.Env.PyObject_Call(m, d, R, u)
	a = m.M
	if V == u {
		w = d
		x = u
		goto j
	}
	W = V
	goto m
}
func Fn2036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ae, b, af, w, x, z, ag, ah, f, k, ai, aj, ak, l, A int32
	var g, B, n, C, al, D, E, o, am, p, an, ao, ap, F, G, aq int32
	var H, I, J, K, L, d, N, h, q, r, s, t, ar, c, as, O int32
	var u, P, Q, R, S, T, U, i, V, W, X, Y, Z, aa, e, v int32
	var ab, ac, j int32
	var at, ad int64
	_, _, _ = ak, am, ap
	y = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	af = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[16])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 50798
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107136
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, p+106516, b)
	a = m.M
a:
	L = m.G1
	Fn1914(m, L+50770, 218, L+2217)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		j = e
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ab {
		j = e
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ac
	if ac != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = e
	goto c
h:
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	e = aa
	goto b
d:
	V = m.G1
	Fn1914(m, V+50770, 218, V+2217)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		e = 0
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	Y = 0
	if X != 0 {
		e = Y
		goto b
	}
	Z = i
	aa = Y
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = g
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
q:
	h = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	s = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	c = m.Env.X_PyObject_GC_New(m, ar)
	a = m.M
	if c == 0 {
		i = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	as = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as + 929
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
	aq = *(*int32)(unsafe.Add(a, uint32(n)+152))
	H = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if H != 0 {
		d = H
		goto i
	}
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		i = I
		goto d
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	i = K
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
	n = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[17])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[18])))
	if C < 1 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if al != 104 {
		goto n
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[18]))) = E
	o = *(*int32)(unsafe.Add(a, uint32(D+922532+E<<2)+1176))
	base.MemoryFill(m, o, int32(0), int32(104))
	am = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	d = o
	goto i
f:
	if l2 != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	ag = m.G1
	ah = Fn2001(m, l3, l1+l2<<2, b+64, b+76, l2, w, ag+50798)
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 50798
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107136
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, k+106516, b+32)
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
func Fn2182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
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
	al = m.G27
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G27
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
	R = m.G27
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
	W = m.G25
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
	Y = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G39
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
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+106916, c)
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
	ax = m.G39
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G39
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G39
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G39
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
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+106916, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G25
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
	ar = m.G27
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
func Fn2397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, y, Z, j, z, p, A, q, B, r, aa, ab, s, C, t int32
	var D, k, ac, ad, ae, u, af, ag, E, v, w, F, ah, G, H, x int32
	var c, d, ai, aj, ak, al, I, am, e, f, J, an, ao, ap, K, g int32
	var L, aq, N, ar, O, P, Q, R, S, h, l, as, at, au, n, T int32
	var U, o, V, W, X, i int32
	var av int64
	_, _ = ae, au
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 13423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29060
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+106516, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn2266(m, X+13391, 221, X+777)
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
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 13423
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29060
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+106516, b+32)
	a = m.M
	goto c
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
b:
	am = m.G33
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < J {
		goto q
	}
	an = m.G33
	*(*int32)(unsafe.Add(a, uint32(an))) = J + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[26])))
	K = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	g = m.Env.PyObject_VectorcallMethod(m, ap, b+64, int32(-2147483645), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		goto j
	}
	aq = m.G33
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = N
	if N != 0 {
		goto j
	}
	ar = m.G33
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
j:
	if g != 0 {
		goto r
	}
	O = m.G1
	Fn2266(m, O+13391, 223, O+777)
	a = m.M
r:
	if f == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if e == 0 {
		i = g
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = g
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto e
k:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto s
	}
	v = l2
	w = b + 56 + l2<<2
	F = E
t:
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if ah == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto t
	}
	x = G
s:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 56 + x<<2
u:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		h = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto v
	}
	h = c + 1
	goto a
l:
	u = 0
	af = m.G1
	ag = Fn2356(m, l3, z, b+64, u, b+56, l2, j, af+13423, u)
	a = m.M
	if ag < u {
		goto c
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	r = 0
	aa = m.G1
	ab = Fn2356(m, l3, z, b+64, r, b+56, l2, j, aa+13423, r)
	a = m.M
	if ab < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	goto i
v:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto u
	}
	goto b
	goto b
}
func Fn2718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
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
	al = m.G27
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G27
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
	R = m.G27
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
	W = m.G25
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
	Y = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G39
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
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+106916, c)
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
	ax = m.G39
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G39
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G39
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G39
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
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+106916, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G25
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
	ar = m.G27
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
func Fn2810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, v, ac, n, o, w, p, x, q, ad, ae, y, af, z, ag int32
	var A, r, ah, g, ai, aj, ak, h, B, C, i, D, s, t, E, al int32
	var F, am, G, d, c, H, u, an, ao, ap, j, I, J, K, L, N int32
	var O, P, e, aq, Q, R, S, ar, as, at, k, T, U, V, W, f int32
	var X, Y, Z, aa, l int32
	var au int64
	_, _, _ = ak, aq, at
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	v = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	au = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 77128
	aq = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto p
	}
	Q = e + 7696
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if l2 < 1 {
		goto r
	}
	R = 2
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	if l2 < 1 {
		goto t
	}
	S = e + 29060
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, e+106516, b)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	V = m.G1
	Fn2591(m, V+77105, 1174, V+2886)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
f:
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
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		l = f
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		l = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = f
	goto e
v:
	W = m.G1
	Fn2591(m, W+77105, 1175, W+2886)
	a = m.M
	f = 0
	goto f
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	u = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, ap, b+64, int32(-2147483644), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if j == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		f = N
		goto f
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	f = P
	goto f
g:
	switch l2 + -1 {
	case 0:
		s = 0
		goto m
	case 1:
		goto x
	default:
		goto o
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if h == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
h:
	q = 0
	ad = m.G1
	ae = Fn2694(m, l3, l1+l2<<2, b+64, q, b+56, l2, n, ad+77128, q)
	a = m.M
	if ae < q {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y != 0 {
		r = y
		goto y
	}
	af = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < z {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = z + 1
z:
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	r = A
y:
	if l2 != 0 {
		d = r
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ah != 0 {
		d = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 77128
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 107136
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, g+106516, b+32)
	a = m.M
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < x {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = x + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	goto h
n:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	goto i
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	if s != 0 {
		d = s
		goto b
	}
	al = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < F {
		goto D
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = F + 1
D:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	d = G
	goto b
x:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	s = i
	goto m
p:
	Q = e + 8377
	goto q
r:
	R = 1
	goto s
t:
	S = e + 107136
	goto u
}
func Fn2811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, v, ac, n, o, w, p, x, q, ad, ae, y, af, z, ag int32
	var A, r, ah, g, ai, aj, ak, h, B, C, i, D, s, t, E, al int32
	var F, am, G, d, c, H, u, an, ao, ap, j, I, J, K, L, N int32
	var O, P, e, aq, Q, R, S, ar, as, at, k, T, U, V, W, f int32
	var X, Y, Z, aa, l int32
	var au int64
	_, _, _ = ak, aq, at
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	v = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	au = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 59914
	aq = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto p
	}
	Q = e + 7696
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if l2 < 1 {
		goto r
	}
	R = 2
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	if l2 < 1 {
		goto t
	}
	S = e + 29060
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, e+106516, b)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	V = m.G1
	Fn2591(m, V+59891, 1177, V+2886)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
f:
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
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		l = f
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		l = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = f
	goto e
v:
	W = m.G1
	Fn2591(m, W+59891, 1178, W+2886)
	a = m.M
	f = 0
	goto f
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	u = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, ap, b+64, int32(-2147483644), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if j == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		f = N
		goto f
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	f = P
	goto f
g:
	switch l2 + -1 {
	case 0:
		s = 0
		goto m
	case 1:
		goto x
	default:
		goto o
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if h == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
h:
	q = 0
	ad = m.G1
	ae = Fn2694(m, l3, l1+l2<<2, b+64, q, b+56, l2, n, ad+59914, q)
	a = m.M
	if ae < q {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y != 0 {
		r = y
		goto y
	}
	af = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < z {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = z + 1
z:
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	r = A
y:
	if l2 != 0 {
		d = r
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ah != 0 {
		d = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 59914
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 107136
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, g+106516, b+32)
	a = m.M
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < x {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = x + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	goto h
n:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	goto i
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	if s != 0 {
		d = s
		goto b
	}
	al = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < F {
		goto D
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = F + 1
D:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	d = G
	goto b
x:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	s = i
	goto m
p:
	Q = e + 8377
	goto q
r:
	R = 1
	goto s
t:
	S = e + 107136
	goto u
}
func Fn2812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, v, ac, n, o, w, p, x, q, ad, ae, y, af, z, ag int32
	var A, r, ah, g, ai, aj, ak, h, B, C, i, D, s, t, E, al int32
	var F, am, G, d, c, H, u, an, ao, ap, j, I, J, K, L, N int32
	var O, P, e, aq, Q, R, S, ar, as, at, k, T, U, V, W, f int32
	var X, Y, Z, aa, l int32
	var au int64
	_, _, _ = ak, aq, at
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	v = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	au = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 76644
	aq = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto p
	}
	Q = e + 7696
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if l2 < 1 {
		goto r
	}
	R = 2
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	if l2 < 1 {
		goto t
	}
	S = e + 29060
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, e+106516, b)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	V = m.G1
	Fn2591(m, V+76621, 1180, V+2886)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
f:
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
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		l = f
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		l = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = f
	goto e
v:
	W = m.G1
	Fn2591(m, W+76621, 1181, W+2886)
	a = m.M
	f = 0
	goto f
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	u = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, ap, b+64, int32(-2147483644), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if j == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		f = N
		goto f
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	f = P
	goto f
g:
	switch l2 + -1 {
	case 0:
		s = 0
		goto m
	case 1:
		goto x
	default:
		goto o
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if h == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
h:
	q = 0
	ad = m.G1
	ae = Fn2694(m, l3, l1+l2<<2, b+64, q, b+56, l2, n, ad+76644, q)
	a = m.M
	if ae < q {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y != 0 {
		r = y
		goto y
	}
	af = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < z {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = z + 1
z:
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	r = A
y:
	if l2 != 0 {
		d = r
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ah != 0 {
		d = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 76644
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 107136
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, g+106516, b+32)
	a = m.M
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < x {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = x + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	goto h
n:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	goto i
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	if s != 0 {
		d = s
		goto b
	}
	al = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < F {
		goto D
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = F + 1
D:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	d = G
	goto b
x:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	s = i
	goto m
p:
	Q = e + 8377
	goto q
r:
	R = 1
	goto s
t:
	S = e + 107136
	goto u
}
func Fn2828(m *base.Module) int32 {
	a := m.M
	var H, b, r, c, e, I, J, K, L, N, O, P, s, d, Q, R int32
	var S, T, U, V, W, t, f, X, Y, Z, aa, ab, ac, ad, u, k int32
	var ae, af, ag, ah, ai, v, g, aj, ak, al, am, an, ao, ap, w, h int32
	var aq, ar, as, at, au, av, aw, x, l, ax, ay, az, aA, aB, y, i int32
	var aC, aD, aE, aF, aG, aH, aI, z, n, aJ, aK, aL, aM, aN, A, j int32
	var aO, aP, aQ, aR, aS, aT, aU, B, C, D, p, E, q, F, G, o int32
	var aV, aW, aX, aY int64
	H = m.G0
	b = H - 80
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	e = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	s = Fn2842(m, b+44, b+48, N, O, P, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	aV = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aV
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	t = Fn2842(m, b+40, b+48, U, V, W, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))) = t
	if t == 0 {
		goto a
	}
	f = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	u = Fn2842(m, b+36, b+48, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56]))) = u
	if u == 0 {
		goto a
	}
	k = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	aW = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aW
	af = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	ah = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58])))
	v = Fn2842(m, b+32, b+48, ag, ah, ai, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59]))) = v
	if v == 0 {
		goto a
	}
	g = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	w = Fn2842(m, b+28, b+48, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62]))) = w
	if w == 0 {
		goto a
	}
	h = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	x = Fn2842(m, b+24, b+48, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	aX = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aX
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	y = Fn2842(m, b+20, b+48, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[70]))) = y
	if y == 0 {
		goto a
	}
	i = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	z = Fn2842(m, b+16, b+48, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74]))) = z
	if z == 0 {
		goto a
	}
	n = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	aY = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aY
	aK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40])))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[48])))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[76])))
	A = Fn2842(m, b+12, b+48, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77]))) = A
	if A == 0 {
		goto a
	}
	j = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	B = Fn2842(m, b+8, b+48, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80]))) = B
	if B == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		o = 0
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	p = 0
	if D == p {
		G = p
		goto c
	}
	o = p
b:
	m.G0 = b + 80
	return o
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = G
	goto b
a:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		o = r
		goto b
	}
	q = -1
	F = E + q
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		o = q
		goto b
	}
	G = q
	goto c
}
func Fn2910(m *base.Module) int32 {
	a := m.M
	var G, b, q, c, l, H, I, J, K, L, r, j, N, O, P, Q int32
	var R, S, s, k, T, U, V, W, X, Y, t, f, Z, aa, ab, ac int32
	var ad, ae, af, ag, u, g, ah, ai, aj, ak, al, am, an, v, h, ao int32
	var ap, aq, ar, as, at, au, w, i, av, aw, ax, ay, az, aA, aB, x int32
	var e, aC, aD, aE, aF, aG, aH, aI, aJ, aK, y, d, aL, aM, aN, aO int32
	var aP, aQ, aR, z, aS, aT, aU, aV, A, B, C, o, D, p, E, F int32
	var n int32
	G = m.G0
	b = G - 96
	m.G0 = b
	q = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		n = q
		goto b
	}
	l = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[83])))
	K = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[84])))
	L = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[85])))
	r = Fn2926(m, b+44, b+48, J, K, L, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86]))) = r
	if r == 0 {
		goto a
	}
	j = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	s = Fn2926(m, b+40, b+48, Q, R, S, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92]))) = s
	if s == 0 {
		goto a
	}
	k = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	X = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	t = Fn2926(m, b+36, b+48, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97]))) = t
	if t == 0 {
		goto a
	}
	f = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	u = Fn2926(m, b+32, b+48, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	v = Fn2926(m, b+28, b+48, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107]))) = v
	if v == 0 {
		goto a
	}
	h = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	w = Fn2926(m, b+24, b+48, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111]))) = w
	if w == 0 {
		goto a
	}
	i = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	x = Fn2926(m, b+20, b+48, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115]))) = x
	if x == 0 {
		goto a
	}
	e = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	y = Fn2926(m, b+16, b+48, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121]))) = y
	if y == 0 {
		goto a
	}
	d = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	A = Fn2926(m, b+12, b+48, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129]))) = A
	if A == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		n = 0
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	o = 0
	if C == o {
		F = o
		goto c
	}
	n = o
b:
	m.G0 = b + 96
	return n
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = F
	goto b
a:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		n = q
		goto b
	}
	p = -1
	E = D + p
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		n = p
		goto b
	}
	F = p
	goto c
}
func Fn3700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ab, b, ac, q, r, x, ad, ae, e, k, af, ag, ah, l, y int32
	var s, z, ai, t, aj, g, A, n, ak, al, am, B, C, D, an, ao int32
	var ap, E, c, aq, F, ar, G, as, at, d, o, H, au, av, u, v int32
	var I, J, K, L, h, f, N, O, P, aw, ax, Q, R, S, T, U int32
	var V, W, X, i, p, Y, Z, aa, j int32
	var ay int64
	_, _ = ah, am
	w = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	ac = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 69772
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107136
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+106516, b)
	a = m.M
a:
	aa = m.G1
	Fn3552(m, aa+69753, 488, aa+3459)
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
	Fn3552(m, X+69753, 489, X+3459)
	a = m.M
	i = 0
	goto i
d:
	aq = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[133])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if G == 0 {
		goto o
	}
	as = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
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
	H = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = m.G32
	if au == av {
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
	aw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	Q = 0
	R = Fn3548(m, h, N, O, Q)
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
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto u
	}
	an = m.G20
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, D, ao)
	a = m.M
	if ap == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	E = Fn3555(m, t)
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
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[131])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[132])))
	aj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ai, t, aj)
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
	ad = m.G1
	ae = Fn3650(m, l3, l1+l2<<2, b+64, b+60, l2, q, ad+69772)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 69772
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107136
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+106516, b+32)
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
	at = m.Env.PyObject_GetAttr(m, c, F)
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
func Fn4308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, f, T, h, U, V, W, X, Y, Z, o, p, aa, q, r, ab int32
	var ac, ad, s, t, ae, u, v, af, ag, w, x, y, ah, ai, aj, ak int32
	var z, al, am, i, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, d, aA, k, aB, aC, aD, aE, aF, l, A, B, aG, aH, aI, aJ int32
	var aK, aL, n, C, D, b, aM, E, aN, aO, aP, aQ, aR, aS, F, G int32
	var aT, H, I, g, J, K, aU, L, aV, N, O, aW, aX, j, P, Q int32
	var R, e, c int32
	_, _ = az, aF
	S = m.G0
	f = S - 32
	m.G0 = f
	T = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[136])))
	if h != U {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if V == 0 {
		goto k
	}
	W = m.G1
	X = m.G6
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+4460)
	a = m.M
	c = -1
a:
	m.G0 = f + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	c = 1
	goto a
j:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[137])))
	if h != ac {
		goto l
	}
	ad = m.G5
	s = Fn4246(m, l1, ad, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	if s == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	if u == 0 {
		e = l1
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
	e = l1
	goto b
k:
	Z = m.G5
	o = Fn4183(m, l1, Z, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	if q == 0 {
		e = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	e = l1
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if x == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto e
	}
	ah = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = ah
c:
	if d != 0 {
		goto p
	}
	Fn4312(m, l1)
	a = m.M
	c = -1
	goto a
m:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ag = Fn4200(m, af, l2)
	a = m.M
	if ag != 0 {
		goto q
	}
	w = 0
r:
	c = w
	goto a
q:
	w = -1
	goto r
d:
	aM = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[136])))
	if E != aN {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aO == 0 {
		goto t
	}
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+4460)
	a = m.M
	g = -1
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = g
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K == 0 {
		R = g
		goto g
	}
	c = g
	goto a
e:
	ai = m.G59
	if h != ai {
		goto h
	}
	aj = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+25)))
	if ak&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= z {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[138])))
	i = m.Env.PyObject_VectorcallMethod(m, am, f+28, int32(-2147483647), int32(0))
	a = m.M
	if i != 0 {
		d = i
		goto c
	}
	an = m.G4
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_ExceptionMatches(m, ao)
	a = m.M
	if ap == 0 {
		d = i
		goto c
	}
	aq = m.G1
	ar = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[138])))
	at = m.Env.PyObject_HasAttr(m, l1, as)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ar)
	a = m.M
	if at != 0 {
		d = i
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = av
	aw = m.G1
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, aw+49488, f+16)
	a = m.M
	c = -1
	goto a
p:
	aA = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA != 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	aC = m.G1
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, aC+106865, f)
	a = m.M
	l = -1
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		c = l
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
u:
	aG = m.G60
	aH = m.G1
	if k == aG {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[136])))
	if k != aI {
		b = d
		goto d
	}
v:
	aJ = m.G1
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+68336)
	a = m.M
	n = -1
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		c = n
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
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
	c = R
	goto a
s:
	aU = *(*int32)(unsafe.Add(a, uint32(E)+112))
	L = m.T0[aU].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	if L == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aV)+40))
	if N == 0 {
		e = b
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O == 0 {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	e = b
	goto b
t:
	aS = m.G5
	F = Fn4183(m, b, aS, l2)
	a = m.M
	if F != 1 {
		g = F
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 1
x:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aT)+40))
	if H == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
w:
	aW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aX = Fn4200(m, aW, l2)
	a = m.M
	if aX != 0 {
		goto y
	}
	j = 0
z:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		c = j
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		c = j
		goto a
	}
	R = j
	goto g
y:
	j = -1
	goto z
}
func Fn4994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, f, T, h, U, V, W, X, Y, Z, o, p, aa, q, r, ab int32
	var ac, ad, s, t, ae, u, v, af, ag, w, x, y, ah, ai, aj, ak int32
	var z, al, am, i, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, d, aA, k, aB, aC, aD, aE, aF, l, A, B, aG, aH, aI, aJ int32
	var aK, aL, n, C, D, b, aM, E, aN, aO, aP, aQ, aR, aS, F, G int32
	var aT, H, I, g, J, K, aU, L, aV, N, O, aW, aX, j, P, Q int32
	var R, e, c int32
	_, _ = az, aF
	S = m.G0
	f = S - 32
	m.G0 = f
	T = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[139])))
	if h != U {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if V == 0 {
		goto k
	}
	W = m.G1
	X = m.G6
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+4460)
	a = m.M
	c = -1
a:
	m.G0 = f + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	c = 1
	goto a
j:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[140])))
	if h != ac {
		goto l
	}
	ad = m.G5
	s = Fn4740(m, l1, ad, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	if s == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	if u == 0 {
		e = l1
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
	e = l1
	goto b
k:
	Z = m.G5
	o = Fn4675(m, l1, Z, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	if q == 0 {
		e = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	e = l1
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if x == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto e
	}
	ah = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = ah
c:
	if d != 0 {
		goto p
	}
	Fn4995(m, l1)
	a = m.M
	c = -1
	goto a
m:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ag = Fn4692(m, af, l2)
	a = m.M
	if ag != 0 {
		goto q
	}
	w = 0
r:
	c = w
	goto a
q:
	w = -1
	goto r
d:
	aM = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[139])))
	if E != aN {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aO == 0 {
		goto t
	}
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+4460)
	a = m.M
	g = -1
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = g
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K == 0 {
		R = g
		goto g
	}
	c = g
	goto a
e:
	ai = m.G59
	if h != ai {
		goto h
	}
	aj = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+25)))
	if ak&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= z {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[141])))
	i = m.Env.PyObject_VectorcallMethod(m, am, f+28, int32(-2147483647), int32(0))
	a = m.M
	if i != 0 {
		d = i
		goto c
	}
	an = m.G4
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_ExceptionMatches(m, ao)
	a = m.M
	if ap == 0 {
		d = i
		goto c
	}
	aq = m.G1
	ar = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[141])))
	at = m.Env.PyObject_HasAttr(m, l1, as)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ar)
	a = m.M
	if at != 0 {
		d = i
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = av
	aw = m.G1
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, aw+49488, f+16)
	a = m.M
	c = -1
	goto a
p:
	aA = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA != 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	aC = m.G1
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, aC+106865, f)
	a = m.M
	l = -1
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		c = l
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
u:
	aG = m.G60
	aH = m.G1
	if k == aG {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[139])))
	if k != aI {
		b = d
		goto d
	}
v:
	aJ = m.G1
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+68336)
	a = m.M
	n = -1
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		c = n
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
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
	c = R
	goto a
s:
	aU = *(*int32)(unsafe.Add(a, uint32(E)+112))
	L = m.T0[aU].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	if L == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aV)+40))
	if N == 0 {
		e = b
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O == 0 {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	e = b
	goto b
t:
	aS = m.G5
	F = Fn4675(m, b, aS, l2)
	a = m.M
	if F != 1 {
		g = F
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 1
x:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aT)+40))
	if H == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
w:
	aW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aX = Fn4692(m, aW, l2)
	a = m.M
	if aX != 0 {
		goto y
	}
	j = 0
z:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		c = j
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		c = j
		goto a
	}
	R = j
	goto g
y:
	j = -1
	goto z
}
func Fn5009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[143])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 23219
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29060
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+106516, b)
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
	Fn4659(m, aa+23192, 1004, aa+1823)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 23219
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 29060
	ao = m.G16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+106516, b+32)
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
	l = Fn5010(m, e, f, g)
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
	ai = Fn4926(m, l3, D, b+64, b+80, l2, j, ah+23219)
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
	ad = Fn4926(m, l3, D, b+64, b+80, l2, j, ac+23219)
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
func Fn5025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ad, b, ae, q, r, x, af, ag, d, l, ah, ai, aj, n, y int32
	var s, z, ak, t, al, i, A, o, am, an, ao, B, C, D, ap, aq int32
	var ar, E, c, as, at, u, v, F, G, H, I, f, j, J, K, L int32
	var g, N, O, P, Q, au, R, S, T, U, V, W, X, h, Y, Z int32
	var e, p, aa, ab, ac, k int32
	var av int64
	_, _ = aj, ao
	w = 0
	ad = m.G0
	b = ad - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	ae = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	if l3 == w {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 53347
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107136
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, o+106516, b)
	a = m.M
a:
	ac = m.G1
	Fn4659(m, ac+53320, 1180, ac+1823)
	a = m.M
	k = 0
b:
	m.G0 = b + 64
	return k
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		k = e
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		k = e
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		k = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = e
	goto b
d:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		e = h
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		e = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = h
	goto c
k:
	X = m.G1
	Fn4659(m, X+53320, 1182, X+1823)
	a = m.M
	h = 0
	goto d
p:
	V = 0
	W = Fn4965(m, g, V, V)
	a = m.M
	if W != 0 {
		h = W
		goto d
	}
	goto k
e:
	U = m.G1
	Fn4659(m, U+53320, 1181, U+1823)
	a = m.M
	e = 0
	goto c
f:
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = m.G32
	if as == at {
		goto q
	}
	f = 0
	j = c
	J = b + 60
	K = -2147483647
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	L = 0
	g = Fn4655(m, j, J, K, L)
	a = m.M
	if f == L {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if g == 0 {
		goto e
	}
	au = m.Env.PyObject_Size(m, g)
	a = m.M
	switch au + 1 {
	case 0:
		goto k
	default:
	case 2:
		goto p
	}
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		h = R
		goto d
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	h = T
	goto d
s:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto t
	}
	ap = m.G20
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_GivenExceptionMatches(m, D, aq)
	a = m.M
	if ar == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	E = Fn4666(m, t)
	a = m.M
	if E == 0 {
		goto e
	}
	c = E
	goto f
u:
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
h:
	z = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[145])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[146])))
	al = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ak, t, al)
	a = m.M
	if i == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		c = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
	c = i
	goto f
i:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	s = n
	goto h
j:
	af = m.G1
	ag = Fn4926(m, l3, l1+l2<<2, b+56, b+52, l2, q, af+53347)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag < 0 {
		goto u
	}
	if l2 != 0 {
		s = d
		goto h
	}
	if d != 0 {
		s = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 53347
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107136
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+106516, b+32)
	a = m.M
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto j
q:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
x:
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
y:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto m
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	f = v
	j = u
	J = b + 56
	K = 2
	goto r
}
func Fn5050(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ap, e, aq, k, i, w, ar, as, at, x, au, av, y, z, l, aw int32
	var A, b, o, B, f, ax, ay, C, az, p, D, q, E, r, F, s int32
	var G, H, aA, aB, aC, I, J, K, L, N, O, P, n, Q, R, aD int32
	var S, t, aE, T, aF, aG, c, u, U, V, aH, aI, d, W, v, X int32
	var Y, Z, aJ, aK, aL, aM, aa, ab, ac, ad, aN, ae, aO, af, aP, ag int32
	var aQ, aR, ah, j, g, ai, aj, ak, al, aS, am, an, h, ao int32
	_ = at
	ap = m.G0
	e = ap - 16
	m.G0 = e
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aq != 0 {
		ao = 0
		goto n
	}
	if l2 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if i != 0 {
		goto o
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 98326
	ar = m.G43
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, w+10539, e)
	a = m.M
a:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aS != 0 {
		goto p
	}
	h = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	ao = h
n:
	m.G0 = e + 16
	return ao
o:
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	au = m.G11
	if x == au {
		goto q
	}
	av = m.G13
	if x != av {
		goto r
	}
q:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		z = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y + 1
	z = 0
s:
	b = i
	o = z
	B = 0
t:
	f = B
u:
	if o != 0 {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ay = m.G11
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ax != ay {
		goto w
	}
	if C <= f {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(az+f<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if D < 1073741824 {
		r = p
		F = D
		goto g
	}
	s = p
h:
	O = s
	P = f + 1
x:
	n = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	if n == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	aD = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[147])))
	t = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if T == 0 {
		goto y
	}
	aF = m.T0[T].(func(*base.Module, int32, int32) int32)(m, t, S)
	a = m.M
	c = aF
z:
	u = 0
	if c == u {
		j = b
		g = u
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
A:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aI, e+8, int32(-2147483647), V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto f
	}
	v = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		Y = v
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto f
	}
	Y = X
B:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if d == 0 {
		j = b
		g = u
		goto d
	}
	aJ = m.G26
	if d == aJ {
		goto i
	}
	aK = m.G14
	if d == aK {
		goto i
	}
	aL = m.G5
	if d != aL {
		goto C
	}
i:
	aM = m.G26
	ab = base.B2i32(d == aM)
D:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto j
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if ab == 0 {
		f = P
		goto u
	}
	aN = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ae {
		goto E
	}
	aO = m.G26
	*(*int32)(unsafe.Add(a, uint32(aO))) = ae + 1
E:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	aP = m.G26
	if 1073741823 < af {
		h = aP
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	aQ = m.G26
	if ag != 0 {
		h = aQ
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aR = m.G26
	h = aR
	goto b
d:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if g == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
l:
	j = ah
	g = 0
	goto d
r:
	l = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if l == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	A = *(*int32)(unsafe.Add(a, uint32(aw)+112))
	if A == 0 {
		ah = l
		goto l
	}
	b = l
	o = A
	B = -1
	goto t
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto m
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
m:
	K = m.G14
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		h = K
		goto b
	}
	N = m.G14
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	h = N
	goto b
v:
	G = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if G != 0 {
		O = G
		P = f
		goto x
	}
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto c
	}
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = Fn4694(m, H, aB)
	a = m.M
	if aC == 0 {
		ah = b
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
	s = r
	goto h
w:
	if C <= f {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		s = q
		goto h
	}
	r = q
	F = E
	goto g
y:
	aG = m.Env.PyObject_GetAttr(m, t, S)
	a = m.M
	c = aG
	goto z
C:
	aa = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aa {
		ab = aa
		goto D
	}
	j = b
	g = d
	goto d
p:
	am = 0
	Fn4949(m, am)
	a = m.M
	an = m.G1
	Fn4659(m, an+37159, 1536, an+1823)
	a = m.M
	h = am
	goto b
}
func Fn5173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, f, b, l, s, K, t, n, u, L, v, o, w, N, x, y int32
	var z, p, O, q, g, A, d, B, C, D, r, E, h, F, i, j int32
	var k, G, H, e, I, J int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(uint32(c)>>4) & 3
	b = m.Env.PyTuple_New(m, f)
	a = m.M
	if b == 0 {
		return 0
	}
	if f == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < s {
		t = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = s + 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = K
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	if f == 1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		v = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = L
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	if f == 2 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		x = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = N
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
b:
	y = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if y != 0 {
		goto h
	}
	e = 0
a:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
h:
	z = 0
	if l4 == z {
		d = z
		goto c
	}
	p = 0
	O = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	q = O<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, p, q)
	a = m.M
	if g == p {
		e = p
		goto a
	}
	A = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if A != 0 {
		goto i
	}
	j = g
	k = 0
j:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		e = k
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		e = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = k
	goto a
c:
	B = 3
	C = 1
	D = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[149])))
	if d != 0 {
		goto k
	}
	E = r
l:
	h = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[150])))
	if l4 != 0 {
		goto m
	}
	F = r
n:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&B, int32(uint32(c)>>2)&C, int32(uint32(c)>>(uint(B)%32))&C, f, int32(0), int32(uint32(c)>>6)&1023, E, h, h, y, h, h, l2, l3, l3, int32(uint32(c)>>16)&31, F, r)
	a = m.M
	if i == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
o:
	if d == 0 {
		e = i
		goto a
	}
	j = d
	k = i
	goto j
i:
	if q == 0 {
		d = g
		goto c
	}
	base.MemoryFill(m, A, int32(0), q)
	d = g
	goto c
k:
	E = d
	goto l
m:
	F = l4
	goto n
}
func Fn5684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	at = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[151])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 88222
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107136
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, p+106516, b)
	a = m.M
a:
	L = m.G1
	Fn5594(m, L+88190, 22, L+1976)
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
	Fn5594(m, V+88190, 22, V+1976)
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
	q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	c = m.Env.X_PyObject_GC_New(m, ar)
	a = m.M
	if c == 0 {
		j = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	as = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as + 3070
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
	o = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[152])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[153])))
	if C < 1 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if al != 12 {
		goto n
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[153]))) = E
	h = *(*int32)(unsafe.Add(a, uint32(D+953828+E<<2)+1572))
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
	ah = Fn5685(m, l3, l1+l2<<2, b+64, b+76, l2, w, ag+88222)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 88222
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107136
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+106516, b+32)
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
func Fn6392(m *base.Module, l0 int32) {
	a := m.M
	var ai, aj, ak, al, am, an, ao, b, v, w, c, x, y, d, z, A int32
	var e, B, C, f, D, E, g, F, G, h, H, I, i, J, K, j int32
	var L, N, k, O, P, l, Q, R, n, S, T, o, U, V, p, W int32
	var X, q, Y, Z, r, aa, ab, s, ac, ad, t, ae, af, ap, ag, u int32
	var aq, ah, ar int32
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+196))
	if aj == 0 {
		goto a
	}
	ak = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ak != 0 {
		goto a
	}
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if an != al+3406 {
		goto a
	}
	ao = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ao != 0 {
		goto t
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto h
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	ap = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[159])))
	if 7 < u {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if aq != 80 {
		goto u
	}
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[159]))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(ah+960100+u<<2)+uint32(_consts[160]))) = l0
	return
t:
	return
u:
	ar = *(*int32)(unsafe.Add(a, uint32(ag)+160))
	m.T0[ar].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto t
}
func Fn6701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, f, T, h, U, V, W, X, Y, Z, o, p, aa, q, r, ab int32
	var ac, ad, s, t, ae, u, v, af, ag, w, x, y, ah, ai, aj, ak int32
	var z, al, am, i, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, d, aA, k, aB, aC, aD, aE, aF, l, A, B, aG, aH, aI, aJ int32
	var aK, aL, n, C, D, b, aM, E, aN, aO, aP, aQ, aR, aS, F, G int32
	var aT, H, I, g, J, K, aU, L, aV, N, O, aW, aX, j, P, Q int32
	var R, e, c int32
	_, _ = az, aF
	S = m.G0
	f = S - 32
	m.G0 = f
	T = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[161])))
	if h != U {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if V == 0 {
		goto k
	}
	W = m.G1
	X = m.G6
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+4460)
	a = m.M
	c = -1
a:
	m.G0 = f + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	c = 1
	goto a
j:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[162])))
	if h != ac {
		goto l
	}
	ad = m.G5
	s = Fn6338(m, l1, ad, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	if s == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	if u == 0 {
		e = l1
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
	e = l1
	goto b
k:
	Z = m.G5
	o = Fn6273(m, l1, Z, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	if q == 0 {
		e = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	e = l1
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if x == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto e
	}
	ah = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = ah
c:
	if d != 0 {
		goto p
	}
	Fn6702(m, l1)
	a = m.M
	c = -1
	goto a
m:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ag = Fn6290(m, af, l2)
	a = m.M
	if ag != 0 {
		goto q
	}
	w = 0
r:
	c = w
	goto a
q:
	w = -1
	goto r
d:
	aM = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[161])))
	if E != aN {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aO == 0 {
		goto t
	}
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+4460)
	a = m.M
	g = -1
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = g
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K == 0 {
		R = g
		goto g
	}
	c = g
	goto a
e:
	ai = m.G59
	if h != ai {
		goto h
	}
	aj = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+25)))
	if ak&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= z {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[163])))
	i = m.Env.PyObject_VectorcallMethod(m, am, f+28, int32(-2147483647), int32(0))
	a = m.M
	if i != 0 {
		d = i
		goto c
	}
	an = m.G4
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_ExceptionMatches(m, ao)
	a = m.M
	if ap == 0 {
		d = i
		goto c
	}
	aq = m.G1
	ar = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[163])))
	at = m.Env.PyObject_HasAttr(m, l1, as)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ar)
	a = m.M
	if at != 0 {
		d = i
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = av
	aw = m.G1
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, aw+49488, f+16)
	a = m.M
	c = -1
	goto a
p:
	aA = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA != 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	aC = m.G1
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, aC+106865, f)
	a = m.M
	l = -1
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		c = l
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
u:
	aG = m.G60
	aH = m.G1
	if k == aG {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[161])))
	if k != aI {
		b = d
		goto d
	}
v:
	aJ = m.G1
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+68336)
	a = m.M
	n = -1
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		c = n
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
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
	c = R
	goto a
s:
	aU = *(*int32)(unsafe.Add(a, uint32(E)+112))
	L = m.T0[aU].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	if L == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aV)+40))
	if N == 0 {
		e = b
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O == 0 {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	e = b
	goto b
t:
	aS = m.G5
	F = Fn6273(m, b, aS, l2)
	a = m.M
	if F != 1 {
		g = F
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 1
x:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aT)+40))
	if H == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
w:
	aW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aX = Fn6290(m, aW, l2)
	a = m.M
	if aX != 0 {
		goto y
	}
	j = 0
z:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		c = j
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		c = j
		goto a
	}
	R = j
	goto g
y:
	j = -1
	goto z
}
func Fn6818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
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
	al = m.G27
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G27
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
	R = m.G27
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
	W = m.G25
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
	Y = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G39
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
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+106916, c)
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
	ax = m.G39
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G39
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G39
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G39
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
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+106916, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G25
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
	ar = m.G27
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
func Fn6994(m *base.Module) int32 {
	a := m.M
	var F, b, q, c, h, G, H, I, J, K, L, N, r, i, O, P int32
	var Q, R, S, T, U, s, j, V, W, X, Y, Z, aa, ab, t, d int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, u, l, am, an, ao, ap int32
	var aq, v, k, ar, as, at, au, av, aw, w, e, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, x, f, aG, aH, aI, aJ, aK, aL, aM, aN, aO, y int32
	var g, aP, aQ, aR, aS, aT, aU, aV, aW, aX, z, A, B, o, C, p int32
	var D, E, n int32
	F = m.G0
	b = F - 80
	m.G0 = b
	q = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		n = q
		goto b
	}
	h = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	I = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	K = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	r = Fn7009(m, b+44, b+48, K, L, N, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171]))) = r
	if r == 0 {
		goto a
	}
	i = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	s = Fn7009(m, b+40, b+48, S, T, U, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173]))) = s
	if s == 0 {
		goto a
	}
	j = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[168])))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[169])))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[170])))
	t = Fn7009(m, b+36, b+48, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	u = Fn7009(m, b+32, b+48, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184]))) = u
	if u == 0 {
		goto a
	}
	l = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[168])))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[186])))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[187])))
	v = Fn7009(m, b+28, b+48, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[188]))) = v
	if v == 0 {
		goto a
	}
	k = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[191])))
	w = Fn7009(m, b+24, b+48, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[192]))) = w
	if w == 0 {
		goto a
	}
	e = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	x = Fn7009(m, b+20, b+48, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195]))) = x
	if x == 0 {
		goto a
	}
	f = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	y = Fn7009(m, b+16, b+48, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198]))) = y
	if y == 0 {
		goto a
	}
	g = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	z = Fn7009(m, b+12, b+48, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200]))) = z
	if z == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		n = 0
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	o = 0
	if B == o {
		E = o
		goto c
	}
	n = o
b:
	m.G0 = b + 80
	return n
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = E
	goto b
a:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		n = q
		goto b
	}
	p = -1
	D = C + p
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		n = p
		goto b
	}
	E = p
	goto c
}
func Fn7672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aa, b, ab, s, t, y, ac, ad, d, n, ae, af, ag, o, z int32
	var g, ah, ai, aj, A, p, ak, al, am, B, C, D, an, ao, q, ap int32
	var aq, h, E, F, G, ar, u, as, i, H, I, at, au, av, J, c int32
	var aw, ax, v, w, K, L, N, O, e, j, P, Q, ay, az, R, S int32
	var T, U, V, f, W, k, r, X, Y, Z, l int32
	var aA int64
	_, _ = ag, am
	x = 0
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	ab = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == x {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 76323
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107136
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, p+106516, b)
	a = m.M
a:
	Z = m.G1
	Fn7625(m, Z+76311, 46, Z+2777)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		l = k
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		l = k
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	if Y != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = k
	goto c
b:
	W = m.G1
	Fn7625(m, W+76311, f, W+2777)
	a = m.M
	k = 0
	goto h
i:
	G = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[202])))
	u = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[203])))
	as = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ar, u, as)
	a = m.M
	if i == 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		c = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
	c = i
j:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = m.G32
	if aw == ax {
		goto q
	}
	e = 0
	j = c
	P = b + 68
	Q = -2147483646
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	R = Fn7624(m, j, P, Q)
	a = m.M
	if e == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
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
	if R != 0 {
		k = R
		goto h
	}
l:
	f = 49
	goto b
s:
	if A != 1 {
		goto i
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	q = 48
	ap = m.G34
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	h = Fn7624(m, aq, b+68, -2147483647)
	a = m.M
	if h == D {
		f = q
		goto b
	}
	Fn7666(m, h)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		f = q
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		f = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = q
	goto b
t:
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
	ah = m.G5
	if g == ah {
		goto i
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[206])))
	A = m.Env.PySequence_Contains(m, g, aj)
	a = m.M
	if 0 <= A {
		goto s
	}
	f = 47
	goto b
f:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	g = o
	goto e
g:
	ac = m.G1
	ad = Fn7665(m, l3, l1+l2<<2, b+64, b+60, l2, s, ac+76323)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad < 0 {
		goto t
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 76323
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107136
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, n+106516, b+32)
	a = m.M
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto g
p:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto w
	}
	at = m.G20
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, I, au)
	a = m.M
	if av == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	J = Fn7627(m, u)
	a = m.M
	if J == 0 {
		goto l
	}
	c = J
	goto j
q:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
x:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
y:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	e = w
	j = v
	P = b + 64
	Q = 3
	goto r
}
func Fn7785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ar, b, as, r, s, G, at, au, f, t, H, u, I, g, av int32
	var J, K, aw, ax, ay, L, N, v, O, w, n, i, P, Q, az, x int32
	var aA, j, R, S, aB, aC, aD, T, c, aE, aF, y, z, U, V, W int32
	var X, h, k, Y, Z, aa, e, ab, ac, ad, ae, aG, aH, af, aI, ag int32
	var aJ, aK, A, ah, ai, B, aj, ak, al, am, C, o, aL, D, p, E int32
	var an, d, q, ao, ap, aq, l int32
	var aM int64
	_ = ay
	F = 0
	ar = m.G0
	b = ar - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	as = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	if l3 == F {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r <= -1 {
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 80538
	av = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	if -1 < l2 {
		goto p
	}
	J = g + 8377
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	if -1 < l2 {
		goto r
	}
	K = g + 29060
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, g+106516, b)
	a = m.M
a:
	aq = m.G1
	Fn7703(m, aq+80515, 146, aq+2629)
	a = m.M
	l = 0
b:
	m.G0 = b + 32
	return l
j:
	Q = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[208])))
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[209])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, az, x, aA)
	a = m.M
	if j == 0 {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		c = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
	c = j
k:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = m.G32
	if aE == aF {
		goto u
	}
	h = 0
	k = c
	Y = b + 28
	Z = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	aa = 0
	e = Fn7697(m, k, Y, Z, aa)
	a = m.M
	if h == aa {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if e == 0 {
		goto f
	}
	aG = m.G5
	if e == aG {
		goto w
	}
	aH = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[210])))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if ag == 0 {
		goto x
	}
	aJ = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, e, af)
	a = m.M
	A = aJ
y:
	if A != 0 {
		C = A
		o = e
		goto z
	}
	ak = 155
	al = e
A:
	am = m.G1
	Fn7703(m, am+80515, ak, am+2629)
	a = m.M
	C = 0
	o = al
z:
	if o == 0 {
		d = C
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	D = aL
	p = C
	E = o
B:
	if 1073741823 < D {
		d = p
		goto c
	}
	an = D + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = an
	if an != 0 {
		d = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	d = p
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if q == 0 {
		l = d
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		l = d
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		l = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = d
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	P = i
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
	i = n
	goto d
C:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741824 <= O {
		i = v
		goto d
	}
	w = O
	n = v
	goto g
D:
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
h:
	switch l2 {
	case 0:
		goto E
	case 1:
		goto C
	default:
		goto o
	}
i:
	at = m.G1
	au = Fn7780(m, l3, l1+l2<<2, b+24, b+20, l2, r, at+80538)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if au < 0 {
		goto D
	}
	if f != 0 {
		P = f
		goto j
	}
	t = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if H < 1073741824 {
		w = H
		n = t
		goto g
	}
	i = t
	goto d
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	goto i
E:
	u = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if I < 1073741824 {
		w = I
		n = u
		goto g
	}
	i = u
	goto d
p:
	J = g + 7696
	goto q
r:
	K = g + 107136
	goto s
f:
	ak = 154
	al = 0
	goto A
t:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto G
	}
	aB = m.G20
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_GivenExceptionMatches(m, S, aC)
	a = m.M
	if aD == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	T = Fn7705(m, x)
	a = m.M
	if T == 0 {
		goto f
	}
	c = T
	goto k
u:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
H:
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = V + 1
I:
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
	h = z
	k = y
	Y = b + 24
	Z = 2
	goto v
w:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		d = ah
		goto c
	}
	B = m.G5
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aj
	D = aj
	p = B
	E = B
	goto B
x:
	aK = m.Env.PyObject_GetAttr(m, e, af)
	a = m.M
	A = aK
	goto y
}
func Fn7802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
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
	al = m.G27
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G27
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
	R = m.G27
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
	W = m.G25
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
	Y = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G39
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
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+106916, c)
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
	ax = m.G39
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G39
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G39
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G39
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
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+106916, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G25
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
	ar = m.G27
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
func Fn7803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ae, b, af, w, x, B, ag, ah, e, l, ai, aj, ak, n, C int32
	var o, y, D, al, c, am, E, an, F, ao, p, ap, aq, ar, G, H int32
	var as, q, h, at, I, au, J, av, aw, r, d, K, L, ax, z, ay int32
	var i, N, O, az, aA, aB, P, f, Q, R, S, T, U, V, aC, aD int32
	var j, W, X, s, t, u, Y, g, Z, aa, v, ab, ac, ad, k int32
	var aE int64
	_, _ = ak, ar
	A = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	af = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	if l3 == A {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 77324
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107136
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+106516, b)
	a = m.M
a:
	ad = m.G1
	Fn7703(m, ad+77301, 284, ad+2629)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
g:
	h = 0
	if q == h {
		s = h
		t = h
		u = h
		goto c
	}
	at = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[213])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if J == 0 {
		goto p
	}
	av = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	r = av
q:
	if r != 0 {
		goto r
	}
	K = 0
s:
	s = 0
	t = K
	u = q
c:
	Fn7687(m, u)
	a = m.M
	Fn7687(m, t)
	a = m.M
	Fn7687(m, s)
	a = m.M
	Y = m.G1
	Fn7703(m, Y+77301, 288, Y+2629)
	a = m.M
	g = h
h:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		k = g
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ab {
		k = g
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ac
	if ac != 0 {
		k = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = g
	goto b
t:
	as = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	q = as
	goto g
u:
	if e == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	y = *(*int32)(unsafe.Add(a, uint32(o)+4))
	D = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < D {
		c = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = D + 1
	al = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = al
v:
	am = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[212])))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if F == 0 {
		goto t
	}
	ao = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	q = ao
	goto g
e:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	o = n
	goto d
f:
	ag = m.G1
	ah = Fn7780(m, l3, l1+l2<<2, b+64, b+76, l2, w, ag+77324)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah < 0 {
		goto u
	}
	if l2 != 0 {
		o = e
		goto d
	}
	if e != 0 {
		o = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 77324
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107136
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+106516, b+32)
	a = m.M
	goto a
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto f
p:
	aw = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	r = aw
	goto q
y:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	L = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[208])))
	z = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[214])))
	ay = *(*int32)(unsafe.Add(a, uint32(z)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ax, z, ay)
	a = m.M
	if i == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		f = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
	f = i
j:
	Q = 0
	R = m.Env.PySequence_Contains(m, f, d)
	a = m.M
	if R < Q {
		s = d
		t = f
		u = Q
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aC = m.G14
	aD = m.G26
	if R == 1 {
		goto A
	}
	j = aC
B:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		g = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	g = j
	goto h
r:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d != 0 {
		goto y
	}
	K = r
	goto s
m:
	X = 0
	s = d
	t = X
	u = X
	goto c
z:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto C
	}
	az = m.G20
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, O, aA)
	a = m.M
	if aB == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	P = Fn7705(m, z)
	a = m.M
	if P == 0 {
		goto m
	}
	f = P
	goto j
A:
	j = aD
	goto B
}
func Fn8419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, ab, b, ac, q, r, w, ad, ae, d, k, af, ag, ah, l, x int32
	var e, y, z, ai, s, aj, h, A, n, ak, al, am, B, C, D, an int32
	var ao, ap, E, c, aq, ar, as, t, u, F, G, H, I, f, i, J int32
	var K, at, L, o, N, O, P, Q, R, S, T, U, au, av, aw, V int32
	var W, X, g, p, Y, Z, aa, j int32
	var ax int64
	_, _, _ = ah, am, aw
	v = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	ac = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 55541
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 107136
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+106516, b+16)
	a = m.M
a:
	aa = m.G1
	Fn8161(m, aa+55461, 346, aa+1010)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		j = g
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		j = g
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = g
	goto c
b:
	X = m.G1
	Fn8161(m, X+55461, 347, X+1010)
	a = m.M
	g = 0
	goto d
e:
	aq = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if aq == 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = m.G32
	if ar == as {
		goto p
	}
	f = 0
	i = c
	J = b + 84
	K = -2147483646
q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	at = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	L = 0
	o = Fn8154(m, i, J, K, L)
	a = m.M
	if f == L {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if o == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
	g = e
	goto d
r:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto s
	}
	an = m.G20
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, D, ao)
	a = m.M
	if ap == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	E = Fn8164(m, s)
	a = m.M
	if E == 0 {
		goto b
	}
	c = E
	goto e
t:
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
g:
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ai = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[216])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[217])))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ai, s, aj)
	a = m.M
	if h == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
	c = h
	goto e
h:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	e = l
	goto g
i:
	ad = m.G1
	ae = Fn8339(m, l3, l1+l2<<2, b+80, b+76, l2, q, ad+55541)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae < 0 {
		goto t
	}
	if l2 != 0 {
		e = d
		goto g
	}
	if d != 0 {
		e = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k + 55541
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k + 107136
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+106516, b+48)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
o:
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 50427
	au = m.G17
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, U+67619, b)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
w:
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
x:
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
	f = u
	i = t
	J = b + 80
	K = 3
	goto q
}
func Fn8535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 63431
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29060
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+106516, b)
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
	Fn8447(m, aa+63423, 109, aa+2696)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 63431
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 29060
	ao = m.G16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+106516, b+32)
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
	l = Fn8536(m, e, f, g)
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
	ai = Fn8523(m, l3, D, b+64, b+80, l2, j, ah+63431)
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
	ad = Fn8523(m, l3, D, b+64, b+80, l2, j, ac+63431)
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
func Fn8824(m *base.Module) int32 {
	a := m.M
	var F, b, n, G, o, H, p, I, J, K, L, N, O, e, P, q int32
	var Q, r, R, S, T, U, V, W, f, X, s, Y, t, Z, aa, ab int32
	var ac, ad, ae, g, af, u, ag, v, ah, ai, aj, ak, al, am, h, an int32
	var w, ao, x, y, ap, aq, ar, as, at, i, au, z, av, A, aw, ax int32
	var ay, az, aA, aB, j, aC, B, aD, C, aE, aF, aG, aH, aI, aJ, k int32
	var aK, D, aL, E, aM, aN, aO, aP, aQ, aR, c, l, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = H, N, Q, V, Y, ad, ag, al, ao, at, av, aA, aD, aI, aL, aQ
	F = m.G0
	b = F - 128
	m.G0 = b
	n = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[220])))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[221])))
	H = m.Env.PyObject_GetOptionalAttr(m, G, o, b+124)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if p != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222]))) = p
		P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
		q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
		Q = m.Env.PyObject_GetOptionalAttr(m, P, q, b+124)
		a = m.M
		r = *(*int32)(unsafe.Add(a, uint32(b)+124))
		if r != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224]))) = r
			X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[220])))
			s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
			Y = m.Env.PyObject_GetOptionalAttr(m, X, s, b+124)
			a = m.M
			t = *(*int32)(unsafe.Add(a, uint32(b)+124))
			if t != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[226]))) = t
				af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[220])))
				u = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[227])))
				ag = m.Env.PyObject_GetOptionalAttr(m, af, u, b+124)
				a = m.M
				v = *(*int32)(unsafe.Add(a, uint32(b)+124))
				if v != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228]))) = v
					an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
					w = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[229])))
					ao = m.Env.PyObject_GetOptionalAttr(m, an, w, b+124)
					a = m.M
					x = *(*int32)(unsafe.Add(a, uint32(b)+124))
					if x != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[230]))) = x
						au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[220])))
						z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[231])))
						av = m.Env.PyObject_GetOptionalAttr(m, au, z, b+124)
						a = m.M
						A = *(*int32)(unsafe.Add(a, uint32(b)+124))
						if A != 0 {
							j = m.G1
							*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[232]))) = A
							aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[220])))
							B = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[233])))
							aD = m.Env.PyObject_GetOptionalAttr(m, aC, B, b+124)
							a = m.M
							C = *(*int32)(unsafe.Add(a, uint32(b)+124))
							if C != 0 {
								k = m.G1
								*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[234]))) = C
								aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[220])))
								D = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[235])))
								aL = m.Env.PyObject_GetOptionalAttr(m, aK, D, b+124)
								a = m.M
								E = *(*int32)(unsafe.Add(a, uint32(b)+124))
								if E != 0 {
									c = m.G1
									l = m.G9
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[236]))) = l
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[237]))) = l
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238]))) = l
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[239]))) = E
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[240]))) = c + 986452
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241]))) = c + 986180
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242]))) = c + 985908
									d = 0
								} else {
									aM = m.Env.PyErr_Occurred(m)
									a = m.M
									if aM != 0 {
									} else {
										*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
										aN = m.G1
										aO = m.G17
										aP = *(*int32)(unsafe.Add(a, uint32(aO)))
										aQ = m.Env.PyErr_Format(m, aP, aN+77550, b+112)
										a = m.M
									}
									aR = m.G1
									*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[239]))) = 0
									d = -1
								}
							} else {
								aE = m.Env.PyErr_Occurred(m)
								a = m.M
								if aE != 0 {
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
									aF = m.G1
									aG = m.G17
									aH = *(*int32)(unsafe.Add(a, uint32(aG)))
									aI = m.Env.PyErr_Format(m, aH, aF+77550, b+96)
									a = m.M
								}
								aJ = m.G1
								*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[234]))) = 0
								d = -1
							}
						} else {
							aw = m.Env.PyErr_Occurred(m)
							a = m.M
							if aw != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
								ax = m.G1
								ay = m.G17
								az = *(*int32)(unsafe.Add(a, uint32(ay)))
								aA = m.Env.PyErr_Format(m, az, ax+77550, b+80)
								a = m.M
							}
							aB = m.G1
							*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[232]))) = 0
							d = -1
						}
					} else {
						y = -1
						ap = m.Env.PyErr_Occurred(m)
						a = m.M
						if ap != 0 {
							d = y
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
							aq = m.G1
							ar = m.G17
							as = *(*int32)(unsafe.Add(a, uint32(ar)))
							at = m.Env.PyErr_Format(m, as, aq+77550, b+64)
							a = m.M
							d = y
						}
					}
				} else {
					ah = m.Env.PyErr_Occurred(m)
					a = m.M
					if ah != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
						ai = m.G1
						aj = m.G17
						ak = *(*int32)(unsafe.Add(a, uint32(aj)))
						al = m.Env.PyErr_Format(m, ak, ai+77550, b+48)
						a = m.M
					}
					am = m.G1
					*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[228]))) = 0
					d = -1
				}
			} else {
				Z = m.Env.PyErr_Occurred(m)
				a = m.M
				if Z != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
					aa = m.G1
					ab = m.G17
					ac = *(*int32)(unsafe.Add(a, uint32(ab)))
					ad = m.Env.PyErr_Format(m, ac, aa+77550, b+32)
					a = m.M
				}
				ae = m.G1
				*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[226]))) = 0
				d = -1
			}
		} else {
			R = m.Env.PyErr_Occurred(m)
			a = m.M
			if R != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
				S = m.G1
				T = m.G17
				U = *(*int32)(unsafe.Add(a, uint32(T)))
				V = m.Env.PyErr_Format(m, U, S+77550, b+16)
				a = m.M
			}
			W = m.G1
			*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[224]))) = 0
			d = -1
		}
	} else {
		I = m.Env.PyErr_Occurred(m)
		a = m.M
		if I != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			J = m.G1
			K = m.G17
			L = *(*int32)(unsafe.Add(a, uint32(K)))
			N = m.Env.PyErr_Format(m, L, J+77550, b)
			a = m.M
		}
		O = m.G1
		*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[222]))) = 0
		d = -1
	}
	m.G0 = b + 128
	return d
}
func Fn8825(m *base.Module) int32 {
	a := m.M
	var T, b, f, U, V, W, k, l, X, n, o, Y, p, Z, q, aa int32
	var r, g, ab, s, ac, h, t, u, ad, v, w, ae, x, y, z, af int32
	var A, i, ag, ah, B, C, ai, D, aj, ak, E, F, al, G, H, am int32
	var I, d, an, ao, ap, aq, ar, as, J, K, at, L, c, au, av, aw int32
	var ax, ay, az, aA, N, e, aB, aC, aD, aE, j, O, aF, P, aG, Q int32
	var aH, R, S int32
	var aI int64
	T = m.G0
	b = T - 32
	m.G0 = b
	f = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	k = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[246]))) = k
	if k == 0 {
		goto a
	}
	l = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	n = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[247]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[248]))) = p
	if p == 0 {
		goto a
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	q = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[250]))) = r
	if r == 0 {
		goto a
	}
	g = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	aI = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	s = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[253]))) = s
	if s == 0 {
		goto a
	}
	ac = m.G1
	h = m.G5
	t = m.Env.PySlice_New(m, h, h, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[254]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[256]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[257])))
	x = m.G5
	y = m.Env.PySlice_New(m, ae, x, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[258]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[260]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[263]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[265]))) = D
	if D == 0 {
		goto a
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = m.G1
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[266]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[268]))) = G
	if G == 0 {
		goto a
	}
	H = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	I = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[270]))) = I
	if I == 0 {
		goto a
	}
	d = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	J = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[277]))) = J
	if J == 0 {
		goto a
	}
	K = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	L = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[279]))) = L
	if L == 0 {
		goto a
	}
	c = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA
	N = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[285]))) = N
	if N == 0 {
		goto a
	}
	e = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	j = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289]))) = j
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	O = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[291]))) = P
	if P == 0 {
		goto a
	}
	aG = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	Q = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	R = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[293]))) = R
	if R != 0 {
		S = 0
		goto b
	}
a:
	S = -1
b:
	m.G0 = b + 32
	return S
}
func Fn9403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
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
	al = m.G27
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G27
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
	R = m.G27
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
	W = m.G25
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
	Y = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G39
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
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+106916, c)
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
	ax = m.G39
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G39
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G39
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G39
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
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+106916, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G25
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
	ar = m.G27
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
func Fn9589(m *base.Module, l0 int32) {
	a := m.M
	var ai, aj, ak, al, am, an, ao, b, v, w, c, x, y, d, z, A int32
	var e, B, C, f, D, E, g, F, G, h, H, I, i, J, K, j int32
	var L, N, k, O, P, l, Q, R, n, S, T, o, U, V, p, W int32
	var X, q, Y, Z, r, aa, ab, s, ac, ad, t, ae, af, ap, ag, u int32
	var aq, ah, ar int32
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+196))
	if aj == 0 {
		goto a
	}
	ak = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ak != 0 {
		goto a
	}
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if an != al+5451 {
		goto a
	}
	ao = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ao != 0 {
		goto t
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto h
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	ap = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[294])))
	if 7 < u {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if aq != 80 {
		goto u
	}
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[294]))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(ah+989988+u<<2+728))) = l0
	return
t:
	return
u:
	ar = *(*int32)(unsafe.Add(a, uint32(ag)+160))
	m.T0[ar].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto t
}
func Fn10206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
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
	al = m.G27
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G27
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
	R = m.G27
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
	W = m.G25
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
	Y = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G39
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
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+106916, c)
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
	ax = m.G39
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G39
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G39
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G39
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
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+106916, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G25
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
	ar = m.G27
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
func Fn10408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, Y, b, Z, s, t, x, aa, ab, f, l, ac, ad, ae, n, y int32
	var g, d, o, af, ag, ah, z, A, ai, aj, ak, al, B, C, D, E int32
	var u, F, j, G, am, H, an, ao, v, ap, aq, I, ar, J, as, at int32
	var au, av, c, K, L, aw, ax, N, ay, az, aA, p, aB, O, P, Q int32
	var R, q, r, S, T, e, U, aC, h, i, V, W, X, k int32
	var aD int64
	_, _ = ae, ah
	w = 0
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	Z = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	if l3 == w {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 74320
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107136
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+106516, b)
	a = m.M
b:
	X = m.G1
	Fn10311(m, X+74307, 199, X+2132)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
d:
	if h == 0 {
		k = i
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		k = i
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		k = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = i
	goto c
a:
	U = m.G1
	Fn10311(m, U+74307, e, U+2132)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = aC
	i = 0
	goto d
q:
	ai = m.G26
	if d == ai {
		goto h
	}
	aj = m.G14
	if d == aj {
		goto h
	}
	ak = m.G5
	if d != ak {
		goto r
	}
h:
	al = m.G26
	C = base.B2i32(d == al)
s:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto i
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if C == 0 {
		goto t
	}
	u = 201
	F = 0
	j = Fn10409(m, g, 1, F)
	a = m.M
	if j == F {
		e = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	G = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	H = b + 68
	an = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[297])))
	ao = m.G27
	v = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if an != v {
		goto u
	}
	I = 24
v:
	ar = m.G27
	J = *(*int32)(unsafe.Add(a, uint32(ar+I)))
	if J == 0 {
		goto j
	}
	as = m.G27
	at = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, as, H, -2147483646, 0)
	a = m.M
	c = at
w:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if c == 0 {
		e = u
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+87)))
	if ax&1 == 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(N) {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = ay * (1 - N&3)
l:
	if p != -1 {
		goto m
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto m
	}
	q = c
	r = 201
z:
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		e = r
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = r
	goto a
A:
	if f == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
e:
	d = Fn10409(m, g, 1, 0)
	a = m.M
	if d != 0 {
		goto q
	}
	e = 200
	goto a
f:
	if l2 != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	g = n
	goto e
g:
	aa = m.G1
	ab = Fn10403(m, l3, l1+l2<<2, b+64, b+60, l2, s, aa+74320)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab < 0 {
		goto A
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 74320
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107136
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+106516, b+32)
	a = m.M
	goto b
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto g
r:
	B = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= B {
		C = B
		goto s
	}
	q = d
	r = 200
	goto z
t:
	R = Fn10409(m, g, 2, 0)
	a = m.M
	if R != 0 {
		h = g
		i = R
		goto d
	}
	e = 203
	goto a
j:
	au = m.G27
	av = m.Env.PyObject_VectorcallDict(m, au, H, int32(-2147483646), int32(0))
	a = m.M
	c = av
	goto w
u:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if ap&8 == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)+28))
	I = aq
	goto v
x:
	aA = Fn10410(m, c)
	a = m.M
	p = aA
	goto l
y:
	az = m.Env.PyLong_AsLong(m, c)
	a = m.M
	p = az
	goto l
m:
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
	Q = m.Env.PyUnicode_FromOrdinal(m, p)
	a = m.M
	if Q == 0 {
		e = u
		goto a
	}
	h = g
	i = Q
	goto d
}
func Fn10445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, Y, b, Z, t, u, y, aa, ab, e, p, ac, ad, ae, q, z int32
	var c, d, r, af, ag, ah, A, B, ai, C, aj, D, ak, al, f, s int32
	var am, an, ao, E, F, ap, G, aq, H, ar, as, g, at, au, av, I int32
	var J, aw, K, ax, L, ay, az, h, aA, aB, aC, N, O, v, i, j int32
	var P, Q, R, S, n, T, w, U, k, l, V, W, X, o int32
	var aD int64
	_, _ = ae, ah
	x = 0
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	Z = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	if l3 == x {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 95314
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107136
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, r+106516, b)
	a = m.M
a:
	X = m.G1
	Fn10311(m, X+95294, 368, X+2132)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
d:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		o = l
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		o = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = l
	goto c
b:
	T = m.G1
	Fn10311(m, T+95294, n, T+2132)
	a = m.M
	w = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == w {
		o = w
		goto c
	}
	k = U
	l = w
	goto d
o:
	ai = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[299])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if D == 0 {
		goto p
	}
	ak = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	f = ak
q:
	s = 370
	if f == 0 {
		v = s
		goto i
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[300])))
	ao = m.Env.PyDict_SetItem(m, d, an, f)
	a = m.M
	if ao < 0 {
		i = f
		j = s
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ap = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[301])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if H == 0 {
		goto r
	}
	ar = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	g = ar
s:
	if g != 0 {
		goto t
	}
	v = 371
i:
	i = 0
	j = v
e:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if i == 0 {
		n = j
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		n = j
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		n = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = j
	goto b
u:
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
f:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto o
	}
	n = 370
	goto b
g:
	if l2 != 1 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	c = q
	goto f
h:
	aa = m.G1
	ab = Fn10403(m, l3, l1+l2<<2, b+64, b+76, l2, t, aa+95314)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab < 0 {
		goto u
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 95314
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107136
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, p+106516, b+32)
	a = m.M
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto h
p:
	al = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	f = al
	goto q
r:
	as = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	g = as
	goto s
t:
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[302])))
	av = m.Env.PyDict_SetItem(m, d, au, g)
	a = m.M
	if av < 0 {
		i = g
		j = s
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aw = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[303])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if L == 0 {
		goto x
	}
	ay = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	h = ay
y:
	if h != 0 {
		goto z
	}
	v = 372
	goto i
x:
	az = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	h = az
	goto y
z:
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[304])))
	aC = m.Env.PyDict_SetItem(m, d, aB, h)
	a = m.M
	if aC < 0 {
		i = h
		j = s
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		k = c
		l = d
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		k = c
		l = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = c
	l = d
	goto d
}
func Fn11068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, Z, b, aa, h, w, p, x, q, ab, ac, r, ad, ae, af, i int32
	var ag, ah, ai, s, y, z, aj, t, ak, f, A, j, al, am, an, B int32
	var ao, ap, aq, C, d, ar, D, as, E, at, au, c, k, F, G, H int32
	var av, aw, l, I, u, J, K, L, N, O, P, Q, R, S, T, e int32
	var n, U, V, o, W, X, Y, g int32
	var ax int64
	_, _ = ai, an
	v = 0
	Z = m.G0
	b = Z - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	aa = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	if l3 == v {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto h
	}
	w = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 27467
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 107136
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, j+106516, b)
	a = m.M
a:
	Y = m.G1
	Fn10742(m, Y+27401, 1007, Y+3421)
	a = m.M
	g = 0
c:
	m.G0 = b + 64
	return g
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		g = e
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		g = e
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		g = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = e
	goto c
b:
	T = m.G1
	Fn10742(m, T+27401, 1009, T+3421)
	a = m.M
	e = 0
	goto d
e:
	ar = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[308])))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if E == 0 {
		goto o
	}
	at = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	c = at
p:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto q
	}
	if 1073741823 < k {
		goto j
	}
	F = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
r:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aw, b+56, int32(-2147483647), H)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto f
	}
	u = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		K = u
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto f
	}
	K = J
s:
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if l == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		e = P
		goto d
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	e = R
	goto d
t:
	B = m.Env.PyErr_Occurred(m)
	a = m.M
	if B == 0 {
		goto u
	}
	ao = m.G20
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_GivenExceptionMatches(m, B, ap)
	a = m.M
	if aq == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	C = Fn10749(m, t)
	a = m.M
	if C == 0 {
		goto b
	}
	d = C
	goto e
g:
	z = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[306])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[307])))
	ak = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aj, t, ak)
	a = m.M
	if f == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		d = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
	d = f
	goto e
h:
	if l2 != 1 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto g
l:
	r = 0
	ad = m.G1
	ae = Fn10931(m, l3, w, b+56, r, b+52, l2, h, ad+27467, r)
	a = m.M
	if ae < r {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 27467
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107136
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, i+106516, b+32)
	a = m.M
	goto a
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	q = 0
	ab = m.G1
	ac = Fn10931(m, l3, w, b+56, q, b+52, l2, h, ab+27467, q)
	a = m.M
	if q <= ac {
		goto g
	}
	goto i
o:
	au = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	c = au
	goto p
q:
	if 1073741823 < k {
		goto b
	}
	S = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn11074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[310])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 47759
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107136
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+106516, b)
	a = m.M
a:
	aa = m.G1
	Fn10742(m, aa+47740, 1067, aa+3421)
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
	Fn10742(m, X+47740, 1073, X+3421)
	a = m.M
	i = 0
	goto i
d:
	aq = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[312])))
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
	av = m.G32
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
	R = Fn10734(m, h, O, P, Q)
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
	an = m.G20
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, E, ao)
	a = m.M
	if ap == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	F = Fn10749(m, u)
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
	ai = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[306])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[311])))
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
	ae = Fn10931(m, l3, l1+l2<<2, b+56, s, b+52, l2, q, ad+47759, s)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 47759
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107136
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+106516, b+32)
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
func Fn11077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ab, b, ac, r, s, z, t, ad, ae, e, l, af, ag, ah, n int32
	var A, u, B, ai, v, aj, h, C, o, ak, al, am, D, E, F, an int32
	var ao, ap, G, c, aq, ar, w, x, H, I, J, K, g, i, L, N int32
	var O, d, P, Q, R, S, as, T, at, U, au, av, j, p, V, W int32
	var X, f, q, Y, Z, aa, k int32
	var aw int64
	_, _ = ah, am
	y = 0
	ab = m.G0
	b = ab - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ac = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 49736
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107136
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+106516, b)
	a = m.M
a:
	aa = m.G1
	Fn10742(m, aa+49717, 1094, aa+3421)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		k = f
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		k = f
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = f
	goto c
b:
	X = m.G1
	Fn10742(m, X+49717, 1101, X+3421)
	a = m.M
	f = 0
	goto d
e:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = m.G32
	if aq == ar {
		goto n
	}
	g = 0
	i = c
	L = b + 60
	N = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	O = 0
	d = Fn10734(m, i, L, N, O)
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
	if d == 0 {
		goto b
	}
	as = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[314])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if U == 0 {
		goto p
	}
	au = m.T0[U].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	j = au
q:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto r
	}
	if 1073741823 < p {
		f = j
		goto d
	}
	V = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = j
	goto d
s:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto t
	}
	an = m.G20
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, F, ao)
	a = m.M
	if ap == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	G = Fn10749(m, v)
	a = m.M
	if G == 0 {
		goto b
	}
	c = G
	goto e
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
	ai = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[306])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[313])))
	aj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ai, v, aj)
	a = m.M
	if h == 0 {
		goto s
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
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	u = n
	goto g
i:
	t = 0
	ad = m.G1
	ae = Fn10931(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ad+49736, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae < t {
		goto u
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 49736
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107136
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+106516, b+32)
	a = m.M
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
n:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
x:
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
y:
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
	g = x
	i = w
	L = b + 56
	N = 2
	goto o
p:
	av = m.Env.PyObject_GetAttr(m, d, T)
	a = m.M
	j = av
	goto q
r:
	if 1073741823 < p {
		goto b
	}
	W = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn11083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, Y, b, Z, p, q, w, r, aa, ab, f, j, ac, ad, ae, k int32
	var x, e, y, z, af, ag, c, A, B, ah, ai, aj, ak, l, al, am int32
	var an, C, D, E, F, g, G, ao, s, H, ap, aq, I, n, J, K int32
	var t, d, L, ar, as, N, O, u, P, Q, R, S, T, U, h, o int32
	var V, W, X, i int32
	var at int64
	_, _ = ae, an
	v = 0
	Y = m.G0
	b = Y - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	Z = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 77428
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 107136
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+106516, b)
	a = m.M
a:
	X = m.G1
	Fn10742(m, X+77409, 1164, X+3421)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		i = h
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		i = h
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = h
	goto c
b:
	U = m.G1
	Fn10742(m, U+77409, 1165, U+3421)
	a = m.M
	h = 0
	goto i
p:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
j:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 0 {
		goto q
	}
	if 1073741823 < g {
		goto k
	}
	G = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	ao = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[318])))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		d = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[318])))
	n = aq
r:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		d = n
		goto d
	}
	K = J + 1
	t = n
s:
	*(*int32)(unsafe.Add(a, uint32(t))) = K
	d = t
d:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	N = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483647), L)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto e
	}
	u = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		Q = u
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto e
	}
	Q = P
t:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if N == 0 {
		goto b
	}
	h = N
	goto i
u:
	E = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if E < 0 {
		goto p
	}
	F = E
	goto j
v:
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
f:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
w:
	z = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, ag, b+56, int32(-2147483646), int32(0))
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto l
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if c == 0 {
		goto b
	}
	ah = m.G26
	if c == ah {
		goto m
	}
	ai = m.G14
	if c == ai {
		goto m
	}
	aj = m.G5
	if c != aj {
		goto u
	}
m:
	ak = m.G26
	F = base.B2i32(c == ak)
	goto j
g:
	if l2 != 1 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	e = k
	goto f
h:
	r = 0
	aa = m.G1
	ab = Fn10931(m, l3, l1+l2<<2, b+56, r, b+52, l2, p, aa+77428, r)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab < r {
		goto v
	}
	if l2 != 0 {
		e = f
		goto f
	}
	if f != 0 {
		e = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 77428
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 107136
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, j+106516, b+32)
	a = m.M
	goto a
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < w {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = w + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto h
q:
	if 1073741823 < g {
		d = c
		goto d
	}
	I = g + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if g == 1073741823 {
		d = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		K = I
		t = c
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = c
	goto r
}
func Fn11647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[321])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 13387
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 29060
	ak = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	J = d + 7696
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	if l2 < 2 {
		goto s
	}
	K = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, d+106516, b)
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
	Fn11599(m, aa+13313, 24, aa+3087)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 13387
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 29060
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, i+106516, b+32)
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
	ad = Fn11639(m, l3, l1+l2<<2, b+64, b+80, l2, p, ac+13387)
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
	J = d + 8377
	goto r
s:
	K = 2
	goto t
}
func Fn11649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[321])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 53060
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 29060
	ak = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	J = d + 7696
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	if l2 < 2 {
		goto s
	}
	K = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, d+106516, b)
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
	Fn11599(m, aa+53019, 33, aa+3087)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 53060
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 29060
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, i+106516, b+32)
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
	ad = Fn11639(m, l3, l1+l2<<2, b+64, b+80, l2, p, ac+53060)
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
	J = d + 8377
	goto r
s:
	K = 2
	goto t
}
func Fn12121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ag, b, ah, u, v, B, ai, aj, g, o, ak, al, am, p, C int32
	var e, an, D, ao, E, ap, q, aq, ar, as, F, G, at, c, l, au int32
	var av, H, I, J, K, aw, w, r, L, h, ax, N, ay, O, az, aA int32
	var d, P, aB, aC, Q, R, S, aD, x, s, T, n, f, U, V, W int32
	var X, y, Y, i, j, k, Z, aa, ab, t, ac, ad, ae, af, z int32
	var aE int64
	_, _ = am, as
	A = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ah = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	if l3 == A {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 95076
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107136
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, q+106516, b)
	a = m.M
a:
	af = m.G1
	Fn11799(m, af+94903, 728, af+1278)
	a = m.M
	z = 0
h:
	m.G0 = b + 80
	return z
i:
	l = 0
	if c == l {
		i = l
		j = l
		k = l
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = m.G27
	if au != av {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H <= 1073741823 {
		goto q
	}
	h = c
c:
	ax = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[324])))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if O == 0 {
		goto r
	}
	az = m.T0[O].(func(*base.Module, int32, int32) int32)(m, e, N)
	a = m.M
	d = az
s:
	if d != 0 {
		goto t
	}
	P = 0
	i = P
	j = h
	k = P
b:
	Fn11758(m, i)
	a = m.M
	Fn11758(m, j)
	a = m.M
	Fn11758(m, k)
	a = m.M
	Z = m.G1
	Fn11799(m, Z+94903, 729, Z+1278)
	a = m.M
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == aa {
		z = l
		goto h
	}
	t = ab
	ac = aa
u:
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	z = ac
	goto h
v:
	at = m.Env.PyObject_GetAttr(m, e, D)
	a = m.M
	c = at
	goto i
w:
	if g == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	an = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[323])))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if E == 0 {
		goto v
	}
	ap = m.T0[E].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	c = ap
	goto i
f:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
g:
	ai = m.G1
	aj = Fn11985(m, l3, l1+l2<<2, b+64, b+76, l2, u, ai+95076)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj < 0 {
		goto w
	}
	if l2 != 0 {
		e = g
		goto d
	}
	if g != 0 {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 95076
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107136
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+106516, b+32)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto g
k:
	if 1073741823 < w {
		h = r
		goto c
	}
	L = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		h = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = r
	goto c
p:
	J = m.Env.PyNumber_Long(m, c)
	a = m.M
	if J != 0 {
		goto z
	}
	K = 0
	i = c
	j = K
	k = K
	goto b
q:
	I = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	w = I
	r = c
	goto k
z:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	w = aw
	r = J
	goto k
r:
	aA = m.Env.PyObject_GetAttr(m, e, N)
	a = m.M
	d = aA
	goto s
t:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = m.G27
	if aB != aC {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q <= 1073741823 {
		goto B
	}
	n = d
e:
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f != 0 {
		goto C
	}
	i = 0
	j = h
	k = n
	goto b
l:
	if 1073741823 < x {
		n = s
		goto e
	}
	T = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		n = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = s
	goto e
A:
	S = m.Env.PyNumber_Long(m, d)
	a = m.M
	if S != 0 {
		goto D
	}
	i = d
	j = h
	k = 0
	goto b
B:
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	x = R
	s = d
	goto l
D:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	x = aD
	s = S
	goto l
C:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	U = m.Env.PyObject_Hash(m, f)
	a = m.M
	if U == -1 {
		V = 0
		i = f
		j = V
		k = V
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	y = 0
	Y = m.Env.PyLong_FromSsize_t(m, U)
	a = m.M
	if Y != 0 {
		t = e
		ac = Y
		goto u
	}
	i = y
	j = y
	k = y
	goto b
}
func Fn12220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ac, b, ad, q, r, z, ae, af, f, l, ag, ah, ai, n, A int32
	var c, aj, B, ak, C, al, o, am, an, ao, D, E, ap, d, aq, ar int32
	var F, as, G, at, au, s, av, H, aw, I, ax, ay, e, t, u, az int32
	var J, aA, K, aB, aC, g, L, N, O, P, Q, R, aD, aE, j, S int32
	var T, U, V, v, w, x, W, i, X, Y, h, p, Z, aa, ab, k int32
	var aF int64
	_, _ = ai, ao
	y = 0
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ad = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 8479
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107136
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, o+106516, b)
	a = m.M
a:
	ab = m.G1
	Fn11799(m, ab+8386, 2037, ab+1278)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
h:
	if d == 0 {
		goto n
	}
	aq = m.G5
	if d == aq {
		goto o
	}
	ar = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[328])))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if G == 0 {
		goto p
	}
	at = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	s = at
q:
	if s != 0 {
		i = s
		goto c
	}
	U = 0
	V = 2048
r:
	v = 0
	w = U
	x = V
i:
	Fn11758(m, v)
	a = m.M
	Fn11758(m, w)
	a = m.M
	W = m.G1
	Fn11799(m, W+8386, x, W+1278)
	a = m.M
	i = 0
c:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		h = i
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		h = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = i
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		k = h
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		k = h
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		k = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = h
	goto b
s:
	ap = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	d = ap
	goto h
t:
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
e:
	aj = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[325])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if C == 0 {
		goto s
	}
	al = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	d = al
	goto h
f:
	if l2 != 1 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	c = n
	goto e
g:
	ae = m.G1
	af = Fn11985(m, l3, l1+l2<<2, b+64, b+76, l2, q, ae+8479)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af < 0 {
		goto t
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 8479
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107136
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+106516, b+32)
	a = m.M
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto g
n:
	T = m.G1
	Fn11799(m, T+8386, 2046, T+1278)
	a = m.M
	h = 0
	goto d
o:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[326])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if I == 0 {
		goto w
	}
	ax = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	e = ax
x:
	t = 2049
	u = 0
	if e == u {
		U = u
		V = t
		goto r
	}
	az = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[327])))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if K == 0 {
		goto y
	}
	aB = m.T0[K].(func(*base.Module, int32, int32) int32)(m, e, J)
	a = m.M
	g = aB
z:
	if g == 0 {
		v = e
		w = u
		x = t
		goto i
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
	P = m.Env.PySequence_Contains(m, g, c)
	a = m.M
	if O <= P {
		goto A
	}
	v = O
	w = g
	x = t
	goto i
p:
	au = m.Env.PyObject_GetAttr(m, d, F)
	a = m.M
	s = au
	goto q
w:
	ay = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	e = ay
	goto x
y:
	aC = m.Env.PyObject_GetAttr(m, e, J)
	a = m.M
	g = aC
	goto z
A:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aD = m.G14
	aE = m.G26
	if P == 1 {
		goto B
	}
	j = aD
C:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		i = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	i = j
	goto c
B:
	j = aE
	goto C
}
func Fn12223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ac, b, ad, q, r, z, ae, af, f, l, ag, ah, ai, n, A int32
	var c, aj, B, ak, C, al, o, am, an, ao, D, E, ap, d, aq, ar int32
	var F, as, G, at, au, s, av, H, aw, I, ax, ay, e, t, u, az int32
	var J, aA, K, aB, aC, g, L, N, O, P, Q, R, aD, aE, j, S int32
	var T, U, V, v, w, x, W, i, X, Y, h, p, Z, aa, ab, k int32
	var aF int64
	_, _ = ai, ao
	y = 0
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ad = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 54233
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107136
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, o+106516, b)
	a = m.M
a:
	ab = m.G1
	Fn11799(m, ab+54138, 2065, ab+1278)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
h:
	if d == 0 {
		goto n
	}
	aq = m.G5
	if d == aq {
		goto o
	}
	ar = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[330])))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if G == 0 {
		goto p
	}
	at = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	s = at
q:
	if s != 0 {
		i = s
		goto c
	}
	U = 0
	V = 2075
r:
	v = 0
	w = U
	x = V
i:
	Fn11758(m, v)
	a = m.M
	Fn11758(m, w)
	a = m.M
	W = m.G1
	Fn11799(m, W+54138, x, W+1278)
	a = m.M
	i = 0
c:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		h = i
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		h = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = i
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		k = h
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		k = h
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		k = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = h
	goto b
s:
	ap = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	d = ap
	goto h
t:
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
e:
	aj = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[325])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if C == 0 {
		goto s
	}
	al = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	d = al
	goto h
f:
	if l2 != 1 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	c = n
	goto e
g:
	ae = m.G1
	af = Fn11985(m, l3, l1+l2<<2, b+64, b+76, l2, q, ae+54233)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af < 0 {
		goto t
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 54233
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107136
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+106516, b+32)
	a = m.M
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto g
n:
	T = m.G1
	Fn11799(m, T+54138, 2073, T+1278)
	a = m.M
	h = 0
	goto d
o:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[326])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if I == 0 {
		goto w
	}
	ax = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	e = ax
x:
	t = 2076
	u = 0
	if e == u {
		U = u
		V = t
		goto r
	}
	az = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[329])))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if K == 0 {
		goto y
	}
	aB = m.T0[K].(func(*base.Module, int32, int32) int32)(m, e, J)
	a = m.M
	g = aB
z:
	if g == 0 {
		v = e
		w = u
		x = t
		goto i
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
	P = m.Env.PySequence_Contains(m, g, c)
	a = m.M
	if O <= P {
		goto A
	}
	v = O
	w = g
	x = t
	goto i
p:
	au = m.Env.PyObject_GetAttr(m, d, F)
	a = m.M
	s = au
	goto q
w:
	ay = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	e = ay
	goto x
y:
	aC = m.Env.PyObject_GetAttr(m, e, J)
	a = m.M
	g = aC
	goto z
A:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aD = m.G14
	aE = m.G26
	if P == 1 {
		goto B
	}
	j = aD
C:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		i = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	i = j
	goto c
B:
	j = aE
	goto C
}
func Fn12230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, V, b, W, p, q, v, X, Y, f, k, Z, aa, ab, l, w int32
	var e, ac, x, ad, y, ae, n, af, ag, ah, z, A, ai, d, aj, ak int32
	var B, al, C, am, an, r, ao, D, ap, E, aq, ar, c, F, as, G int32
	var at, H, au, av, aw, ax, ay, az, I, aA, aB, aC, J, K, g, L int32
	var N, O, s, t, P, h, Q, R, i, o, S, T, U, j int32
	var aD int64
	var aE float64
	_, _ = ab, ah
	u = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	W = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	if l3 == u {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 55804
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107136
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, n+106516, b)
	a = m.M
a:
	U = m.G1
	Fn11799(m, U+55677, 2151, U+1278)
	a = m.M
	j = 0
b:
	m.G0 = b + 80
	return j
i:
	if d == 0 {
		goto m
	}
	aj = m.G5
	if d == aj {
		goto n
	}
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[333])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if C == 0 {
		goto o
	}
	am = m.T0[C].(func(*base.Module, int32, int32) int32)(m, d, B)
	a = m.M
	r = am
p:
	if r != 0 {
		h = r
		goto c
	}
	s = 0
	t = 2162
j:
	Fn11758(m, s)
	a = m.M
	P = m.G1
	Fn11799(m, P+55677, t, P+1278)
	a = m.M
	h = 0
c:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		i = h
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		i = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = h
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		j = i
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		j = i
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		j = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = i
	goto b
q:
	ai = m.Env.PyObject_GetAttr(m, e, x)
	a = m.M
	d = ai
	goto i
r:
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
f:
	ac = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[325])))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if y == 0 {
		goto q
	}
	ae = m.T0[y].(func(*base.Module, int32, int32) int32)(m, e, x)
	a = m.M
	d = ae
	goto i
g:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	e = l
	goto f
h:
	X = m.G1
	Y = Fn11985(m, l3, l1+l2<<2, b+64, b+76, l2, p, X+55804)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < 0 {
		goto r
	}
	if l2 != 0 {
		e = f
		goto f
	}
	if f != 0 {
		e = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 55804
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107136
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+106516, b+32)
	a = m.M
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto h
m:
	O = m.G1
	Fn11799(m, O+55677, 2160, O+1278)
	a = m.M
	i = 0
	goto e
n:
	ao = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[331])))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if E == 0 {
		goto u
	}
	aq = m.T0[E].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	c = aq
v:
	F = 2163
	if c != 0 {
		goto w
	}
	s = 0
	t = F
	goto j
o:
	an = m.Env.PyObject_GetAttr(m, d, B)
	a = m.M
	r = an
	goto p
u:
	ar = m.Env.PyObject_GetAttr(m, e, D)
	a = m.M
	c = ar
	goto v
w:
	as = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[332])))
	at = m.G26
	if c == G {
		g = at
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G27
	if H != au {
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = m.G14
	if av&-6 != 8 {
		g = aw
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = m.G14
	az = m.G26
	if ax == 1 {
		goto y
	}
	I = ay
z:
	g = I
d:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		h = g
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		h = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = g
	goto c
x:
	aA = m.G25
	if H != aA {
		goto A
	}
	aE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aB = m.G14
	aC = m.G26
	if base.F64_eq(aE, float64(1)) != 0 {
		goto B
	}
	J = aB
C:
	g = J
	goto d
y:
	I = az
	goto z
A:
	K = m.Env.PyObject_RichCompare(m, c, G, int32(2))
	a = m.M
	if K == 0 {
		s = c
		t = F
		goto j
	}
	g = K
	goto d
B:
	J = aC
	goto C
}
