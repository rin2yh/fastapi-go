//go:build !arm64 && !amd64

package p136

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p135"
	"unsafe"
)

func Fn300(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G15
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn261(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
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
	ak = m.Env.PyErr_Format(m, aj, ah+106444, c)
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
	aJ = m.Env.PyErr_Format(m, aI, aG+106444, c+16)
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
	ax = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 72382
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106664
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, o+106044, b)
	a = m.M
a:
	ab = m.G1
	Fn277(m, ab+72366, 395, ab+2009)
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
	Fn277(m, Y+72366, 401, Y+2009)
	a = m.M
	j = 0
	goto i
d:
	ar = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[3])))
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
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2])))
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
	af = Fn411(m, l3, l1+l2<<2, b+56, s, b+52, l2, q, ae+72382, s)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 72382
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106664
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+106044, b+32)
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
	ax = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 47039
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106664
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, o+106044, b)
	a = m.M
a:
	ab = m.G1
	Fn277(m, ab+47026, 1102, ab+2009)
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
	Fn277(m, Y+47026, 1104, Y+2009)
	a = m.M
	j = 0
	goto i
d:
	ar = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[5])))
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
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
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
	af = Fn411(m, l3, l1+l2<<2, b+56, s, b+52, l2, q, ae+47039, s)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 47039
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106664
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+106044, b+32)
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
	ak = m.Env.PyErr_Format(m, aj, ah+106444, c)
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
	aJ = m.Env.PyErr_Format(m, aI, aG+106444, c+16)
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
	ak = m.Env.PyErr_Format(m, aj, ah+106444, c)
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
	aJ = m.Env.PyErr_Format(m, aI, aG+106444, c+16)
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
	ak = m.Env.PyErr_Format(m, aj, ah+106444, c)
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
	aJ = m.Env.PyErr_Format(m, aI, aG+106444, c+16)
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
	ak = m.Env.PyErr_Format(m, aj, ah+106444, c)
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
	aJ = m.Env.PyErr_Format(m, aI, aG+106444, c+16)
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
func Fn2736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 51185
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29040
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+106044, b)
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
	Fn2591(m, Z+51163, 224, Z+2886)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 51185
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29040
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+106044, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[8])))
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
	Fn2591(m, N+51163, 225, N+2886)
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
	ai = Fn2694(m, l3, z, b+56, u, b+72, l2, j, ah+51185, u)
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
	ad = Fn2694(m, l3, z, b+56, r, b+72, l2, j, ac+51185, r)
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
func Fn2753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, y, Y, j, z, p, A, q, B, r, Z, aa, s, C, t int32
	var D, k, ab, ac, ad, u, ae, af, E, v, w, F, ag, G, H, x int32
	var d, e, ah, ai, aj, ak, I, f, c, J, al, am, g, K, L, N int32
	var O, P, Q, R, h, l, an, ao, ap, n, S, T, o, U, V, W int32
	var i int32
	var aq int64
	_, _ = ad, ap
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	aq = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 91927
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29040
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, k+106044, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	W = m.G1
	Fn2591(m, W+91852, 422, W+2886)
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
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 91927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29040
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+106044, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, am, b+56, int32(-2147483646), int32(0))
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if g != 0 {
		goto r
	}
	N = m.G1
	Fn2591(m, N+91852, 431, N+2886)
	a = m.M
r:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 0 {
		i = g
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		i = g
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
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
	w = b + 72 + l2<<2
	F = E
t:
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	if ag == 0 {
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
	d = x
	e = b + 72 + x<<2
u:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if ah == 0 {
		h = d
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ai != 0 {
		goto v
	}
	h = d + 1
	goto a
l:
	u = 0
	ae = m.G1
	af = Fn2694(m, l3, z, b+56, u, b+72, l2, j, ae+91927, u)
	a = m.M
	if af < u {
		goto c
	}
	goto k
g:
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	Z = m.G1
	aa = Fn2694(m, l3, z, b+56, r, b+72, l2, j, Z+91927, r)
	a = m.M
	if aa < r {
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
v:
	aj = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aj == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ak == 0 {
		goto p
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn2778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 66148
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29040
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+106044, b)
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
	Fn2591(m, Z+66126, 659, Z+2886)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 66148
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29040
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+106044, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[14])))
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
	Fn2591(m, N+66126, 666, N+2886)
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
	ai = Fn2694(m, l3, z, b+56, u, b+72, l2, j, ah+66148, u)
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
	ad = Fn2694(m, l3, z, b+56, r, b+72, l2, j, ac+66148, r)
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
func Fn2794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, V, b, W, p, q, u, r, X, Y, g, k, Z, aa, ab, l int32
	var v, d, w, x, ac, ad, e, y, z, ae, A, B, C, n, af, ag int32
	var ah, D, E, ai, F, aj, G, ak, al, c, am, j, an, ao, ap, s int32
	var aq, ar, as, at, au, av, aw, ax, H, I, J, K, L, N, h, O int32
	var P, f, Q, R, i, S, T, U, o int32
	var ay int64
	_, _ = ab, ah
	t = 0
	V = m.G0
	b = V - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	W = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	if l3 == t {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 10742
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 106664
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, n+106044, b)
	a = m.M
a:
	U = m.G1
	Fn2591(m, U+10719, 1017, U+2886)
	a = m.M
	o = 0
h:
	m.G0 = b + 64
	return o
d:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		o = i
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		o = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = i
	goto h
b:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		i = f
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		i = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = f
	goto d
c:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		f = h
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		f = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = h
	goto b
e:
	N = m.G1
	Fn2591(m, N+10719, 1019, N+2886)
	a = m.M
	f = 0
	goto b
f:
	J = m.Env.PyObject_RichCompare(m, c, j, int32(2))
	a = m.M
	if J != 0 {
		h = J
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
n:
	I = m.G1
	Fn2591(m, I+10719, 1018, I+2886)
	a = m.M
	i = 0
	goto d
o:
	ai = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[17])))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if G == 0 {
		goto p
	}
	ak = m.T0[G].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	c = ak
