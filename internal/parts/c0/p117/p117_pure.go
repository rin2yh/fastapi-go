//go:build !arm64 && !amd64

package p117

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p116"
	"unsafe"
)

func Fn566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, c, d, e, q, r, s, t, u, v, f, g, h, i int32
	var w int32
	var x, y, j, k, l, n int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G36
	if o != p {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b&1 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
	return l0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto e
	}
	h = g
f:
	i = base.I32_rem_s(h, l2)
	w = m.Env.PyLong_FromLong(m, i>>31&l2+i)
	a = m.M
	return w
a:
	return f
b:
	v = m.Env.PyNumber_Remainder(m, l0, l1)
	a = m.M
	f = v
	goto a
c:
	d = b & 2
	e = int32(uint32(b) >> 3)
	if e == 1 {
		goto d
	}
	if e != 2 {
		goto g
	}
	x = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	y = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	j = x<<30 | y
	if d != 0 {
		goto h
	}
	k = j
i:
	l = base.I64_extend_i32_u(l2)
	n = base.I64_rem_s(k, l)
	q = m.Env.PyLong_FromLongLong(m, n>>63&l+n)
	a = m.M
	return q
g:
	r = m.G36
	s = *(*int32)(unsafe.Add(a, uint32(r)+48))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return u
h:
	k = 0 - j
	goto i
e:
	h = 0 - g
	goto f
}
func Fn1099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, A, ak, k, B, s, C, t, D, al, am, u, E, v, F int32
	var l, an, ao, ap, aq, ar, G, w, x, H, as, I, J, y, f, g int32
	var at, au, av, aw, K, d, L, h, N, ax, ay, c, O, P, Q, R int32
	var az, aA, n, S, T, U, V, W, X, Y, aB, o, z, Z, e, aa int32
	var ab, ac, ad, i, p, aC, aD, aE, q, ae, af, r, ag, ah, ai, j int32
	var aF int64
	_, _ = ap, aE
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aF = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[1])))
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
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 83788
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+123345, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ai = m.G1
	Fn936(m, ai+83768, 78, ai+789)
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
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 83788
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30434
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+123345, b+32)
	a = m.M
	goto b
s:
	i = f + 2
	goto a
t:
	i = f + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
u:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, ay, b+56, int32(-2147483647), N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c != 0 {
		goto v
	}
	Q = m.G1
	Fn936(m, Q+83768, 79, Q+789)
	a = m.M
	e = 0
f:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if h == 0 {
		j = e
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		j = e
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = e
	goto d
l:
	G = (2 - l2) & 3
	if G == 0 {
		y = l2
		goto w
	}
	w = l2
	x = b + 72 + l2<<2
	H = G
x:
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if as == 0 {
		i = w
		goto a
	}
	I = w + 1
	J = H + -1
	if J != 0 {
		w = I
		x = x + 4
		H = J
		goto x
	}
	y = I
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = y
	g = b + 72 + y<<2
y:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if at == 0 {
		i = f
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if au != 0 {
		goto z
	}
	i = f + 1
	goto a
p:
	aq = m.G1
	ar = Fn1068(m, l3, B, b+56, b+72, l2, k, aq+83788)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto r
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
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	al = m.G1
	am = Fn1068(m, l3, B, b+56, b+72, l2, k, al+83788)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto i
z:
	av = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aw == 0 {
		goto t
	}
	K = f + 4
	if K != 2 {
		f = K
		g = g + 16
		goto y
	}
	goto e
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if n == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W <= 1073741823 {
		goto G
	}
	e = c
	goto f
o:
	if 1073741823 < z {
		e = o
		goto f
	}
	Z = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		e = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = o
	goto f
F:
	Y = m.G1
	Fn936(m, Y+83768, 80, Y+789)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	o = 0
	z = aB
	goto o
G:
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	o = c
	z = X
	goto o
}
func Fn1115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, A, ak, k, B, s, C, t, D, al, am, u, E, v, F int32
	var l, an, ao, ap, aq, ar, G, w, x, H, as, I, J, y, f, g int32
	var at, au, av, aw, K, d, L, h, N, ax, ay, c, O, P, Q, R int32
	var az, aA, n, S, T, U, V, W, X, Y, aB, o, z, Z, e, aa int32
	var ab, ac, ad, i, p, aC, aD, aE, q, ae, af, r, ag, ah, ai, j int32
	var aF int64
	_, _ = ap, aE
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aF = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[1])))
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
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 83747
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+123345, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ai = m.G1
	Fn936(m, ai+83727, 122, ai+789)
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
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 83747
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30434
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+123345, b+32)
	a = m.M
	goto b
s:
	i = f + 2
	goto a
t:
	i = f + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
u:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, ay, b+56, int32(-2147483647), N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c != 0 {
		goto v
	}
	Q = m.G1
	Fn936(m, Q+83727, 123, Q+789)
	a = m.M
	e = 0
f:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if h == 0 {
		j = e
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		j = e
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = e
	goto d
l:
	G = (2 - l2) & 3
	if G == 0 {
		y = l2
		goto w
	}
	w = l2
	x = b + 72 + l2<<2
	H = G
x:
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if as == 0 {
		i = w
		goto a
	}
	I = w + 1
	J = H + -1
	if J != 0 {
		w = I
		x = x + 4
		H = J
		goto x
	}
	y = I
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = y
	g = b + 72 + y<<2
y:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if at == 0 {
		i = f
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if au != 0 {
		goto z
	}
	i = f + 1
	goto a
p:
	aq = m.G1
	ar = Fn1068(m, l3, B, b+56, b+72, l2, k, aq+83747)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto r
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
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	al = m.G1
	am = Fn1068(m, l3, B, b+56, b+72, l2, k, al+83747)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto i
z:
	av = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aw == 0 {
		goto t
	}
	K = f + 4
	if K != 2 {
		f = K
		g = g + 16
		goto y
	}
	goto e
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if n == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W <= 1073741823 {
		goto G
	}
	e = c
	goto f
o:
	if 1073741823 < z {
		e = o
		goto f
	}
	Z = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		e = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = o
	goto f
F:
	Y = m.G1
	Fn936(m, Y+83727, 124, Y+789)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	o = 0
	z = aB
	goto o
G:
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	o = c
	z = X
	goto o
}
func Fn2151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, E, au, k, F, v, G, w, H, av, aw, x, I, y, J int32
	var l, ax, ay, az, aA, aB, K, z, A, L, aC, N, O, B, e, f int32
	var aD, aE, aF, aG, P, Q, n, C, D, R, aH, S, T, g, aI, aJ int32
	var U, V, W, X, c, Y, Z, aK, o, aL, aM, aa, aN, p, ab, ac int32
	var h, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, i, s int32
	var aO, aP, aQ, t, an, ao, u, ap, aq, ar, j int32
	var aR, as int64
	_, _, _ = az, aI, aQ
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 90818
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn2018(m, ar+90795, 182, ar+2191)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 90818
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, s+123345, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
e:
	Q = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[8])))
	if R < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aH != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[8]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+916132+T<<2)+880))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	as = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(g))) = as
	aI = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aK = m.G2
	o = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	p = Fn2138(m, aL, aK+1073, aM, c, aa, aa, aN)
	a = m.M
	if p == 0 {
		h = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		j = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		i = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD == 0 {
		i = e
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aE != 0 {
		goto z
	}
	i = e + 1
	goto a
o:
	aA = m.G1
	aB = Fn2128(m, l3, F, b+56, b+72, l2, k, aA+90818)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	av = m.G1
	aw = Fn2128(m, l3, F, b+56, b+72, l2, k, av+90818)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aF = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aG == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn2018(m, ad+90795, 182, ad+2191)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = h
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	U = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
	goto h
}
func Fn2895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 45672
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn2373(m, aq+45642, 133, aq+2299)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 45672
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[15])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[16])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[16]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+917812+T<<2)+3640))
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	p = Fn2885(m, aK, aJ+1372, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn2868(m, l3, F, b+56, b+72, l2, l, az+45672)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn2868(m, l3, F, b+56, b+72, l2, l, au+45672)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn2373(m, ac+45642, 133, ac+2299)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn2897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 115552
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn2373(m, aq+115522, 136, aq+2299)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 115552
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[22])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[23])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[23]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+917812+T<<2)+3676))
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	p = Fn2885(m, aK, aJ+1373, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn2868(m, l3, F, b+56, b+72, l2, l, az+115552)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn2868(m, l3, F, b+56, b+72, l2, l, au+115552)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn2373(m, ac+115522, 136, ac+2299)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn2899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 70611
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn2373(m, aq+70581, 139, aq+2299)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 70611
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[27])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[28])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[28]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+917812+T<<2)+3712))
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	p = Fn2885(m, aK, aJ+1374, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn2868(m, l3, F, b+56, b+72, l2, l, az+70611)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn2868(m, l3, F, b+56, b+72, l2, l, au+70611)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn2373(m, ac+70581, 139, ac+2299)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn2901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 70611
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn2373(m, aq+70581, 142, aq+2299)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 70611
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[32])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[33])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[33]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+917812+T<<2)+3748))
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	p = Fn2885(m, aK, aJ+1375, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn2868(m, l3, F, b+56, b+72, l2, l, az+70611)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn2868(m, l3, F, b+56, b+72, l2, l, au+70611)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn2373(m, ac+70581, 142, ac+2299)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn2903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 70611
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn2373(m, aq+70581, 145, aq+2299)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 70611
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[35])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[36])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[36]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+917812+T<<2)+3784))
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	p = Fn2885(m, aK, aJ+1376, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn2868(m, l3, F, b+56, b+72, l2, l, az+70611)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn2868(m, l3, F, b+56, b+72, l2, l, au+70611)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn2373(m, ac+70581, 145, ac+2299)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn2905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 28607
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn2373(m, aq+28577, 148, aq+2299)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 28607
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[40])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[41])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[41]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+917812+T<<2)+3820))
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	p = Fn2885(m, aK, aJ+1377, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn2868(m, l3, F, b+56, b+72, l2, l, az+28607)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn2868(m, l3, F, b+56, b+72, l2, l, au+28607)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn2373(m, ac+28577, 148, ac+2299)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn2907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 28607
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn2373(m, aq+28577, 153, aq+2299)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 28607
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[45])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[46])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[46]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+917812+T<<2)+3856))
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	p = Fn2885(m, aK, aJ+1378, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn2868(m, l3, F, b+56, b+72, l2, l, az+28607)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn2868(m, l3, F, b+56, b+72, l2, l, au+28607)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn2373(m, ac+28577, 153, ac+2299)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn2909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 28607
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn2373(m, aq+28577, 156, aq+2299)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 28607
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[48])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[49])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[49]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+917812+T<<2)+3892))
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	p = Fn2885(m, aK, aJ+1379, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn2868(m, l3, F, b+56, b+72, l2, l, az+28607)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn2868(m, l3, F, b+56, b+72, l2, l, au+28607)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn2373(m, ac+28577, 156, ac+2299)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn2992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 46871
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn2373(m, aq+46846, 654, aq+2299)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 46871
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[53])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[54])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[54]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+917812+T<<2)+uint32(_consts[55])))
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	p = Fn2885(m, aK, aJ+1401, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn2868(m, l3, F, b+56, b+72, l2, l, az+46871)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn2868(m, l3, F, b+56, b+72, l2, l, au+46871)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn2373(m, ac+46846, 654, ac+2299)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn4279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 35284
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn3995(m, aq+35245, 363, aq+2329)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 35284
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[61])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[62])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[62]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+929780+T<<2)+2604))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	p = Fn4219(m, aK, aJ+2450, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn4207(m, l3, F, b+56, b+72, l2, l, az+35284)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn4207(m, l3, F, b+56, b+72, l2, l, au+35284)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn3995(m, ac+35245, 363, ac+2329)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn5264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, E, av, l, F, v, G, w, H, aw, I, ax, x, J, y int32
	var K, n, ay, az, aA, aB, L, aC, N, z, A, O, aD, P, Q, B int32
	var e, f, aE, aF, aG, aH, R, S, o, C, D, T, aI, U, V, g int32
	var aJ, aK, W, X, Y, Z, c, aa, ab, aL, h, aM, aN, aO, aP, aQ int32
	var p, ac, ad, i, ae, af, ag, ah, ai, aj, d, q, ak, al, r, am int32
	var an, j, s, aR, aS, aT, t, ao, ap, u, aq, ar, as, k int32
	var aU, at int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 44407
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn5024(m, as+44373, 141, as+2224)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 44407
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	S = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[70])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[71])))
	if T < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[71]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+936884+V<<2)+1936))
	at = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(g))) = at
	aJ = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	p = Fn5250(m, aM, aL+3166, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		d = p
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		ai = p
		aj = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		k = d
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	O = N
x:
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD == 0 {
		j = z
		goto a
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto x
	}
	B = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	aB = m.G1
	L = 0
	aC = Fn5240(m, l3, F, b+56, b+72, l2, l, aB+44407, L)
	a = m.M
	if aC < L {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aw = m.G1
	I = 0
	ax = Fn5240(m, l3, F, b+56, b+72, l2, l, aw+44407, I)
	a = m.M
	if ax < I {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ai
	goto f
h:
	ae = m.G1
	Fn5024(m, ae+44373, 141, ae+2224)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		d = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 0
	if ag != 0 {
		d = ah
		goto f
	}
	ai = ah
	aj = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	W = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto h
}
func Fn5276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, s, ar, g, E, t, F, u, G, v, H, w, I, as, J int32
	var at, x, K, y, L, z, N, A, O, h, au, av, aw, ax, P, ay int32
	var Q, R, B, S, C, az, T, U, D, c, d, aA, aB, aC, aD, V int32
	var W, aE, X, aF, i, Y, Z, j, aa, ab, k, ac, ad, aG, l, ae int32
	var aH, af, aI, aJ, e, n, aK, aL, aM, o, ag, ah, p, ai, aj, q int32
	var ak, al, r, am, an, ao, f int32
	var ap, aN, aO int64
	_, _ = aw, aM
	aq = m.G0
	b = aq - 112
	m.G0 = b
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	s = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto l
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 91073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, h+123345, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	ao = m.G1
	Fn5024(m, ao+91039, 218, ao+2224)
	a = m.M
	f = 0
e:
	m.G0 = b + 112
	return f
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 91073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30434
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+123345, b+32)
	a = m.M
	goto c
t:
	e = d + 2
	goto a
u:
	e = d + 3
	goto a
b:
	aE = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < X {
		goto v
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = X + 1
v:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aG = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		f = aG
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	aH = m.G5
	if 1073741823 < ae {
		f = aH
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	aI = m.G5
	if af != 0 {
		f = aI
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aJ = m.G5
	f = aJ
	goto e
p:
	Q = 0
	R = (Q - l2) & 3
	if R == Q {
		D = l2
		goto w
	}
	B = b + 96 + l2<<2
	S = R
	C = l2
x:
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if az == 0 {
		e = C
		goto a
	}
	T = C + 1
	U = S + -1
	if U != 0 {
		B = B + 4
		S = U
		C = T
		goto x
	}
	D = T
w:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + D<<2
	d = D
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA == 0 {
		e = d
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aB != 0 {
		goto z
	}
	e = d + 1
	goto a
q:
	ax = m.G1
	P = 0
	ay = Fn5240(m, l3, E, b+64, b+96, l2, g, ax+91073, P)
	a = m.M
	if ay < P {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto b
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	as = m.G1
	J = 0
	at = Fn5240(m, l3, E, b+64, b+96, l2, g, as+91073, J)
	a = m.M
	if at < J {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	goto m
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	goto n
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	goto o
z:
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aC == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aD == 0 {
		goto u
	}
	V = 4
	W = d + V
	if W != V {
		c = c + 16
		d = W
		goto y
	}
	goto b
	goto b
}
func Fn5277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, s, ar, g, E, t, F, u, G, v, H, w, I, as, J int32
	var at, x, K, y, L, z, N, A, O, h, au, av, aw, ax, P, ay int32
	var Q, R, B, S, C, az, T, U, D, c, d, aA, aB, aC, aD, V int32
	var W, aE, X, aF, i, Y, Z, j, aa, ab, k, ac, ad, aG, l, ae int32
	var aH, af, aI, aJ, e, n, aK, aL, aM, o, ag, ah, p, ai, aj, q int32
	var ak, al, r, am, an, ao, f int32
	var ap, aN, aO int64
	_, _ = aw, aM
	aq = m.G0
	b = aq - 112
	m.G0 = b
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	s = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto l
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 91129
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, h+123345, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	ao = m.G1
	Fn5024(m, ao+91095, 228, ao+2224)
	a = m.M
	f = 0
e:
	m.G0 = b + 112
	return f
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 91129
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30434
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+123345, b+32)
	a = m.M
	goto c
t:
	e = d + 2
	goto a
u:
	e = d + 3
	goto a
b:
	aE = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < X {
		goto v
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = X + 1
v:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aG = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		f = aG
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	aH = m.G5
	if 1073741823 < ae {
		f = aH
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	aI = m.G5
	if af != 0 {
		f = aI
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aJ = m.G5
	f = aJ
	goto e
p:
	Q = 0
	R = (Q - l2) & 3
	if R == Q {
		D = l2
		goto w
	}
	B = b + 96 + l2<<2
	S = R
	C = l2
x:
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if az == 0 {
		e = C
		goto a
	}
	T = C + 1
	U = S + -1
	if U != 0 {
		B = B + 4
		S = U
		C = T
		goto x
	}
	D = T
w:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + D<<2
	d = D
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA == 0 {
		e = d
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aB != 0 {
		goto z
	}
	e = d + 1
	goto a
q:
	ax = m.G1
	P = 0
	ay = Fn5240(m, l3, E, b+64, b+96, l2, g, ax+91129, P)
	a = m.M
	if ay < P {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto b
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	as = m.G1
	J = 0
	at = Fn5240(m, l3, E, b+64, b+96, l2, g, as+91129, J)
	a = m.M
	if at < J {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	goto m
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	goto n
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	goto o
z:
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aC == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aD == 0 {
		goto u
	}
	V = 4
	W = d + V
	if W != V {
		c = c + 16
		d = W
		goto y
	}
	goto b
	goto b
}
func Fn5278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, s, ar, g, E, t, F, u, G, v, H, w, I, as, J int32
	var at, x, K, y, L, z, N, A, O, h, au, av, aw, ax, P, ay int32
	var Q, R, B, S, C, az, T, U, D, c, d, aA, aB, aC, aD, V int32
	var W, aE, X, aF, i, Y, Z, j, aa, ab, k, ac, ad, aG, l, ae int32
	var aH, af, aI, aJ, e, n, aK, aL, aM, o, ag, ah, p, ai, aj, q int32
	var ak, al, r, am, an, ao, f int32
	var ap, aN, aO int64
	_, _ = aw, aM
	aq = m.G0
	b = aq - 112
	m.G0 = b
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	s = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto l
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 49298
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, h+123345, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	ao = m.G1
	Fn5024(m, ao+49264, 238, ao+2224)
	a = m.M
	f = 0
e:
	m.G0 = b + 112
	return f
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 49298
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30434
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+123345, b+32)
	a = m.M
	goto c
t:
	e = d + 2
	goto a
u:
	e = d + 3
	goto a
b:
	aE = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < X {
		goto v
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = X + 1
v:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aG = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		f = aG
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	aH = m.G5
	if 1073741823 < ae {
		f = aH
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	aI = m.G5
	if af != 0 {
		f = aI
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aJ = m.G5
	f = aJ
	goto e
p:
	Q = 0
	R = (Q - l2) & 3
	if R == Q {
		D = l2
		goto w
	}
	B = b + 96 + l2<<2
	S = R
	C = l2
x:
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if az == 0 {
		e = C
		goto a
	}
	T = C + 1
	U = S + -1
	if U != 0 {
		B = B + 4
		S = U
		C = T
		goto x
	}
	D = T
w:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + D<<2
	d = D
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA == 0 {
		e = d
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aB != 0 {
		goto z
	}
	e = d + 1
	goto a
q:
	ax = m.G1
	P = 0
	ay = Fn5240(m, l3, E, b+64, b+96, l2, g, ax+49298, P)
	a = m.M
	if ay < P {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto b
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	as = m.G1
	J = 0
	at = Fn5240(m, l3, E, b+64, b+96, l2, g, as+49298, J)
	a = m.M
	if at < J {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	goto m
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	goto n
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	goto o
z:
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aC == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aD == 0 {
		goto u
	}
	V = 4
	W = d + V
	if W != V {
		c = c + 16
		d = W
		goto y
	}
	goto b
	goto b
}
func Fn5300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, E, av, l, F, v, G, w, H, aw, I, ax, x, J, y int32
	var K, n, ay, az, aA, aB, L, aC, N, z, A, O, aD, P, Q, B int32
	var e, f, aE, aF, aG, aH, R, S, o, C, D, T, aI, U, V, g int32
	var aJ, aK, W, X, Y, Z, c, aa, ab, aL, h, aM, aN, aO, aP, aQ int32
	var p, ac, ad, i, ae, af, ag, ah, ai, aj, d, q, ak, al, r, am int32
	var an, j, s, aR, aS, aT, t, ao, ap, u, aq, ar, as, k int32
	var aU, at int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 81847
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn5024(m, as+81813, 361, as+2224)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 81847
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	S = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[82])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[83])))
	if T < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[83]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+936884+V<<2)+2332))
	at = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(g))) = at
	aJ = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	p = Fn5250(m, aM, aL+3177, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		d = p
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		ai = p
		aj = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		k = d
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	O = N
x:
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD == 0 {
		j = z
		goto a
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto x
	}
	B = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	aB = m.G1
	L = 0
	aC = Fn5240(m, l3, F, b+56, b+72, l2, l, aB+81847, L)
	a = m.M
	if aC < L {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aw = m.G1
	I = 0
	ax = Fn5240(m, l3, F, b+56, b+72, l2, l, aw+81847, I)
	a = m.M
	if ax < I {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ai
	goto f
h:
	ae = m.G1
	Fn5024(m, ae+81813, 361, ae+2224)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		d = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 0
	if ag != 0 {
		d = ah
		goto f
	}
	ai = ah
	aj = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	W = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto h
}
func Fn5302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, E, av, l, F, v, G, w, H, aw, I, ax, x, J, y int32
	var K, n, ay, az, aA, aB, L, aC, N, z, A, O, aD, P, Q, B int32
	var e, f, aE, aF, aG, aH, R, S, o, C, D, T, aI, U, V, g int32
	var aJ, aK, W, X, Y, Z, c, aa, ab, aL, h, aM, aN, aO, aP, aQ int32
	var p, ac, ad, i, ae, af, ag, ah, ai, aj, d, q, ak, al, r, am int32
	var an, j, s, aR, aS, aT, t, ao, ap, u, aq, ar, as, k int32
	var aU, at int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 81185
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn5024(m, as+81151, 366, as+2224)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 81185
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	S = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[87])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[88])))
	if T < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[88]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+936884+V<<2)+2368))
	at = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(g))) = at
	aJ = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	p = Fn5250(m, aM, aL+3178, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		d = p
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		ai = p
		aj = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		k = d
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	O = N
x:
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD == 0 {
		j = z
		goto a
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto x
	}
	B = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	aB = m.G1
	L = 0
	aC = Fn5240(m, l3, F, b+56, b+72, l2, l, aB+81185, L)
	a = m.M
	if aC < L {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aw = m.G1
	I = 0
	ax = Fn5240(m, l3, F, b+56, b+72, l2, l, aw+81185, I)
	a = m.M
	if ax < I {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ai
	goto f
h:
	ae = m.G1
	Fn5024(m, ae+81151, 366, ae+2224)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		d = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 0
	if ag != 0 {
		d = ah
		goto f
	}
	ai = ah
	aj = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	W = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto h
}
func Fn5305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, E, av, l, F, v, G, w, H, aw, I, ax, x, J, y int32
	var K, n, ay, az, aA, aB, L, aC, N, z, A, O, aD, P, Q, B int32
	var e, f, aE, aF, aG, aH, R, S, o, C, D, T, aI, U, V, g int32
	var aJ, aK, W, X, Y, Z, c, aa, ab, aL, h, aM, aN, aO, aP, aQ int32
	var p, ac, ad, i, ae, af, ag, ah, ai, aj, d, q, ak, al, r, am int32
	var an, j, s, aR, aS, aT, t, ao, ap, u, aq, ar, as, k int32
	var aU, at int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 15257
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn5024(m, as+15223, 376, as+2224)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 15257
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	S = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[94])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[95])))
	if T < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[95]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+936884+V<<2)+2404))
	at = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(g))) = at
	aJ = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	p = Fn5250(m, aM, aL+3179, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		d = p
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		ai = p
		aj = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		k = d
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	O = N
x:
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD == 0 {
		j = z
		goto a
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto x
	}
	B = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	aB = m.G1
	L = 0
	aC = Fn5240(m, l3, F, b+56, b+72, l2, l, aB+15257, L)
	a = m.M
	if aC < L {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aw = m.G1
	I = 0
	ax = Fn5240(m, l3, F, b+56, b+72, l2, l, aw+15257, I)
	a = m.M
	if ax < I {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ai
	goto f
h:
	ae = m.G1
	Fn5024(m, ae+15223, 376, ae+2224)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		d = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 0
	if ag != 0 {
		d = ah
		goto f
	}
	ai = ah
	aj = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	W = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto h
}
func Fn5307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, E, av, l, F, v, G, w, H, aw, I, ax, x, J, y int32
	var K, n, ay, az, aA, aB, L, aC, N, z, A, O, aD, P, Q, B int32
	var e, f, aE, aF, aG, aH, R, S, o, C, D, T, aI, U, V, g int32
	var aJ, aK, W, X, Y, Z, c, aa, ab, aL, h, aM, aN, aO, aP, aQ int32
	var p, ac, ad, i, ae, af, ag, ah, ai, aj, d, q, ak, al, r, am int32
	var an, j, s, aR, aS, aT, t, ao, ap, u, aq, ar, as, k int32
	var aU, at int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 17586
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn5024(m, as+17552, 381, as+2224)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 17586
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	S = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[99])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[100])))
	if T < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[100]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+936884+V<<2)+2440))
	at = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(g))) = at
	aJ = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	p = Fn5250(m, aM, aL+3180, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		d = p
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		ai = p
		aj = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		k = d
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	O = N
x:
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD == 0 {
		j = z
		goto a
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto x
	}
	B = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	aB = m.G1
	L = 0
	aC = Fn5240(m, l3, F, b+56, b+72, l2, l, aB+17586, L)
	a = m.M
	if aC < L {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aw = m.G1
	I = 0
	ax = Fn5240(m, l3, F, b+56, b+72, l2, l, aw+17586, I)
	a = m.M
	if ax < I {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ai
	goto f
h:
	ae = m.G1
	Fn5024(m, ae+17552, 381, ae+2224)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		d = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 0
	if ag != 0 {
		d = ah
		goto f
	}
	ai = ah
	aj = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	W = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto h
}
func Fn5309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, E, av, l, F, v, G, w, H, aw, I, ax, x, J, y int32
	var K, n, ay, az, aA, aB, L, aC, N, z, A, O, aD, P, Q, B int32
	var e, f, aE, aF, aG, aH, R, S, o, C, D, T, aI, U, V, g int32
	var aJ, aK, W, X, Y, Z, c, aa, ab, aL, h, aM, aN, aO, aP, aQ int32
	var p, ac, ad, i, ae, af, ag, ah, ai, aj, d, q, ak, al, r, am int32
	var an, j, s, aR, aS, aT, t, ao, ap, u, aq, ar, as, k int32
	var aU, at int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 17466
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn5024(m, as+17432, 386, as+2224)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 17466
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	S = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[104])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[105])))
	if T < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[105]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+936884+V<<2)+2476))
	at = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(g))) = at
	aJ = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	p = Fn5250(m, aM, aL+3181, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		d = p
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		ai = p
		aj = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		k = d
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	O = N
x:
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD == 0 {
		j = z
		goto a
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto x
	}
	B = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	aB = m.G1
	L = 0
	aC = Fn5240(m, l3, F, b+56, b+72, l2, l, aB+17466, L)
	a = m.M
	if aC < L {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aw = m.G1
	I = 0
	ax = Fn5240(m, l3, F, b+56, b+72, l2, l, aw+17466, I)
	a = m.M
	if ax < I {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ai
	goto f
h:
	ae = m.G1
	Fn5024(m, ae+17432, 386, ae+2224)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		d = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 0
	if ag != 0 {
		d = ah
		goto f
	}
	ai = ah
	aj = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	W = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto h
}
func Fn5311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, E, av, l, F, v, G, w, H, aw, I, ax, x, J, y int32
	var K, n, ay, az, aA, aB, L, aC, N, z, A, O, aD, P, Q, B int32
	var e, f, aE, aF, aG, aH, R, S, o, C, D, T, aI, U, V, g int32
	var aJ, aK, W, X, Y, Z, c, aa, ab, aL, h, aM, aN, aO, aP, aQ int32
	var p, ac, ad, i, ae, af, ag, ah, ai, aj, d, q, ak, al, r, am int32
	var an, j, s, aR, aS, aT, t, ao, ap, u, aq, ar, as, k int32
	var aU, at int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 15371
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn5024(m, as+15337, 391, as+2224)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 15371
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	S = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[109])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[110])))
	if T < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[110]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+936884+V<<2)+2512))
	at = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(g))) = at
	aJ = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	p = Fn5250(m, aM, aL+3182, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		d = p
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		ai = p
		aj = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		k = d
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	O = N
x:
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD == 0 {
		j = z
		goto a
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto x
	}
	B = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	aB = m.G1
	L = 0
	aC = Fn5240(m, l3, F, b+56, b+72, l2, l, aB+15371, L)
	a = m.M
	if aC < L {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aw = m.G1
	I = 0
	ax = Fn5240(m, l3, F, b+56, b+72, l2, l, aw+15371, I)
	a = m.M
	if ax < I {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ai
	goto f
h:
	ae = m.G1
	Fn5024(m, ae+15337, 391, ae+2224)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		d = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 0
	if ag != 0 {
		d = ah
		goto f
	}
	ai = ah
	aj = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	W = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto h
}
func Fn5313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, E, av, l, F, v, G, w, H, aw, I, ax, x, J, y int32
	var K, n, ay, az, aA, aB, L, aC, N, z, A, O, aD, P, Q, B int32
	var e, f, aE, aF, aG, aH, R, S, o, C, D, T, aI, U, V, g int32
	var aJ, aK, W, X, Y, Z, c, aa, ab, aL, h, aM, aN, aO, aP, aQ int32
	var p, ac, ad, i, ae, af, ag, ah, ai, aj, d, q, ak, al, r, am int32
	var an, j, s, aR, aS, aT, t, ao, ap, u, aq, ar, as, k int32
	var aU, at int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 15702
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn5024(m, as+15668, 396, as+2224)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 15702
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	S = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[114])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[115])))
	if T < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[115]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+936884+V<<2)+2548))
	at = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(g))) = at
	aJ = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	p = Fn5250(m, aM, aL+3183, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		d = p
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		ai = p
		aj = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		k = d
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	O = N
x:
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD == 0 {
		j = z
		goto a
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto x
	}
	B = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	aB = m.G1
	L = 0
	aC = Fn5240(m, l3, F, b+56, b+72, l2, l, aB+15702, L)
	a = m.M
	if aC < L {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aw = m.G1
	I = 0
	ax = Fn5240(m, l3, F, b+56, b+72, l2, l, aw+15702, I)
	a = m.M
	if ax < I {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ai
	goto f
h:
	ae = m.G1
	Fn5024(m, ae+15668, 396, ae+2224)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		d = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 0
	if ag != 0 {
		d = ah
		goto f
	}
	ai = ah
	aj = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	W = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto h
}
func Fn5315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, E, av, l, F, v, G, w, H, aw, I, ax, x, J, y int32
	var K, n, ay, az, aA, aB, L, aC, N, z, A, O, aD, P, Q, B int32
	var e, f, aE, aF, aG, aH, R, S, o, C, D, T, aI, U, V, g int32
	var aJ, aK, W, X, Y, Z, c, aa, ab, aL, h, aM, aN, aO, aP, aQ int32
	var p, ac, ad, i, ae, af, ag, ah, ai, aj, d, q, ak, al, r, am int32
	var an, j, s, aR, aS, aT, t, ao, ap, u, aq, ar, as, k int32
	var aU, at int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 16656
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn5024(m, as+16622, 401, as+2224)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 16656
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	S = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[119])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[120])))
	if T < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[120]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+936884+V<<2)+2584))
	at = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(g))) = at
	aJ = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	p = Fn5250(m, aM, aL+3184, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		d = p
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		ai = p
		aj = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		k = d
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	O = N
x:
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD == 0 {
		j = z
		goto a
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto x
	}
	B = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	aB = m.G1
	L = 0
	aC = Fn5240(m, l3, F, b+56, b+72, l2, l, aB+16656, L)
	a = m.M
	if aC < L {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aw = m.G1
	I = 0
	ax = Fn5240(m, l3, F, b+56, b+72, l2, l, aw+16656, I)
	a = m.M
	if ax < I {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ai
	goto f
h:
	ae = m.G1
	Fn5024(m, ae+16622, 401, ae+2224)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		d = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 0
	if ag != 0 {
		d = ah
		goto f
	}
	ai = ah
	aj = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	W = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto h
}
func Fn5317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, E, av, l, F, v, G, w, H, aw, I, ax, x, J, y int32
	var K, n, ay, az, aA, aB, L, aC, N, z, A, O, aD, P, Q, B int32
	var e, f, aE, aF, aG, aH, R, S, o, C, D, T, aI, U, V, g int32
	var aJ, aK, W, X, Y, Z, c, aa, ab, aL, h, aM, aN, aO, aP, aQ int32
	var p, ac, ad, i, ae, af, ag, ah, ai, aj, d, q, ak, al, r, am int32
	var an, j, s, aR, aS, aT, t, ao, ap, u, aq, ar, as, k int32
	var aU, at int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 17189
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn5024(m, as+17155, 406, as+2224)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 17189
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	S = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[124])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[125])))
	if T < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[125]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+936884+V<<2)+2620))
	at = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(g))) = at
	aJ = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	p = Fn5250(m, aM, aL+3185, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		d = p
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		ai = p
		aj = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		k = d
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	O = N
x:
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD == 0 {
		j = z
		goto a
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto x
	}
	B = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	aB = m.G1
	L = 0
	aC = Fn5240(m, l3, F, b+56, b+72, l2, l, aB+17189, L)
	a = m.M
	if aC < L {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aw = m.G1
	I = 0
	ax = Fn5240(m, l3, F, b+56, b+72, l2, l, aw+17189, I)
	a = m.M
	if ax < I {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ai
	goto f
h:
	ae = m.G1
	Fn5024(m, ae+17155, 406, ae+2224)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		d = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 0
	if ag != 0 {
		d = ah
		goto f
	}
	ai = ah
	aj = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	W = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto h
}
func Fn5693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 16541
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn5495(m, aq+16509, 187, aq+1056)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 16541
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[131])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[132])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[132]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+940180+T<<2)+1256))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	p = Fn5695(m, aK, aJ+3477, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn5665(m, l3, F, b+56, b+72, l2, l, az+16541)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn5665(m, l3, F, b+56, b+72, l2, l, au+16541)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn5495(m, ac+16509, 187, ac+1056)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn5699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 16541
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn5495(m, aq+16461, 204, aq+1056)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 16541
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[138])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[139])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[139]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+940180+T<<2)+1292))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	p = Fn5695(m, aK, aJ+3478, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn5665(m, l3, F, b+56, b+72, l2, l, az+16541)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn5665(m, l3, F, b+56, b+72, l2, l, au+16541)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn5495(m, ac+16461, 204, ac+1056)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn5705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 16541
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn5495(m, aq+16415, 249, aq+1056)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 16541
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[142])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[143])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[143]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+940180+T<<2)+1400))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	p = Fn5695(m, aK, aJ+3481, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn5665(m, l3, F, b+56, b+72, l2, l, az+16541)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn5665(m, l3, F, b+56, b+72, l2, l, au+16541)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn5495(m, ac+16415, 249, ac+1056)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn5711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 16541
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn5495(m, aq+16374, 293, aq+1056)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 16541
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[146])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[147])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[147]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+940180+T<<2)+1508))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	p = Fn5695(m, aK, aJ+3484, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn5665(m, l3, F, b+56, b+72, l2, l, az+16541)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn5665(m, l3, F, b+56, b+72, l2, l, au+16541)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn5495(m, ac+16374, 293, ac+1056)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn5715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 16541
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn5495(m, aq+16324, 323, aq+1056)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 16541
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[150])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[151])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[151]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+940180+T<<2)+1580))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	p = Fn5695(m, aK, aJ+3486, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn5665(m, l3, F, b+56, b+72, l2, l, az+16541)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn5665(m, l3, F, b+56, b+72, l2, l, au+16541)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn5495(m, ac+16324, 323, ac+1056)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn5717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 16541
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn5495(m, aq+16274, 352, aq+1056)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 16541
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[154])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[155])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[155]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+940180+T<<2)+1616))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	p = Fn5695(m, aK, aJ+3487, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn5665(m, l3, F, b+56, b+72, l2, l, az+16541)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn5665(m, l3, F, b+56, b+72, l2, l, au+16541)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn5495(m, ac+16274, 352, ac+1056)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn5721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 16541
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn5495(m, aq+16215, 382, aq+1056)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 16541
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[158])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[159])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[159]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+940180+T<<2)+1688))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	p = Fn5695(m, aK, aJ+3489, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn5665(m, l3, F, b+56, b+72, l2, l, az+16541)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn5665(m, l3, F, b+56, b+72, l2, l, au+16541)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn5495(m, ac+16215, 382, ac+1056)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn6281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, s, ap, g, E, t, F, u, G, v, H, w, I, aq, ar int32
	var x, J, y, K, z, L, A, N, h, as, at, au, av, aw, O, P int32
	var B, Q, C, ax, R, S, D, c, d, ay, az, aA, aB, T, U, aC int32
	var V, aD, i, W, X, j, Y, Z, k, aa, ab, aE, l, ac, aF, ad int32
	var aG, aH, e, n, aI, aJ, aK, o, ae, af, p, ag, ah, q, ai, aj int32
	var r, ak, al, am, f int32
	var an, aL, aM int64
	_, _ = au, aK
	ao = m.G0
	b = ao - 112
	m.G0 = b
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	s = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	aL = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto l
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 98671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, h+123345, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	am = m.G1
	Fn6236(m, am+98030, 26, am+2521)
	a = m.M
	f = 0
e:
	m.G0 = b + 112
	return f
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 98671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30434
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, n+123345, b+32)
	a = m.M
	goto c
