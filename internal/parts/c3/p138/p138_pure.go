//go:build !arm64 && !amd64

package p138

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p137"
	"unsafe"
)

func Fn1738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G29
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G29
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G28
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G28
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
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
	R = m.G28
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
	W = m.G29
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
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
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
	Y = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G37
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+104678, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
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
	aw = m.G37
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G37
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G37
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G37
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+104678, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G29
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G28
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn2004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G29
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G29
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G28
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G28
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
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
	R = m.G28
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
	W = m.G29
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
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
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
	Y = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G37
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+104678, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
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
	aw = m.G37
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G37
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G37
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G37
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+104678, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G29
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G28
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn2030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 90492
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104833
	ai = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, o+104287, b)
	a = m.M
a:
	J = m.G1
	Fn1817(m, J+90125, 467, J+1609)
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
	Fn1817(m, V+90125, 468, V+1609)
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
	Fn1817(m, S+26518, 468, S+1609)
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
	h = Fn2001(m, an, am+962, ao, e, ap, aq, ar)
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
	P = Fn1810(m, at, b+60, -2147483647, O)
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
	d = *(*int32)(unsafe.Add(a, uint32(B+887492+C<<2)+2940))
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
	ac = Fn1956(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ab+90492, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 90492
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104833
	ad = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, k+104287, b+32)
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
func Fn2057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, z, Y, h, A, o, B, p, C, q, Z, aa, r, D, s int32
	var E, i, ab, ac, ad, t, ae, af, F, u, v, G, ag, H, I, w int32
	var c, d, ah, ai, aj, ak, J, e, x, al, am, f, y, K, L, N int32
	var j, O, P, Q, R, g, k, an, ao, ap, l, S, T, n, U, V int32
	var W int32
	var aq int64
	_, _ = ad, ap
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	aq = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto c
	}
	if h == 0 {
		goto i
	}
	A = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 31220
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 21920
	ab = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, i+104287, b)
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
	Fn1817(m, W+31202, 740, W+1609)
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 31220
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21920
	an = m.G12
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+104287, b+32)
	a = m.M
	goto c
o:
	g = c + 2
	goto a
p:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	al = m.G12
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	f = Fn1810(m, am, b+60, -2147483647, x)
	a = m.M
	if f == x {
		goto g
	}
	y = 0
	Fn1853(m, f, y, y, y)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	N = m.G1
	Fn1817(m, N+31202, 747, N+1609)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if e == 0 {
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
	goto e
k:
	F = (2 - l2) & 3
	if F == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	G = F
r:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if ag == 0 {
		g = u
		goto a
	}
	H = u + 1
	I = G + -1
	if I != 0 {
		u = H
		v = v + 4
		G = I
		goto r
	}
	w = H
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah == 0 {
		g = c
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ai != 0 {
		goto t
	}
	g = c + 1
	goto a
l:
	t = 0
	ae = m.G1
	af = Fn1956(m, l3, A, b+56, t, b+72, l2, h, ae+31220, t)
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
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	Z = m.G1
	aa = Fn1956(m, l3, A, b+56, q, b+72, l2, h, Z+31220, q)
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
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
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
	J = c + 4
	if J != 2 {
		c = J
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn2314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, S, b, T, n, o, t, U, V, e, j, W, X, Y, k, u int32
	var d, Z, f, v, aa, ab, ac, l, ad, ae, af, w, x, y, ag, ah int32
	var c, z, A, p, B, q, ai, aj, g, C, ak, al, D, E, F, G int32
	var H, I, J, r, K, L, N, O, h, P, Q, R, i int32
	var am int64
	_, _, _ = Y, ac, af
	s = 0
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	T = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	if l3 == s {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 27571
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 104833
	ad = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, l+104287, b+16)
	a = m.M
b:
	R = m.G1
	Fn2089(m, R+27523, 632, R+1200)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
g:
	if d == 0 {
		i = h
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		i = h
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = h
	goto c
a:
	O = m.G1
	Fn2089(m, O+27523, 633, O+1200)
	a = m.M
	h = 0
	goto g
n:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	c = m.Env.PyObject_VectorcallMethod(m, ah, b+72, int32(-2147483646), int32(0))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if c == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		q = p
		goto p
	}
	B = p + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	q = B
p:
	ai = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aj = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[13])))
	if g == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
r:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[14])))
	D = m.Env.PyObject_VectorcallMethod(m, al, b+72, int32(-2147483647), g)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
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
	if D == 0 {
		goto a
	}
	h = D
	goto g
s:
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if f != 0 {
		goto n
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 44010
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, v+57119, b)
	a = m.M
	goto a
e:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		d = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
	d = k
	goto d
f:
	U = m.G1
	V = Fn2217(m, l3, l1+l2<<2, b+72, b+68, l2, n, U+27571)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V < 0 {
		goto s
	}
	if l2 != 0 {
		d = e
		goto d
	}
	if e != 0 {
		d = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j + 27571
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j + 104833
	W = m.G12
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, j+104287, b+48)
	a = m.M
	goto b
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < t {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = t + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	goto f
q:
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		L = r
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto a
	}
	L = K
u:
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn2547(m *base.Module) int32 {
	a := m.M
	var F, b, q, c, d, G, H, I, J, K, L, N, O, P, r, l int32
	var Q, R, S, T, U, V, s, e, W, X, Y, Z, aa, ab, ac, t int32
	var f, ad, ae, af, ag, ah, ai, aj, u, g, ak, al, am, an, ao, ap int32
	var aq, v, h, ar, as, at, au, av, aw, ax, w, i, ay, az, aA, aB int32
	var aC, aD, aE, x, j, aF, aG, aH, aI, aJ, aK, aL, y, k, aM, aN int32
	var aO, aP, aQ, aR, aS, z, A, B, o, C, p, D, E, n int32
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
	d = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	r = Fn2559(m, b+44, b+48, N, O, P, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))) = r
	if r == 0 {
		goto a
	}
	l = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	s = Fn2559(m, b+40, b+48, T, U, V, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28]))) = s
	if s == 0 {
		goto a
	}
	e = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	t = Fn2559(m, b+36, b+48, aa, ab, ac, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))) = t
	if t == 0 {
		goto a
	}
	f = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	u = Fn2559(m, b+32, b+48, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	v = Fn2559(m, b+28, b+48, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35]))) = v
	if v == 0 {
		goto a
	}
	h = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	w = Fn2559(m, b+24, b+48, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38]))) = w
	if w == 0 {
		goto a
	}
	i = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	x = Fn2559(m, b+20, b+48, aC, aD, aE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40]))) = x
	if x == 0 {
		goto a
	}
	j = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	y = Fn2559(m, b+16, b+48, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42]))) = y
	if y == 0 {
		goto a
	}
	k = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	z = Fn2559(m, b+12, b+48, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44]))) = z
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
func Fn2978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	as = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 54610
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104833
	ag = m.G12
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+104287, b)
	a = m.M