q:
	if c == 0 {
		goto e
	}
	am = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[18])))
	an = m.G5
	if j != an {
		goto r
	}
	ao = m.G5
	ap = m.G26
	if c != ao {
		goto f
	}
	h = ap
	goto c
s:
	if g == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
t:
	x = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	e = m.Env.PyObject_VectorcallMethod(m, ad, b+56, int32(-2147483646), int32(0))
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto k
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if e == 0 {
		goto n
	}
	ae = m.G5
	if e != ae {
		goto o
	}
	A = m.G14
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B {
		f = A
		goto b
	}
	C = m.G14
	*(*int32)(unsafe.Add(a, uint32(C))) = B + 1
	f = C
	goto b
i:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < v {
		d = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
	d = l
	goto g
j:
	r = 0
	X = m.G1
	Y = Fn2694(m, l3, l1+l2<<2, b+56, r, b+52, l2, p, X+10742, r)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y < r {
		goto s
	}
	if l2 != 0 {
		d = g
		goto g
	}
	if g != 0 {
		d = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 10742
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106664
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+106044, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = u + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto j
p:
	al = m.Env.PyObject_GetAttr(m, e, F)
	a = m.M
	c = al
	goto q
r:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = m.G25
	if s == aq {
		goto f
	}
	ar = m.G27
	if s != ar {
		goto v
	}
	as = m.G26
	if c == j {
		h = as
		goto c
	}
	goto f
v:
	at = m.G33
	if s != at {
		goto f
	}
	au = m.G26
	if c == j {
		h = au
		goto c
	}
	av = m.G14
	aw = m.G26
	ax = m.Env.PyUnicode_Equal(m, c, j)
	a = m.M
	if ax != 0 {
		goto w
	}
	H = av
x:
	h = H
	goto c
w:
	H = aw
	goto x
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
	ac = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	au = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[20])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 59485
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
	S = e + 29040
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, e+106044, b)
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
	Fn2591(m, V+59462, 1177, V+2886)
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
	Fn2591(m, W+59462, 1178, W+2886)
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
	an = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23])))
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
	ae = Fn2694(m, l3, l1+l2<<2, b+64, q, b+56, l2, n, ad+59485, q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 59485
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 106664
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, g+106044, b+32)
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
	S = e + 106664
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
	ac = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	au = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[20])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 76172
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
	S = e + 29040
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, e+106044, b)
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
	Fn2591(m, V+76149, 1180, V+2886)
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
	Fn2591(m, W+76149, 1181, W+2886)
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
	an = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23])))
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
	ae = Fn2694(m, l3, l1+l2<<2, b+64, q, b+56, l2, n, ad+76172, q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 76172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 106664
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, g+106044, b+32)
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
	S = e + 106664
	goto u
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
	H = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	K = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	L = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	r = Fn2926(m, b+44, b+48, J, K, L, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31]))) = r
	if r == 0 {
		goto a
	}
	j = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	s = Fn2926(m, b+40, b+48, Q, R, S, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37]))) = s
	if s == 0 {
		goto a
	}
	k = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	X = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41])))
	t = Fn2926(m, b+36, b+48, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42]))) = t
	if t == 0 {
		goto a
	}
	f = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	u = Fn2926(m, b+32, b+48, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	v = Fn2926(m, b+28, b+48, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52]))) = v
	if v == 0 {
		goto a
	}
	h = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	w = Fn2926(m, b+24, b+48, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56]))) = w
	if w == 0 {
		goto a
	}
	i = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	x = Fn2926(m, b+20, b+48, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60]))) = x
	if x == 0 {
		goto a
	}
	e = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	y = Fn2926(m, b+16, b+48, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66]))) = y
	if y == 0 {
		goto a
	}
	d = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	A = Fn2926(m, b+12, b+48, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74]))) = A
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
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[75])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[76])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[75])))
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
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[77])))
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
	as = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[77])))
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
	az = m.Env.PyErr_Format(m, ay, aw+49350, f+16)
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
	aF = m.Env.PyErr_Format(m, aE, aC+106393, f)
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
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[75])))
	if k != aI {
		b = d
		goto d
	}
v:
	aJ = m.G1
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+67864)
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
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[78])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[79])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[78])))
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
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[80])))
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
	as = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[80])))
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
	az = m.Env.PyErr_Format(m, ay, aw+49350, f+16)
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
	aF = m.Env.PyErr_Format(m, aE, aC+106393, f)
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
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[78])))
	if k != aI {
		b = d
		goto d
	}
v:
	aJ = m.G1
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+67864)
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
	av = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[81])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 53178
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106664
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, o+106044, b)
	a = m.M