t:
	e = d + 2
	goto a
u:
	e = d + 3
	goto a
b:
	aC = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < V {
		goto v
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = V + 1
v:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aE = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		f = aE
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	aF = m.G5
	if 1073741823 < ac {
		f = aF
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	aG = m.G5
	if ad != 0 {
		f = aG
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aH = m.G5
	f = aH
	goto e
p:
	O = 0
	P = (O - l2) & 3
	if P == O {
		D = l2
		goto w
	}
	B = b + 96 + l2<<2
	Q = P
	C = l2
x:
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	if ax == 0 {
		e = C
		goto a
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		B = B + 4
		Q = S
		C = R
		goto x
	}
	D = R
w:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + D<<2
	d = D
y:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay == 0 {
		e = d
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if az != 0 {
		goto z
	}
	e = d + 1
	goto a
q:
	av = m.G1
	aw = Fn6276(m, l3, E, b+64, b+96, l2, g, av+98671)
	a = m.M
	if aw < 0 {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto b
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	aq = m.G1
	ar = Fn6276(m, l3, E, b+64, b+96, l2, g, aq+98671)
	a = m.M
	if ar < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	goto m
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	goto n
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	goto o
z:
	aA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aA == 0 {
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aB == 0 {
		goto u
	}
	T = 4
	U = d + T
	if U != T {
		c = c + 16
		d = U
		goto y
	}
	goto b
	goto b
}
func Fn6490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, an, b, C, k, D, r, E, s, F, t, G, ao, ap, u, H int32
	var v, I, w, J, l, aq, ar, as, at, au, K, L, x, y, av, z int32
	var A, d, e, aw, ax, ay, az, N, aA, O, f, g, c, aB, P, aC int32
	var aD, Q, R, aE, S, aF, T, aG, aH, U, V, W, X, Y, Z, h int32
	var aa, ab, ac, ad, ae, af, i, n, aI, aJ, aK, o, ag, ah, p, ai int32
	var aj, q, ak, al, am, j int32
	var aL, aM int64
	_, _ = as, aK
	B = 0
	an = m.G0
	b = an - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == B {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+123345, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	am = m.G1
	Fn6319(m, am+101024, 132, am+2770)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30434
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, n+123345, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
t:
	i = l2 + y
	goto a
e:
	aA = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[167])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aB)+76))
	if P == 0 {
		goto u
	}
	aC = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, g)
	a = m.M
	Q = aC
v:
	R = 0
	if R <= Q {
		goto w
	}
	Y = 135
x:
	Z = m.G1
	Fn6319(m, Z+101024, Y, Z+2770)
	a = m.M
	h = R
l:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		j = h
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		j = h
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
n:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto y
	}
	x = b + 80 + l2<<2
	y = 0