a:
	V = m.G1
	Fn2920(m, V+54152, 90, V+1339)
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
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[47])))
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
	C = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[46])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[47])))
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
	w = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[46])))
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
	Z = Fn2966(m, l3, l1+l2<<2, b+56, b+52, l2, q, Y+54610)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 54610
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104833
	aa = m.G12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, i+104287, b+32)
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
	Fn2920(m, S+54152, g, S+1339)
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
func Fn2985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	as = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 54610
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104833
	ag = m.G12
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+104287, b)
	a = m.M
a:
	V = m.G1
	Fn2920(m, V+54097, 159, V+1339)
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
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[47])))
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
	C = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[46])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[47])))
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
	w = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[46])))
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
	Z = Fn2966(m, l3, l1+l2<<2, b+56, b+52, l2, q, Y+54610)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 54610
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104833
	aa = m.G12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, i+104287, b+32)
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
	Fn2920(m, S+54097, g, S+1339)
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
func Fn3446(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G29
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G29
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G28
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G28
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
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
	R = m.G28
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
	W = m.G29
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
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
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
	Y = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G37
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+104678, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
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
	aw = m.G37
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G37
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G37
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G37
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+104678, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G29
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G28
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn3578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G29
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G29
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G28
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G28
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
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
	R = m.G28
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
	W = m.G29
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
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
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
	Y = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G37
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+104678, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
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
	aw = m.G37
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G37
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G37
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G37
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+104678, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G29
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G28
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn3826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ay = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[48])))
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
	ak = Fn3709(m, B, b+64, l, b+76, aj+67884)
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
	Fn3622(m, ad+67845, 924, ad+2194)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 67884
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 104833
	av = m.G12
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, g+104287, b+32)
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
	am = Fn3710(m, l3, b+64, b+72, k, d, al+67884, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 67884
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 104833
	an = m.G12
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, e+104287, b)
	a = m.M
	goto a
}
func Fn3954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G29
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G29
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G28
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G28
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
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
	R = m.G28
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
	W = m.G29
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
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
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
	Y = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G37
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+104678, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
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
	aw = m.G37
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G37
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G37
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G37
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+104678, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G29
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G28
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn4640(m *base.Module, l0 int32) int32 {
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
	v = m.Env.PyObject_GetAttrString(m, l0, aj+93962)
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
	l = m.Env.PyObject_GetAttrString(m, l0, an+80586)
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
	m.Env.PyErr_SetString(m, at, ar+93918)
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
	aJ = m.G41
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
	aG = m.G11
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[49])))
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
func Fn4740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	au = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[50])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 7300
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104833
	ai = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+104287, b)
	a = m.M
a:
	Y = m.G1
	Fn4645(m, Y+7293, 36, Y+2242)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
j:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = m.G28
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
	ac = Fn4730(m, l3, l1+l2<<2, b+64, b+76, l2, s, ab+7300)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 7300
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104833
	ad = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, k+104287, b+32)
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
	ap = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.G22
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = Fn4678(m, I, as, aq)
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
	Fn4739(m, f, h, o, i)
	a = m.M
	d = c
	goto b
v:
	ao = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = ao
	goto w
x:
	Fn4739(m, f, h, o, i)
	a = m.M
	O = m.G1
	Fn4645(m, O+7293, 41, O+2242)
	a = m.M
	d = 0
	goto b
}
func Fn4762(m *base.Module, l0 int32) int32 {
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
	v = m.Env.PyObject_GetAttrString(m, l0, aj+93962)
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
	l = m.Env.PyObject_GetAttrString(m, l0, an+80586)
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
	m.Env.PyErr_SetString(m, at, ar+93918)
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
	aJ = m.G41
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
	aG = m.G11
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[51])))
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
func Fn4844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	af = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[52])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 73234
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104833
	aa = m.G12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+104287, b)
	a = m.M
b:
	L = m.G1
	Fn4766(m, L+73213, 82, L+922)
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
	Fn4766(m, I+73213, 82, I+922)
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
	ad = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[55])))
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
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[53])))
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
	W = m.G9
	if c == W {
		goto l
	}
	X = m.G10
	if c == X {
		goto l
	}
	Y = m.G5
	if c != Y {
		goto r
	}
l:
	Z = m.G9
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
	Q = Fn4845(m, l3, l1+l2<<2, b+56, b+52, l2, o, P+73234)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 73234
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	R = m.G12
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, j+104287, b+32)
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
func Fn4850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	af = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[52])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 97471
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104833
	aa = m.G12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+104287, b)
	a = m.M
b:
	L = m.G1
	Fn4766(m, L+97360, 87, L+922)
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
	Fn4766(m, I+97360, 87, I+922)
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
	ad = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[55])))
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
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[53])))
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
	W = m.G9
	if c == W {
		goto l
	}
	X = m.G10
	if c == X {
		goto l
	}
	Y = m.G5
	if c != Y {
		goto r
	}
l:
	Z = m.G9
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
	Q = Fn4845(m, l3, l1+l2<<2, b+56, b+52, l2, o, P+97471)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 97471
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	R = m.G12
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, j+104287, b+32)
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
func Fn4851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	af = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[52])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 96930
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104833
	aa = m.G12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+104287, b)
	a = m.M