a:
	ac = m.G1
	Fn4659(m, ac+53151, 1180, ac+1823)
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
	Fn4659(m, X+53151, 1182, X+1823)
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
	Fn4659(m, U+53151, 1181, U+1823)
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
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[82])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[83])))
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
	ag = Fn4926(m, l3, l1+l2<<2, b+56, b+52, l2, q, af+53178)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 53178
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106664
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+106044, b+32)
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
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[84])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[85])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[84])))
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
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[86])))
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
	as = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[86])))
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
	az = m.Env.PyErr_Format(m, ay, aw+49350, f+16)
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
	aF = m.Env.PyErr_Format(m, aE, aC+106393, f)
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
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[84])))
	if k != aI {
		b = d
		goto d
	}
v:
	aJ = m.G1
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+67864)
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
func Fn6713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[88])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29040
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+106044, b)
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
	Fn6255(m, Z+84044, 243, Z+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29040
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+106044, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[89])))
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
	Fn6255(m, N+84044, 244, N+2714)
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
	ai = Fn6687(m, l3, z, b+56, u, b+72, l2, j, ah+86521, u)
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
	ad = Fn6687(m, l3, z, b+56, r, b+72, l2, j, ac+86521, r)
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
func Fn6725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[91])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29040
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+106044, b)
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
	Fn6255(m, Z+84821, 307, Z+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29040
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+106044, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[92])))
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
	Fn6255(m, N+84821, 308, N+2714)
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
	ai = Fn6687(m, l3, z, b+56, u, b+72, l2, j, ah+86521, u)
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
	ad = Fn6687(m, l3, z, b+56, r, b+72, l2, j, ac+86521, r)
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
	ak = m.Env.PyErr_Format(m, aj, ah+106444, c)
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
	aJ = m.Env.PyErr_Format(m, aI, aG+106444, c+16)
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
func Fn6964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, S, b, T, n, o, t, p, U, V, e, h, W, X, Y, i int32
	var u, c, q, d, v, Z, aa, ab, j, ac, ad, ae, w, x, y, z int32
	var A, af, ag, ah, B, C, ai, aj, ak, al, f, D, am, an, k, E int32
	var F, G, H, I, J, K, L, N, O, P, ao, r, l, Q, R, g int32
	var ap int64
	_, _, _, _, _ = Y, ab, ae, ah, ak
	s = 0
	S = m.G0
	b = S - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	T = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	if l3 == s {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j + 38207
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j + 106664
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, j+106044, b+48)
	a = m.M
a:
	R = m.G1
	Fn6255(m, R+37923, 3695, R+2714)
	a = m.M
	g = 0
b:
	m.G0 = b + 128
	return g
g:
	if 1073741823 < r {
		g = l
		goto b
	}
	Q = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		g = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = l
	goto b
c:
	P = m.G1
	Fn6255(m, P+37923, 3696, P+2714)
	a = m.M
	if c != 0 {
		goto n
	}
	g = 0
	goto b
o:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
p:
	z = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if z != 0 {
		goto q
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A + 56685
	af = m.G17
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, A+67147, b+16)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
r:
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
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if d != 0 {
		goto o
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 58888
	Z = m.G17
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, v+67147, b)
	a = m.M
	goto c
e:
	if l2 != 1 {
		goto m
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
f:
	p = 0
	U = m.G1
	V = Fn6687(m, l3, l1+l2<<2, b+112, p, b+108, l2, n, U+38207, p)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V < p {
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
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h + 38207
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h + 106664
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, h+106044, b+80)
	a = m.M
	goto a
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < t {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = t + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	goto f
q:
	B = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if B == 0 {
		C = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 69645
		ai = m.G17
		aj = *(*int32)(unsafe.Add(a, uint32(ai)))
		ak = m.Env.PyErr_Format(m, aj, C+67147, b+32)
		a = m.M
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	al = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[94])))
	if f == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = D + 1
t:
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[95])))
	k = m.Env.PyObject_VectorcallMethod(m, an, b+112, int32(-2147483645), f)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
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
	if k == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(K <= 1073741823) {
		g = c
		goto b
	}
	L = K + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	r = L
	l = c
	goto g
n:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	r = ao
	l = 0
	goto g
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
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	I = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	K = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	r = Fn7009(m, b+44, b+48, K, L, N, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103]))) = r
	if r == 0 {
		goto a
	}
	i = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	s = Fn7009(m, b+40, b+48, S, T, U, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105]))) = s
	if s == 0 {
		goto a
	}
	j = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100])))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	t = Fn7009(m, b+36, b+48, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[107]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	u = Fn7009(m, b+32, b+48, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116]))) = u
	if u == 0 {
		goto a
	}
	l = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[100])))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[118])))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[119])))
	v = Fn7009(m, b+28, b+48, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[120]))) = v
	if v == 0 {
		goto a
	}
	k = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	w = Fn7009(m, b+24, b+48, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124]))) = w
	if w == 0 {
		goto a
	}
	e = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	x = Fn7009(m, b+20, b+48, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127]))) = x
	if x == 0 {
		goto a
	}
	f = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	y = Fn7009(m, b+16, b+48, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130]))) = y
	if y == 0 {
		goto a
	}
	g = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	z = Fn7009(m, b+12, b+48, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132]))) = z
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
	ak = m.Env.PyErr_Format(m, aj, ah+106444, c)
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
	aJ = m.Env.PyErr_Format(m, aI, aG+106444, c+16)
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
func Fn8728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	au = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[134])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 22376
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 29040
	al = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	L = c + 7696
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if l2 < 2 {
		goto s
	}
	N = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, c+106044, b)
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
	Fn8548(m, ab+22357, 616, ab+1614)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 22376
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29040
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, l+106044, b+32)
	a = m.M
	goto d
a:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = Fn8543(m, ap, aq, d)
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
	ae = Fn8649(m, l3, l1+l2<<2, b+64, b+80, l2, r, ad+22376)
	a = m.M
	if ae < 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D != 0 {
		f = D
		goto v
	}
	af = m.G26
	E = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < E {
		goto w
	}
	ag = m.G26
	*(*int32)(unsafe.Add(a, uint32(ag))) = E + 1
w:
	F = m.G26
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
	aj = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < J {
		goto C
	}
	ak = m.G26
	*(*int32)(unsafe.Add(a, uint32(ak))) = J + 1
C:
	K = m.G26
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
	L = c + 8377
	goto r
s:
	N = 2
	goto t
}
func Fn8787(m *base.Module) int32 {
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
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	k = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138]))) = k
	if k == 0 {
		goto a
	}
	l = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	n = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[140]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[141]))) = p
	if p == 0 {
		goto a
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	q = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[143]))) = r
	if r == 0 {
		goto a
	}
	g = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	aI = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	s = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146]))) = s
	if s == 0 {
		goto a
	}
	ac = m.G1
	h = m.G5
	t = m.Env.PySlice_New(m, h, h, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[147]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[149]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[150])))
	x = m.G5
	y = m.Env.PySlice_New(m, ae, x, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[151]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[153]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[158]))) = D
	if D == 0 {
		goto a
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = m.G1
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[159]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[161]))) = G
	if G == 0 {
		goto a
	}
	H = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	I = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[163]))) = I
	if I == 0 {
		goto a
	}
	d = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	J = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170]))) = J
	if J == 0 {
		goto a
	}
	K = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	L = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[172]))) = L
	if L == 0 {
		goto a
	}
	c = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA
	N = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178]))) = N
	if N == 0 {
		goto a
	}
	e = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	j = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182]))) = j
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	O = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[184]))) = P
	if P == 0 {
		goto a
	}
	aG = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	Q = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	R = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[186]))) = R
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
func Fn9028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[188])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29040
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+106044, b)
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
	Fn8824(m, Z+86401, 210, Z+1770)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29040
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+106044, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[189])))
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
	Fn8824(m, N+86401, 211, N+1770)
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
	ai = Fn8985(m, l3, z, b+56, u, b+72, l2, j, ah+86521, u)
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
	ad = Fn8985(m, l3, z, b+56, r, b+72, l2, j, ac+86521, r)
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
func Fn9365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ak = m.Env.PyErr_Format(m, aj, ah+106444, c)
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
	aJ = m.Env.PyErr_Format(m, aI, aG+106444, c+16)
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
func Fn9642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	au = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[191])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 8283
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 29040
	al = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	L = c + 7696
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if l2 < 2 {
		goto s
	}
	N = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, c+106044, b)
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
	Fn9508(m, ab+8277, 477, ab+2456)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 8283
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29040
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, l+106044, b+32)
	a = m.M
	goto d
a:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = Fn9643(m, ap, aq, d)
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
	ae = Fn9587(m, l3, l1+l2<<2, b+64, b+80, l2, r, ad+8283)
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
	L = c + 8377
	goto r
s:
	N = 2
	goto t
}
func Fn9646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	au = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[191])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 8299
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 29040
	al = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	L = c + 7696
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if l2 < 2 {
		goto s
	}
	N = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, c+106044, b)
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
	Fn9508(m, ab+8293, 537, ab+2456)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 8299
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29040
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, l+106044, b+32)
	a = m.M
	goto d
a:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = Fn9647(m, ap, aq, d)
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
	ae = Fn9587(m, l3, l1+l2<<2, b+64, b+80, l2, r, ad+8299)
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
	L = c + 8377
	goto r
s:
	N = 2
	goto t
}
func Fn10168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ak = m.Env.PyErr_Format(m, aj, ah+106444, c)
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
	aJ = m.Env.PyErr_Format(m, aI, aG+106444, c+16)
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
func Fn10211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[193])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 52980
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29040
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+106044, b)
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
	Fn9992(m, Z+52953, 997, Z+1036)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 52980
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29040
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+106044, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[194])))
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
	Fn9992(m, N+52953, 998, N+1036)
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
	ai = Fn10093(m, l3, z, b+56, u, b+72, l2, j, ah+52980, u)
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
	ad = Fn10093(m, l3, z, b+56, r, b+72, l2, j, ac+52980, r)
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
func Fn10224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, y, Z, g, z, p, A, q, B, r, aa, ab, s, C, t int32
	var D, h, ac, ad, ae, u, af, ag, E, v, w, F, ah, G, H, x int32
	var d, e, ai, aj, ak, al, I, c, J, K, am, an, i, L, N, O int32
	var j, P, Q, R, S, f, k, ao, ap, aq, l, T, U, n, V, W int32
	var X, o int32
	var ar int64
	_, _ = ae, aq
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	ar = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 8158
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29040
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, h+106044, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	X = m.G1
	Fn9992(m, X+8131, 1325, X+1036)
	a = m.M
	o = 0
f:
	m.G0 = b + 80
	return o
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 8158
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29040
	ao = m.G16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, k+106044, b+32)
	a = m.M
	goto c