z:
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if av == 0 {
		goto t
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto z
	}
	A = l2 + z
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + A<<2
	e = A
A:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw == 0 {
		i = e
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ax != 0 {
		goto B
	}
	i = e + 1
	goto a
o:
	at = m.G1
	au = Fn6475(m, l3, D, b+64, b+80, l2, k, at+103078)
	a = m.M
	if au < 0 {
		goto b
	}
	goto n
i:
	if l2 != 3 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ao = m.G1
	ap = Fn6475(m, l3, D, b+64, b+80, l2, k, ao+103078)
	a = m.M
	if ap < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto n
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto k
B:
	ay = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ay == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if az == 0 {
		goto s
	}
	N = e + 4
	if N != 3 {
		d = d + 16
		e = N
		goto A
	}
	goto e
u:
	aD = m.Env.PyObject_SetAttr(m, c, O, g)
	a = m.M
	Q = aD
	goto v
w:
	aE = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[168])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aF)+76))
	if T == 0 {
		goto I
	}
	aG = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, f)
	a = m.M
	U = aG
J:
	if 0 <= U {
		goto K
	}
	Y = 136
	goto x
I:
	aH = m.Env.PyObject_SetAttr(m, c, S, f)
	a = m.M
	U = aH
	goto J
K:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto l
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
	goto l
}
func Fn6777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, au, b, av, t, u, F, v, G, w, H, x, aw, ax, ay, h int32
	var az, aA, aB, i, I, J, y, K, z, L, A, N, O, j, B, C int32
	var D, P, aC, Q, R, e, aD, k, aE, aF, aG, l, S, T, n, U int32
	var V, W, aH, X, Y, Z, aa, c, ab, ac, ad, aI, o, aJ, aK, ae int32
	var aL, p, af, ag, f, ah, ai, aj, ak, al, am, d, q, an, ao, r int32
	var ap, aq, s, ar, as, g int32
	var aM, at int64
	_, _, _ = aB, aD, aG
	E = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	av = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	if l3 == E {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto k
	}
	switch l2 + -2 {
	case 0:
		goto l
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 83618
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30434
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, k+123345, b)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if l == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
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
	W = m.G1
	Fn6585(m, W+83602, 327, W+1532)
	a = m.M
	g = 0