b:
	L = m.G1
	Fn4766(m, L+96831, 92, L+922)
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
	Fn4766(m, I+96831, 92, I+922)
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
	ad = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[55])))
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
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[53])))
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
	W = m.G9
	if c == W {
		goto l
	}
	X = m.G10
	if c == X {
		goto l
	}
	Y = m.G5
	if c != Y {
		goto r
	}
l:
	Z = m.G9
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
	Q = Fn4845(m, l3, l1+l2<<2, b+56, b+52, l2, o, P+96930)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 96930
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	R = m.G12
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, j+104287, b+32)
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
func Fn4852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	af = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[52])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 96779
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104833
	aa = m.G12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+104287, b)
	a = m.M
b:
	L = m.G1
	Fn4766(m, L+96706, 97, L+922)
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
	Fn4766(m, I+96706, 97, I+922)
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
	ad = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[55])))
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
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[53])))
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
	W = m.G9
	if c == W {
		goto l
	}
	X = m.G10
	if c == X {
		goto l
	}
	Y = m.G5
	if c != Y {
		goto r
	}
l:
	Z = m.G9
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
	Q = Fn4845(m, l3, l1+l2<<2, b+56, b+52, l2, o, P+96779)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 96779
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	R = m.G12
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, j+104287, b+32)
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
func Fn4897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, T, b, U, p, q, s, V, W, e, h, X, Y, Z, i, t int32
	var c, aa, u, ab, v, ac, ad, j, ae, af, ag, w, x, ah, ai, y int32
	var z, aj, A, ak, B, al, am, d, k, an, ao, C, l, D, E, F int32
	var ap, aq, n, G, H, I, J, K, L, N, O, f, P, g, Q, R int32
	var S, o int32
	var ar int64
	_, _ = Z, ag
	r = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	U = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[59])))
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 54610
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104833
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, j+104287, b)
	a = m.M
a:
	S = m.G1
	Fn4766(m, S+53722, 516, S+922)
	a = m.M
	o = 0
e:
	m.G0 = b + 64
	return o
h:
	z = 0
	if z <= y {
		goto n
	}
	f = 518
b:
	P = m.G1
	Fn4766(m, P+53722, f, P+922)
	a = m.M
	g = z
i:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		o = g
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = g
	goto e
o:
	ah = m.G9
	ai = m.Env.PyObject_SetAttr(m, c, u, ah)
	a = m.M
	y = ai
	goto h
p:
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
c:
	aa = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[60])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(ab)+76))
	if v == 0 {
		goto o
	}
	ac = m.G9
	ad = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, c, u, ac)
	a = m.M
	y = ad
	goto h
f:
	if l2 != 1 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
	c = i
	goto c
g:
	V = m.G1
	W = Fn4845(m, l3, l1+l2<<2, b+56, b+52, l2, p, V+54610)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W < 0 {
		goto p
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 54610
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+104287, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < s {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto g
n:
	aj = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[61])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if B == 0 {
		goto r
	}
	al = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	d = al
s:
	k = 519
	if d == 0 {
		f = k
		goto b
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[62])))
	C = Fn4878(m, d, ao)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if C < 0 {
		goto t
	}
	if 1073741823 < l {
		goto j
	}
	D = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if C == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
u:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aq, b+56, int32(-2147483647), F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if n != 0 {
		goto v
	}
	f = 520
	goto b
r:
	am = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	d = am
	goto s
t:
	if 1073741823 < l {
		f = k
		goto b
	}
	O = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = k
	goto b
d:
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		g = K
		goto i
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	g = N
	goto i
v:
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
}
func Fn5768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, af, b, l, ag, ah, u, ai, aj, ak, n, v, al, d, am, an int32
	var o, p, w, x, y, z, f, g, A, B, q, h, C, D, E, F int32
	var G, H, I, J, r, K, L, i, N, O, ao, j, P, ap, aq, ar int32
	var as, Q, at, R, au, av, c, S, T, U, aw, ax, k, V, s, W int32
	var X, Y, Z, aa, ab, ac, ay, e, az, ad, aA, ae int32
	_ = ar
	t = 0
	af = m.G0
	b = af - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ag {
	case 0:
		goto m
	case 1:
		goto n
	default:
		ae = t
	}
o:
	m.G0 = b + 16
	return ae
f:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = aA
	goto o
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5634(m, l0)
	a = m.M
	goto f
a:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if az == 0 {
		goto b
	}
	Fn5763(m, 0)
	a = m.M
	ad = m.G1
	Fn5623(m, ad+36898, e, ad+752)
	a = m.M
	goto b
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	j = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	if j != 0 {
		goto p
	}
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 34070
	ap = m.G13
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, P+57119, b)
	a = m.M
	e = 26
	goto a
n:
	if l2 != 0 {
		goto g
	}
	e = 25
	goto a
m:
	ah = m.G5
	if l2 == ah {
		goto q
	}
	u = 24
	if l2 == 0 {
		e = u
		goto a
	}
	ai = m.G1
	aj = m.G12
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.Env.PyErr_SetString(m, ak, ai+57674)
	a = m.M
	e = u
	goto a
q:
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < v {
		d = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
	al = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d = al
r:
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = m.G21
	if am == an {
		goto s
	}
	f = 0
	g = d
	A = -2147483648
	B = b + 8
t:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	h = Fn5617(m, g, B, A, q)
	a = m.M
	if f == q {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	G = 25
	if h == 0 {
		e = G
		goto a
	}
	H = Fn5759(m, l0, h, b+12)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if H == 1 {
		goto u
	}
	if H != 0 {
		e = G
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto g
s:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
v:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
w:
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
	f = p
	g = o
	A = 1
	B = b + 4
	goto t
u:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
p:
	as = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[64])))
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if R == 0 {
		goto x
	}
	au = m.T0[R].(func(*base.Module, int32, int32) int32)(m, j, Q)
	a = m.M
	c = au
y:
	S = 26
	if c == 0 {
		e = S
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
z:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	k = m.Env.PyObject_VectorcallMethod(m, ax, b+4, int32(-2147483647), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto e
	}
	s = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		X = s
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto e
	}
	X = W
A:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if k == 0 {
		e = S
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		goto b
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ac + 1
	goto b
x:
	av = m.Env.PyObject_GetAttr(m, j, Q)
	a = m.M
	c = av
	goto y
}
func Fn5842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	am = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[67])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 6530
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21920
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+104287, b)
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
	Fn5798(m, S+6424, 13, S+1149)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 6530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21920
	aj = m.G12
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+104287, b+32)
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
	ah = m.G60
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	e = Fn5791(m, ai, b+60, -2147483648)
	a = m.M
	if e == 0 {
		goto g
	}
	Fn5844(m, e, 0)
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
	Fn5798(m, I+6424, 14, I+1149)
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
	ab = Fn5843(m, l3, w, b+56, b+72, l2, g, aa+6530)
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
	W = Fn5843(m, l3, w, b+56, b+72, l2, g, V+6530)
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
func Fn5849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	am = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[67])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 47106
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21920
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+104287, b)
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
	Fn5798(m, S+47075, 16, S+1149)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 47106
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21920
	aj = m.G12
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+104287, b+32)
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
	ah = m.G60
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	e = Fn5791(m, ai, b+60, -2147483648)
	a = m.M
	if e == 0 {
		goto g
	}
	Fn5844(m, e, 0)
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
	Fn5798(m, I+47075, 17, I+1149)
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
	ab = Fn5843(m, l3, w, b+56, b+72, l2, g, aa+47106)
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
	W = Fn5843(m, l3, w, b+56, b+72, l2, g, V+47106)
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
func Fn5915(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[68])))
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
	ak = Fn5930(m, e)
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
	an = Fn5919(m, l0, H, l1, I)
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
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[68])))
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
func Fn5930(m *base.Module, l0 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[69])))
	if h != x {
		z = m.G1
		A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[68])))
		if h != A {
			C = m.G1
			D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[70])))
			if h != D {
				F = m.G1
				G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[71])))
				H = m.Env.PyObject_GetOptionalAttr(m, l0, G, b+8)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if d != 0 {
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
					n = 0
					o = Fn5893(m, d, b+8|4, -2147483648, n)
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
				e = Fn5915(m, E, b+8)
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
			B = Fn5915(m, l0, b+4)
			a = m.M
			c = B
		}
	} else {
		y = Fn5915(m, l0, b+4)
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
func Fn6084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G29
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G29
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G28
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G28
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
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
	R = m.G28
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
	W = m.G29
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
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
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
	Y = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G37
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+104678, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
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
	aw = m.G37
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G37
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G37
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G37
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+104678, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G29
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G28
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn6372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	at = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[72])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 6689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104833
	af = m.G12
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+104287, b)
	a = m.M
a:
	V = m.G1
	Fn6260(m, V+6594, 92, V+1307)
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
	Fn6260(m, S+6594, g, S+1307)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[73])))
	w = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[74])))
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
	Z = Fn6365(m, l3, l1+l2<<2, b+56, b+52, l2, p, Y+6689)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 6689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104833
	aa = m.G12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, i+104287, b+32)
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
	aj = m.G36
	e = Fn6267(m, aj, b+60, -2147483648)
	a = m.M
	if e == 0 {
		g = 94
		goto b
	}
	ak = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[75])))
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
	ao = m.G36
	f = Fn6267(m, ao, b+60, -2147483648)
	a = m.M
	if f == 0 {
		g = 95
		goto b
	}
	ap = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[76])))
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
func Fn6721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, af, b, f, ag, ah, u, ai, aj, ak, n, v, al, d, am, an int32
	var o, p, w, x, y, z, g, h, A, B, C, i, D, E, F, G int32
	var H, I, J, K, ao, j, L, N, O, q, ap, k, P, aq, ar, as int32
	var at, Q, au, R, av, aw, c, S, T, U, ax, ay, l, V, r, W int32
	var X, Y, Z, aa, s, ab, az, ac, e, aA, ad, aB, ae int32
	_ = as
	t = 0
	af = m.G0
	b = af - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ag {
	case 0:
		goto l
	case 1:
		goto m
	default:
		ae = t
	}
n:
	m.G0 = b + 16
	return ae
g:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = aB
	goto n
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6535(m, l0)
	a = m.M
	goto g
a:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aA == 0 {
		goto b
	}
	Fn6705(m, 0)
	a = m.M
	ad = m.G1
	Fn6522(m, ad+35618, e, ad+2465)
	a = m.M
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if k != 0 {
		goto o
	}
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 34070
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, P+57119, b)
	a = m.M
	e = 121
	goto a
m:
	if l2 != 0 {
		goto p
	}
	e = 120
	goto a
l:
	ah = m.G5
	if l2 == ah {
		goto q
	}
	u = 119
	if l2 == 0 {
		e = u
		goto a
	}
	ai = m.G1
	aj = m.G12
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.Env.PyErr_SetString(m, ak, ai+57674)
	a = m.M
	e = u
	goto a
q:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < v {
		d = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = al
r:
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = m.G21
	if am == an {
		goto s
	}
	g = 0
	h = d
	A = -2147483648
	B = b + 8
t:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	i = Fn6515(m, h, B, A)
	a = m.M
	if g == C {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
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
	H = 120
	if i == 0 {
		e = H
		goto a
	}
	I = Fn6702(m, l0, i, b+12)
	a = m.M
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
	if I == 1 {
		goto u
	}
	if I != 0 {
		e = H
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	q = ao
	goto c
s:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
v:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
w:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto j
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	g = p
	h = o
	A = 1
	B = b + 4
	goto t
u:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
p:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < O {
		q = l2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = O + 1
	q = l2
	goto c
o:
	at = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[77])))
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	R = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if R == 0 {
		goto x
	}
	av = m.T0[R].(func(*base.Module, int32, int32) int32)(m, k, Q)
	a = m.M
	c = av
y:
	S = 121
	if c == 0 {
		e = S
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
z:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	l = m.Env.PyObject_VectorcallMethod(m, ay, b+4, int32(-2147483647), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	r = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		X = r
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto f
	}
	X = W
A:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if l == 0 {
		e = S
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		ac = s
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ab + 1
	az = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ac = az
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	goto b
x:
	aw = m.Env.PyObject_GetAttr(m, k, Q)
	a = m.M
	c = aw
	goto y
}
func Fn7078(m *base.Module, l0 int32, l1 int32) int32 {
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
	ak = Fn7095(m, e)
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
	an = Fn7082(m, l0, H, l1, I)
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
func Fn7095(m *base.Module, l0 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[80])))
	if h != w {
		y = m.G1
		z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[79])))
		if h != z {
			B = m.G1
			C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[81])))
			if h != C {
				E = m.G1
				F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[82])))
				G = m.Env.PyObject_GetOptionalAttr(m, l0, F, b+8)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if d != 0 {
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
					n = Fn7091(m, d, b+8|4, -2147483648)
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
				e = Fn7078(m, D, b+8)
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
			A = Fn7078(m, l0, b+4)
			a = m.M
			c = A
		}
	} else {
		x = Fn7078(m, l0, b+4)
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
func Fn7391(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[83])))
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
	ak = Fn7407(m, e)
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
	an = Fn7395(m, l0, H, l1, I)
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
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[83])))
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
func Fn7407(m *base.Module, l0 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[84])))
	if h != w {
		y = m.G1
		z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[83])))
		if h != z {
			B = m.G1
			C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[85])))
			if h != C {
				E = m.G1
				F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[86])))
				G = m.Env.PyObject_GetOptionalAttr(m, l0, F, b+8)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if d != 0 {
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
					n = Fn7374(m, d, b+8|4, -2147483648)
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
				e = Fn7391(m, D, b+8)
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
			A = Fn7391(m, l0, b+4)
			a = m.M
			c = A
		}
	} else {
		x = Fn7391(m, l0, b+4)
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
func Fn7550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G29
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G29
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G28
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G28
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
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
	R = m.G28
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
	W = m.G29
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
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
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
	Y = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G37
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+104678, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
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
	aw = m.G37
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G37
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G37
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G37
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+104678, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G29
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G28
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn8368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, af, b, l, ag, ah, t, ai, aj, ak, n, u, al, d, am, an int32
	var o, p, v, w, x, y, f, g, z, A, B, h, C, D, E, F int32
	var G, H, I, J, q, K, L, i, N, O, ao, j, P, ap, aq, ar int32
	var as, Q, at, R, au, av, c, S, T, U, aw, ax, k, V, r, W int32
	var X, Y, Z, aa, ab, ac, ay, e, az, ad, aA, ae int32
	_ = ar
	s = 0
	af = m.G0
	b = af - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ag {
	case 0:
		goto m
	case 1:
		goto n
	default:
		ae = s
	}
o:
	m.G0 = b + 16
	return ae
f:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = aA
	goto o
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8118(m, l0)
	a = m.M
	goto f
a:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if az == 0 {
		goto b
	}
	Fn8346(m, 0)
	a = m.M
	ad = m.G1
	Fn8105(m, ad+35618, e, ad+1715)
	a = m.M
	goto b
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	j = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	if j != 0 {
		goto p
	}
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 34070
	ap = m.G13
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, P+57119, b)
	a = m.M
	e = 284
	goto a
n:
	if l2 != 0 {
		goto g
	}
	e = 283
	goto a
m:
	ah = m.G5
	if l2 == ah {
		goto q
	}
	t = 282
	if l2 == 0 {
		e = t
		goto a
	}
	ai = m.G1
	aj = m.G12
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.Env.PyErr_SetString(m, ak, ai+57674)
	a = m.M
	e = t
	goto a
q:
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		d = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
	al = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d = al
r:
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = m.G21
	if am == an {
		goto s
	}
	f = 0
	g = d
	z = -2147483648
	A = b + 8
t:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	h = Fn8096(m, g, A, z)
	a = m.M
	if f == B {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	G = 283
	if h == 0 {
		e = G
		goto a
	}
	H = Fn8345(m, l0, h, b+12)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if H == 1 {
		goto u
	}
	if H != 0 {
		e = G
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto g
s:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
v:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
w:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto k
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	f = p
	g = o
	z = 1
	A = b + 4
	goto t
u:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
p:
	as = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[87])))
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if R == 0 {
		goto x
	}
	au = m.T0[R].(func(*base.Module, int32, int32) int32)(m, j, Q)
	a = m.M
	c = au
y:
	S = 284
	if c == 0 {
		e = S
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
z:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	k = m.Env.PyObject_VectorcallMethod(m, ax, b+4, int32(-2147483647), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto e
	}
	r = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		X = r
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto e
	}
	X = W
A:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if k == 0 {
		e = S
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		goto b
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ac + 1
	goto b
x:
	av = m.Env.PyObject_GetAttr(m, j, Q)
	a = m.M
	c = av
	goto y
}
func Fn8443(m *base.Module) int32 {
	a := m.M
	var S, b, e, T, U, q, f, V, W, r, s, X, t, u, Y, v int32
	var g, Z, aa, w, h, ab, ac, x, y, ad, z, i, ae, af, A, B int32
	var ag, C, D, ah, E, j, ai, aj, F, d, ak, al, am, G, k, an int32
	var H, I, ao, J, l, ap, aq, K, c, ar, as, at, au, L, n, av int32
	var aw, N, ax, ay, O, o, P, p, az, Q, R int32
	var aA, aB, aC, aD int64
	S = m.G0
	b = S - 16
	m.G0 = b
	e = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91]))) = q
	if q == 0 {
		goto a
	}
	f = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[96]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[98]))) = v
	if v == 0 {
		goto a
	}
	g = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101]))) = w
	if w == 0 {
		goto a
	}
	h = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[105]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[109]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[111]))) = E
	if E == 0 {
		goto a
	}
	j = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	F = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	G = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114]))) = G
	if G == 0 {
		goto a
	}
	k = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	aA = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	H = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117]))) = H
	if H == 0 {
		goto a
	}
	I = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[119]))) = J
	if J == 0 {
		goto a
	}
	l = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[122]))) = K
	if K == 0 {
		goto a
	}
	c = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	L = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = L
	if L == 0 {
		goto a
	}
	n = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127]))) = N
	if N == 0 {
		goto a
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	ay = m.G1
	O = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[128]))) = O
	if O == 0 {
		goto a
	}
	o = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	P = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131]))) = P
	if P == 0 {
		goto a
	}
	p = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	aD = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	Q = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[134]))) = Q
	if Q != 0 {
		R = 0
		goto b
	}
