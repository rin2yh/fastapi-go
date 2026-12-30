//go:build !arm64 && !amd64

package p128

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p127"
	"unsafe"
)

func Fn313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, ae, b, f, af, e, x, c, y, ag, ah, ai, aj, z, ak, al int32
	var am, A, an, ao, B, ap, C, D, E, F, g, G, H, aq, ar, s int32
	var t, I, J, as, k, l, i, u, v, h, K, L, at, n, au, N int32
	var O, o, av, P, Q, R, aw, ax, ay, S, T, d, U, V, W, X int32
	var p, Y, Z, q, aa, ab, w, az, ac, j, ad int32
	_, _ = ai, am
	r = 0
	ae = m.G0
	b = ae - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if af != 0 {
		ad = r
		goto m
	}
	if l2 == 0 {
		goto a
	}
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c != 0 {
		goto n
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 116176
	ag = m.G27
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+11168, b)
	a = m.M
	d = x
b:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto i
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if d == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if q == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	w = 0
	az = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if az == w {
		j = w
		goto c
	}
	ac = m.G1
	Fn356(m)
	a = m.M
	Fn305(m, ac+33520, 164, ac+2622)
	a = m.M
	j = w
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn320(m, l0)
	a = m.M
	ad = j
m:
	m.G0 = b + 48
	return ad
n:
	aj = m.G5
	if c == aj {
		z = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + 25335
		ak = m.G4
		al = *(*int32)(unsafe.Add(a, uint32(ak)))
		am = m.Env.PyErr_Format(m, al, z+123566, b+16)
		a = m.M
		d = 0
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = m.G9
	ao = m.G1
	if A == an {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[0])))
	ap = m.G28
	if A != ap {
		goto p
	}
o:
	C = m.Env.PyDict_Size(m, c)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D <= 1073741823 {
		goto q
	}
	i = c
	u = 1
	v = C
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if i != 0 {
		h = i
		K = u
		L = v
		goto k
	}
	d = 0
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
r:
	at = Fn355(m, h, L, b+40, b+36, b+32, K)
	a = m.M
	switch at + 1 {
	case 0:
		d = h
		goto b
	case 1:
		goto s
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = au
	if n == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = av
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	if o == P {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = m.Env.PyDict_SetItem(m, e, aw, ax)
	a = m.M
	if ay != 0 {
		d = h
		goto b
	}
	goto r
l:
	h = g
	K = F
	L = 0
	goto k
p:
	if B == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	F = 0
	g = m.Env.PyObject_VectorcallMethod(m, B, b+44, int32(-2147483647), F)
	a = m.M
	if g != 0 {
		goto u
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	d = G
	goto b
q:
	E = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D + E
	i = c
	u = E
	v = C
	goto j
d:
	i = k
	u = 0
	v = l
	goto j
t:
	as = m.Env.PyObject_GetIter(m, c)
	a = m.M
	k = as
	l = 0
	goto d
u:
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = m.G21
	if H == aq {
		goto l
	}
	ar = m.G20
	if H == ar {
		goto l
	}
	s = m.Env.PyObject_GetIter(m, g)
	a = m.M
	t = 0
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		k = s
		l = t
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		k = s
		l = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = s
	l = t
	goto d
s:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		j = e
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = e
	goto c
}
func Fn316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, ae, b, f, af, e, x, c, y, ag, ah, ai, aj, z, ak, al int32
	var am, A, an, ao, B, ap, C, D, E, F, g, G, H, aq, ar, s int32
	var t, I, J, as, k, l, i, u, v, h, K, L, at, n, au, N int32
	var O, o, av, P, Q, R, aw, ax, ay, S, T, d, U, V, W, X int32
	var p, Y, Z, q, aa, ab, w, az, ac, j, ad int32
	_, _ = ai, am
	r = 0
	ae = m.G0
	b = ae - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if af != 0 {
		ad = r
		goto m
	}
	if l2 == 0 {
		goto a
	}
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c != 0 {
		goto n
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 116176
	ag = m.G27
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+11168, b)
	a = m.M
	d = x
b:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto i
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if d == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if q == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	w = 0
	az = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if az == w {
		j = w
		goto c
	}
	ac = m.G1
	Fn356(m)
	a = m.M
	Fn305(m, ac+33520, 166, ac+2622)
	a = m.M
	j = w
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn320(m, l0)
	a = m.M
	ad = j
m:
	m.G0 = b + 48
	return ad
n:
	aj = m.G5
	if c == aj {
		z = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + 25335
		ak = m.G4
		al = *(*int32)(unsafe.Add(a, uint32(ak)))
		am = m.Env.PyErr_Format(m, al, z+123566, b+16)
		a = m.M
		d = 0
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = m.G9
	ao = m.G1
	if A == an {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[0])))
	ap = m.G28
	if A != ap {
		goto p
	}
o:
	C = m.Env.PyDict_Size(m, c)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D <= 1073741823 {
		goto q
	}
	i = c
	u = 1
	v = C
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if i != 0 {
		h = i
		K = u
		L = v
		goto k
	}
	d = 0
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
r:
	at = Fn355(m, h, L, b+40, b+36, b+32, K)
	a = m.M
	switch at + 1 {
	case 0:
		d = h
		goto b
	case 1:
		goto s
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = au
	if n == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = av
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	if o == P {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = m.Env.PyDict_SetItem(m, e, aw, ax)
	a = m.M
	if ay != 0 {
		d = h
		goto b
	}
	goto r
l:
	h = g
	K = F
	L = 0
	goto k
p:
	if B == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	F = 0
	g = m.Env.PyObject_VectorcallMethod(m, B, b+44, int32(-2147483647), F)
	a = m.M
	if g != 0 {
		goto u
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	d = G
	goto b
q:
	E = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D + E
	i = c
	u = E
	v = C
	goto j
d:
	i = k
	u = 0
	v = l
	goto j
t:
	as = m.Env.PyObject_GetIter(m, c)
	a = m.M
	k = as
	l = 0
	goto d
u:
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = m.G21
	if H == aq {
		goto l
	}
	ar = m.G20
	if H == ar {
		goto l
	}
	s = m.Env.PyObject_GetIter(m, g)
	a = m.M
	t = 0
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		k = s
		l = t
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		k = s
		l = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = s
	l = t
	goto d
s:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		j = e
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = e
	goto c
}
func Fn562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, j, f, g, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	g = 16
	k = m.Env.Memcmp(m, l0+g, l1+g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, v, S, T, U, V, j, w, W, g, o, x, p, y, z int32
	var A, B, h, C, q, r, s, X, Y, t, D, Z, u, E, aa, F int32
	var G, c, ab, ac, ad, ae, af, k, H, I, ag, ah, ai, J, K, aj int32
	var ak, L, al, am, an, ao, ap, N, aq, ar, as, at, d, au, av, aw int32
	var ax, ay, l, O, P, b, az, aA, i, Q, n int32
	var aB, aC, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
	if v != S {
		goto i
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ge(aB, aC) == 0 {
		goto c
	}
	return 1
d:
	return int32(uint32(n^-1) >> 31)
e:
	if i != 0 {
		goto j
	}
	return 1
c:
	return 0
k:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = az - aA
	goto e
a:
	return b
b:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if d != 0 {
		goto l
	}
	return -1
h:
	V = m.G36
	if f != V {
		goto m
	}
	j = 1
	if l0 == l1 {
		b = j
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G36
	if w != W {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != o {
		goto o
	}
	h = int32(uint32(g) >> 3)
p:
	if h == 0 {
		b = j
		goto a
	}
	if h == 1 {
		goto k
	}
	C = h<<2 + 8
	q = l0 + C
	r = l1 + C
	s = h
q:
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
		goto q
	}
	i = t
	goto e
i:
	T = m.G36
	if v != T {
		goto b
	}
	U = Fn582(m, l0, l1)
	a = m.M
	return U
m:
	ag = m.G17
	if f != ag {
		goto r
	}
	if l0 != l1 {
		goto s
	}
	return 1
n:
	Z = m.G35
	if w != Z {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(u) {
		goto t
	}
	E = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_le(e, base.F64_convert_i32_s(aa*(E-u&3))) != 0 {
		b = E
		goto a
	}
	goto c
o:
	x = 3
	p = g & x
	y = o & x
	if !(uint32(p) <= uint32(y)) {
		n = -1
		goto d
	}
	if !(uint32(y) <= uint32(p)) {
		n = 1
		goto d
	}
	z = 3
	A = int32(uint32(g) >> (uint(z) % 32))
	B = (A - int32(uint32(o)>>(uint(z)%32))) * (1 - p)
	if B != 0 {
		n = B
		goto d
	}
	h = A
	goto p
t:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto u
	}
	if base.F64_le(e, float64(0)) == 0 {
		goto c
	}
	b = j
	goto a
u:
	F = u & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	G = 1
	if uint32(G) < uint32(F) {
		goto c
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		b = G
		goto a
	}
w:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if c != 0 {
		goto x
	}
	return -1
v:
	if F == 0 {
		b = j
		goto a
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto w
x:
	ab = m.G31
	if c == ab {
		goto f
	}
	ac = m.G30
	if c == ac {
		goto f
	}
	ad = m.G5
	if c != ad {
		goto y
	}
f:
	ae = m.G31
	k = base.B2i32(c == ae)
z:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		b = k
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return k
y:
	af = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	k = af
	goto z
r:
	ak = m.G37
	if f != ak {
		goto A
	}
	if l0 != l1 {
		goto B
	}
	return 1
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = m.G17
	if ah != ai {
		goto b
	}
	J = -1
	K = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if K != J {
		goto C
	}
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj != 0 {
		b = J
		goto a
	}
C:
	return int32(uint32(K^-1) >> 31)
A:
	ap = m.G38
	if f != ap {
		goto b
	}
	if l0 != l1 {
		goto D
	}
	return 1
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G37
	if L == al {
		am = Fn583(m, l0, l1)
		a = m.M
		return am
	}
	an = m.G38
	if L != an {
		goto b
	}
	ao = Fn584(m, l0, l1)
	a = m.M
	return ao
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G38
	if N == aq {
		ar = Fn585(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G37
	if N != as {
		goto b
	}
	at = Fn586(m, l0, l1)
	a = m.M
	return at
l:
	au = m.G31
	if d == au {
		goto g
	}
	av = m.G30
	if d == av {
		goto g
	}
	aw = m.G5
	if d != aw {
		goto E
	}
g:
	ax = m.G31
	l = base.B2i32(d == ax)
F:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		b = l
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = l
	goto a
E:
	ay = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ay
	goto F
j:
	if g&2 != 0 {
		goto G
	}
	Q = i
H:
	n = Q
	goto d
G:
	Q = 0 - i
	goto H
}
func Fn677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, y, U, i, z, p, A, q, B, r, V, W, s, C, t int32
	var D, j, X, Y, Z, u, aa, ab, E, v, w, F, ac, G, H, x int32
	var c, d, ad, ae, af, ag, I, e, f, k, J, K, L, N, g, l int32
	var ah, ai, aj, n, O, P, o, Q, R, S, h int32
	var ak int64
	_, _ = Z, aj
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ak = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	z = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 4522
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30434
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+123345, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	S = m.G1
	Fn388(m, S+4503, 1713, S+2422)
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
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 4522
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30434
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+123345, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn678(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		h = k
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if ac == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		g = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	u = 0
	aa = m.G1
	ab = Fn524(m, l3, z, b+56, u, b+72, l2, i, aa+4522, u)
	a = m.M
	if ab < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	V = m.G1
	W = Fn524(m, l3, z, b+56, r, b+72, l2, i, V+4522, r)
	a = m.M
	if W < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn1085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, R, b, S, p, q, u, T, U, d, i, V, W, X, j, v int32
	var c, Y, w, Z, x, aa, k, ab, ac, ad, y, z, ae, e, A, r int32
	var l, B, C, af, ag, s, D, E, h, F, f, g, G, H, I, J int32
	var K, L, N, n, O, P, Q, o int32
	var ah int64
	_, _ = X, ad
	t = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	S = m.G1
	ah = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	if l3 == t {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 113620
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 123923
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, k+123345, b)
	a = m.M
a:
	Q = m.G1
	Fn936(m, Q+113376, 42, Q+789)
	a = m.M
	o = 0
d:
	m.G0 = b + 64
	return o
h:
	if e == 0 {
		goto b
	}
	A = 0
	r = m.Env.PySequence_List(m, c)
	a = m.M
	if r != 0 {
		goto n
	}
	f = A
	g = 0
i:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if g == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	if f == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	N = m.G1
	Fn936(m, N+113376, 43, N+789)
	a = m.M
	n = 0
o:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		o = n
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = n
	goto d
p:
	ae = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	e = ae
	goto h
q:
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
	Y = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4])))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	if x == 0 {
		goto p
	}
	aa = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	e = aa
	goto h
f:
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
g:
	T = m.G1
	U = Fn1068(m, l3, l1+l2<<2, b+56, b+52, l2, p, T+113620)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U < 0 {
		goto q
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 113620
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 123923
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, i+123345, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < u {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = u + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e
	n = h
	goto o
n:
	l = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if l == 0 {
		f = A
		g = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = r
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
t:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	s = m.Env.PyObject_VectorcallMethod(m, ag, b+56, int32(-2147483647), C)
	a = m.M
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
	if s != 0 {
		goto u
	}
	F = 0
v:
	f = l
	g = F
	goto i
u:
	h = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if h != 0 {
		goto s
	}
	F = s
	goto v
}
func Fn1547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, y, U, i, z, p, A, q, B, r, V, W, s, C, t int32
	var D, j, X, Y, Z, u, aa, ab, E, v, w, F, ac, G, H, x int32
	var c, d, ad, ae, af, ag, I, e, f, k, J, K, L, N, g, l int32
	var ah, ai, aj, n, O, P, o, Q, R, S, h int32
	var ak int64
	_, _ = Z, aj
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ak = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	z = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 7374
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30434
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+123345, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	S = m.G1
	Fn1370(m, S+7347, 397, S+2819)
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
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 7374
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30434
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+123345, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn1548(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		h = k
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if ac == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		g = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	u = 0
	aa = m.G1
	ab = Fn1495(m, l3, z, b+56, u, b+72, l2, i, aa+7374, u)
	a = m.M
	if ab < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	V = m.G1
	W = Fn1495(m, l3, z, b+56, r, b+72, l2, i, V+7374, r)
	a = m.M
	if W < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn1567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, T, b, U, s, t, y, u, V, W, f, n, X, Y, Z, o int32
	var z, h, A, p, B, aa, C, D, i, ab, q, ac, ad, ae, E, F int32
	var af, G, H, I, J, K, L, d, N, j, ag, ah, ai, aj, c, v int32
	var w, O, k, e, g, P, Q, r, R, S, l int32
	var ak int64
	_, _, _ = Z, ab, ae
	x = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	U = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 43481
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 123923
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, q+123345, b)
	a = m.M
a:
	L = m.G1
	Fn1370(m, L+43454, 537, L+2819)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
b:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = e
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		l = e
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	if S != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = e
	goto c
m:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= k {
		e = c
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	if k == 1073741823 {
		e = c
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		e = c
		g = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	g = d
	goto b
d:
	O = m.G1
	Fn1370(m, O+43454, v, O+2819)
	a = m.M
	e = 0
	g = w
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
n:
	j = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	c = Fn1363(m, j+663928, 0, ag, d, ah, ai, aj)
	a = m.M
	if c != 0 {
		goto m
	}
	v = 538
	w = d
	goto d
j:
	af = *(*int32)(unsafe.Add(a, uint32(p)+152))
	G = m.T0[af].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if G != 0 {
		d = G
		goto i
	}
	H = 537
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		v = H
		w = I
		goto d
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	v = H
	w = K
	goto d
o:
	if f == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	A = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	if B < 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aa != 12 {
		goto j
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10]))) = D
	i = *(*int32)(unsafe.Add(a, uint32(C+910484+D<<2)+2564))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	ab = m.Env.PyObject_Init(m, i, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	d = i
	goto i
f:
	if l2 != 1 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	h = o
	goto e
g:
	u = 0
	V = m.G1
	W = Fn1495(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, V+43481, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < u {
		goto o
	}
	if l2 != 0 {
		h = f
		goto e
	}
	if f != 0 {
		h = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 43481
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 123923
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, n+123345, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn1569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, T, b, U, s, t, y, u, V, W, f, n, X, Y, Z, o int32
	var z, h, A, p, B, aa, C, D, i, ab, q, ac, ad, ae, E, F int32
	var af, G, H, I, J, K, L, d, N, j, ag, ah, ai, aj, c, v int32
	var w, O, k, e, g, P, Q, r, R, S, l int32
	var ak int64
	_, _, _ = Z, ab, ae
	x = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	U = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 43347
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 123923
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, q+123345, b)
	a = m.M
a:
	L = m.G1
	Fn1370(m, L+43320, 562, L+2819)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
b:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = e
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		l = e
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	if S != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = e
	goto c
m:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= k {
		e = c
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	if k == 1073741823 {
		e = c
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		e = c
		g = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	g = d
	goto b
d:
	O = m.G1
	Fn1370(m, O+43320, v, O+2819)
	a = m.M
	e = 0
	g = w
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
n:
	j = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	c = Fn1363(m, j+663944, 0, ag, d, ah, ai, aj)
	a = m.M
	if c != 0 {
		goto m
	}
	v = 563
	w = d
	goto d
j:
	af = *(*int32)(unsafe.Add(a, uint32(p)+152))
	G = m.T0[af].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if G != 0 {
		d = G
		goto i
	}
	H = 562
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		v = H
		w = I
		goto d
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	v = H
	w = K
	goto d
o:
	if f == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	A = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[16])))
	if B < 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aa != 12 {
		goto j
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[16]))) = D
	i = *(*int32)(unsafe.Add(a, uint32(C+910484+D<<2)+2600))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	ab = m.Env.PyObject_Init(m, i, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	d = i
	goto i
f:
	if l2 != 1 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	h = o
	goto e
g:
	u = 0
	V = m.G1
	W = Fn1495(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, V+43347, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < u {
		goto o
	}
	if l2 != 0 {
		h = f
		goto e
	}
	if f != 0 {
		h = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 43347
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 123923
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, n+123345, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn1571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, T, b, U, s, t, y, u, V, W, f, n, X, Y, Z, o int32
	var z, h, A, p, B, aa, C, D, i, ab, q, ac, ad, ae, E, F int32
	var af, G, H, I, J, K, L, d, N, j, ag, ah, ai, aj, c, v int32
	var w, O, k, e, g, P, Q, r, R, S, l int32
	var ak int64
	_, _, _ = Z, ab, ae
	x = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	U = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 76383
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 123923
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, q+123345, b)
	a = m.M
a:
	L = m.G1
	Fn1370(m, L+76356, 587, L+2819)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
b:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = e
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		l = e
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	if S != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = e
	goto c
m:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= k {
		e = c
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	if k == 1073741823 {
		e = c
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		e = c
		g = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	g = d
	goto b
d:
	O = m.G1
	Fn1370(m, O+76356, v, O+2819)
	a = m.M
	e = 0
	g = w
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
n:
	j = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	c = Fn1363(m, j+663960, 0, ag, d, ah, ai, aj)
	a = m.M
	if c != 0 {
		goto m
	}
	v = 588
	w = d
	goto d
j:
	af = *(*int32)(unsafe.Add(a, uint32(p)+152))
	G = m.T0[af].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if G != 0 {
		d = G
		goto i
	}
	H = 587
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		v = H
		w = I
		goto d
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	v = H
	w = K
	goto d
o:
	if f == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	A = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[19])))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20])))
	if B < 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aa != 12 {
		goto j
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20]))) = D
	i = *(*int32)(unsafe.Add(a, uint32(C+910484+D<<2)+2636))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	ab = m.Env.PyObject_Init(m, i, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	d = i
	goto i
f:
	if l2 != 1 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	h = o
	goto e
g:
	u = 0
	V = m.G1
	W = Fn1495(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, V+76383, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < u {
		goto o
	}
	if l2 != 0 {
		h = f
		goto e
	}
	if f != 0 {
		h = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 76383
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 123923
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, n+123345, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn1573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, T, b, U, s, t, y, u, V, W, f, n, X, Y, Z, o int32
	var z, h, A, p, B, aa, C, D, i, ab, q, ac, ad, ae, E, F int32
	var af, G, H, I, J, K, L, d, N, j, ag, ah, ai, aj, c, v int32
	var w, O, k, e, g, P, Q, r, R, S, l int32
	var ak int64
	_, _, _ = Z, ab, ae
	x = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	U = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 43627
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 123923
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, q+123345, b)
	a = m.M
a:
	L = m.G1
	Fn1370(m, L+43600, 610, L+2819)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
b:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = e
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		l = e
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	if S != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = e
	goto c
m:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= k {
		e = c
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	if k == 1073741823 {
		e = c
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		e = c
		g = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	g = d
	goto b
d:
	O = m.G1
	Fn1370(m, O+43600, v, O+2819)
	a = m.M
	e = 0
	g = w
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
n:
	j = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	c = Fn1363(m, j+664000, 0, ag, d, ah, ai, aj)
	a = m.M
	if c != 0 {
		goto m
	}
	v = 611
	w = d
	goto d
j:
	af = *(*int32)(unsafe.Add(a, uint32(p)+152))
	G = m.T0[af].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if G != 0 {
		d = G
		goto i
	}
	H = 610
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		v = H
		w = I
		goto d
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	v = H
	w = K
	goto d
o:
	if f == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	A = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[23])))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[24])))
	if B < 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aa != 12 {
		goto j
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[24]))) = D
	i = *(*int32)(unsafe.Add(a, uint32(C+910484+D<<2)+2672))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	ab = m.Env.PyObject_Init(m, i, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	d = i
	goto i
f:
	if l2 != 1 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	h = o
	goto e
g:
	u = 0
	V = m.G1
	W = Fn1495(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, V+43627, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < u {
		goto o
	}
	if l2 != 0 {
		h = f
		goto e
	}
	if f != 0 {
		h = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 43627
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 123923
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, n+123345, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn1706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, b, B, ac, ad, ae, g, af, ag, ah, ai, aj, C, D, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, E, F, au, av, aw, l, j, ax int32
	var ay, az, G, H, o, aA, aB, aC, aD, aE, aF, aG, aH, I, aI, k int32
	var aJ, aK, aL, J, K, L, h, aM, aN, aO, aP, aQ, aR, N, O, P int32
	var Q, aS, aT, aU, aV, q, aW, aX, c, i, aY, f, aZ, a0, a1, n int32
	var r, s, R, S, t, u, T, v, a2, w, U, a3, V, x, W, y int32
	var z, X, Y, A, Z, a4, e, p, a5, a6, aa, a7, a8, a9, d int32
	_ = am
	ab = m.G0
	b = ab - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B != 2 {
		goto j
	}
	ac = m.G1
	ad = m.G6
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+123470)
	a = m.M
	d = 0
a:
	m.G0 = b + 32
	return d
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if af == -1 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
		ag = m.G22
		ah = *(*int32)(unsafe.Add(a, uint32(ag)))
		m.Env.PyErr_SetNone(m, ah)
		a = m.M
		d = 0
		goto a
	}
	if B != 0 {
		goto k
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+70)))
	if ai == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = m.G1
	if aj != 0 {
		goto m
	}
	D = 73128
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + D
	ak = m.G6
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, C+63528, b+16)
	a = m.M
	d = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	q = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aW)+70)) = uint8(q)
	aX = m.G63
	c = m.Env.PyErr_Occurred(m)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = m.G29
	if c == i {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	if c == f {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	if -1 < a0 {
		goto h
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if a1&64 == 0 {
		goto h
	}
	if i == 0 {
		goto o
	}
	n = 1
	if c == i {
		e = n
		goto b
	}
	if c == f {
		e = n
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if r != 0 {
		goto p
	}
	s = c
q:
	if s == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if R != i {
		s = R
		goto q
	}
	e = n
b:
	p = e
g:
	aa = p
s:
	if aa != 0 {
		goto d
	}
	d = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	Q = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aS)+70)) = uint8(Q)
	aT = m.G1
	aU = m.G6
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+11981)
	a = m.M
	d = Q
	goto a
i:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aI = Fn1649(m, g, l1, b+28)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch aI {
	case 0:
		goto t
	case 1:
		h = k
		goto u
	default:
	}
e:
	h = 0
u:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aM == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = Fn1676(m, aN, h, l2)
	a = m.M
	d = aO
	goto a
l:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+69)))
	if an == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	ao = m.G63
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetNone(m, ap)
	a = m.M
	d = 0
	goto a
m:
	D = 4734
	goto n
w:
	aq = m.G5
	if l1 != aq {
		ar = m.G1
		as = m.G6
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		m.Env.PyErr_SetString(m, at, ar+78268)
		a = m.M
		d = 0
		goto a
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+70)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F != 0 {
		goto x
	}
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+69)) = uint8(au)
	av = m.G29
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = 0
	j = Fn1659(m, g, aw, l, l, l, l)
	a = m.M
	if j == l {
		goto f
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[27])))
	if ay != az {
		d = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H == 0 {
		P = j
		goto i
	}
	goto c
x:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	aB = m.Env.PyArg_UnpackTuple(m, F, aA+4734, int32(1), int32(3), b)
	a = m.M
	if aB == o {
		d = o
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = Fn1659(m, g, aC, aD, aE, aF, 0)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = Fn1676(m, aH, aG, l2)
	a = m.M
	if I != 0 {
		d = I
		goto a
	}
	goto f
t:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[28])))
	J = 0
	Fn1657(m, k, base.B2i32(aK == aL), J)
	a = m.M
	if k == J {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto e
v:
	if h == 0 {
		goto f
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[27])))
	if aQ != aR {
		d = h
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto c
	}
	P = h
	goto i
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a7 != 0 {
		d = q
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	a8 = m.G22
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetNone(m, a9)
	a = m.M
	d = q
	goto a
h:
	a5 = m.Env.PyErr_GivenExceptionMatches(m, c, i)
	a = m.M
	if a5 != 0 {
		goto d
	}
	a6 = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	aa = a6
	goto s
o:
	V = 1
	if c == f {
		e = V
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if x == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= W {
		goto z
	}
	p = 0
	goto g
r:
	a2 = m.G14
	if i == a2 {
		e = n
		goto b
	}
	w = c
A:
	if w == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(w)+128))
	if U != f {
		w = U
		goto A
	}
	e = n
	goto b
p:
	S = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if !(1 <= S) {
		p = 0
		goto g
	}
	t = r + 16
	u = S + -1
C:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	v = base.B2i32(T == i) | base.B2i32(T == f)
	if v != 0 {
		e = v
		goto b
	}
	if u != 0 {
		t = t + 4
		u = u + -1
		goto C
	}
	e = v
	goto b
B:
	a3 = m.G14
	p = base.B2i32(f == a3)
	goto g
y:
	A = c
D:
	if A == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if Z != f {
		A = Z
		goto D
	}
	e = V
	goto b
z:
	y = x + 16
	z = W + -1
F:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = base.B2i32(X == f)
	if X == f {
		e = Y
		goto b
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto F
	}
	e = Y
	goto b
E:
	a4 = m.G14
	e = base.B2i32(f == a4)
	goto b
}
func Fn1820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, c, r, ac, d, s, e, t, f, u, g, v, w, k, x, ad int32
	var y, z, i, ae, l, af, ag, ah, A, ai, B, C, D, E, b, F int32
	var G, H, I, aj, n, ak, al, J, am, o, K, L, j, N, O, P int32
	var Q, R, S, h, T, U, V, W, X, Y, Z, aa, p int32
	var q int64
	_, _ = ae, ah
	ab = m.G0
	c = ab - 32
	m.G0 = c
	if l3 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto e
	}
	if r == 0 {
		goto d
	}
	ac = m.G1
	Fn1813(m, ac+40698, l3)
	a = m.M
e:
	A = m.G1
	Fn1633(m, A+40646, 42, A+1586)
	a = m.M
	p = 0
b:
	m.G0 = c + 32
	return p
a:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		p = h
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		p = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	p = h
	goto b
i:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	h = S
	goto a
c:
	N = m.G1
	Fn1633(m, N+40646, 42, N+1586)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		h = 0
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	Q = 0
	if P != 0 {
		h = Q
		goto a
	}
	R = j
	S = Q
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
o:
	aj = m.G2
	n = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	al = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[32])))
	J = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[33])))
	am = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	o = Fn1815(m, ak, aj+845, al, b, J, J, am)
	a = m.M
	if o == 0 {
		j = b
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		h = o
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L == 0 {
		R = b
		S = o
		goto i
	}
	h = o
	goto a
k:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+152))
	B = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, k, 0)
	a = m.M
	if B != 0 {
		b = B
		goto j
	}
	C = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < D {
		j = C
		goto c
	}
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(E))) = D + 1
	j = E
	goto c
d:
	if l2 != 4 {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
r:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = u + 1
s:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
t:
	w = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[29])))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[30])))
	if x < 1 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ad != 24 {
		goto k
	}
	y = m.G1
	z = x + -1
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[30]))) = z
	i = *(*int32)(unsafe.Add(a, uint32(y+913364+z<<2)+924))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(i))) = q
	ae = m.Env.PyObject_Init(m, i, k)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	b = i
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 40698
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 30434
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+123345, c)
	a = m.M
	goto e
}
func Fn2446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, b, B, ac, ad, ae, g, af, ag, ah, ai, aj, C, D, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, E, F, au, av, aw, l, j, ax int32
	var ay, az, G, H, o, aA, aB, aC, aD, aE, aF, aG, aH, I, aI, k int32
	var aJ, aK, aL, J, K, L, h, aM, aN, aO, aP, aQ, aR, N, O, P int32
	var Q, aS, aT, aU, aV, q, aW, aX, c, i, aY, f, aZ, a0, a1, n int32
	var r, s, R, S, t, u, T, v, a2, w, U, a3, V, x, W, y int32
	var z, X, Y, A, Z, a4, e, p, a5, a6, aa, a7, a8, a9, d int32
	_ = am
	ab = m.G0
	b = ab - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B != 2 {
		goto j
	}
	ac = m.G1
	ad = m.G6
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+123470)
	a = m.M
	d = 0
a:
	m.G0 = b + 32
	return d
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if af == -1 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
		ag = m.G22
		ah = *(*int32)(unsafe.Add(a, uint32(ag)))
		m.Env.PyErr_SetNone(m, ah)
		a = m.M
		d = 0
		goto a
	}
	if B != 0 {
		goto k
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+70)))
	if ai == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = m.G1
	if aj != 0 {
		goto m
	}
	D = 73128
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + D
	ak = m.G6
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, C+63528, b+16)
	a = m.M
	d = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	q = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aW)+70)) = uint8(q)
	aX = m.G63
	c = m.Env.PyErr_Occurred(m)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = m.G29
	if c == i {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	if c == f {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	if -1 < a0 {
		goto h
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if a1&64 == 0 {
		goto h
	}
	if i == 0 {
		goto o
	}
	n = 1
	if c == i {
		e = n
		goto b
	}
	if c == f {
		e = n
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if r != 0 {
		goto p
	}
	s = c
q:
	if s == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if R != i {
		s = R
		goto q
	}
	e = n
b:
	p = e
g:
	aa = p
s:
	if aa != 0 {
		goto d
	}
	d = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	Q = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aS)+70)) = uint8(Q)
	aT = m.G1
	aU = m.G6
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+11981)
	a = m.M
	d = Q
	goto a
i:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aI = Fn2391(m, g, l1, b+28)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch aI {
	case 0:
		goto t
	case 1:
		h = k
		goto u
	default:
	}
e:
	h = 0
u:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aM == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = Fn2416(m, aN, h, l2)
	a = m.M
	d = aO
	goto a
l:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+69)))
	if an == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	ao = m.G63
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetNone(m, ap)
	a = m.M
	d = 0
	goto a
m:
	D = 4734
	goto n