o:
	f = d + 2
	goto a
p:
	f = d + 3
	goto a
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
q:
	K = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	an = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	i = m.Env.PyObject_VectorcallMethod(m, an, b+56, int32(-2147483646), int32(0))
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
	if i != 0 {
		goto r
	}
	O = m.G1
	Fn9992(m, O+8131, 1327, O+1036)
	a = m.M
r:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		o = i
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		o = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = i
	goto f
k:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto s
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
t:
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if ah == 0 {
		f = v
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
	d = x
	e = b + 72 + x<<2
u:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if ai == 0 {
		f = d
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aj != 0 {
		goto v
	}
	f = d + 1
	goto a
l:
	u = 0
	af = m.G1
	ag = Fn10093(m, l3, z, b+56, u, b+72, l2, g, af+8158, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	aa = m.G1
	ab = Fn10093(m, l3, z, b+56, r, b+72, l2, g, aa+8158, r)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
v:
	ak = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if al == 0 {
		goto p
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto u
	}
	goto b
	goto b
}
func Fn10407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aD = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[199])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 94842
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 106664
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, r+106044, b)
	a = m.M
a:
	X = m.G1
	Fn10273(m, X+94822, 368, X+2132)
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
	Fn10273(m, T+94822, n, T+2132)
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
	C = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[200])))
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
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[201])))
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
	G = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[202])))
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
	ab = Fn10365(m, l3, l1+l2<<2, b+64, b+76, l2, t, aa+94842)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 94842
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 106664
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, p+106044, b+32)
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
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[203])))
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
	K = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[204])))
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
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[205])))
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
func Fn10918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var au, b, c, av, aw, I, ax, ay, az, J, i, K, aA, aB, aC, L int32
	var N, O, d, z, g, A, P, h, f, j, aD, aE, aF, aG, aH, Q int32
	var B, R, S, aI, T, aJ, aK, C, U, aL, aM, aN, D, V, W, aO int32
	var X, Y, Z, aa, q, r, o, k, s, p, ab, ac, ad, ae, af, ag int32
	var E, t, ah, ai, u, aj, v, ak, al, aP, e, am, aQ, aR, aS, an int32
	var F, aT, aU, aV, ao, aW, aX, G, ap, aq, aY, w, ar, as, l, n int32
	var x, aZ, at, y, H int32
	_, _ = aC, aS
	au = m.G0
	b = au - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch av {
	case 0:
		goto p
	case 1:
		goto q
	default:
		H = 0
	}
i:
	m.G0 = b + 32
	return H
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10715(m, l0)
	a = m.M
	H = y
	goto i
a:
	Fn10661(m, n)
	a = m.M
	Fn10661(m, l)
	a = m.M
	x = 0
	Fn10661(m, x)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aZ == x {
		y = x
		goto b
	}
	at = m.G1
	Fn10905(m)
	a = m.M
	Fn10704(m, at+37055, 276, at+3421)
	a = m.M
	y = x
	goto b
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	if v == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if e != 0 {
		goto r
	}
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am + 58888
	aQ = m.G17
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, am+67147, b+16)
	a = m.M
	l = 0
	n = u
	goto a
c:
	ah = A
	ai = t
	u = d
	aj = 0
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(E))) = ag + 1
	t = E
	goto c
f:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		y = ad
		goto b
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	y = af
	goto b
d:
	switch r + 1 {
	case 0:
		l = o
		n = k
		goto a
	case 1:
		p = k
		goto f
	default:
		ah = q
		ai = o
		u = k
		aj = s
		goto j
	}
m:
	q = X
	r = Y
	o = 0
	k = Z
	s = aa
	goto d
s:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = m.G13
	if T != aJ {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK <= g {
		p = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 1
	C = *(*int32)(unsafe.Add(a, uint32(d+g<<2+16)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741824 <= U {
		t = C
		goto c
	}
	ag = U
	E = C
	goto k
g:
	aD = m.Env.PyDict_Size(m, f)
	a = m.M
	if h == aD {
		goto u
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+48936)
	a = m.M
	X = h
	Y = -1
	Z = f
	aa = j
	goto m
q:
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if l2 == z {
		l = z
		n = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	P = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if P == 0 {
		goto s
	}
	h = A
	f = d
	j = P
	goto g
p:
	aw = m.G5
	if l2 == aw {
		goto v
	}
	I = 0
	if l2 == I {
		goto w
	}
	ax = m.G1
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+38697)
	a = m.M
w:
	l = I
	n = 0
	goto a
v:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = K + 97854
		aA = m.G43
		aB = *(*int32)(unsafe.Add(a, uint32(aA)))
		aC = m.Env.PyErr_Format(m, aB, K+10539, b)
		a = m.M
		l = J
		n = 0
		goto a
	}
	L = m.Env.PyDict_Size(m, i)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		h = L
		f = i
		j = 1
		goto g
	}
	O = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = N + O
	h = L
	f = i
	j = O
	goto g
u:
	aH = m.Env.PyDict_Next(m, f, b+20, b+28, b+24)
	a = m.M
	if aH == 0 {
		Q = 0
		q = h
		r = Q
		o = Q
		k = f
		s = j
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		q = h
		r = 1
		o = B
		k = f
		s = j
		goto d
	}
	S = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = R + S
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = h
	r = S
	o = aI
	k = f
	s = j
	goto d
t:
	aL = m.G11
	if T != aL {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aM <= g {
		p = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 1
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aN+g<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if V < 1073741824 {
		ag = V
		E = D
		goto k
	}
	t = D
	goto c
x:
	W = m.Env.PyIter_Next(m, d)
	a = m.M
	if W != 0 {
		t = W
		goto c
	}
	aO = Fn10901(m)
	a = m.M
	X = A
	Y = aO
	Z = d
	aa = 0
	goto m
r:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
y:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+87)))
	if aU&16 == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if ao == 0 {
		goto n
	}
	aW = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	G = aW
z:
	if G == 0 {
		l = e
		n = u
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
	aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aY
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	H = G
	goto i
n:
	aX = m.Env.PyObject_GetAttr(m, e, F)
	a = m.M
	G = aX
	goto z
}
func Fn11008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[207])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29040
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+106044, b)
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
	Fn10704(m, Z+85146, 839, Z+3421)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29040
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+106044, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[208])))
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
	Fn10704(m, N+85146, 840, N+3421)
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
	ai = Fn10893(m, l3, z, b+56, u, b+72, l2, j, ah+86521, u)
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
	ad = Fn10893(m, l3, z, b+56, r, b+72, l2, j, ac+86521, r)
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
func Fn11025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, X, b, Y, p, q, t, r, Z, aa, f, j, ab, ac, ad, k int32
	var u, c, v, w, ae, af, e, x, y, ag, z, ah, A, ai, l, aj int32
	var ak, al, B, C, am, d, n, D, an, E, ao, F, ap, aq, G, ar int32
	var as, at, au, H, I, o, J, K, L, N, O, P, Q, R, S, T int32
	var g, h, U, V, W, i int32
	var av int64
	_, _ = ad, al
	s = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	Y = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 59145
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 106664
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+106044, b)
	a = m.M