c:
	m.G0 = b + 80
	return g
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		g = d
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		g = d
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		g = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = d
	goto c
m:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	d = am
	goto a
i:
	ah = m.G1
	Fn6585(m, ah+83602, 327, ah+1532)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		d = 0
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	ak = 0
	if aj != 0 {
		d = ak
		goto a
	}
	al = f
	am = ak
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
r:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ac {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ac + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
t:
	aI = m.G2
	o = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[172])))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174])))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	p = Fn6732(m, aJ, aI+4159, aK, c, ae, ae, aL)
	a = m.M
	if p == 0 {
		f = c
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		d = p
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag == 0 {
		al = c
		am = p
		goto m
	}
	d = p
	goto a
o:
	aH = *(*int32)(unsafe.Add(a, uint32(j)+152))
	X = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, j, 0)
	a = m.M
	if X != 0 {
		c = X
		goto n
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		f = Y
		goto i
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	f = aa
	goto i
j:
	O = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[170])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[171])))
	if P < 1 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aC != 20 {
		goto o
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[171]))) = R
	e = *(*int32)(unsafe.Add(a, uint32(Q+947524+R<<2)+1296))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	at = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(e))) = at
	aD = m.Env.PyObject_Init(m, e, j)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto n
k:
	if l2 != 3 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	goto j
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if i == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	x = 0
	aw = m.G1
	ax = Fn6721(m, l3, l1+l2<<2, b+56, x, b+72, l2+-2, t, aw+83618, x)
	a = m.M
	if ax < x {
		goto d
	}
	if 2 < uint32(l2) {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 83618
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 30434
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, h+123345, b+32)
	a = m.M
	goto d
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto l
}
func Fn6781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aC, b, aD, I, y, z, J, A, K, B, L, C, aE, aF, N int32
	var j, O, k, P, D, E, Q, F, R, l, S, e, aG, T, U, aH int32
	var aI, aJ, n, V, W, o, X, Y, p, Z, aa, ab, f, g, ac, q int32
	var G, H, ad, aK, ae, af, r, aL, aM, ag, ah, ai, aj, c, ak, al int32
	var am, aN, s, aO, aP, an, aQ, t, ao, ap, h, aq, ar, as, at, au int32
	var av, d, u, aw, ax, v, ay, az, w, aA, aB, i int32
	var aR int64
	_, _, _ = aG, aJ, aL
	x = 0
	aC = m.G0
	b = aC - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	aD = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == x {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y <= -1 {
		goto a
	}
	if y == 0 {
		goto k
	}
	switch l2 + -2 {
	case 0:
		goto l
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 83618
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 30434
	aG = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto r
	}
	T = e + 6331
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 2 {
		goto t
	}
	U = 3
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, e+123345, b)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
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
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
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
	Fn6585(m, ab+83602, 344, ab+1532)
	a = m.M
	i = 0