w:
	aq = m.G5
	if l1 != aq {
		ar = m.G1
		as = m.G6
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		m.Env.PyErr_SetString(m, at, ar+78268)
		a = m.M
		d = 0
		goto a
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+70)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F != 0 {
		goto x
	}
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+69)) = uint8(au)
	av = m.G29
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = 0
	j = Fn2400(m, g, aw, l, l, l, l)
	a = m.M
	if j == l {
		goto f
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[35])))
	if ay != az {
		d = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H == 0 {
		P = j
		goto i
	}
	goto c
x:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	aB = m.Env.PyArg_UnpackTuple(m, F, aA+4734, int32(1), int32(3), b)
	a = m.M
	if aB == o {
		d = o
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = Fn2400(m, g, aC, aD, aE, aF, 0)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = Fn2416(m, aH, aG, l2)
	a = m.M
	if I != 0 {
		d = I
		goto a
	}
	goto f
t:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[36])))
	J = 0
	Fn2398(m, k, base.B2i32(aK == aL), J)
	a = m.M
	if k == J {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto e
v:
	if h == 0 {
		goto f
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[35])))
	if aQ != aR {
		d = h
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto c
	}
	P = h
	goto i
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a7 != 0 {
		d = q
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	a8 = m.G22
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetNone(m, a9)
	a = m.M
	d = q
	goto a
h:
	a5 = m.Env.PyErr_GivenExceptionMatches(m, c, i)
	a = m.M
	if a5 != 0 {
		goto d
	}
	a6 = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	aa = a6
	goto s
o:
	V = 1
	if c == f {
		e = V
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if x == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= W {
		goto z
	}
	p = 0
	goto g
r:
	a2 = m.G14
	if i == a2 {
		e = n
		goto b
	}
	w = c
A:
	if w == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(w)+128))
	if U != f {
		w = U
		goto A
	}
	e = n
	goto b
p:
	S = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if !(1 <= S) {
		p = 0
		goto g
	}
	t = r + 16
	u = S + -1
C:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	v = base.B2i32(T == i) | base.B2i32(T == f)
	if v != 0 {
		e = v
		goto b
	}
	if u != 0 {
		t = t + 4
		u = u + -1
		goto C
	}
	e = v
	goto b
B:
	a3 = m.G14
	p = base.B2i32(f == a3)
	goto g
y:
	A = c
D:
	if A == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if Z != f {
		A = Z
		goto D
	}
	e = V
	goto b
z:
	y = x + 16
	z = W + -1
F:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = base.B2i32(X == f)
	if X == f {
		e = Y
		goto b
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto F
	}
	e = Y
	goto b
E:
	a4 = m.G14
	e = base.B2i32(f == a4)
	goto b
}
func Fn2877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, V, b, d, W, X, r, Y, Z, aa, s, e, t, u, ab, ac int32
	var h, v, w, x, y, z, A, ad, k, B, C, p, l, D, E, i int32
	var ae, af, ag, ah, F, G, q, H, ai, j, n, I, J, aj, K, L int32
	var N, O, ak, al, P, Q, R, S, T, am, o, c, an, U, ao, f int32
	g = 0
	V = m.G0
	b = V - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch W {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
		f = g
	}
b:
	m.G0 = b + 16
	return f
h:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = ao
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if an == 0 {
		goto c
	}
	Fn2880(m, 1)
	a = m.M
	U = m.G1
	Fn2373(m, U+110080, c, U+2299)
	a = m.M
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	if l == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = m.G31
	if i == ae {
		goto i
	}
	af = m.G30
	if i == af {
		goto i
	}
	ag = m.G5
	if i != ag {
		goto p
	}
i:
	ah = m.G31
	G = base.B2i32(i == ah)
q:
	if G == 0 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < H {
		j = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = H + 1
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = ai
s:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aj = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[38])))
	if K == 0 {
		goto t
	}
	L = m.G1
	N = K + -1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[38]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(L+917812+N<<2)+uint32(_consts[39])))
	m.Env.X_Py_NewReference(m, O)
	a = m.M
	o = O
u:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	f = o
	goto b
j:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
v:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	h = m.Env.PyObject_VectorcallMethod(m, ac, b+4, int32(-2147483647), u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto k
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	x = 111
	if h == 0 {
		c = x
		goto a
	}
	y = Fn2879(m, l0, h, b+12)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto l
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if y == 1 {
		goto w
	}
	if y != 0 {
		c = x
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	p = ad
	goto d
o:
	if l2 != 0 {
		goto j
	}
	c = 113
	goto a
n:
	if l2 != 0 {
		goto x
	}
	c = 111
	goto a
m:
	X = m.G5
	if l2 == X {
		goto j
	}
	r = 109
	if l2 == 0 {
		c = r
		goto a
	}
	Y = m.G1
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+34428)
	a = m.M
	c = r
	goto a
x:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < s {
		p = l2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = s + 1
	p = l2
	goto d
w:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
p:
	F = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= F {
		G = F
		goto q
	}
	c = 112
	goto a
r:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto c
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = T + 1
	goto c
t:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[35])))
	P = m.Env.X_PyObject_GC_New(m, al)
	a = m.M
	if P != 0 {
		o = P
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		f = g
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		f = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = g
	goto b
}
func Fn2883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, W, X, d, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, e, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an, t int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[40])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 73128
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 123923
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+123345, b)
	a = m.M
a:
	H = m.G1
	Fn2373(m, H+73056, 117, H+2299)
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
	Fn2373(m, L+73056, 117, L+2299)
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	p = Fn2885(m, ai, ah+1367, aj, f, ak, al, am)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = p
		R = f
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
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
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[41])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[42])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 28 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[42]))) = A
	e = *(*int32)(unsafe.Add(a, uint32(z+917812+A<<2)+3460))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	ac = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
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
	g = l
	goto e
g:
	W = m.G1
	X = Fn2868(m, l3, l1+l2<<2, b+64, b+76, l2, r, W+73128)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 73128
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+123345, b+32)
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
func Fn4254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, R, b, S, l, n, r, T, U, e, h, V, W, X, i, s int32
	var c, Y, t, Z, u, aa, j, ab, ac, ad, v, w, ae, f, x, y int32
	var af, z, A, B, ag, C, ah, D, ai, aj, d, E, F, G, ak, al int32
	var H, I, o, J, K, L, p, N, g, O, P, Q, k int32
	var am int64
	_, _ = X, ad
	q = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	S = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	if l3 == q {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 90288
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 123923
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, j+123345, b)
	a = m.M
a:
	Q = m.G1
	Fn3995(m, Q+90103, 259, Q+2329)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
h:
	if f != 0 {
		goto m
	}
	p = 261
i:
	N = m.G1
	Fn3995(m, N+90103, p, N+2329)
	a = m.M
	g = 0
d:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		k = g
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = g
	goto c
n:
	ae = m.Env.PyObject_GetAttr(m, c, t)
	a = m.M
	f = ae
	goto h
o:
	if e == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	Y = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[49])))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	if u == 0 {
		goto n
	}
	aa = m.T0[u].(func(*base.Module, int32, int32) int32)(m, c, t)
	a = m.M
	f = aa
	goto h
f:
	if l2 != 1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	c = i
	goto b
g:
	T = m.G1
	U = Fn4207(m, l3, l1+l2<<2, b+56, b+52, l2, l, T+90288)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U < 0 {
		goto o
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 90288
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 123923
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+123345, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto g
m:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto j
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	af = m.G5
	if f != af {
		goto q
	}
	z = m.G30
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < A {
		g = z
		goto d
	}
	B = m.G30
	*(*int32)(unsafe.Add(a, uint32(B))) = A + 1
	g = B
	goto d
q:
	ag = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[49])))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if D == 0 {
		goto r
	}
	ai = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = ai
s:
	E = 264
	if d == 0 {
		p = E
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
t:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	H = m.Env.PyObject_VectorcallMethod(m, al, b+56, int32(-2147483647), G)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto e
	}
	o = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		K = o
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto e
	}
	K = J
u:
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if H != 0 {
		g = H
		goto d
	}
	p = E
	goto i
r:
	aj = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = aj
	goto s
}
func Fn4338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, S, b, T, n, o, s, U, V, e, j, W, X, Y, k, t int32
	var c, Z, u, aa, v, ab, l, ac, ad, ae, w, x, af, f, y, z int32
	var A, ag, ah, p, B, ai, aj, ak, C, al, D, am, an, d, E, ao int32
	var F, ap, G, aq, ar, q, H, I, J, K, L, N, O, g, h, P int32
	var Q, R, i int32
	var as int64
	_, _ = Y, ae
	r = 0
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	T = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == r {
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
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 25091
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 123923
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+123345, b)
	a = m.M
a:
	R = m.G1
	Fn3995(m, R+24978, 704, R+2329)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
g:
	y = 0
	if f != 0 {
		goto l
	}
	J = 706
m:
	K = 0
	L = J
n:
	Fn3951(m, K)
	a = m.M
	N = m.G1
	Fn3995(m, N+24978, L, N+2329)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		i = y
		goto b
	}
	g = y
	h = O
c:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		i = g
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		i = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = g
	goto b
o:
	af = m.Env.PyObject_GetAttr(m, c, u)
	a = m.M
	f = af
	goto g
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
d:
	Z = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[51])))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	if v == 0 {
		goto o
	}
	ab = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, u)
	a = m.M
	f = ab
	goto g
e:
	if l2 != 1 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < t {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	c = k
	goto d
f:
	U = m.G1
	V = Fn4207(m, l3, l1+l2<<2, b+64, b+76, l2, n, U+25091)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V < 0 {
		goto p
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 25091
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 123923
	W = m.G10
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, j+123345, b+32)
	a = m.M
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < s {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = s + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto f
l:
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
	ag = m.G5
	if f != ag {
		goto s
	}
	ah = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[53])))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		g = p
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[53])))
	g = aj
	h = c
	goto c
s:
	ak = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[51])))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if D == 0 {
		goto t
	}
	am = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = am
u:
	E = 709
	if d == 0 {
		J = E
		goto m
	}
	ao = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[52])))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if G == 0 {
		goto v
	}
	aq = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	q = aq
w:
	if q == 0 {
		K = d
		L = E
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	g = q
	h = c
	goto c
t:
	an = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = an
	goto u
v:
	ar = m.Env.PyObject_GetAttr(m, d, F)
	a = m.M
	q = ar
	goto w
}
func Fn4358(m *base.Module) int32 {
	a := m.M
	var I, b, p, J, q, r, s, h, K, L, t, u, N, v, k, O int32
	var w, c, P, x, i, y, d, l, Q, R, z, e, A, S, f, n int32
	var T, U, B, g, j, V, W, X, C, D, Y, E, Z, aa, F, o int32
	var G, H int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	I = m.G0
	b = I - 32
	m.G0 = b
	p = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	ab = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57]))) = s
	if s == 0 {
		goto a
	}
	h = m.G1
	ac = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	K = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	t = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[63]))) = v
	if v == 0 {
		goto a
	}
	k = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	ad = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	w = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66]))) = w
	if w == 0 {
		goto a
	}
	c = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	ae = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	x = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = x
	if x == 0 {
		goto a
	}
	i = m.G1
	ah = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	y = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75]))) = y
	if y == 0 {
		goto a
	}
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	l = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	z = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[78]))) = z
	if z == 0 {
		goto a
	}
	e = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	A = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83]))) = A
	if A == 0 {
		goto a
	}
	S = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	n = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	U = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	B = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84]))) = B
	if B == 0 {
		goto a
	}
	g = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	j = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	C = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[87]))) = E
	if E == 0 {
		goto a
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = m.G1
	F = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[88]))) = F
	if F == 0 {
		goto a
	}
	o = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	G = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91]))) = G
	if G != 0 {
		H = 0
		goto b
	}
a:
	H = -1
b:
	m.G0 = b + 32
	return H
}
func Fn4696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, T, b, U, r, s, w, V, W, d, k, X, Y, Z, l, x int32
	var f, y, n, z, aa, A, B, g, ab, o, ac, ad, ae, C, D, af int32
	var E, F, G, H, I, e, J, ag, h, ah, ai, aj, ak, al, p, K int32
	var L, t, N, i, O, u, P, Q, c, q, R, S, j int32
	var am int64
	_, _, _ = Z, ab, ae
	v = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	U = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == v {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 73128
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 123923
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, o+123345, b)
	a = m.M
a:
	I = m.G1
	Fn4407(m, I+73006, 309, I+2647)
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
d:
	O = m.G1
	Fn4407(m, O+73006, 309, O+2647)
	a = m.M
	u = 0
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		c = u
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		c = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = u
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
m:
	ag = m.G2
	h = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	p = Fn4676(m, ah, ag+2763, ai, e, aj, ak, al)
	a = m.M
	if p == 0 {
		i = e
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = t
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < N {
		c = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = N + 1
	c = p
	goto b
j:
	af = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[af].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		e = E
		goto h
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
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
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[93])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[94])))
	if z < 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aa != 12 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[94]))) = B
	g = *(*int32)(unsafe.Add(a, uint32(A+932916+B<<2)+1760))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ab = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
	goto h
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	V = m.G1
	W = Fn4667(m, l3, l1+l2<<2, b+64, b+76, l2, r, V+73128)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 73128
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, k+123345, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn4704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, e, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, c, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, d, q, S, T, j int32
	var an, r int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 36177
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 123923
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+123345, b)
	a = m.M
a:
	H = m.G1
	Fn4407(m, H+36134, 322, H+2647)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = d
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = Q
	goto b
d:
	L = m.G1
	Fn4407(m, L+36134, 322, L+2647)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		d = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		d = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	p = Fn4676(m, ai, ah+2765, aj, f, ak, al, am)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		d = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = p
		R = f
		goto h
	}
	d = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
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
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[100])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[101])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 36 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[101]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+932916+A<<2)+1832))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	ac = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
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
	g = l
	goto e
g:
	W = m.G1
	X = Fn4667(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+36177)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 36177
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+123345, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn4713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, T, b, U, r, s, w, V, W, d, k, X, Y, Z, l, x int32
	var f, y, n, z, aa, A, B, g, ab, o, ac, ad, ae, C, D, af int32
	var E, F, G, H, I, e, J, ag, h, ah, ai, aj, ak, al, p, K int32
	var L, t, N, i, O, u, P, Q, c, q, R, S, j int32
	var am int64
	_, _, _ = Z, ab, ae
	v = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	U = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == v {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 78612
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 123923
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, o+123345, b)
	a = m.M
a:
	I = m.G1
	Fn4407(m, I+78530, 357, I+2647)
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
d:
	O = m.G1
	Fn4407(m, O+78530, 357, O+2647)
	a = m.M
	u = 0
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		c = u
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		c = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = u
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
m:
	ag = m.G2
	h = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	p = Fn4676(m, ah, ag+2768, ai, e, aj, ak, al)
	a = m.M
	if p == 0 {
		i = e
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = t
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < N {
		c = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = N + 1
	c = p
	goto b
j:
	af = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[af].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		e = E
		goto h
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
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
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[105])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[106])))
	if z < 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aa != 12 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[106]))) = B
	g = *(*int32)(unsafe.Add(a, uint32(A+932916+B<<2)+1940))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ab = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
	goto h
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	V = m.G1
	W = Fn4667(m, l3, l1+l2<<2, b+64, b+76, l2, r, V+78612)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 78612
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, k+123345, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn4715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, T, b, U, r, s, w, V, W, d, k, X, Y, Z, l, x int32
	var f, y, n, z, aa, A, B, g, ab, o, ac, ad, ae, C, D, af int32
	var E, F, G, H, I, e, J, ag, h, ah, ai, aj, ak, al, p, K int32
	var L, t, N, i, O, u, P, Q, c, q, R, S, j int32
	var am int64
	_, _, _ = Z, ab, ae
	v = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	U = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == v {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 28806
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 123923
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, o+123345, b)
	a = m.M