a:
	W = m.G1
	Fn10704(m, W+59117, 971, W+3421)
	a = m.M
	i = 0
d:
	m.G0 = b + 64
	return i
b:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		i = g
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = g
	goto d
c:
	T = m.G1
	Fn10704(m, T+59117, 977, T+3421)
	a = m.M
	g = 0
	h = c
	goto b
i:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto o
	}
	if 1073741823 < n {
		goto j
	}
	D = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	an = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[212])))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	if F == 0 {
		goto p
	}
	ap = m.G1
	aq = m.Env.Py_EnterRecursiveCall(m, ap+14034)
	a = m.M
	if aq != 0 {
		goto e
	}
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, d, E, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if G != 0 {
		o = G
		goto k
	}
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar != 0 {
		goto e
	}
	as = m.G1
	at = m.G24
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	m.Env.PyErr_SetString(m, au, as+52899)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto c
	}
	P = d
q:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10704(m, Q+59117, 977, Q+3421)
	a = m.M
	S = 0
	if R != 0 {
		g = S
		h = R
		goto b
	}
	i = S
	goto d
r:
	am = m.Env.PyObject_GetAttr(m, e, z)
	a = m.M
	d = am
	goto i
s:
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
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
t:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, af, b+56, int32(-2147483647), w)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto l
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if e == 0 {
		goto c
	}
	ag = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[211])))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if A == 0 {
		goto r
	}
	ai = m.T0[A].(func(*base.Module, int32, int32) int32)(m, e, z)
	a = m.M
	d = ai
	goto i
g:
	if l2 != 1 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	c = k
	goto f
h:
	r = 0
	Z = m.G1
	aa = Fn10893(m, l3, l1+l2<<2, b+56, r, b+52, l2, p, Z+59145, r)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aa < r {
		goto s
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 59145
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 106664
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, j+106044, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto h
o:
	if 1073741823 < n {
		goto c
	}
	L = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L == 0 {
		P = e
		goto q
	}
	goto c
k:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		g = o
		h = c
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		g = o
		h = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = o
	h = c
	goto b
p:
	H = 0
	I = m.Env.PyObject_Call(m, d, E, H)
	a = m.M
	if I == H {
		goto e
	}
	o = I
	goto k
}
func Fn11030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[213])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 27447
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106664
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, j+106044, b)
	a = m.M
a:
	Y = m.G1
	Fn10704(m, Y+27381, 1007, Y+3421)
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
	Fn10704(m, T+27381, 1009, T+3421)
	a = m.M
	e = 0
	goto d
e:
	ar = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[216])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[217])))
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
	C = Fn10711(m, t)
	a = m.M
	if C == 0 {
		goto b
	}
	d = C
	goto e
g:
	z = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[214])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[215])))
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
	ae = Fn10893(m, l3, w, b+56, r, b+52, l2, h, ad+27447, r)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 27447
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 106664
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, i+106044, b+32)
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
	ac = Fn10893(m, l3, w, b+56, q, b+52, l2, h, ab+27447, q)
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
func Fn11031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29040
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+106044, b)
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
	Fn10704(m, Z+84566, 1013, Z+3421)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29040
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+106044, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[220])))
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
	Fn10704(m, N+84566, 1018, N+3421)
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
	ai = Fn10893(m, l3, z, b+56, u, b+72, l2, j, ah+86521, u)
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
	ad = Fn10893(m, l3, z, b+56, r, b+72, l2, j, ac+86521, r)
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
func Fn11036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[221])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 47621
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 106664
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+106044, b)
	a = m.M
a:
	aa = m.G1
	Fn10704(m, aa+47602, 1067, aa+3421)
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
	Fn10704(m, X+47602, 1073, X+3421)
	a = m.M
	i = 0
	goto i