b:
	m.G0 = b + 48
	return i
g:
	ac = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[176])))
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	H = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[177])))
	if ad < 1 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aK != 76 {
		goto m
	}
	ae = m.G1
	af = ad + -1
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[177]))) = af
	r = *(*int32)(unsafe.Add(a, uint32(ae+947524+af<<2)+1368))
	base.MemoryFill(m, r, int32(0), int32(76))
	aL = m.Env.PyObject_Init(m, r, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, r)
	a = m.M
	c = r
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = am + 1
y:
	aN = m.G2
	s = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[172])))
	aP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[178])))
	an = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[174])))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[175])))
	t = Fn6732(m, aO, aN+4161, aP, c, an, an, aQ)
	a = m.M
	if t == 0 {
		h = c
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		d = t
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap == 0 {
		au = c
		av = t
		goto n
	}
	d = t
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if u == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if v == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if w == 0 {
		i = d
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		i = d
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		i = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = d
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	g = f
	goto g
z:
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if n == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
k:
	switch l2 + -2 {
	case 0:
		D = x
		goto o
	case 1:
		goto A
	default:
		goto q
	}
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	C = 0
	aE = m.G1
	aF = Fn6721(m, l3, l1+l2<<2, b+24, C, b+40, l2+-2, y, aE+83618, C)
	a = m.M
	if aF < C {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N != 0 {
		g = N
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(I)+8))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
	f = j
	goto d
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	goto l
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if D != 0 {
		g = D
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(I)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		f = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
	f = l
	goto d
A:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	D = k
	goto o
r:
	T = e + 7301
	goto s
t:
	U = 2
	goto u
n:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	d = av
	goto c
h:
	aq = m.G1
	Fn6585(m, aq+83602, 344, aq+1532)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		d = 0
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	at = 0
	if as != 0 {
		d = at
		goto c
	}
	au = h
	av = at
	goto n
m:
	aM = *(*int32)(unsafe.Add(a, uint32(q)+152))
	ag = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if ag != 0 {
		c = ag
		goto v
	}
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		h = ah
		goto h
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	h = aj
	goto h
}
func Fn7137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, F, au, k, G, u, H, v, I, av, aw, w, J, x, K int32
	var l, ax, ay, az, aA, aB, L, y, z, N, aC, O, P, A, f, g int32
	var aD, aE, aF, aG, Q, R, n, B, C, S, aH, T, U, e, aI, aJ int32
	var V, W, X, Y, c, Z, aa, aK, D, aL, ab, aM, o, ac, ad, h int32
	var ae, af, ag, ah, ai, aj, d, p, ak, al, q, am, an, i, r, aN int32
	var aO, aP, s, ao, ap, t, aq, ar, as, j int32
	var aQ, E int64
	_, _, _ = az, aI, aP
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aQ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 74178
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+123345, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto g
	}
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
	as = m.G1
	Fn6832(m, as+74162, 321, as+1506)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 74178
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 30434
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, r+123345, b+32)
	a = m.M
	goto b