a:
	I = m.G1
	Fn4407(m, I+28723, 364, I+2647)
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
d:
	O = m.G1
	Fn4407(m, O+28723, 364, O+2647)
	a = m.M
	u = 0
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		c = u
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		c = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = u
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
m:
	ag = m.G2
	h = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	p = Fn4676(m, ah, ag+2769, ai, e, aj, ak, al)
	a = m.M
	if p == 0 {
		i = e
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = t
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < N {
		c = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = N + 1
	c = p
	goto b
j:
	af = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[af].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		e = E
		goto h
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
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
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[110])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[111])))
	if z < 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aa != 12 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[111]))) = B
	g = *(*int32)(unsafe.Add(a, uint32(A+932916+B<<2)+1976))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ab = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
	goto h
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	V = m.G1
	W = Fn4667(m, l3, l1+l2<<2, b+64, b+76, l2, r, V+28806)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 28806
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, k+123345, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn4723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, T, b, U, r, s, w, V, W, d, k, X, Y, Z, l, x int32
	var f, y, n, z, aa, A, B, g, ab, o, ac, ad, ae, C, D, af int32
	var E, F, G, H, I, e, J, ag, h, ah, ai, aj, ak, al, p, K int32
	var L, t, N, i, O, u, P, Q, c, q, R, S, j int32
	var am int64
	_, _, _ = Z, ab, ae
	v = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	U = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == v {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 54629
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 123923
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, o+123345, b)
	a = m.M
a:
	I = m.G1
	Fn4407(m, I+54551, 392, I+2647)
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
d:
	O = m.G1
	Fn4407(m, O+54551, 392, O+2647)
	a = m.M
	u = 0
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		c = u
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		c = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = u
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
m:
	ag = m.G2
	h = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	p = Fn4676(m, ah, ag+2773, ai, e, aj, ak, al)
	a = m.M
	if p == 0 {
		i = e
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = t
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < N {
		c = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = N + 1
	c = p
	goto b
j:
	af = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[af].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		e = E
		goto h
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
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
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[115])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[116])))
	if z < 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aa != 12 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[116]))) = B
	g = *(*int32)(unsafe.Add(a, uint32(A+932916+B<<2)+2120))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ab = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
	goto h
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	V = m.G1
	W = Fn4667(m, l3, l1+l2<<2, b+64, b+76, l2, r, V+54629)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 54629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, k+123345, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn5261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, V, b, W, r, s, v, X, w, Y, d, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, e, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, c, q, T, U, j int32
	var ao, t int64
	_, _, _ = ab, ad, ag
	u = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 10422
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 123923
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+123345, b)
	a = m.M
a:
	I = m.G1
	Fn5024(m, I+10388, 129, I+2224)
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
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = c
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = R
	goto b
d:
	N = m.G1
	Fn5024(m, N+10388, 129, N+2224)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		c = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		c = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	p = Fn5250(m, aj, ai+3165, ak, f, al, am, an)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		c = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = p
		S = f
		goto h
	}
	c = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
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
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[121])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[122])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 28 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[122]))) = B
	e = *(*int32)(unsafe.Add(a, uint32(A+936884+B<<2)+1900))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	ad = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	X = m.G1
	w = 0
	Y = Fn5240(m, l3, l1+l2<<2, b+64, b+76, l2, r, X+10422, w)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < w {
		goto n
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 10422
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+123345, b+32)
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
func Fn6491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, e, l, Y, Z, aa, n, w int32
	var h, x, o, y, ab, z, A, c, ac, p, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, i, ai, aj, ak, al, am, q, J int32
	var K, j, L, N, O, P, Q, R, d, r, S, T, k int32
	var an, g int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 52893
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 123923
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, p+123345, b)
	a = m.M
a:
	H = m.G1
	Fn6319(m, H+52846, 138, H+2770)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		k = d
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		k = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = Q
	goto b
d:
	L = m.G1
	Fn6319(m, L+52846, 138, L+2770)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		d = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	P = 0
	if O != 0 {
		d = P
		goto b
	}
	Q = P
	R = j
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
m:
	ah = m.G2
	i = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133])))
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	q = Fn6493(m, ai, ah+3988, aj, f, ak, al, am)
	a = m.M
	if q == 0 {
		j = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		d = q
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = q
		R = f
		goto h
	}
	d = q
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if D != 0 {
		f = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		j = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	j = G
	goto d
n:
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
e:
	x = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[129])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[130])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ab != 60 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[130]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+945252+A<<2)+1752))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	ac = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	h = n
	goto e
g:
	W = m.G1
	X = Fn6475(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+52893)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		h = e
		goto e
	}
	if e != 0 {
		h = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 52893
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 123923
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, l+123345, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn6907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, b, B, ac, ad, ae, g, af, ag, ah, ai, aj, C, D, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, E, F, au, av, aw, l, j, ax int32
	var ay, az, G, H, o, aA, aB, aC, aD, aE, aF, aG, aH, I, aI, k int32
	var aJ, aK, aL, J, K, L, h, aM, aN, aO, aP, aQ, aR, N, O, P int32
	var Q, aS, aT, aU, aV, q, aW, aX, c, i, aY, f, aZ, a0, a1, n int32
	var r, s, R, S, t, u, T, v, a2, w, U, a3, V, x, W, y int32
	var z, X, Y, A, Z, a4, e, p, a5, a6, aa, a7, a8, a9, d int32
	_ = am
	ab = m.G0
	b = ab - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B != 2 {
		goto j
	}
	ac = m.G1
	ad = m.G6
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+123470)
	a = m.M
	d = 0
a:
	m.G0 = b + 32
	return d
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if af == -1 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
		ag = m.G22
		ah = *(*int32)(unsafe.Add(a, uint32(ag)))
		m.Env.PyErr_SetNone(m, ah)
		a = m.M
		d = 0
		goto a
	}
	if B != 0 {
		goto k
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+70)))
	if ai == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = m.G1
	if aj != 0 {
		goto m
	}
	D = 73128
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + D
	ak = m.G6
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, C+63528, b+16)
	a = m.M
	d = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	q = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aW)+70)) = uint8(q)
	aX = m.G63
	c = m.Env.PyErr_Occurred(m)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = m.G29
	if c == i {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	if c == f {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	if -1 < a0 {
		goto h
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if a1&64 == 0 {
		goto h
	}
	if i == 0 {
		goto o
	}
	n = 1
	if c == i {
		e = n
		goto b
	}
	if c == f {
		e = n
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if r != 0 {
		goto p
	}
	s = c
q:
	if s == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if R != i {
		s = R
		goto q
	}
	e = n
b:
	p = e
g:
	aa = p
s:
	if aa != 0 {
		goto d
	}
	d = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	Q = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aS)+70)) = uint8(Q)
	aT = m.G1
	aU = m.G6
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+11981)
	a = m.M
	d = Q
	goto a
i:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aI = Fn6850(m, g, l1, b+28)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch aI {
	case 0:
		goto t
	case 1:
		h = k
		goto u
	default:
	}
e:
	h = 0
u:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aM == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = Fn6877(m, aN, h, l2)
	a = m.M
	d = aO
	goto a
l:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+69)))
	if an == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	ao = m.G63
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetNone(m, ap)
	a = m.M
	d = 0
	goto a
m:
	D = 4734
	goto n
w:
	aq = m.G5
	if l1 != aq {
		ar = m.G1
		as = m.G6
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		m.Env.PyErr_SetString(m, at, ar+78268)
		a = m.M
		d = 0
		goto a
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+70)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F != 0 {
		goto x
	}
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+69)) = uint8(au)
	av = m.G29
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = 0
	j = Fn6860(m, g, aw, l, l, l, l)
	a = m.M
	if j == l {
		goto f
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[136])))
	if ay != az {
		d = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H == 0 {
		P = j
		goto i
	}
	goto c
x:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	aB = m.Env.PyArg_UnpackTuple(m, F, aA+4734, int32(1), int32(3), b)
	a = m.M
	if aB == o {
		d = o
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = Fn6860(m, g, aC, aD, aE, aF, 0)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = Fn6877(m, aH, aG, l2)
	a = m.M
	if I != 0 {
		d = I
		goto a
	}
	goto f
t:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[137])))
	J = 0
	Fn6858(m, k, base.B2i32(aK == aL), J)
	a = m.M
	if k == J {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto e
v:
	if h == 0 {
		goto f
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[136])))
	if aQ != aR {
		d = h
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto c
	}
	P = h
	goto i
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a7 != 0 {
		d = q
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	a8 = m.G22
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetNone(m, a9)
	a = m.M
	d = q
	goto a
h:
	a5 = m.Env.PyErr_GivenExceptionMatches(m, c, i)
	a = m.M
	if a5 != 0 {
		goto d
	}
	a6 = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	aa = a6
	goto s
o:
	V = 1
	if c == f {
		e = V
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if x == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= W {
		goto z
	}
	p = 0
	goto g
r:
	a2 = m.G14
	if i == a2 {
		e = n
		goto b
	}
	w = c
A:
	if w == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(w)+128))
	if U != f {
		w = U
		goto A
	}
	e = n
	goto b
p:
	S = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if !(1 <= S) {
		p = 0
		goto g
	}
	t = r + 16
	u = S + -1
C:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	v = base.B2i32(T == i) | base.B2i32(T == f)
	if v != 0 {
		e = v
		goto b
	}
	if u != 0 {
		t = t + 4
		u = u + -1
		goto C
	}
	e = v
	goto b
B:
	a3 = m.G14
	p = base.B2i32(f == a3)
	goto g
y:
	A = c
D:
	if A == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if Z != f {
		A = Z
		goto D
	}
	e = V
	goto b
z:
	y = x + 16
	z = W + -1
F:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = base.B2i32(X == f)
	if X == f {
		e = Y
		goto b
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto F
	}
	e = Y
	goto b
E:
	a4 = m.G14
	e = base.B2i32(f == a4)
	goto b
}
func Fn7083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, e, l, Y, Z, aa, n, w int32
	var g, x, o, y, ab, z, A, c, ac, p, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, q, J int32
	var K, i, L, N, O, P, Q, R, d, r, S, T, j int32
	var an, k int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 95476
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 123923
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, p+123345, b)
	a = m.M
a:
	H = m.G1
	Fn6832(m, H+95287, 57, H+1506)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		j = d
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = Q
	goto b
d:
	L = m.G1
	Fn6832(m, L+95287, 57, L+1506)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		d = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		d = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	q = Fn7086(m, ai, ah+4324, aj, f, ak, al, am)
	a = m.M
	if q == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		d = q
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = q
		R = f
		goto h
	}
	d = q
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if D != 0 {
		f = D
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
e:
	x = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[139])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[140])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ab != 40 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[140]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+948980+A<<2)+1560))
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	ac = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto e
g:
	W = m.G1
	X = Fn7084(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+95476)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 95476
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 123923
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, l+123345, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn7165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, w, S, i, x, p, y, q, z, T, U, r, A, s, B int32
	var j, V, W, X, Y, Z, C, t, u, D, aa, E, F, v, c, d int32
	var ab, ac, ad, ae, G, e, f, k, H, I, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 4623
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30434
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+123345, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn6832(m, Q+4600, 413, Q+1506)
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
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 4623
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30434
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+123345, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn7153(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		h = k
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
q:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto q
	}
	v = E
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		g = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn7084(m, l3, x, b+56, b+72, l2, i, Y+4623)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	T = m.G1
	U = Fn7084(m, l3, x, b+56, b+72, l2, i, T+4623)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn7166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, V, b, W, r, s, v, X, Y, e, k, Z, aa, ab, l, w int32
	var h, x, n, y, ac, z, A, c, ad, o, ae, af, ag, B, C, ah int32
	var D, E, F, G, H, f, I, ai, t, aj, J, ak, p, K, L, i int32
	var N, O, P, Q, R, S, d, q, T, U, j int32
	var al, g int64
	_, _, _ = ab, ad, ag
	u = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	W = m.G1
	al = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 74253
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 123923
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+123345, b)
	a = m.M
a:
	H = m.G1
	Fn6832(m, H+74237, 469, H+1506)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn6832(m, N+74237, 469, N+1506)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
m:
	ai = m.G2
	t = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[151])))
	J = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[152])))
	ak = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[145])))
	p = Fn7111(m, ai+4340, aj, f, J, J, ak)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		d = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = p
		S = f
		goto h
	}
	d = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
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
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[149])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[150])))
	if y < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 56 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[150]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+948980+A<<2)+2136))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	ad = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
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
	h = l
	goto e
g:
	X = m.G1
	Y = Fn7084(m, l3, l1+l2<<2, b+64, b+76, l2, r, X+74253)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < 0 {
		goto n
	}
	if l2 != 0 {
		h = e
		goto e
	}
	if e != 0 {
		h = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 74253
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+123345, b+32)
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
func Fn7180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, b, r, s, ab, o, p, ac, ad, e, ae, t, af, u, g, ag int32
	var ah, ai, v, w, x, y, z, A, aj, B, h, C, i, D, ak, E int32
	var F, j, al, am, G, H, I, J, c, K, L, an, q, ao, N, ap int32
	var k, O, P, f, Q, R, S, T, U, V, d, l, W, X, Y, Z int32
	var n int32
	var aq int64
	_, _ = ai, al
	aa = m.G0
	b = aa - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	if l2 == 0 {
		goto f
	}
	o = m.Env.PyDict_Size(m, l2)
	a = m.M
	if o <= -1 {
		goto a
	}
	if o == 0 {
		goto f
	}
	p = 0
	ac = m.G1
	ad = Fn7084(m, l2, p, b+32, b+44, p, o, ac+7289)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ad < p {
		goto l
	}
	if e != 0 {
		h = e
		goto m
	}
	ae = m.G5
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741824 <= t {
		goto g
	}
	A = t
n:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = A + 1
g:
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	h = B
m:
	C = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[154])))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[155])))
	if D < 1 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ak != 88 {
		goto h
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[155]))) = F
	j = *(*int32)(unsafe.Add(a, uint32(E+948980+F<<2)+2424))
	base.MemoryFill(m, j, int32(0), int32(88))
	al = m.Env.PyObject_Init(m, j, i)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	c = j
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < L {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + 1
q:
	an = m.G2
	q = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[156])))
	N = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[157])))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[145])))
	k = Fn7111(m, an+4347, ao, c, N, N, ap)
	a = m.M
	if k == 0 {
		f = c
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		d = k
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P == 0 {
		U = c
		V = k
		goto i
	}
	d = k
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < Y {
		n = d
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	if Z != 0 {
		n = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	n = d
e:
	m.G0 = b + 48
	return n
a:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < x {
		goto j
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	if y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
j:
	z = m.G1
	Fn6832(m, z+7273, 596, z+1506)
	a = m.M
	n = 0
	goto e
l:
	if e == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
f:
	if s < 0 {
		goto r
	}
	af = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(af)))
	if u < 1073741824 {
		A = u
		goto n
	}
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 7289
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30434
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, g+123345, b)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = V
	goto b
c:
	Q = m.G1
	Fn6832(m, Q+7273, 596, Q+1506)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		d = 0
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	T = 0
	if S != 0 {
		d = T
		goto b
	}
	U = f
	V = T
	goto i
h:
	am = *(*int32)(unsafe.Add(a, uint32(i)+152))
	G = m.T0[am].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	if G != 0 {
		c = G
		goto o
	}
	H = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		f = H
		goto c
	}
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = I + 1
	f = J
	goto c
}
func Fn7313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, aa, b, ab, ac, s, ad, ae, af, t, ag, k, ah, g, u, v int32
	var ai, aj, ak, w, d, al, am, l, n, x, y, z, A, B, h, e int32
	var C, D, c, E, F, G, H, o, I, J, an, ao, i, K, p, L int32
	var N, O, P, Q, R, q, S, T, U, V, ap, j, W, X, f, aq int32
	var Y, ar, Z int32
	r = 0
	aa = m.G0
	b = aa - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ab {
	case 0:
		goto m
	case 1:
		goto n
	default:
		Z = r
	}
o:
	m.G0 = b + 16
	return Z
i:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = ar
	goto o
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7221(m, l0)
	a = m.M
	goto i
a:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aq == 0 {
		goto b
	}
	Y = m.G1
	Fn7316(m)
	a = m.M
	Fn7208(m, Y+10607, f, Y+2397)
	a = m.M
	goto b
p:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
c:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		goto b
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = V + 1
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = m.G43
	if al == am {
		goto q
	}
	B = b + 8
	h = d
	e = 0
	C = -2147483648
r:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	c = Fn7199(m, h, B, C)
	a = m.M
	if e == D {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	o = 40
	if c == 0 {
		f = o
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	i = m.Env.PyObject_VectorcallMethod(m, ao, b+4, int32(-2147483647), J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto g
	}
	p = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		N = p
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto g
	}
	N = L
t:
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if i == 0 {
		f = o
		goto a
	}
	P = Fn7315(m, l0, i, b+12)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if P == 1 {
		goto p
	}
	if P != 0 {
		f = o
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
h:
	f = 40
	goto a
n:
	if l2 != 0 {
		goto c
	}
	goto h
m:
	ac = m.G5
	if l2 == ac {
		goto u
	}
	s = 28
	if l2 == 0 {
		f = s
		goto a
	}
	ad = m.G1
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+78268)
	a = m.M
	f = s
	goto a
u:
	t = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[158])))
	k = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[159])))
	ah = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ag, k, ah)
	a = m.M
	if g == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		d = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
	d = g
	goto e
v:
	v = m.Env.PyErr_Occurred(m)
	a = m.M
	if v == 0 {
		goto w
	}
	ai = m.G11
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_GivenExceptionMatches(m, v, aj)
	a = m.M
	if ak == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	w = Fn7211(m, k)
	a = m.M
	if w != 0 {
		d = w
		goto e
	}
	goto h
q:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
x:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
y:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto l
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	B = b + 4
	h = l
	e = n
	C = 1
	goto r
}
func Fn7320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, aa, b, ab, ac, s, ad, ae, af, t, ag, k, ah, g, u, v int32
	var ai, aj, ak, w, d, al, am, l, n, x, y, z, A, B, h, e int32
	var C, D, c, E, F, G, H, o, I, J, an, ao, i, K, p, L int32
	var N, O, P, Q, R, q, S, T, U, V, ap, j, W, X, f, aq int32
	var Y, ar, Z int32
	r = 0
	aa = m.G0
	b = aa - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ab {
	case 0:
		goto m
	case 1:
		goto n
	default:
		Z = r
	}
o:
	m.G0 = b + 16
	return Z
i:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = ar
	goto o
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7221(m, l0)
	a = m.M
	goto i
a:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aq == 0 {
		goto b
	}
	Y = m.G1
	Fn7316(m)
	a = m.M
	Fn7208(m, Y+89485, f, Y+2397)
	a = m.M
	goto b
p:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
c:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		goto b
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = V + 1
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = m.G43
	if al == am {
		goto q
	}
	B = b + 8
	h = d
	e = 0
	C = -2147483648
r:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	c = Fn7199(m, h, B, C)
	a = m.M
	if e == D {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	o = 52
	if c == 0 {
		f = o
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	i = m.Env.PyObject_VectorcallMethod(m, ao, b+4, int32(-2147483647), J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto g
	}
	p = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		N = p
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto g
	}
	N = L
t:
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if i == 0 {
		f = o
		goto a
	}
	P = Fn7315(m, l0, i, b+12)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if P == 1 {
		goto p
	}
	if P != 0 {
		f = o
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
h:
	f = 52
	goto a
n:
	if l2 != 0 {
		goto c
	}
	goto h
m:
	ac = m.G5
	if l2 == ac {
		goto u
	}
	s = 43
	if l2 == 0 {
		f = s
		goto a
	}
	ad = m.G1
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+78268)
	a = m.M
	f = s
	goto a
u:
	t = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[158])))
	k = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[159])))
	ah = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ag, k, ah)
	a = m.M
	if g == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		d = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
	d = g
	goto e
v:
	v = m.Env.PyErr_Occurred(m)
	a = m.M
	if v == 0 {
		goto w
	}
	ai = m.G11
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_GivenExceptionMatches(m, v, aj)
	a = m.M
	if ak == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	w = Fn7211(m, k)
	a = m.M
	if w != 0 {
		d = w
		goto e
	}
	goto h
q:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
x:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
y:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto l
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	B = b + 4
	h = l
	e = n
	C = 1
	goto r
}
func Fn7322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, aa, b, ab, ac, s, ad, ae, af, t, ag, k, ah, g, u, v int32
	var ai, aj, ak, w, d, al, am, l, n, x, y, z, A, B, h, e int32
	var C, D, c, E, F, G, H, o, I, J, an, ao, i, K, p, L int32
	var N, O, P, Q, R, q, S, T, U, V, ap, j, W, X, f, aq int32
	var Y, ar, Z int32
	r = 0
	aa = m.G0
	b = aa - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ab {
	case 0:
		goto m
	case 1:
		goto n
	default:
		Z = r
	}
o:
	m.G0 = b + 16
	return Z
i:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = ar
	goto o
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7221(m, l0)
	a = m.M
	goto i
a:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aq == 0 {
		goto b
	}
	Y = m.G1
	Fn7316(m)
	a = m.M
	Fn7208(m, Y+10422, f, Y+2397)
	a = m.M
	goto b
p:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
c:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		goto b
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = V + 1
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = m.G43
	if al == am {
		goto q
	}
	B = b + 8
	h = d
	e = 0
	C = -2147483648
r:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	c = Fn7199(m, h, B, C)
	a = m.M
	if e == D {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	o = 67
	if c == 0 {
		f = o
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	i = m.Env.PyObject_VectorcallMethod(m, ao, b+4, int32(-2147483647), J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto g
	}
	p = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		N = p
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto g
	}
	N = L
t:
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if i == 0 {
		f = o
		goto a
	}
	P = Fn7315(m, l0, i, b+12)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if P == 1 {
		goto p
	}
	if P != 0 {
		f = o
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
h:
	f = 67
	goto a
n:
	if l2 != 0 {
		goto c
	}
	goto h
m:
	ac = m.G5
	if l2 == ac {
		goto u
	}
	s = 55
	if l2 == 0 {
		f = s
		goto a
	}
	ad = m.G1
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+78268)
	a = m.M
	f = s
	goto a
u:
	t = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[158])))
	k = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[159])))
	ah = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ag, k, ah)
	a = m.M
	if g == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		d = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
	d = g
	goto e
v:
	v = m.Env.PyErr_Occurred(m)
	a = m.M
	if v == 0 {
		goto w
	}
	ai = m.G11
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_GivenExceptionMatches(m, v, aj)
	a = m.M
	if ak == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	w = Fn7211(m, k)
	a = m.M
	if w != 0 {
		d = w
		goto e
	}
	goto h
q:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
x:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
y:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto l
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	B = b + 4
	h = l
	e = n
	C = 1
	goto r
}
func Fn7677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, e, l, Y, Z, aa, n, w int32
	var g, x, o, y, ab, z, A, c, ac, p, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, q, J int32
	var K, i, L, N, O, P, Q, R, d, r, S, T, j int32
	var an, k int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 69330
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 123923
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, p+123345, b)
	a = m.M
a:
	H = m.G1
	Fn7555(m, H+69040, 116, H+729)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		j = d
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = Q
	goto b
d:
	L = m.G1
	Fn7555(m, L+69040, 116, L+729)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		d = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		d = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	q = Fn7679(m, ai, ah+4754, aj, f, ak, al, am)
	a = m.M
	if q == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		d = q
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = q
		R = f
		goto h
	}
	d = q
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if D != 0 {
		f = D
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
e:
	x = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[164])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[165])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ab != 44 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[165]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+954228+A<<2)+1072))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	ac = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto e
g:
	W = m.G1
	X = Fn7665(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+69330)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 69330
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 123923
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, l+123345, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn8148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, e, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, c, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, d, q, S, T, j int32
	var an, r int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 73128
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 123923
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+123345, b)
	a = m.M
a:
	H = m.G1
	Fn7957(m, H+72938, 254, H+1478)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = d
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = Q
	goto b
d:
	L = m.G1
	Fn7957(m, L+72938, 254, L+1478)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		d = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		d = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	p = Fn8128(m, ai, ah+5016, aj, f, ak, al, am)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		d = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = p
		R = f
		goto h
	}
	d = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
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
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[172])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[173])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 36 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[173]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+956708+A<<2)+1556))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	ac = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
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
	g = l
	goto e
g:
	W = m.G1
	X = Fn8126(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+73128)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 73128
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+123345, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn8175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, e, l, Y, Z, aa, n, w int32
	var g, x, o, y, ab, z, A, c, ac, p, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, q, J int32
	var K, i, L, N, O, P, Q, R, d, r, S, T, j int32
	var an, k int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 19277
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 123923
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, p+123345, b)
	a = m.M
a:
	H = m.G1
	Fn7957(m, H+19200, 438, H+1478)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		j = d
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = Q
	goto b
d:
	L = m.G1
	Fn7957(m, L+19200, 438, L+1478)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		d = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		d = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	q = Fn8128(m, ai, ah+5024, aj, f, ak, al, am)
	a = m.M
	if q == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		d = q
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = q
		R = f
		goto h
	}
	d = q
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if D != 0 {
		f = D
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
e:
	x = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[179])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[180])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ab != 40 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[180]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+956708+A<<2)+1916))
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	ac = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto e
g:
	W = m.G1
	X = Fn8126(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+19277)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 19277
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 123923
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, l+123345, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn8796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, X, s, t, w, u, Y, Z, e, k, aa, ab, ac, l int32
	var x, g, y, n, z, ad, A, B, c, ae, o, af, ag, ah, C, D int32
	var ai, E, F, G, H, I, f, J, aj, p, ak, al, K, am, q, L int32
	var N, h, O, P, Q, R, S, T, d, r, U, V, i int32
	var an, j int64
	_, _, _ = ac, ae, ah
	v = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	X = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 29187
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 123923
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+123345, b)
	a = m.M
a:
	I = m.G1
	Fn8628(m, I+29183, 304, I+775)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = d
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		i = d
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	d = S
	goto b
d:
	O = m.G1
	Fn8628(m, O+29183, 304, O+775)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		d = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	R = 0
	if Q != 0 {
		d = R
		goto b
	}
	S = R
	T = h
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	aj = m.G2
	p = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[187])))
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[188])))
	K = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[189])))
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[190])))
	q = Fn8785(m, ak, aj+5383, al, f, K, K, am)
	a = m.M
	if q == 0 {
		h = f
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		d = q
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N == 0 {
		S = q
		T = f
		goto h
	}
	d = q
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		h = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	h = H
	goto d
n:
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
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[185])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[186])))
	if z < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 40 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[186]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+961236+B<<2)+1980))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	ae = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	u = 0
	Y = m.G1
	Z = Fn8746(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, Y+29187, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < u {
		goto n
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 29187
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+123345, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn8798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, X, s, t, w, u, Y, Z, e, k, aa, ab, ac, l int32
	var x, h, y, n, z, ad, A, B, c, ae, o, af, ag, ah, C, D int32
	var ai, E, F, G, H, I, f, J, aj, p, ak, al, K, am, q, L int32
	var N, i, O, P, Q, R, S, T, d, r, U, V, j int32
	var an, g int64
	_, _, _ = ac, ae, ah
	v = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	X = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 28953
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 123923
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+123345, b)
	a = m.M
a:
	I = m.G1
	Fn8628(m, I+28949, 316, I+775)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		j = d
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	d = S
	goto b
d:
	O = m.G1
	Fn8628(m, O+28949, 316, O+775)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		d = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	R = 0
	if Q != 0 {
		d = R
		goto b
	}
	S = R
	T = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = J + 1
m:
	aj = m.G2
	p = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[187])))
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[193])))
	K = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[194])))
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[190])))
	q = Fn8785(m, ak, aj+5384, al, f, K, K, am)
	a = m.M
	if q == 0 {
		i = f
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		d = q
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N == 0 {
		S = q
		T = f
		goto h
	}
	d = q
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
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
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[191])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[192])))
	if z < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 48 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[192]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+961236+B<<2)+2016))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	ae = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	h = l
	goto e
g:
	u = 0
	Y = m.G1
	Z = Fn8746(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, Y+28953, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < u {
		goto n
	}
	if l2 != 0 {
		h = e
		goto e
	}
	if e != 0 {
		h = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 28953
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+123345, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn8817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, y, U, i, z, p, A, q, B, r, V, W, s, C, t int32
	var D, j, X, Y, Z, u, aa, ab, E, v, w, F, ac, G, H, x int32
	var c, d, ad, ae, af, ag, I, e, f, k, J, K, L, N, g, l int32
	var ah, ai, aj, n, O, P, o, Q, R, S, h int32
	var ak int64
	_, _ = Z, aj
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ak = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	z = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 76442
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30434
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+123345, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	S = m.G1
	Fn8628(m, S+76430, 454, S+775)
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
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 76442
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30434
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+123345, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn8816(m, l0, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		h = k
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if ac == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		g = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	u = 0
	aa = m.G1
	ab = Fn8746(m, l3, z, b+56, u, b+72, l2, i, aa+76442, u)
	a = m.M
	if ab < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	V = m.G1
	W = Fn8746(m, l3, z, b+56, r, b+72, l2, i, V+76442, r)
	a = m.M
	if W < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn8820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, y, U, i, z, p, A, q, B, r, V, W, s, C, t int32
	var D, j, X, Y, Z, u, aa, ab, E, v, w, F, ac, G, H, x int32
	var c, d, ad, ae, af, ag, I, e, f, k, J, K, L, N, g, l int32
	var ah, ai, aj, n, O, P, o, Q, R, S, h int32
	var ak int64
	_, _ = Z, aj
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ak = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	z = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 29227
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30434
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+123345, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	S = m.G1
	Fn8628(m, S+29215, 477, S+775)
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
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 29227
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30434
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+123345, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn8813(m, l0, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		h = k
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if ac == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		g = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	u = 0
	aa = m.G1
	ab = Fn8746(m, l3, z, b+56, u, b+72, l2, i, aa+29227, u)
	a = m.M
	if ab < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	V = m.G1
	W = Fn8746(m, l3, z, b+56, r, b+72, l2, i, V+29227, r)
	a = m.M
	if W < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn8821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, y, U, i, z, p, A, q, B, r, V, W, s, C, t int32
	var D, j, X, Y, Z, u, aa, ab, E, v, w, F, ac, G, H, x int32
	var c, d, ad, ae, af, ag, I, e, f, k, J, K, L, N, g, l int32
	var ah, ai, aj, n, O, P, o, Q, R, S, h int32
	var ak int64
	_, _ = Z, aj
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ak = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	z = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 26875
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30434
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+123345, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	S = m.G1
	Fn8628(m, S+26863, 494, S+775)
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
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 26875
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30434
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+123345, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn8814(m, l0, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		h = k
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if ac == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		g = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	u = 0
	aa = m.G1
	ab = Fn8746(m, l3, z, b+56, u, b+72, l2, i, aa+26875, u)
	a = m.M
	if ab < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	V = m.G1
	W = Fn8746(m, l3, z, b+56, r, b+72, l2, i, V+26875, r)
	a = m.M
	if W < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn9348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, s, t, w, u, X, Y, d, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, e, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, c, q, T, U, j int32
	var ao, r int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 25201
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 123923
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+123345, b)
	a = m.M
a:
	I = m.G1
	Fn8947(m, I+25167, 575, I+967)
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
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = c
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = R
	goto b
d:
	N = m.G1
	Fn8947(m, N+25167, 575, N+967)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		c = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		c = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	p = Fn9271(m, aj, ai+5612, ak, f, al, am, an)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		c = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = p
		S = f
		goto h
	}
	c = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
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
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[198])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[199])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 32 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[199]))) = B
	e = *(*int32)(unsafe.Add(a, uint32(A+963908+B<<2)+uint32(_consts[205])))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(e))) = r
	ad = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	u = 0
	X = m.G1
	Y = Fn9245(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+25201, u)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < u {
		goto n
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 25201
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+123345, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn10261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, e, l, Y, Z, aa, n, w int32
	var h, x, o, y, ab, z, A, c, ac, p, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, i, ai, aj, ak, al, am, q, J int32
	var K, j, L, N, O, P, Q, R, d, r, S, T, k int32
	var an, g int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 14406
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 123923
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, p+123345, b)
	a = m.M
a:
	H = m.G1
	Fn10022(m, H+14248, 511, H+1738)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		k = d
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		k = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = Q
	goto b
d:
	L = m.G1
	Fn10022(m, L+14248, 511, L+1738)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		d = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	P = 0
	if O != 0 {
		d = P
		goto b
	}
	Q = P
	R = j
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
m:
	ah = m.G2
	i = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[209])))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[210])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[211])))
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[212])))
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	q = Fn10196(m, ai, ah+6240, aj, f, ak, al, am)
	a = m.M
	if q == 0 {
		j = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		d = q
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = q
		R = f
		goto h
	}
	d = q
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if D != 0 {
		f = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		j = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	j = G
	goto d
n:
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
e:
	x = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[207])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[208])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ab != 48 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[208]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+973412+A<<2)+1752))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	ac = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	h = n
	goto e