d:
	aq = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[223])))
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
	R = Fn10696(m, h, O, P, Q)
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
	F = Fn10711(m, u)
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
	ai = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[214])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[222])))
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
	ae = Fn10893(m, l3, l1+l2<<2, b+56, s, b+52, l2, q, ad+47621, s)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 47621
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106664
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+106044, b+32)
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
func Fn11039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[221])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 49598
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106664
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+106044, b)
	a = m.M
a:
	aa = m.G1
	Fn10704(m, aa+49579, 1094, aa+3421)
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
	Fn10704(m, X+49579, 1101, X+3421)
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
	d = Fn10696(m, i, L, N, O)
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
	T = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[225])))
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
	G = Fn10711(m, v)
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
	ai = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[214])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[224])))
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
	ae = Fn10893(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ad+49598, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 49598
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106664
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+106044, b+32)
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
func Fn11042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[221])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 26408
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106664
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+106044, b)
	a = m.M
a:
	aa = m.G1
	Fn10704(m, aa+26389, 1128, aa+3421)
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
	Fn10704(m, X+26389, 1134, X+3421)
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
	d = Fn10696(m, i, L, N, O)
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
	T = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[226])))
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
	G = Fn10711(m, v)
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
	ai = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[214])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[224])))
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
	ae = Fn10893(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ad+26408, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 26408
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106664
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+106044, b+32)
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
func Fn11043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[221])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 25547
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106664
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+106044, b)
	a = m.M
a:
	aa = m.G1
	Fn10704(m, aa+25528, 1137, aa+3421)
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
	Fn10704(m, X+25528, 1144, X+3421)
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
	d = Fn10696(m, i, L, N, O)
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
	T = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[227])))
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
	G = Fn10711(m, v)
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
	ai = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[214])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[224])))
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
	ae = Fn10893(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ad+25547, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 25547
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106664
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+106044, b+32)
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
func Fn11611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[229])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 52891
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 29040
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
	an = m.Env.PyErr_Format(m, am, d+106044, b)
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
	Fn11561(m, aa+52850, 33, aa+3087)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 52891
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 29040
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, i+106044, b+32)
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
	ad = Fn11601(m, l3, l1+l2<<2, b+64, b+80, l2, p, ac+52891)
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
func Fn12083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aE = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[230])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 94604
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 106664
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, q+106044, b)
	a = m.M
a:
	af = m.G1
	Fn11761(m, af+94431, 728, af+1278)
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
	N = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[232])))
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
	Fn11720(m, i)
	a = m.M
	Fn11720(m, j)
	a = m.M
	Fn11720(m, k)
	a = m.M
	Z = m.G1
	Fn11761(m, Z+94431, 729, Z+1278)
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
	D = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[231])))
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
	aj = Fn11947(m, l3, l1+l2<<2, b+64, b+76, l2, u, ai+94604)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 94604
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 106664
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+106044, b+32)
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
func Fn12110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 58843
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29040
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+106044, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn11761(m, U+58820, 1039, U+1278)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 58843
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29040
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+106044, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[235])))
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+64, int32(-2147483645), int32(0))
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
	Fn11761(m, K+58820, 1041, K+1278)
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
	u = b + 56 + l2<<2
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
	e = b + 56 + v<<2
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
	ad = Fn11947(m, l3, x, b+64, b+56, l2, j, ac+58843)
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
	X = m.G1
	Y = Fn11947(m, l3, x, b+64, b+56, l2, j, X+58843)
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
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
func Fn12111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 58771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29040
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+106044, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn11761(m, U+58748, 1043, U+1278)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 58771
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29040
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+106044, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[235])))
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+64, int32(-2147483645), int32(0))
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
	Fn11761(m, K+58748, 1045, K+1278)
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
	u = b + 56 + l2<<2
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
	e = b + 56 + v<<2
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
	ad = Fn11947(m, l3, x, b+64, b+56, l2, j, ac+58771)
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
	X = m.G1
	Y = Fn11947(m, l3, x, b+64, b+56, l2, j, X+58771)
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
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
func Fn12132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	av = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[230])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 77687
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106664
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+106044, b)
	a = m.M
a:
	Z = m.G1
	Fn11761(m, Z+77665, 1304, Z+1278)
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
	Fn11761(m, W+77665, 1307, W+1278)
	a = m.M
	j = 0
	goto i
d:
	ap = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[238])))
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
	au = m.G32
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
	N = Fn11754(m, i, K, L)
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
	am = m.G20
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, C, an)
	a = m.M
	if ao == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	D = Fn11768(m, s)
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
	ah = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[236])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[237])))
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
	ad = Fn11947(m, l3, l1+l2<<2, b+56, b+52, l2, q, ac+77687)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 77687
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106664
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+106044, b+32)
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
func Fn12137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ac, b, ad, s, t, x, ae, af, f, o, ag, ah, ai, p, y int32
	var c, aj, z, ak, A, al, q, am, an, ao, B, C, ap, e, j, aq int32
	var D, ar, E, as, at, g, F, G, H, I, J, K, u, L, au, N int32
	var av, O, aw, ax, d, P, ay, az, aA, aB, Q, R, S, T, U, aC int32
	var aD, r, V, W, v, k, l, X, Y, h, i, Z, aa, ab, n int32
	var aE int64
	_, _ = ai, ao
	w = 0
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	ad = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	if l3 == w {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 54269
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 106664
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, q+106044, b)
	a = m.M