r:
	i = f + 2
	goto a
s:
	i = f + 3
	goto a
e:
	R = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[181])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[182])))
	if S < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aH != 28 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[182]))) = U
	e = *(*int32)(unsafe.Add(a, uint32(T+948980+U<<2)+2028))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	aI = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aa + 1
v:
	aK = m.G2
	D = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[183])))
	ab = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[184])))
	aM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[185])))
	o = Fn7111(m, aK+4337, aL, c, ab, ab, aM)
	a = m.M
	if o == 0 {
		h = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		d = o
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		ai = o
		aj = c
		goto m
	}
	d = o
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		j = d
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		A = l2
		goto w
	}
	y = l2
	z = b + 72 + l2<<2
	N = L
x:
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if aC == 0 {
		i = y
		goto a
	}
	O = y + 1
	P = N + -1
	if P != 0 {
		y = O
		z = z + 4
		N = P
		goto x
	}
	A = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = A
	g = b + 72 + A<<2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if aD == 0 {
		i = f
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aE != 0 {
		goto z
	}
	i = f + 1
	goto a
o:
	aA = m.G1
	aB = Fn7084(m, l3, G, b+56, b+72, l2, k, aA+74178)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	av = m.G1
	aw = Fn7084(m, l3, G, b+56, b+72, l2, k, av+74178)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
z:
	aF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aG == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ai
	goto f
h:
	ae = m.G1
	Fn6832(m, ae+74162, 321, ae+1506)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		d = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	ah = 0
	if ag != 0 {
		d = ah
		goto f
	}
	ai = ah
	aj = h
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	V = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		h = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	h = Y
	goto h
}
func Fn7178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, F, au, k, G, u, H, v, I, av, aw, w, J, x, K int32
	var l, ax, ay, az, aA, aB, L, y, z, N, aC, O, P, A, f, g int32
	var aD, aE, aF, aG, Q, R, n, B, C, S, aH, T, U, e, aI, aJ int32
	var V, W, X, Y, c, Z, aa, aK, D, aL, ab, aM, o, ac, ad, h int32
	var ae, af, ag, ah, ai, aj, d, p, ak, al, q, am, an, i, r, aN int32
	var aO, aP, s, ao, ap, t, aq, ar, as, j int32
	var aQ, E int64
	_, _, _ = az, aI, aP
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aQ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 79895
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+123345, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto g
	}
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
	as = m.G1
	Fn6832(m, as+79879, 576, as+1506)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 79895
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 30434
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, r+123345, b+32)
	a = m.M
	goto b
r:
	i = f + 2
	goto a
s:
	i = f + 3
	goto a
e:
	R = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[186])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[187])))
	if S < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aH != 28 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[187]))) = U
	e = *(*int32)(unsafe.Add(a, uint32(T+948980+U<<2)+2388))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	aI = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aa + 1
v:
	aK = m.G2
	D = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[188])))
	ab = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[189])))
	aM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[185])))
	o = Fn7111(m, aK+4346, aL, c, ab, ab, aM)
	a = m.M
	if o == 0 {
		h = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		d = o
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		ai = o
		aj = c
		goto m
	}
	d = o
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		j = d
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		A = l2
		goto w
	}
	y = l2
	z = b + 72 + l2<<2
	N = L
x:
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if aC == 0 {
		i = y
		goto a
	}
	O = y + 1
	P = N + -1
	if P != 0 {
		y = O
		z = z + 4
		N = P
		goto x
	}
	A = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = A
	g = b + 72 + A<<2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if aD == 0 {
		i = f
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aE != 0 {
		goto z
	}
	i = f + 1
	goto a
o:
	aA = m.G1
	aB = Fn7084(m, l3, G, b+56, b+72, l2, k, aA+79895)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	av = m.G1
	aw = Fn7084(m, l3, G, b+56, b+72, l2, k, av+79895)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
z:
	aF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aG == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ai
	goto f
h:
	ae = m.G1
	Fn6832(m, ae+79879, 576, ae+1506)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		d = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	ah = 0
	if ag != 0 {
		d = ah
		goto f
	}
	ai = ah
	aj = h
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	V = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		h = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	h = Y
	goto h
}
func Fn9252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aq, b, ar, u, v, F, w, as, at, h, r, au, av, aw, s int32
	var G, c, H, ax, x, ay, k, I, t, az, aA, aB, J, K, L, aC int32
	var aD, aE, N, d, aF, O, aG, P, aH, aI, i, Q, R, S, y, T int32
	var U, V, aJ, z, W, aK, aL, X, aM, A, aN, l, Y, Z, aO, aP int32
	var aQ, aa, e, aR, ab, aS, ac, aT, aU, j, ad, ae, af, ag, ah, ai int32
	var aj, aV, B, ak, aW, aX, al, C, D, n, o, p, am, aY, f, g int32
	var an, ao, ap, q int32
	var aZ int64
	_, _ = aw, aB
	E = 0
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	ar = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	if l3 == E {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 77041
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 123923
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, t+123345, b)
	a = m.M
a:
	ap = m.G1
	Fn8947(m, ap+77021, 82, ap+967)
	a = m.M
	q = 0
d:
	m.G0 = b + 80
	return q