a:
	R = -1
b:
	m.G0 = b + 16
	return R
}
func Fn8714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[136])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 20602
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21920
	ab = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, h+104287, b)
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
	Fn8478(m, W+20542, 191, W+2303)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 20602
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21920
	an = m.G12
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+104287, b+32)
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
	al = m.G60
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	I = 0
	e = Fn8476(m, am, b+60, -2147483648, I)
	a = m.M
	if e == I {
		goto g
	}
	J = 0
	Fn8513(m, e, J, J)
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
	Fn8478(m, N+20542, 192, N+2303)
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
	af = Fn8676(m, l3, y, b+56, t, b+72, l2, g, ae+20602, t)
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
	aa = Fn8676(m, l3, y, b+56, q, b+72, l2, g, Z+20602, q)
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
func Fn8754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, K, b, L, l, n, t, o, N, O, e, g, P, Q, R, h int32
	var u, c, S, v, T, w, U, i, V, W, X, x, y, Y, f, p int32
	var q, d, Z, aa, ab, z, A, r, B, C, D, E, F, G, j, H int32
	var I, J, k int32
	var ac int64
	_, _ = R, X
	s = 0
	K = m.G0
	b = K - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	L = m.G1
	ac = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	if l3 == s {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 19574
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 104833
	V = m.G12
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, i+104287, b)
	a = m.M
a:
	J = m.G1
	Fn8478(m, J+19510, 413, J+2303)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	p = 0
	if f == p {
		r = p
		goto d
	}
	q = 0
	d = m.Env.PyList_New(m, q)
	a = m.M
	if d == q {
		r = q
		goto d
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[104])))
	ab = m.Env.PyObject_GetOptionalAttr(m, f, aa, b+64)
	a = m.M
	if ab != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
m:
	C = d
n:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	j = C
o:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		k = j
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto c
p:
	Y = m.Env.PyObject_GetAttr(m, c, v)
	a = m.M
	f = Y
	goto g
q:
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
b:
	S = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[138])))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if w == 0 {
		goto p
	}
	U = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	f = U
	goto g
e:
	if l2 != 1 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = u + 1
	c = h
	goto b
f:
	o = 0
	N = m.G1
	O = Fn8676(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, N+19574, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O < o {
		goto q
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 19574
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 104833
	P = m.G12
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, g+104287, b+32)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
d:
	Fn8439(m, f)
	a = m.M
	Fn8439(m, r)
	a = m.M
	B = m.G1
	Fn8478(m, B+19510, 415, B+2303)
	a = m.M
	j = p
	goto o
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A != 0 {
		C = A
		goto n
	}
	r = d
	goto d
}
func Fn9355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G29
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G29
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G28
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G28
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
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
	R = m.G28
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
	W = m.G29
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
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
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
	Y = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G37
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+104678, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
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
	aw = m.G37
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G37
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G37
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G37
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+104678, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G29
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G28
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn9476(m *base.Module, l0 int32) int32 {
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
	v = m.Env.PyObject_GetAttrString(m, l0, aj+93962)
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
	l = m.Env.PyObject_GetAttrString(m, l0, an+80586)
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
	m.Env.PyErr_SetString(m, at, ar+93918)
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
	aJ = m.G41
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
	aG = m.G11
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[139])))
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
func Fn9623(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G29
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G29
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G28
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G28
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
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
	R = m.G28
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
	W = m.G29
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
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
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
	Y = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G37
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+104678, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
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
	aw = m.G37
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G37
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G37
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G37
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+104678, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G29
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G28
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn9802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G29
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G29
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G28
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G28
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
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
	R = m.G28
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
	W = m.G29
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
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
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
	Y = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G37
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+104678, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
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
	aw = m.G37
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G37
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G37
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G37
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+104678, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G29
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G28
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn9816(m *base.Module, l0 int32, l1 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[140])))
	o = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[141])))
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
	y = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[142])))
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
	at = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[140])))
	p = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[143])))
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
	az = m.G21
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
	k = Fn9646(m, j, J, K)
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
	aB = m.G21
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
	X = Fn9646(m, l, V, W)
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
	Fn9652(m, ah+30859, 366, ah+2501)
	a = m.M
	ai = 0
	goto v
m:
	w = m.Env.PyErr_Occurred(m)
	a = m.M
	if w == 0 {
		goto w
	}
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, w, an)
	a = m.M
	if ao == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	x = Fn9665(m, o)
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
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, D, aw)
	a = m.M
	if ax == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	E = Fn9665(m, p)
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
func Fn9817(m *base.Module, l0 int32, l1 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[140])))
	o = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[141])))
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
	y = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[144])))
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
	at = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[140])))
	p = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[143])))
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
	az = m.G21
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
	k = Fn9646(m, j, J, K)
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
	aB = m.G21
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
	X = Fn9646(m, l, V, W)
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
	Fn9652(m, ah+68865, 370, ah+2501)
	a = m.M
	ai = 0
	goto v
m:
	w = m.Env.PyErr_Occurred(m)
	a = m.M
	if w == 0 {
		goto w
	}
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, w, an)
	a = m.M
	if ao == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	x = Fn9665(m, o)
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
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, D, aw)
	a = m.M
	if ax == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	E = Fn9665(m, p)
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
func Fn9853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, Z, b, aa, s, t, B, ab, ac, f, i, ad, ae, af, j, C int32
	var d, ag, D, ah, E, ai, k, aj, ak, al, F, G, am, e, u, H int32
	var an, I, ao, J, ap, aq, c, K, L, ar, as, at, au, N, O, P int32
	var Q, R, v, av, aw, ax, ay, g, h, S, T, l, U, V, n, o int32
	var p, W, w, az, x, y, q, X, r, Y, z int32
	var aA int64
	_, _ = af, al
	A = 0
	Z = m.G0
	b = Z - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	aa = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	if l3 == A {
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 88729
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104833
	aj = m.G12
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+104287, b)
	a = m.M