a:
	ab = m.G1
	Fn11761(m, ab+54182, 1342, ab+1278)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
h:
	j = 0
	if e == j {
		k = j
		l = j
		goto c
	}
	aq = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[240])))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if E == 0 {
		goto p
	}
	as = m.T0[E].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	g = as
q:
	if g != 0 {
		goto r
	}
	k = 0
	l = e
c:
	Fn11720(m, l)
	a = m.M
	Fn11720(m, k)
	a = m.M
	X = m.G1
	Fn11761(m, X+54182, 1358, X+1278)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		n = j
		goto b
	}
	h = Y
	i = j
d:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		n = i
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		n = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto b
s:
	ap = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	e = ap
	goto h
t:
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
	aj = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[239])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if A == 0 {
		goto s
	}
	al = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	e = al
	goto h
f:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	c = p
	goto e
g:
	ae = m.G1
	af = Fn11947(m, l3, l1+l2<<2, b+64, b+76, l2, s, ae+54269)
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 54269
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 106664
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, o+106044, b+32)
	a = m.M
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
p:
	at = m.Env.PyObject_GetAttr(m, e, D)
	a = m.M
	g = at
	goto q
r:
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
	H = 0
	I = m.Env.PySequence_Contains(m, g, c)
	a = m.M
	if I < H {
		k = g
		l = H
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if I == 0 {
		goto w
	}
	u = m.G14
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L < 1073741824 {
		W = L
		v = u
		goto k
	}
	h = c
	i = u
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(v))) = W + 1
	h = c
	i = v
	goto d
w:
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[241])))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if O == 0 {
		goto x
	}
	aw = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	d = aw
y:
	if d != 0 {
		goto z
	}
	P = 0
	k = P
	l = P
	goto c
x:
	ax = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	d = ax
	goto y
z:
	ay = m.G26
	if d == ay {
		goto l
	}
	az = m.G14
	if d == az {
		goto l
	}
	aA = m.G5
	if d != aA {
		goto A
	}
l:
	aB = m.G26
	S = base.B2i32(d == aB)
B:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aC = m.G26
	aD = m.G14
	if S != 0 {
		goto C
	}
	r = aC
D:
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741824 <= V {
		h = c
		i = r
		goto d
	}
	W = V
	v = r
	goto k
A:
	Q = 0
	R = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if R < Q {
		k = d
		l = Q
		goto c
	}
	S = R
	goto B
C:
	r = aD
	goto D
}
func Fn12149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	av = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[230])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 46150
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106664
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+106044, b)
	a = m.M
a:
	Z = m.G1
	Fn11761(m, Z+46126, 1460, Z+1278)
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
	Fn11761(m, W+46126, 1462, W+1278)
	a = m.M
	j = 0
	goto i
d:
	ap = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[238])))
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
	au = m.G32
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
	N = Fn11754(m, i, K, L)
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
	am = m.G20
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, C, an)
	a = m.M
	if ao == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	D = Fn11768(m, s)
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
	ah = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[236])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[242])))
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
	ad = Fn11947(m, l3, l1+l2<<2, b+56, b+52, l2, q, ac+46150)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 46150
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106664
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+106044, b+32)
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
func Fn12181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	av = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[230])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 77687
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106664
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+106044, b)
	a = m.M
a:
	Z = m.G1
	Fn11761(m, Z+77636, 2032, Z+1278)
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
	Fn11761(m, W+77636, 2035, W+1278)
	a = m.M
	j = 0
	goto i
d:
	ap = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[238])))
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
	au = m.G32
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
	N = Fn11754(m, i, K, L)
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
	am = m.G20
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, C, an)
	a = m.M
	if ao == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	D = Fn11768(m, s)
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
	ah = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[236])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[243])))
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
	ad = Fn11947(m, l3, l1+l2<<2, b+56, b+52, l2, q, ac+77687)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 77687
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106664
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+106044, b+32)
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
func Fn12192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aD = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[230])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 55375
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 106664
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, n+106044, b)
	a = m.M
a:
	U = m.G1
	Fn11761(m, U+55248, 2151, U+1278)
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
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[246])))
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
	Fn11720(m, s)
	a = m.M
	P = m.G1
	Fn11761(m, P+55248, t, P+1278)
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
	x = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[244])))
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
	Y = Fn11947(m, l3, l1+l2<<2, b+64, b+76, l2, p, X+55375)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 55375
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106664
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+106044, b+32)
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
	Fn11761(m, O+55248, 2160, O+1278)
	a = m.M
	i = 0
	goto e
n:
	ao = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[238])))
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
	G = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[245])))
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
func Fn12203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	av = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[230])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 46150
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106664
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+106044, b)
	a = m.M
a:
	Z = m.G1
	Fn11761(m, Z+46099, 2254, Z+1278)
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
	Fn11761(m, W+46099, 2256, W+1278)
	a = m.M
	j = 0
	goto i
d:
	ap = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[238])))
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
	au = m.G32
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
	N = Fn11754(m, i, K, L)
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
	am = m.G20
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, C, an)
	a = m.M
	if ao == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	D = Fn11768(m, s)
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
	ah = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[236])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[247])))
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
	ad = Fn11947(m, l3, l1+l2<<2, b+56, b+52, l2, q, ac+46150)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 46150
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106664
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+106044, b+32)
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