b:
	if f == 0 {
		q = g
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		q = g
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		q = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = g
	goto d
c:
	Fn8899(m, n)
	a = m.M
	Fn8899(m, o)
	a = m.M
	am = m.G1
	Fn8947(m, am+77021, p, am+967)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = aY
	g = 0
	goto b
e:
	n = 0
	o = C
	p = D
	goto c
j:
	C = 0
	D = 83
	goto e
f:
	aF = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[193])))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if P == 0 {
		goto s
	}
	aH = m.T0[P].(func(*base.Module, int32, int32) int32)(m, d, O)
	a = m.M
	i = aH
t:
	Q = 83
	if i != 0 {
		goto u
	}
	n = d
	o = 0
	p = Q
	goto c
v:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto w
	}
	aC = m.G11
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_GivenExceptionMatches(m, L, aD)
	a = m.M
	if aE == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	N = Fn8967(m, x)
	a = m.M
	if N == 0 {
		goto j
	}
	d = N
	goto f
x:
	if h == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
g:
	H = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[191])))
	x = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[192])))
	ay = *(*int32)(unsafe.Add(a, uint32(x)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ax, x, ay)
	a = m.M
	if k == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		d = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
	d = k
	goto f
h:
	if l2 != 1 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	c = s
	goto g
i:
	w = 0
	as = m.G1
	at = Fn9245(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, as+77041, w)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at < w {
		goto x
	}
	if l2 != 0 {
		c = h
		goto g
	}
	if h != 0 {
		c = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 77041
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 123923
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, r+123345, b+32)
	a = m.M
	goto a
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
s:
	aI = m.Env.PyObject_GetAttr(m, d, O)
	a = m.M
	i = aI
	goto t
u:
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
	y = 0
	T = Fn9253(m, c, i)
	a = m.M
	if T < y {
		n = y
		o = i
		p = Q
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if T == 0 {
		goto A
	}
	aJ = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[194])))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		f = c
		g = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[194])))
	f = c
	g = aL
	goto b
A:
	X = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[191])))
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[192])))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aM, A, aN)
	a = m.M
	if l == 0 {
		goto B
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		e = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
	e = l
m:
	aR = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[195])))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if ac == 0 {
		goto C
	}
	aT = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, e, ab)
	a = m.M
	j = aT
D:
	ad = 85
	if j == 0 {
		n = y
		o = e
		p = ad
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ag = 0
	ah = Fn9253(m, c, j)
	a = m.M
	if ag <= ah {
		goto E
	}
	n = j
	o = ag
	p = ad
	goto c
o:
	C = 0
	D = 85
	goto e
B:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto F
	}
	aO = m.G11
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, Z, aP)
	a = m.M
	if aQ == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	aa = Fn8967(m, A)
	a = m.M
	if aa == 0 {
		goto o
	}
	e = aa
	goto m
C:
	aU = m.Env.PyObject_GetAttr(m, e, ab)
	a = m.M
	j = aU
	goto D
E:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if ah == 0 {
		goto G
	}
	aV = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[196])))
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ak {
		f = c
		g = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ak + 1
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[196])))
	f = c
	g = aX
	goto b
G:
	al = m.Env.PyObject_Repr(m, c)
	a = m.M
	if al != 0 {
		f = c
		g = al
		goto b
	}
	C = 0
	D = 88
	goto e
}
func Fn10232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 35284
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn10022(m, aq+35212, 303, aq+1738)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 35284
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[199])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[200])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[200]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+973412+T<<2)+1572))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205])))
	p = Fn10196(m, aK, aJ+6235, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn10194(m, l3, F, b+56, b+72, l2, l, az+35284)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn10194(m, l3, F, b+56, b+72, l2, l, au+35284)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn10022(m, ac+35212, 303, ac+1738)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn11026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 9887
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn10781(m, aq+9841, 699, aq+933)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 9887
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[208])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[209])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[209]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+978324+T<<2)+3116))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	p = Fn10980(m, aK, aJ+6702, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn10947(m, l3, F, b+56, b+72, l2, l, az+9887)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn10947(m, l3, F, b+56, b+72, l2, l, au+9887)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn10781(m, ac+9841, 699, ac+933)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn12202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, as, b, at, y, z, H, au, av, f, t, aw, ax, ay, u, I int32
	var g, az, J, aA, K, aB, v, aC, aD, aE, L, N, aF, e, l, O int32
	var aG, A, aH, n, P, Q, B, aI, aJ, aK, C, R, c, aL, S, aM int32
	var T, aN, aO, h, U, V, D, E, W, X, Y, aP, F, aQ, o, Z int32
	var aa, aR, aS, aT, ab, d, aU, ac, aV, ad, aW, aX, i, ae, af, ag int32
	var w, ah, ai, x, aj, ak, aY, aZ, p, al, am, j, k, an, ao, q int32
	var r, ap, aq, ar, s int32
	var a0 int64
	_, _ = ay, aE
	G = 0
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	at = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	if l3 == G {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 88833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 123923
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, v+123345, b)
	a = m.M
a:
	ar = m.G1
	Fn12095(m, ar+88808, 72, ar+847)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
h:
	l = 0
	if e == l {
		j = l
		k = l
		goto b
	}
	O = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[217])))
	A = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[218])))
	aH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aG, A, aH)
	a = m.M
	if n == 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		c = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = P + 1
	c = n
i:
	aL = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[219])))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if T == 0 {
		goto t
	}
	aN = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	h = aN
u:
	if h != 0 {
		goto v
	}
	am = c
w:
	j = 0
	k = am
b:
	Fn12077(m, e)
	a = m.M
	Fn12077(m, k)
	a = m.M
	Fn12077(m, j)
	a = m.M
	an = m.G1
	Fn12095(m, an+88808, 74, an+847)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ao == 0 {
		s = l
		goto c
	}
	q = ao
	r = l
j:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		s = r
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = r
	goto c
x:
	aF = m.Env.PyObject_GetAttr(m, g, J)
	a = m.M
	e = aF
	goto h
y:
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
e:
	az = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[216])))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if K == 0 {
		goto x
	}
	aB = m.T0[K].(func(*base.Module, int32, int32) int32)(m, g, J)
	a = m.M
	e = aB
	goto h
f:
	if l2 != 1 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	g = u
	goto e
g:
	au = m.G1
	av = Fn12189(m, l3, l1+l2<<2, b+64, b+76, l2, y, au+88833)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av < 0 {
		goto y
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 88833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 123923
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, t+123345, b+32)
	a = m.M
	goto a
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto g
s:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto B
	}
	B = 0
	aI = m.G11
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_GivenExceptionMatches(m, Q, aJ)
	a = m.M
	if aK == B {
		j = B
		k = B
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	C = 0
	R = Fn12098(m, A)
	a = m.M
	if R == C {
		j = C
		k = C
		goto b
	}
	c = R
	goto i
t:
	aO = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	h = aO
	goto u
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	D = 0
	E = Fn12203(m, e, h)
	a = m.M
	if E < D {
		j = h
		k = D
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if E != 0 {
		x = E
		goto d
	}
	Y = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[217])))
	F = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[218])))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aP, F, aQ)
	a = m.M
	if o == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		d = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
	d = o
m:
	aU = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[220])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if ad == 0 {
		goto D
	}
	aW = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, d, ac)
	a = m.M
	i = aW
E:
	if i == 0 {
		j = d
		k = D
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ag = 0
	w = Fn12203(m, e, i)
	a = m.M
	if ag <= w {
		goto F
	}
	j = ag
	k = i
	goto b
o:
	am = 0
	goto w
d:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aY = m.G30
	aZ = m.G31
	if x != 0 {
		goto G
	}
	p = aY
H:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		q = g
		r = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
	q = g
	r = p
	goto j
C:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto I
	}
	aR = m.G11
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, aa, aS)
	a = m.M
	if aT == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	ab = Fn12098(m, F)
	a = m.M
	if ab == 0 {
		goto o
	}
	d = ab
	goto m
D:
	aX = m.Env.PyObject_GetAttr(m, d, ac)
	a = m.M
	i = aX
	goto E
F:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		x = w
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		x = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	x = w
	goto d
G:
	p = aZ
	goto H
}