g:
	W = m.G1
	X = Fn10194(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+14406)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		h = e
		goto e
	}
	if e != 0 {
		h = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 14406
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 123923
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, l+123345, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn10270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, o, ai, p, x, aj, ak, al, y, am, z, an, A, ao, ap, b int32
	var s, B, aq, t, ar, k, C, D, as, at, au, E, c, av, F, aw int32
	var G, ax, ay, e, u, H, I, J, K, L, N, O, az, v, aA, l int32
	var P, Q, aB, aC, aD, R, d, aE, S, aF, T, aG, aH, f, U, V int32
	var W, q, X, Y, r, Z, aa, aI, aJ, n, ab, ac, ad, ae, af, g int32
	var h, i, j, ag, w int32
	_ = al
	ah = m.G0
	o = ah - 16
	m.G0 = o
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if p != 0 {
		goto l
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 66589
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, x+76954, o)
	a = m.M
	y = 0
	ad = y
	ae = 541
	af = y
m:
	g = ad
	h = ae
	i = af
	j = 0
a:
	Fn9988(m, j)
	a = m.M
	Fn9988(m, g)
	a = m.M
	Fn9988(m, i)
	a = m.M
	ag = m.G1
	Fn10022(m, ag+115195, h, ag+1738)
	a = m.M
	w = 0
c:
	m.G0 = o + 16
	return w
l:
	am = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[214])))
	an = *(*int32)(unsafe.Add(a, uint32(p)+4))
	A = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if A == 0 {
		goto n
	}
	ao = m.T0[A].(func(*base.Module, int32, int32) int32)(m, p, z)
	a = m.M
	b = ao
o:
	s = 0
	if b != 0 {
		goto p
	}
	ad = 0
	ae = 541
	af = s
	goto m
n:
	ap = m.Env.PyObject_GetAttr(m, p, z)
	a = m.M
	b = ap
	goto o
p:
	B = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[215])))
	t = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[216])))
	ar = *(*int32)(unsafe.Add(a, uint32(t)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aq, t, ar)
	a = m.M
	if k == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		c = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = C + 1
	c = k
d:
	av = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[217])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if G == 0 {
		goto r
	}
	ax = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	e = ax
s:
	u = 542
	if e == 0 {
		g = c
		h = u
		i = s
		j = b
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	J = 0
	K = Fn10271(m, b, e)
	a = m.M
	if J <= K {
		goto t
	}
	g = J
	h = 541
	i = e
	j = b
	goto a
f:
	g = 0
	h = 542
	i = s
	j = b
	goto a
q:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto u
	}
	as = m.G11
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_GivenExceptionMatches(m, D, at)
	a = m.M
	if au == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	E = Fn10029(m, t)
	a = m.M
	if E == 0 {
		goto f
	}
	c = E
	goto d
r:
	ay = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	e = ay
	goto s
t:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if K != 0 {
		goto v
	}
	r = 0
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	aI = m.G30
	aJ = m.G31
	if r != 0 {
		goto w
	}
	n = aI
x:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		w = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
	w = n
	goto c
i:
	ac = 0
	g = ac
	h = u
	i = ac
	j = b
	goto a
v:
	O = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[215])))
	v = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[216])))
	aA = *(*int32)(unsafe.Add(a, uint32(v)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, az, v, aA)
	a = m.M
	if l == 0 {
		goto y
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		d = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
	d = l
j:
	aE = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[218])))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if T == 0 {
		goto z
	}
	aG = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, S)
	a = m.M
	f = aG
A:
	if f != 0 {
		goto B
	}
	g = 0
	h = u
	i = d
	j = b
	goto a
y:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto C
	}
	aB = m.G11
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_GivenExceptionMatches(m, Q, aC)
	a = m.M
	if aD == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	R = Fn10029(m, v)
	a = m.M
	if R == 0 {
		goto i
	}
	d = R
	goto j
z:
	aH = m.Env.PyObject_GetAttr(m, d, S)
	a = m.M
	f = aH
	goto A
B:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	W = 0
	q = Fn10271(m, b, f)
	a = m.M
	if !(W <= q) {
		g = f
		h = 541
		i = W
		j = b
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		r = q
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		r = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = q
	goto b
w:
	n = aJ
	goto x
}
func Fn10282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, e, l, Y, Z, aa, n, w int32
	var g, x, o, y, ab, z, A, c, ac, p, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, q, J int32
	var K, i, L, N, O, P, Q, R, d, r, S, T, j int32
	var an, k int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 14679
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 123923
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, p+123345, b)
	a = m.M
a:
	H = m.G1
	Fn10022(m, H+14629, 577, H+1738)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		j = d
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = Q
	goto b
d:
	L = m.G1
	Fn10022(m, L+14629, 577, L+1738)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		d = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		d = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[223])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	q = Fn10196(m, ai, ah+6244, aj, f, ak, al, am)
	a = m.M
	if q == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		d = q
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = q
		R = f
		goto h
	}
	d = q
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if D != 0 {
		f = D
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
e:
	x = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[219])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[220])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ab != 44 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[220]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+973412+A<<2)+1896))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	ac = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto e
g:
	W = m.G1
	X = Fn10194(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+14679)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 14679
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 123923
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, l+123345, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn10284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, e, l, Y, Z, aa, n, w int32
	var g, x, o, y, ab, z, A, c, ac, p, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, q, J int32
	var K, i, L, N, O, P, Q, R, d, r, S, T, j int32
	var an, k int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 9246
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 123923
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, p+123345, b)
	a = m.M
a:
	H = m.G1
	Fn10022(m, H+9224, 592, H+1738)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		j = d
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = Q
	goto b
d:
	L = m.G1
	Fn10022(m, L+9224, 592, L+1738)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		d = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		d = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[226])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	q = Fn10196(m, ai, ah+6245, aj, f, ak, al, am)
	a = m.M
	if q == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		d = q
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = q
		R = f
		goto h
	}
	d = q
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if D != 0 {
		f = D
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
e:
	x = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[224])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[225])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ab != 44 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[225]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+973412+A<<2)+1932))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	ac = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto e
g:
	W = m.G1
	X = Fn10194(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+9246)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 9246
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 123923
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, l+123345, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn11184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, v, S, T, U, V, j, w, W, g, o, x, p, y, z int32
	var A, B, h, C, q, r, s, X, Y, t, D, Z, u, E, aa, F int32
	var G, c, ab, ac, ad, ae, af, k, H, I, ag, ah, ai, J, K, aj int32
	var ak, L, al, am, an, ao, ap, N, aq, ar, as, at, d, au, av, aw int32
	var ax, ay, l, O, P, b, az, aA, i, Q, n int32
	var aB, aC, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
	if v != S {
		goto i
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ge(aB, aC) == 0 {
		goto c
	}
	return 1
d:
	return int32(uint32(n^-1) >> 31)
e:
	if i != 0 {
		goto j
	}
	return 1
c:
	return 0
k:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = az - aA
	goto e
a:
	return b
b:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if d != 0 {
		goto l
	}
	return -1
h:
	V = m.G36
	if f != V {
		goto m
	}
	j = 1
	if l0 == l1 {
		b = j
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G36
	if w != W {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != o {
		goto o
	}
	h = int32(uint32(g) >> 3)
p:
	if h == 0 {
		b = j
		goto a
	}
	if h == 1 {
		goto k
	}
	C = h<<2 + 8
	q = l0 + C
	r = l1 + C
	s = h
q:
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
		goto q
	}
	i = t
	goto e
i:
	T = m.G36
	if v != T {
		goto b
	}
	U = Fn11185(m, l0, l1)
	a = m.M
	return U
m:
	ag = m.G17
	if f != ag {
		goto r
	}
	if l0 != l1 {
		goto s
	}
	return 1
n:
	Z = m.G35
	if w != Z {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(u) {
		goto t
	}
	E = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_le(e, base.F64_convert_i32_s(aa*(E-u&3))) != 0 {
		b = E
		goto a
	}
	goto c
o:
	x = 3
	p = g & x
	y = o & x
	if !(uint32(p) <= uint32(y)) {
		n = -1
		goto d
	}
	if !(uint32(y) <= uint32(p)) {
		n = 1
		goto d
	}
	z = 3
	A = int32(uint32(g) >> (uint(z) % 32))
	B = (A - int32(uint32(o)>>(uint(z)%32))) * (1 - p)
	if B != 0 {
		n = B
		goto d
	}
	h = A
	goto p
t:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto u
	}
	if base.F64_le(e, float64(0)) == 0 {
		goto c
	}
	b = j
	goto a
u:
	F = u & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	G = 1
	if uint32(G) < uint32(F) {
		goto c
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		b = G
		goto a
	}
w:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if c != 0 {
		goto x
	}
	return -1
v:
	if F == 0 {
		b = j
		goto a
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto w
x:
	ab = m.G31
	if c == ab {
		goto f
	}
	ac = m.G30
	if c == ac {
		goto f
	}
	ad = m.G5
	if c != ad {
		goto y
	}
f:
	ae = m.G31
	k = base.B2i32(c == ae)
z:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		b = k
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return k
y:
	af = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	k = af
	goto z
r:
	ak = m.G37
	if f != ak {
		goto A
	}
	if l0 != l1 {
		goto B
	}
	return 1
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = m.G17
	if ah != ai {
		goto b
	}
	J = -1
	K = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if K != J {
		goto C
	}
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj != 0 {
		b = J
		goto a
	}
C:
	return int32(uint32(K^-1) >> 31)
A:
	ap = m.G38
	if f != ap {
		goto b
	}
	if l0 != l1 {
		goto D
	}
	return 1
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G37
	if L == al {
		am = Fn11189(m, l0, l1)
		a = m.M
		return am
	}
	an = m.G38
	if L != an {
		goto b
	}
	ao = Fn11190(m, l0, l1)
	a = m.M
	return ao
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G38
	if N == aq {
		ar = Fn11191(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G37
	if N != as {
		goto b
	}
	at = Fn11192(m, l0, l1)
	a = m.M
	return at
l:
	au = m.G31
	if d == au {
		goto g
	}
	av = m.G30
	if d == av {
		goto g
	}
	aw = m.G5
	if d != aw {
		goto E
	}
g:
	ax = m.G31
	l = base.B2i32(d == ax)
F:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		b = l
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = l
	goto a
E:
	ay = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ay
	goto F
j:
	if g&2 != 0 {
		goto G
	}
	Q = i
H:
	n = Q
	goto d
G:
	Q = 0 - i
	goto H
}
func Fn11200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, Q, b, R, p, q, u, S, T, e, l, U, V, W, n, v int32
	var f, X, w, Y, x, Z, o, aa, ab, ac, y, z, ad, d, g, ae int32
	var A, af, B, ag, ah, c, C, D, ai, aj, ak, al, E, F, G, H int32
	var I, am, an, h, J, r, s, K, L, i, j, N, O, P, k int32
	var ao int64
	_, _ = W, ac
	t = 0
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	R = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 64078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 123923
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, o+123345, b)
	a = m.M
a:
	P = m.G1
	Fn11106(m, P+63941, 127, P+2272)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
f:
	g = 0
	if d == g {
		r = g
		s = g
		goto g
	}
	ae = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[231])))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if B == 0 {
		goto n
	}
	ag = m.T0[B].(func(*base.Module, int32, int32) int32)(m, d, A)
	a = m.M
	c = ag
o:
	if c != 0 {
		goto p
	}
	r = 0
	s = d
g:
	Fn11094(m, s)
	a = m.M
	Fn11094(m, r)
	a = m.M
	K = m.G1
	Fn11106(m, K+63941, 128, K+2272)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		k = g
		goto b
	}
	i = L
	j = g
h:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		k = j
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
q:
	ad = m.Env.PyObject_GetAttr(m, f, w)
	a = m.M
	d = ad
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
c:
	X = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[230])))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if x == 0 {
		goto q
	}
	Z = m.T0[x].(func(*base.Module, int32, int32) int32)(m, f, w)
	a = m.M
	d = Z
	goto f
d:
	if l2 != 1 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	f = n
	goto c
e:
	S = m.G1
	T = Fn11177(m, l3, l1+l2<<2, b+64, b+76, l2, p, S+64078)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T < 0 {
		goto r
	}
	if l2 != 0 {
		f = e
		goto c
	}
	if e != 0 {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 64078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 123923
	U = m.G10
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, l+123345, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < u {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = u + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto e
n:
	ah = m.Env.PyObject_GetAttr(m, d, A)
	a = m.M
	c = ah
	goto o
p:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	ai = m.G31
	if c == ai {
		goto j
	}
	aj = m.G30
	if c == aj {
		goto j
	}
	ak = m.G5
	if c != ak {
		goto u
	}
j:
	al = m.G31
	G = base.B2i32(c == al)
v:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	am = m.G31
	an = m.G30
	if G != 0 {
		goto w
	}
	h = am
x:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		i = f
		j = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = J + 1
	i = f
	j = h
	goto h
u:
	E = 0
	F = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if F < E {
		r = c
		s = E
		goto g
	}
	G = F
	goto v
w:
	h = an
	goto x
}
func Fn11286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, v, S, T, U, V, j, w, W, g, o, x, p, y, z int32
	var A, B, h, C, q, r, s, X, Y, t, D, Z, u, E, aa, F int32
	var G, c, ab, ac, ad, ae, af, k, H, I, ag, ah, ai, J, K, aj int32
	var ak, L, al, am, an, ao, ap, N, aq, ar, as, at, d, au, av, aw int32
	var ax, ay, l, O, P, b, az, aA, i, Q, n int32
	var aB, aC, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
	if v != S {
		goto i
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_le(aB, aC) == 0 {
		goto c
	}
	return 1
d:
	return base.B2i32(n < 1)
e:
	if i != 0 {
		goto j
	}
	return 1
c:
	return 0
k:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = az - aA
	goto e
a:
	return b
b:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if d != 0 {
		goto l
	}
	return -1
h:
	V = m.G36
	if f != V {
		goto m
	}
	j = 1
	if l0 == l1 {
		b = j
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G36
	if w != W {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != o {
		goto o
	}
	h = int32(uint32(g) >> 3)
p:
	if h == 0 {
		b = j
		goto a
	}
	if h == 1 {
		goto k
	}
	C = h<<2 + 8
	q = l0 + C
	r = l1 + C
	s = h
q:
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
		goto q
	}
	i = t
	goto e
i:
	T = m.G36
	if v != T {
		goto b
	}
	U = Fn11221(m, l0, l1)
	a = m.M
	return U
m:
	ag = m.G17
	if f != ag {
		goto r
	}
	if l0 != l1 {
		goto s
	}
	return 1
n:
	Z = m.G35
	if w != Z {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(u) {
		goto t
	}
	E = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ge(e, base.F64_convert_i32_s(aa*(E-u&3))) != 0 {
		b = E
		goto a
	}
	goto c
o:
	x = 3
	p = g & x
	y = o & x
	if !(uint32(p) <= uint32(y)) {
		n = -1
		goto d
	}
	if !(uint32(y) <= uint32(p)) {
		n = 1
		goto d
	}
	z = 3
	A = int32(uint32(g) >> (uint(z) % 32))
	B = (A - int32(uint32(o)>>(uint(z)%32))) * (1 - p)
	if B != 0 {
		n = B
		goto d
	}
	h = A
	goto p
t:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto u
	}
	if base.F64_ge(e, float64(0)) == 0 {
		goto c
	}
	b = j
	goto a
u:
	F = u & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	G = 1
	if uint32(G) < uint32(F) {
		b = G
		goto a
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		goto c
	}
w:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if c != 0 {
		goto x
	}
	return -1
v:
	if F == 0 {
		goto c
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		b = j
		goto a
	}
	goto w
x:
	ab = m.G31
	if c == ab {
		goto f
	}
	ac = m.G30
	if c == ac {
		goto f
	}
	ad = m.G5
	if c != ad {
		goto y
	}
f:
	ae = m.G31
	k = base.B2i32(c == ae)
z:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		b = k
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return k
y:
	af = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	k = af
	goto z
r:
	ak = m.G37
	if f != ak {
		goto A
	}
	if l0 != l1 {
		goto B
	}
	return 1
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = m.G17
	if ah != ai {
		goto b
	}
	J = -1
	K = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if K != J {
		goto C
	}
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj != 0 {
		b = J
		goto a
	}
C:
	return base.B2i32(K < 1)
A:
	ap = m.G38
	if f != ap {
		goto b
	}
	if l0 != l1 {
		goto D
	}
	return 1
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G37
	if L == al {
		am = Fn11287(m, l0, l1)
		a = m.M
		return am
	}
	an = m.G38
	if L != an {
		goto b
	}
	ao = Fn11288(m, l0, l1)
	a = m.M
	return ao
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G38
	if N == aq {
		ar = Fn11289(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G37
	if N != as {
		goto b
	}
	at = Fn11290(m, l0, l1)
	a = m.M
	return at
l:
	au = m.G31
	if d == au {
		goto g
	}
	av = m.G30
	if d == av {
		goto g
	}
	aw = m.G5
	if d != aw {
		goto E
	}
g:
	ax = m.G31
	l = base.B2i32(d == ax)
F:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		b = l
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = l
	goto a
E:
	ay = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ay
	goto F
j:
	if g&2 != 0 {
		goto G
	}
	Q = i
H:
	n = Q
	goto d
G:
	Q = 0 - i
	goto H
}
func Fn11291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, S, b, T, r, s, u, U, V, f, j, W, X, Y, k, v int32
	var c, Z, w, aa, x, ab, l, ac, ad, ae, y, z, af, d, h, ag int32
	var A, ah, B, ai, aj, e, C, D, ak, E, al, F, am, an, g, G int32
	var H, I, J, K, L, n, o, N, O, p, q, P, Q, R, i int32
	var ao int64
	_, _ = Y, ae
	t = 0
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	T = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == t {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 66919
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 123923
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+123345, b)
	a = m.M
a:
	R = m.G1
	Fn11106(m, R+66890, 860, R+2272)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
g:
	h = 0
	if d == h {
		n = h
		o = h
		goto c
	}
	ag = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[233])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if B == 0 {
		goto m
	}
	ai = m.T0[B].(func(*base.Module, int32, int32) int32)(m, d, A)
	a = m.M
	e = ai
n:
	if e != 0 {
		goto o
	}
	n = 0
	o = d
c:
	Fn11094(m, o)
	a = m.M
	Fn11094(m, n)
	a = m.M
	N = m.G1
	Fn11106(m, N+66890, 861, N+2272)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		i = h
		goto b
	}
	p = O
	q = h
p:
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < P {
		i = q
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	if Q != 0 {
		i = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = q
	goto b
q:
	af = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	d = af
	goto g
r:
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
d:
	Z = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[232])))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	if x == 0 {
		goto q
	}
	ab = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	d = ab
	goto g
e:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	c = k
	goto d
f:
	U = m.G1
	V = Fn11177(m, l3, l1+l2<<2, b+64, b+76, l2, r, U+66919)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V < 0 {
		goto r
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 66919
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 123923
	W = m.G10
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, j+123345, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < u {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = u + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto f
m:
	aj = m.Env.PyObject_GetAttr(m, d, A)
	a = m.M
	e = aj
	goto n
o:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	ak = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[234])))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if F == 0 {
		goto u
	}
	am = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	g = am