a:
	Y = m.G1
	Fn9652(m, Y+88673, 813, Y+2501)
	a = m.M
	z = 0
h:
	m.G0 = b + 64
	return z
i:
	u = 814
	if e != 0 {
		goto o
	}
	H = 0
	n = H
	o = H
	p = u
b:
	Fn9627(m, n)
	a = m.M
	Fn9627(m, o)
	a = m.M
	W = m.G1
	Fn9652(m, W+88673, p, W+2501)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		z = 0
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	x = w
	y = az
	q = 0
p:
	if 1073741823 < y {
		r = q
		goto c
	}
	X = y + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	if X != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = q
c:
	z = r
	goto h
q:
	am = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	e = am
	goto i
r:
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
d:
	ag = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[146])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if E == 0 {
		goto q
	}
	ai = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	e = ai
	goto i
f:
	if l2 != 1 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = C + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	d = j
	goto d
g:
	ab = m.G1
	ac = Fn9778(m, l3, l1+l2<<2, b+56, b+52, l2, s, ab+88729)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac < 0 {
		goto r
	}
	if l2 != 0 {
		d = f
		goto d
	}
	if f != 0 {
		d = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 88729
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104833
	ad = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, i+104287, b+32)
	a = m.M
	goto a
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto g
o:
	an = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[147])))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if J == 0 {
		goto u
	}
	ap = m.T0[J].(func(*base.Module, int32, int32) int32)(m, e, I)
	a = m.M
	c = ap
v:
	if c != 0 {
		goto w
	}
	n = e
	o = 0
	p = u
	goto b
u:
	aq = m.Env.PyObject_GetAttr(m, e, I)
	a = m.M
	c = aq
	goto v
w:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ar = m.G9
	if c == ar {
		goto k
	}
	as = m.G10
	if c == as {
		goto k
	}
	at = m.G5
	if c != at {
		goto x
	}
k:
	au = m.G9
	P = base.B2i32(c == au)
y:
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
	if P == 0 {
		goto z
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	g = Fn9646(m, ay, b+60, -2147483647)
	a = m.M
	if g == v {
		l = v
		goto e
	}
	h = 0
	Fn9696(m, g, h, h)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		l = h
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = h
e:
	n = 0
	o = l
	p = 815
	goto b
x:
	N = 0
	O = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if O < N {
		n = N
		o = c
		p = u
		goto b
	}
	P = O
	goto y
z:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		r = d
		goto c
	}
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	x = d
	y = V
	q = d
	goto p
}
func Fn10039(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G29
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G29
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G28
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G28
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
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
	R = m.G28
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
	W = m.G29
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
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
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
	Y = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G37
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+104678, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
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
	aw = m.G37
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G37
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G37
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G37
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+104678, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G29
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G28
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn10196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[149])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 8487
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 104833
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, i+104287, b)
	a = m.M
a:
	W = m.G1
	Fn10080(m, W+8470, 170, W+2360)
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
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[151])))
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
	H = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[152])))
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
	Fn10080(m, T+8470, k, T+2360)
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
	u = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[150])))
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
	aa = Fn10172(m, l3, l1+l2<<2, b+56, p, b+52, l2, n, Z+8487, p)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 8487
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 104833
	ab = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, g+104287, b+32)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	N = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[154])))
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
func Fn10241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ao = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[149])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 43618
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104833
	ai = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+104287, b)
	a = m.M
a:
	X = m.G1
	Fn10080(m, X+43598, 433, X+2360)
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
	Fn10080(m, T+43598, 440, T+2360)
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
	y = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[155])))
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
	ab = Fn10172(m, l3, l1+l2<<2, b+56, r, b+52, l2, p, aa+43618, r)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 43618
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104833
	ac = m.G12
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+104287, b+32)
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
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[156])))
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
func Fn10295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aq = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[157])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 58117
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104833
	ai = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+104287, b)
	a = m.M
a:
	Y = m.G1
	Fn10080(m, Y+58107, 991, Y+2360)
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
	Fn10080(m, V+58107, 992, V+2360)
	a = m.M
	f = 0
	goto d
e:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = m.G21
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
	e = Fn10092(m, i, L, N)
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
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_GivenExceptionMatches(m, F, am)
	a = m.M
	if an == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
r:
	G = Fn10099(m, v)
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
	ag = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[158])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[159])))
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
	ac = Fn10172(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ab+58117, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 58117
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104833
	ad = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, k+104287, b+32)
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
func Fn10317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	as = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[149])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 37613
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104833
	af = m.G12
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+104287, b)
	a = m.M
a:
	V = m.G1
	Fn10080(m, V+37596, 1350, V+2360)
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
	ai = m.G42
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	v = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	f = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[163])))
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
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[164])))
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
	Fn10080(m, Q+37596, h, Q+2360)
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
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[160])))
	c = Fn10076(m, ae, s, s)
	a = m.M
	if c != 0 {
		goto m
	}
	B = m.G1
	Fn10080(m, B+37596, 1356, B+2360)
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
	Z = Fn10172(m, l3, l1+l2<<2, b+64, r, b+60, l2, p, Y+37613, r)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 37613
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	aa = m.G12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+104287, b+32)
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
	N = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[165])))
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
func Fn10319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	as = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[149])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 59355
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104833
	af = m.G12
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+104287, b)
	a = m.M