v:
	if g != 0 {
		goto w
	}
	n = e
	o = 0
	goto c
u:
	an = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	g = an
	goto v
w:
	G = 0
	H = Fn11282(m, e, g, G)
	a = m.M
	if H == G {
		n = e
		o = g
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	p = c
	q = H
	goto p
}
func Fn11301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, N, b, O, n, o, q, P, Q, e, i, R, S, T, j, r int32
	var d, U, V, W, s, X, t, Y, k, Z, aa, ab, u, v, ac, c int32
	var g, ad, ae, af, ag, w, x, y, z, ah, ai, aj, A, ak, B, al int32
	var am, an, ao, C, D, E, F, G, H, f, I, h, J, K, L, l int32
	var ap int64
	_, _ = T, ab
	p = 0
	N = m.G0
	b = N - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	O = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == p {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 62185
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 123923
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+123345, b)
	a = m.M
a:
	L = m.G1
	Fn11106(m, L+62156, 909, L+2272)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
e:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		l = h
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		l = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = h
	goto d
b:
	I = m.G1
	Fn11106(m, I+62156, f, I+2272)
	a = m.M
	h = 0
	goto e
n:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		f = g
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		f = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = g
	goto b
h:
	aj = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[236])))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ak)+76))
	if B == 0 {
		goto o
	}
	al = m.G31
	am = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, d, A, al)
	a = m.M
	C = am
p:
	if 0 <= C {
		goto q
	}
	f = 914
	goto b
i:
	g = 913
	if c == 0 {
		f = g
		goto b
	}
	ad = m.G31
	if c == ad {
		goto j
	}
	ae = m.G30
	if c == ae {
		goto j
	}
	af = m.G5
	if c != af {
		goto r
	}
j:
	ag = m.G31
	x = base.B2i32(c == ag)
s:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto k
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if x == 0 {
		goto h
	}
	ah = m.G23
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	Fn11178(m, ai)
	a = m.M
	f = g
	goto b
t:
	ac = m.Env.PyObject_GetAttr(m, d, s)
	a = m.M
	c = ac
	goto i
u:
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[235])))
	if V == 0 {
		goto h
	}
	W = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[236])))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if t == 0 {
		goto t
	}
	Y = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, s)
	a = m.M
	c = Y
	goto i
f:
	if l2 != 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		d = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
	d = j
	goto c
g:
	P = m.G1
	Q = Fn11177(m, l3, l1+l2<<2, b+64, b+76, l2, n, P+62185)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q < 0 {
		goto u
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 62185
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 123923
	R = m.G10
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, i+123345, b+32)
	a = m.M
	goto a
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < q {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = q + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto g
r:
	w = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if w < 0 {
		goto n
	}
	x = w
	goto s
o:
	an = m.G31
	ao = m.Env.PyObject_SetAttr(m, d, A, an)
	a = m.M
	C = ao
	goto p
q:
	D = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		h = D
		goto e
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = E + 1
	h = F
	goto e
}
func Fn11904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, y, U, i, z, p, A, q, B, r, V, W, s, C, t int32
	var D, j, X, Y, Z, u, aa, ab, E, v, w, F, ac, G, H, x int32
	var c, d, ad, ae, af, ag, I, e, f, k, J, K, L, N, g, l int32
	var ah, ai, aj, n, O, P, o, Q, R, S, h int32
	var ak int64
	_, _ = Z, aj
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ak = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	z = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 11547
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30434
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+123345, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	S = m.G1
	Fn11698(m, S+11528, 292, S+1714)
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
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 11547
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30434
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+123345, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn11905(m, l0, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		h = k
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if ac == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		g = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	u = 0
	aa = m.G1
	ab = Fn11866(m, l3, z, b+56, u, b+72, l2, i, aa+11547, u)
	a = m.M
	if ab < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	V = m.G1
	W = Fn11866(m, l3, z, b+56, r, b+72, l2, i, V+11547, r)
	a = m.M
	if W < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn11927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, X, r, s, w, t, Y, Z, d, j, aa, ab, ac, k int32
	var x, g, y, l, z, ad, A, B, e, ae, n, af, ag, ah, C, D int32
	var ai, E, F, G, H, I, f, J, aj, o, ak, al, K, am, p, L int32
	var N, h, O, P, Q, R, S, T, c, q, U, V, i int32
	var an, u int64
	_, _, _ = ac, ae, ah
	v = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	X = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == v {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 13331
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 123923
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, n+123345, b)
	a = m.M
a:
	I = m.G1
	Fn11698(m, I+13317, 545, I+1714)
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
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		i = c
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		i = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	c = S
	goto b
d:
	O = m.G1
	Fn11698(m, O+13317, 545, O+1714)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		c = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	R = 0
	if Q != 0 {
		c = R
		goto b
	}
	S = R
	T = h
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	aj = m.G2
	o = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[242])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[243])))
	K = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[244])))
	am = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[245])))
	p = Fn11910(m, ak, aj+7247, al, f, K, K, am)
	a = m.M
	if p == 0 {
		h = f
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		c = p
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N == 0 {
		S = p
		T = f
		goto h
	}
	c = p
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+152))
	E = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		h = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	h = H
	goto d
n:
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
e:
	y = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[240])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[241])))
	if z < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ad != 28 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[241]))) = B
	e = *(*int32)(unsafe.Add(a, uint32(A+985988+B<<2)+2276))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	ae = m.Env.PyObject_Init(m, e, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	g = k
	goto e
g:
	t = 0
	Y = m.G1
	Z = Fn11866(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, Y+13331, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < t {
		goto n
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 13331
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 123923
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+123345, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn12219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, T, b, U, o, p, v, V, W, d, j, X, Y, Z, k, w int32
	var q, x, aa, r, ab, f, y, l, ac, ad, ae, z, A, B, af, ag int32
	var ah, C, c, ai, aj, s, t, D, E, F, G, e, g, H, I, J int32
	var K, L, N, O, P, h, n, Q, R, S, i int32
	var ak int64
	_, _ = Z, ae
	u = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	U = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == u {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 20203
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 123923
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+123345, b)
	a = m.M
a:
	S = m.G1
	Fn12095(m, S+20186, 164, S+847)
	a = m.M
	i = 0
b:
	m.G0 = b + 64
	return i
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		i = h
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		i = h
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = h
	goto b
c:
	P = m.G1
	Fn12095(m, P+20186, 183, P+847)
	a = m.M
	h = 0
	goto i
d:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G43
	if ai == aj {
		goto n
	}
	e = 0
	g = c
	H = b + 60
	I = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	J = Fn12094(m, g, H, I)
	a = m.M
	if e == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if J != 0 {
		h = J
		goto i
	}
	goto c
p:
	B = m.Env.PyErr_Occurred(m)
	a = m.M
	if B == 0 {
		goto q
	}
	af = m.G11
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_GivenExceptionMatches(m, B, ag)
	a = m.M
	if ah == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	C = Fn12098(m, r)
	a = m.M
	if C == 0 {
		goto c
	}
	c = C
	goto d
r:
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
	x = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[247])))
	r = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[248])))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aa, r, ab)
	a = m.M
	if f == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	c = f
	goto d
g:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	q = k
	goto f
h:
	V = m.G1
	W = Fn12189(m, l3, l1+l2<<2, b+56, b+52, l2, o, V+20203)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W < 0 {
		goto r
	}
	if l2 != 0 {
		q = d
		goto f
	}
	if d != 0 {
		q = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 20203
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 123923
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+123345, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
n:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
v:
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
	e = t
	g = s
	H = b + 56
	I = 2
	goto o
}
func Fn12782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, T, b, U, o, p, v, V, W, d, j, X, Y, Z, k, w int32
	var q, x, aa, r, ab, f, y, l, ac, ad, ae, z, A, B, af, ag int32
	var ah, C, c, ai, aj, s, t, D, E, F, G, e, g, H, I, J int32
	var K, L, N, O, P, h, n, Q, R, S, i int32
	var ak int64
	_, _ = Z, ae
	u = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	U = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == u {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 82858
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 123923
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+123345, b)
	a = m.M
a:
	S = m.G1
	Fn12714(m, S+82851, 135, S+3029)
	a = m.M
	i = 0
b:
	m.G0 = b + 64
	return i
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		i = h
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		i = h
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = h
	goto b
c:
	P = m.G1
	Fn12714(m, P+82851, 140, P+3029)
	a = m.M
	h = 0
	goto i
d:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G43
	if ai == aj {
		goto n
	}
	e = 0
	g = c
	H = b + 60
	I = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	J = Fn12713(m, g, H, I)
	a = m.M
	if e == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if J != 0 {
		h = J
		goto i
	}
	goto c
p:
	B = m.Env.PyErr_Occurred(m)
	a = m.M
	if B == 0 {
		goto q
	}
	af = m.G11
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_GivenExceptionMatches(m, B, ag)
	a = m.M
	if ah == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	C = Fn12720(m, r)
	a = m.M
	if C == 0 {
		goto c
	}
	c = C
	goto d
r:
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
	x = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[250])))
	r = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[251])))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aa, r, ab)
	a = m.M
	if f == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	c = f
	goto d
g:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	q = k
	goto f
h:
	V = m.G1
	W = Fn12760(m, l3, l1+l2<<2, b+56, b+52, l2, o, V+82858)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W < 0 {
		goto r
	}
	if l2 != 0 {
		q = d
		goto f
	}
	if d != 0 {
		q = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 82858
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 123923
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+123345, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
n:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
v:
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
	e = t
	g = s
	H = b + 56
	I = 2
	goto o
}
func Fn12783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, T, b, U, o, p, v, V, W, d, j, X, Y, Z, k, w int32
	var q, x, aa, r, ab, f, y, l, ac, ad, ae, z, A, B, af, ag int32
	var ah, C, c, ai, aj, s, t, D, E, F, G, e, g, H, I, J int32
	var K, L, N, O, P, h, n, Q, R, S, i int32
	var ak int64
	_, _ = Z, ae
	u = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	U = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == u {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 83045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 123923
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+123345, b)
	a = m.M
a:
	S = m.G1
	Fn12714(m, S+83038, 142, S+3029)
	a = m.M
	i = 0
b:
	m.G0 = b + 64
	return i
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		i = h
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		i = h
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = h
	goto b
c:
	P = m.G1
	Fn12714(m, P+83038, 150, P+3029)
	a = m.M
	h = 0
	goto i
d:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G43
	if ai == aj {
		goto n
	}
	e = 0
	g = c
	H = b + 60
	I = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	J = Fn12713(m, g, H, I)
	a = m.M
	if e == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if J != 0 {
		h = J
		goto i
	}
	goto c
p:
	B = m.Env.PyErr_Occurred(m)
	a = m.M
	if B == 0 {
		goto q
	}
	af = m.G11
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_GivenExceptionMatches(m, B, ag)
	a = m.M
	if ah == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	C = Fn12720(m, r)
	a = m.M
	if C == 0 {
		goto c
	}
	c = C
	goto d
r:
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
	x = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[250])))
	r = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[252])))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aa, r, ab)
	a = m.M
	if f == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	c = f
	goto d
g:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	q = k
	goto f
h:
	V = m.G1
	W = Fn12760(m, l3, l1+l2<<2, b+56, b+52, l2, o, V+83045)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W < 0 {
		goto r
	}
	if l2 != 0 {
		q = d
		goto f
	}
	if d != 0 {
		q = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 83045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 123923
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+123345, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
n:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
v:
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
	e = t
	g = s
	H = b + 56
	I = 2
	goto o
}
func Fn12904(m *base.Module) int32 {
	a := m.M
	var B, b, o, c, e, C, D, E, F, G, H, I, J, K, L, p int32
	var f, N, O, P, Q, R, S, T, U, V, q, g, W, X, Y, Z int32
	var aa, ab, ac, ad, r, i, ae, af, ag, ah, ai, s, d, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, t, j, av, aw, ax, ay, az int32
	var u, h, aA, aB, aC, aD, aE, aF, aG, aH, v, w, x, l, y, n int32
	var z, A, k int32
	B = m.G0
	b = B - 64
	m.G0 = b
	o = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		k = o
		goto b
	}
	e = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
	p = Fn12915(m, b+28, b+32, J, K, L, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263]))) = p
	if p == 0 {
		goto a
	}
	f = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[260])))
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[266])))
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[267])))
	q = Fn12915(m, b+24, b+32, T, U, V, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[268]))) = q
	if q == 0 {
		goto a
	}
	g = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[260])))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[270])))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[271])))
	r = Fn12915(m, b+20, b+32, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[272]))) = r
	if r == 0 {
		goto a
	}
	i = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[260])))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[275])))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[276])))
	s = Fn12915(m, b+16, b+32, ag, ah, ai, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[277]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[281])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[282])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	t = Fn12915(m, b+12, b+32, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[284]))) = t
	if t == 0 {
		goto a
	}
	j = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[260])))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[275])))
	az = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[286])))
	u = Fn12915(m, b+8, b+32, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[287]))) = u
	if u == 0 {
		goto a
	}
	h = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[260])))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[281])))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[289])))
	v = Fn12915(m, b+4, b+32, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[290]))) = v
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		k = 0
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	l = 0
	if x == l {
		A = l
		goto c
	}
	k = l
b:
	m.G0 = b + 64
	return k
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = A
	goto b
a:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		k = o
		goto b
	}
	n = -1
	z = y + n
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		k = n
		goto b
	}
	A = n
	goto c
}
func Fn13177(m *base.Module) int32 {
	a := m.M
	var z, b, k, A, l, B, n, C, D, E, F, G, H, e, I, o int32
	var J, p, K, L, N, O, P, Q, f, R, q, S, r, T, U, V int32
	var W, X, Y, g, Z, s, aa, t, ab, ac, ad, ae, af, ag, h, ah int32
	var u, ai, v, aj, ak, al, am, an, ao, i, ap, w, aq, x, ar, as int32
	var at, au, av, aw, c, ax, ay, j, y, d int32
	_, _, _, _, _, _, _, _, _, _, _, _ = B, G, J, P, S, X, aa, af, ai, an, aq, av
	z = m.G0
	b = z - 96
	m.G0 = b
	k = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[291])))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[292])))
	B = m.Env.PyObject_GetOptionalAttr(m, A, l, b+92)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[293]))) = n
		I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[291])))
		o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294])))
		J = m.Env.PyObject_GetOptionalAttr(m, I, o, b+92)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(b)+92))
		if p != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[295]))) = p
			R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[291])))
			q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[296])))
			S = m.Env.PyObject_GetOptionalAttr(m, R, q, b+92)
			a = m.M
			r = *(*int32)(unsafe.Add(a, uint32(b)+92))
			if r != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[297]))) = r
				Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[291])))
				s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[298])))
				aa = m.Env.PyObject_GetOptionalAttr(m, Z, s, b+92)
				a = m.M
				t = *(*int32)(unsafe.Add(a, uint32(b)+92))
				if t != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[299]))) = t
					ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[291])))
					u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[300])))
					ai = m.Env.PyObject_GetOptionalAttr(m, ah, u, b+92)
					a = m.M
					v = *(*int32)(unsafe.Add(a, uint32(b)+92))
					if v != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[301]))) = v
						ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291])))
						w = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[302])))
						aq = m.Env.PyObject_GetOptionalAttr(m, ap, w, b+92)
						a = m.M
						x = *(*int32)(unsafe.Add(a, uint32(b)+92))
						if x != 0 {
							c = m.G1
							ax = m.G56
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[303]))) = ax
							ay = m.G20
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[304]))) = ay
							j = m.G9
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[305]))) = j
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[306]))) = j
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[307]))) = j
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[308]))) = x
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[309]))) = c + 998912
							y = c + 998796
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[310]))) = y
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[311]))) = c + 998920
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[312]))) = y
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[313]))) = c + 998728
							d = 0
						} else {
							ar = m.Env.PyErr_Occurred(m)
							a = m.M
							if ar != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
								as = m.G1
								at = m.G15
								au = *(*int32)(unsafe.Add(a, uint32(at)))
								av = m.Env.PyErr_Format(m, au, as+89092, b+80)
								a = m.M
							}
							aw = m.G1
							*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[308]))) = 0
							d = -1
						}
					} else {
						aj = m.Env.PyErr_Occurred(m)
						a = m.M
						if aj != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
							ak = m.G1
							al = m.G15
							am = *(*int32)(unsafe.Add(a, uint32(al)))
							an = m.Env.PyErr_Format(m, am, ak+89092, b+64)
							a = m.M
						}
						ao = m.G1
						*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[301]))) = 0
						d = -1
					}
				} else {
					ab = m.Env.PyErr_Occurred(m)
					a = m.M
					if ab != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
						ac = m.G1
						ad = m.G15
						ae = *(*int32)(unsafe.Add(a, uint32(ad)))
						af = m.Env.PyErr_Format(m, ae, ac+89092, b+48)
						a = m.M
					}
					ag = m.G1
					*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[299]))) = 0
					d = -1
				}
			} else {
				T = m.Env.PyErr_Occurred(m)
				a = m.M
				if T != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
					U = m.G1
					V = m.G15
					W = *(*int32)(unsafe.Add(a, uint32(V)))
					X = m.Env.PyErr_Format(m, W, U+89092, b+32)
					a = m.M
				}
				Y = m.G1
				*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[297]))) = 0
				d = -1
			}
		} else {
			K = m.Env.PyErr_Occurred(m)
			a = m.M
			if K != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
				L = m.G1
				N = m.G15
				O = *(*int32)(unsafe.Add(a, uint32(N)))
				P = m.Env.PyErr_Format(m, O, L+89092, b+16)
				a = m.M
			}
			Q = m.G1
			*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[295]))) = 0
			d = -1
		}
	} else {
		C = m.Env.PyErr_Occurred(m)
		a = m.M
		if C != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			D = m.G1
			E = m.G15
			F = *(*int32)(unsafe.Add(a, uint32(E)))
			G = m.Env.PyErr_Format(m, F, D+89092, b)
			a = m.M
		}
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[293]))) = 0
		d = -1
	}
	m.G0 = b + 96
	return d
}
func Fn13233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, as, at, au, av, aw, c, E, ax, d, ay, az, aA, aB, F int32
	var aC, G, r, H, s, t, I, J, u, K, aD, g, L, v, w, N int32
	var aE, O, x, f, aF, aG, aH, l, y, P, z, Q, aI, R, A, S int32
	var aJ, T, h, B, aK, C, aL, U, V, W, n, X, Y, aM, aN, aO int32
	var Z, aP, aQ, aR, i, aa, ab, aS, ac, ad, o, ae, af, j, ag, ah int32
	var aT, D, p, ai, aj, aU, aV, k, ak, al, am, an, ao, q, ap, aq int32
	var e int32
	_, _ = aR, aV
	ar = m.G0
	b = ar - 32
	m.G0 = b
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(at)
	if as == 0 {
		goto q
	}
	au = m.G1
	av = m.G25
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+61832)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
r:
	ax = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(ax)))
	if l1 == d {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto f
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aA&64 == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < F {
		goto k
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aC&64 == 0 {
		goto k
	}
	G = 1
	if l1 == d {
		g = G
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= H {
		goto u
	}
	L = 0
v:
	C = L
l:
	if C == 0 {
		goto w
	}
s:
	aL = Fn13236(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == W {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if 0 <= aL {
		goto e
	}
x:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	ap = Fn13219(m, l0, q, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap != 1 {
		goto y
	}
	e = aq
	goto a
e:
	Fn13237(m, l1, l2, l3)
	a = m.M
	goto x
w:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[314])))
	if aN != aO {
		goto z
	}
	Z = Fn13233(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	j = Z
h:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if j == 0 {
		goto A
	}
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aT)
	e = j
	goto a
f:
	aK = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aK
	goto l
k:
	if F&67108864 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto B
	}
	B = 0
o:
	C = B
	goto l
b:
	L = g
	goto v
t:
	u = l1
C:
	if u == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if K != d {
		u = K
		goto C
	}
	g = G
	goto b
u:
	s = r + 16
	t = H + -1
E:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	J = base.B2i32(I == d)
	if I == d {
		g = J
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto E
	}
	g = J
	goto b
D:
	aD = m.G14
	g = base.B2i32(d == aD)
	goto b
B:
	w = d + 16
	N = v
F:
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aE {
		goto G
	}
	O = N + -1
	if O != 0 {
		w = w + 4
		N = O
		goto F
	}
	x = 0
H:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aH&64 == 0 {
		goto c
	}
	l = 1
	if l1 == f {
		h = l
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto I
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if P < 1 {
		goto c
	}
	z = y + 16
	Q = P
J:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if aI == f {
		h = l
		goto d
	}
	R = Q + -1
	if R == 0 {
		goto c
	}
	z = z + 4
	Q = R
	goto J
G:
	B = 1
	goto o
d:
	B = h
	goto o
K:
	h = 0
	goto d
c:
	T = x + 1
	if T != v {
		x = T
		goto H
	}
	goto K
I:
	A = l1
L:
	if A == 0 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != f {
		A = S
		goto L
	}
	h = l
	goto d
M:
	aJ = m.G14
	if f == aJ {
		h = l
		goto d
	}
	goto c
N:
	Fn13224(m, l0)
	a = m.M
	goto e
z:
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[315])))
	aR = m.Env.PyObject_GetOptionalAttr(m, c, aQ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto O
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto N
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ac)
	e = ac
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto P
	}
	ad = 1
Q:
	o = Fn13193(m, i, b|4, ad+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		j = o
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		j = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = o
	goto h
P:
	ad = 2
	goto Q
A:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aV = Fn13225(m, aU, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = Fn13219(m, l0, k, b+28)
	a = m.M
	if k == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ak == 1 {
		e = ao
		goto a
	}
	Fn13220(m, ak, ao, 0)
	a = m.M
	e = an
	goto a
y:
	Fn13220(m, ap, aq, 0)
	a = m.M
	e = q
	goto a
}
func Fn13878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, b, B, ac, ad, ae, g, af, ag, ah, ai, aj, C, D, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, E, F, au, av, aw, l, j, ax int32
	var ay, az, G, H, o, aA, aB, aC, aD, aE, aF, aG, aH, I, aI, k int32
	var aJ, aK, aL, J, K, L, h, aM, aN, aO, aP, aQ, aR, N, O, P int32
	var Q, aS, aT, aU, aV, q, aW, aX, c, i, aY, f, aZ, a0, a1, n int32
	var r, s, R, S, t, u, T, v, a2, w, U, a3, V, x, W, y int32
	var z, X, Y, A, Z, a4, e, p, a5, a6, aa, a7, a8, a9, d int32
	_ = am
	ab = m.G0
	b = ab - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B != 2 {
		goto j
	}
	ac = m.G1
	ad = m.G6
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+123470)
	a = m.M
	d = 0
a:
	m.G0 = b + 32
	return d
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if af == -1 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
		ag = m.G22
		ah = *(*int32)(unsafe.Add(a, uint32(ag)))
		m.Env.PyErr_SetNone(m, ah)
		a = m.M
		d = 0
		goto a
	}
	if B != 0 {
		goto k
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+70)))
	if ai == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = m.G1
	if aj != 0 {
		goto m
	}
	D = 73128
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + D
	ak = m.G6
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, C+63528, b+16)
	a = m.M
	d = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	q = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aW)+70)) = uint8(q)
	aX = m.G63
	c = m.Env.PyErr_Occurred(m)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = m.G29
	if c == i {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	if c == f {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	if -1 < a0 {
		goto h
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if a1&64 == 0 {
		goto h
	}
	if i == 0 {
		goto o
	}
	n = 1
	if c == i {
		e = n
		goto b
	}
	if c == f {
		e = n
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if r != 0 {
		goto p
	}
	s = c
q:
	if s == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if R != i {
		s = R
		goto q
	}
	e = n
b:
	p = e
g:
	aa = p
s:
	if aa != 0 {
		goto d
	}
	d = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	Q = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aS)+70)) = uint8(Q)
	aT = m.G1
	aU = m.G6
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+11981)
	a = m.M
	d = Q
	goto a
i:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aI = Fn13822(m, g, l1, b+28)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch aI {
	case 0:
		goto t
	case 1:
		h = k
		goto u
	default:
	}
e:
	h = 0
u:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aM == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = Fn13848(m, aN, h, l2)
	a = m.M
	d = aO
	goto a
l:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+69)))
	if an == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	ao = m.G63
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetNone(m, ap)
	a = m.M
	d = 0
	goto a
m:
	D = 4734
	goto n
w:
	aq = m.G5
	if l1 != aq {
		ar = m.G1
		as = m.G6
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		m.Env.PyErr_SetString(m, at, ar+78268)
		a = m.M
		d = 0
		goto a
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+70)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F != 0 {
		goto x
	}
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+69)) = uint8(au)
	av = m.G29
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = 0
	j = Fn13831(m, g, aw, l, l, l, l)
	a = m.M
	if j == l {
		goto f
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[316])))
	if ay != az {
		d = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H == 0 {
		P = j
		goto i
	}
	goto c
x:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	aB = m.Env.PyArg_UnpackTuple(m, F, aA+4734, int32(1), int32(3), b)
	a = m.M
	if aB == o {
		d = o
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = Fn13831(m, g, aC, aD, aE, aF, 0)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = Fn13848(m, aH, aG, l2)
	a = m.M
	if I != 0 {
		d = I
		goto a
	}
	goto f
t:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[317])))
	J = 0
	Fn13829(m, k, base.B2i32(aK == aL), J)
	a = m.M
	if k == J {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto e
v:
	if h == 0 {
		goto f
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[316])))
	if aQ != aR {
		d = h
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto c
	}
	P = h
	goto i
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a7 != 0 {
		d = q
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	a8 = m.G22
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetNone(m, a9)
	a = m.M
	d = q
	goto a
h:
	a5 = m.Env.PyErr_GivenExceptionMatches(m, c, i)
	a = m.M
	if a5 != 0 {
		goto d
	}
	a6 = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	aa = a6
	goto s
o:
	V = 1
	if c == f {
		e = V
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if x == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= W {
		goto z
	}
	p = 0
	goto g
r:
	a2 = m.G14
	if i == a2 {
		e = n
		goto b
	}
	w = c
A:
	if w == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(w)+128))
	if U != f {
		w = U
		goto A
	}
	e = n
	goto b
p:
	S = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if !(1 <= S) {
		p = 0
		goto g
	}
	t = r + 16
	u = S + -1
C:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	v = base.B2i32(T == i) | base.B2i32(T == f)
	if v != 0 {
		e = v
		goto b
	}
	if u != 0 {
		t = t + 4
		u = u + -1
		goto C
	}
	e = v
	goto b
B:
	a3 = m.G14
	p = base.B2i32(f == a3)
	goto g
y:
	A = c
D:
	if A == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if Z != f {
		A = Z
		goto D
	}
	e = V
	goto b
z:
	y = x + 16
	z = W + -1
F:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = base.B2i32(X == f)
	if X == f {
		e = Y
		goto b
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto F
	}
	e = Y
	goto b
E:
	a4 = m.G14
	e = base.B2i32(f == a4)
	goto b
}
func Fn14156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, y, U, i, z, p, A, q, B, r, V, W, s, C, t int32
	var D, j, X, Y, Z, u, aa, ab, E, v, w, F, ac, G, H, x int32
	var c, d, ad, ae, af, ag, I, e, f, k, J, K, L, N, g, l int32
	var ah, ai, aj, n, O, P, o, Q, R, S, h int32
	var ak int64
	_, _ = Z, aj
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ak = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	z = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 5307
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30434
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+123345, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	S = m.G1
	Fn13806(m, S+5277, 637, S+2798)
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
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 5307
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30434
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+123345, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn14155(m, l0, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		h = k
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if ac == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		g = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	u = 0
	aa = m.G1
	ab = Fn14062(m, l3, z, b+56, u, b+72, l2, i, aa+5307, u)
	a = m.M
	if ab < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	V = m.G1
	W = Fn14062(m, l3, z, b+56, r, b+72, l2, i, V+5307, r)
	a = m.M
	if W < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn14172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, y, U, i, z, p, A, q, B, r, V, W, s, C, t int32
	var D, j, X, Y, Z, u, aa, ab, E, v, w, F, ac, G, H, x int32
	var c, d, ad, ae, af, ag, I, e, f, k, J, K, L, N, g, l int32
	var ah, ai, aj, n, O, P, o, Q, R, S, h int32
	var ak int64
	_, _ = Z, aj
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ak = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	z = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 5307
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30434
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+123345, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	S = m.G1
	Fn13806(m, S+5218, 768, S+2798)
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
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 5307
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30434
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+123345, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn14171(m, l0, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		h = k
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if ac == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		g = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	u = 0
	aa = m.G1
	ab = Fn14062(m, l3, z, b+56, u, b+72, l2, i, aa+5307, u)
	a = m.M
	if ab < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	V = m.G1
	W = Fn14062(m, l3, z, b+56, r, b+72, l2, i, V+5307, r)
	a = m.M
	if W < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto r
	}
	goto b
	goto b
}