a:
	V = m.G1
	Fn10080(m, V+59338, 1372, V+2360)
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
	ai = m.G42
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	v = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	f = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[163])))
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
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[164])))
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
	Fn10080(m, Q+59338, h, Q+2360)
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
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[160])))
	c = Fn10076(m, ae, s, s)
	a = m.M
	if c != 0 {
		goto m
	}
	B = m.G1
	Fn10080(m, B+59338, 1378, B+2360)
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
	Z = Fn10172(m, l3, l1+l2<<2, b+64, r, b+60, l2, p, Y+59355, r)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 59355
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	aa = m.G12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+104287, b+32)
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
	N = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[167])))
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
func Fn10873(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G29
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G29
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G28
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G28
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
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
	R = m.G28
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
	W = m.G29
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
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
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
	Y = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G37
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+104678, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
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
	aw = m.G37
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G37
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G37
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G37
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+104678, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G29
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G28
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn10940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ap = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[168])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 19125
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104833
	ag = m.G12
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+104287, b)
	a = m.M
a:
	W = m.G1
	Fn10711(m, W+19112, 791, W+2414)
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
	Fn10711(m, T+19112, 793, T+2414)
	a = m.M
	i = 0
	goto i
d:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = m.G21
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
	h = Fn10701(m, g, J, K)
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
	ao = m.G35
	Q = Fn10701(m, ao, b+60, -2147483647)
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
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_GivenExceptionMatches(m, D, ak)
	a = m.M
	if al == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
r:
	E = Fn10718(m, t)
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
	ae = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[169])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[170])))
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
	aa = Fn10842(m, l3, l1+l2<<2, b+56, r, b+52, l2, p, Z+19125, r)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 19125
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104833
	ab = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, k+104287, b+32)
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
func Fn10987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[171])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 21961
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 104833
	ac = m.G12
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+104287, b+16)
	a = m.M
a:
	S = m.G1
	Fn10711(m, S+21948, 1390, S+2414)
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
	g = Fn10866(m, e, n, n)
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
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+61493, b)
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
	Fn10711(m, N+21948, 1394, N+2414)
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
	aa = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[173])))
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
	Fn10711(m, B+21948, 1393, B+2414)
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
	W = Fn10842(m, l3, l1+l2<<2, b+72, s, b+68, l2, q, V+21961, s)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j + 21961
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j + 104833
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+104287, b+48)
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
	Fn10711(m, H+21948, 1394, H+2414)
	a = m.M
	i = n
	goto i
p:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[174])))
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
func Fn11125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G29
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G29
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G28
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G28
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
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
	R = m.G28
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
	W = m.G29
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
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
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
	Y = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G37
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+104678, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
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
	aw = m.G37
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G37
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G37
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G37
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+104678, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G29
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G28
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn11219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11033(m, l0)
	a = m.M
	F = t
	goto h
a:
	Fn10992(m, e)
	a = m.M
	Fn10992(m, d)
	a = m.M
	s = 0
	Fn10992(m, s)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aW == s {
		t = s
		goto b
	}
	ar = m.G1
	Fn11220(m)
	a = m.M
	Fn11017(m, ar+26603, 526, ar+2551)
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
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[175])))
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
	aH = m.G23
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = Fn11044(m, U, aI)
	a = m.M
	if aJ != 0 {
		goto r
	}
	d = 0
	e = j
	goto a
f:
	aF = m.G32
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
	aw = m.G12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+27013)
	a = m.M
	E = u
	goto d
w:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 0 {
		G = m.G1
		*(*int32)(unsafe.Add(a, uint32(l))) = G + 97487
		ay = m.G38
		az = *(*int32)(unsafe.Add(a, uint32(ay)))
		aA = m.Env.PyErr_Format(m, az, G+7505, l)
		a = m.M
		H = 0
		d = H
		e = H
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aB = m.G32
	if n == aB {
		goto x
	}
	aC = m.G31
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
	ac = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[176])))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aP)+64))
	if ad == 0 {
		goto z
	}
	aQ = m.G1
	aR = m.Env.Py_EnterRecursiveCall(m, aQ+11065)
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
	aU = m.G19
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+43629)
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
func Fn12131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[177])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 94671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104833
	ag = m.G12
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+104287, b)
	a = m.M
a:
	V = m.G1
	Fn12032(m, V+94579, 93, V+2742)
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
	E = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[179])))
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
	Fn12011(m, p)
	a = m.M
	Fn12011(m, q)
	a = m.M
	Fn12011(m, r)
	a = m.M
	R = m.G1
	Fn12032(m, R+94579, 94, R+2742)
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
	A = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[178])))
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
	Z = Fn12116(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, Y+94671, w)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 94671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	aa = m.G12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+104287, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[178])))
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
	L = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[180])))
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
func Fn12135(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G29
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G29
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G28
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G28
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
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
	R = m.G28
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
	W = m.G29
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
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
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
	Y = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G37
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+104678, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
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
	aw = m.G37
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G37
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G37
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G37
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+104678, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G29
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G28
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn12444(m *base.Module) int32 {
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
	E = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	G = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[183])))
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	I = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
	q = Fn12458(m, b+28, b+32, G, H, I, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[186]))) = q
	if q == 0 {
		goto a
	}
	j = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183])))
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[189])))
	r = Fn12458(m, b+24, b+32, L, N, O, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193])))
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	s = Fn12458(m, b+20, b+32, S, T, U, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195]))) = s
	if s == 0 {
		goto a
	}
	e = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	t = Fn12458(m, b+16, b+32, ac, ad, ae, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205]))) = t
	if t == 0 {
		goto a
	}
	c = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	aP = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = base.I64_rotl(aQ, int64(32))
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[223])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[224])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	v = Fn12458(m, b+12, b+32, au, av, aw, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[226]))) = v
	if v == 0 {
		goto a
	}
	g = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[232])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[233])))
	w = Fn12458(m, b+8, b+32, aD, aE, aF, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[234]))) = w
	if w == 0 {
		goto a
	}
	f = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[240])))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[241])))
	x = Fn12458(m, b+4, b+32, aM, aN, aO, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[242]))) = x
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
func Fn12562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G29
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G29
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G28
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G28
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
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
	R = m.G28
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
	W = m.G29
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
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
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
	Y = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G37
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+104678, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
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
	aw = m.G37
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G37
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G37
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G37
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+104678, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G29
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G28
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
