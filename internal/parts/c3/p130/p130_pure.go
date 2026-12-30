//go:build !arm64 && !amd64

package p130

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p129"
	"unsafe"
)

func Fn423(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G34
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G34
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G12
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G12
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G12
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G9
	if c == V {
		goto d
	}
	W = m.G10
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G9
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G14
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G34
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G9
	if d == ag {
		goto e
	}
	ah = m.G10
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G9
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G13
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G14
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G36
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G13
	if N == aq {
		ar = Fn426(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G36
	if N != as {
		goto c
	}
	at = Fn427(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G36
	if O == av {
		aw = Fn428(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G13
	if O != ax {
		goto c
	}
	ay = Fn429(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G9
	if e == az {
		goto f
	}
	aA = m.G10
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G9
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G34
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G34
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G12
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G12
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G12
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G9
	if c == V {
		goto d
	}
	W = m.G10
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G9
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G14
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G34
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G9
	if d == ag {
		goto e
	}
	ah = m.G10
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G9
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G13
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G14
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G36
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G13
	if N == aq {
		ar = Fn550(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G36
	if N != as {
		goto c
	}
	at = Fn551(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G36
	if O == av {
		aw = Fn552(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G13
	if O != ax {
		goto c
	}
	ay = Fn553(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G9
	if e == az {
		goto f
	}
	aA = m.G10
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G9
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G34
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G34
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G12
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G12
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G12
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G9
	if c == V {
		goto d
	}
	W = m.G10
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G9
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G14
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G34
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G9
	if d == ag {
		goto e
	}
	ah = m.G10
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G9
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G13
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G14
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G36
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G13
	if N == aq {
		ar = Fn762(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G36
	if N != as {
		goto c
	}
	at = Fn763(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G36
	if O == av {
		aw = Fn764(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G13
	if O != ax {
		goto c
	}
	ay = Fn765(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G9
	if e == az {
		goto f
	}
	aA = m.G10
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G9
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G34
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G34
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G12
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G12
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G12
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G9
	if c == aa {
		goto e
	}
	ab = m.G10
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G9
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G14
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G14
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G34
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G9
	if d == al {
		goto f
	}
	am = m.G10
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G9
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G13
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G13
	if S != av {
		goto F
	}
	aw = Fn766(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G36
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G36
	if T != aA {
		goto G
	}
	aB = Fn768(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G36
	if S != ax {
		goto c
	}
	ay = Fn767(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G13
	if T != aC {
		goto c
	}
	aD = Fn769(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G9
	if e == aE {
		goto g
	}
	aF = m.G10
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G9
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, p, b, az, aA, y, aB, aC, aD, d, K, aE, aF, aG, L, q int32
	var aH, aI, N, O, z, r, aJ, P, s, A, Q, R, aK, e, B, c int32
	var aL, S, aM, C, T, D, U, V, E, F, W, h, G, X, Y, aN int32
	var aO, aP, Z, aa, f, ab, t, ac, ad, ae, aQ, H, aR, n, af, ag int32
	var aS, aT, aU, ah, i, ai, aj, ak, al, am, g, aV, an, ao, ap, j int32
	var aW, aq, aX, ar, as, at, au, aY, u, v, av, aw, o, I, k, l int32
	var w, aZ, ax, x, J int32
	_ = aG
	ay = m.G0
	p = ay - 16
	m.G0 = p
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch az {
	case 0:
		goto r
	case 1:
		goto s
	default:
		J = 0
	}
k:
	m.G0 = p + 16
	return J
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn603(m, l0)
	a = m.M
	J = x
	goto k
a:
	Fn557(m, l)
	a = m.M
	w = 0
	Fn557(m, w)
	a = m.M
	Fn557(m, k)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aZ == w {
		x = w
		goto c
	}
	ax = m.G1
	Fn783(m)
	a = m.M
	Fn589(m, ax+25400, 872, ax+2522)
	a = m.M
	x = w
	goto c
e:
	k = I
	l = 0
	goto a
b:
	k = 0
	l = o
	goto a
f:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = m.Env.PyObject_IsInstance(m, aV, g)
	a = m.M
	if an == -1 {
		k = g
		l = f
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if an == 0 {
		goto t
	}
	aW = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[2])))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if ar == 0 {
		goto u
	}
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, j, aq)
	a = m.M
	if as == 0 {
		o = f
		goto b
	}
	u = as
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	J = u
	goto k
d:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto m
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		x = ak
		goto c
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	x = am
	goto c
v:
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	if t == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	ae = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[0])))
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[1])))
	aR = *(*int32)(unsafe.Add(a, uint32(H)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, H, aR)
	a = m.M
	if n == 0 {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		g = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	g = n
	goto f
o:
	X = m.T0[G].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if X != 0 {
		Z = W
		aa = X
		f = h
		ab = G
		goto n
	}
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		i = h
		goto d
	}
	aN = m.G27
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = Fn614(m, Y, aO)
	a = m.M
	if aP != 0 {
		goto v
	}
	o = h
	goto b
j:
	aL = m.G31
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B != aL {
		goto x
	}
	if S <= e {
		i = c
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(aM+e<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if T < 1073741824 {
		V = T
		E = C
		goto p
	}
	F = C
q:
	Z = e + 1
	aa = F
	f = c
	ab = 0
	goto n
s:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	if l2 == A {
		k = A
		l = s
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R != 0 {
		W = Q
		h = s
		G = R
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = Q
	B = aK
	c = s
	goto j
r:
	aA = m.G5
	if l2 == aA {
		goto y
	}
	y = 0
	if l2 == y {
		I = y
		goto e
	}
	aB = m.G1
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+25810)
	a = m.M
	I = y
	goto e
y:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(p))) = K + 93017
		aE = m.G39
		aF = *(*int32)(unsafe.Add(a, uint32(aE)))
		aG = m.Env.PyErr_Format(m, aF, K+7102, p)
		a = m.M
		L = 0
		k = L
		l = L
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = m.G31
	if q == aH {
		goto z
	}
	aI = m.G32
	if q != aI {
		goto A
	}
z:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		e = N
		B = q
		c = d
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
	e = N
	B = q
	c = d
	goto j
A:
	z = 0
	r = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if r == z {
		I = z
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aJ)+112))
	if P == 0 {
		k = z
		l = r
		goto a
	}
	W = -1
	h = r
	G = P
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
	F = E
	goto q
x:
	if S <= e {
		i = c
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+e<<2+16)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		F = D
		goto q
	}
	V = U
	E = D
	goto p
w:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto B
	}
	aS = m.G18
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, ag, aT)
	a = m.M
	if aU == 0 {
		o = f
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	ah = Fn592(m, H)
	a = m.M
	if ah == 0 {
		o = f
		goto b
	}
	g = ah
	goto f
t:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		u = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = au + 1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = aY
	goto g
u:
	at = m.Env.PyObject_GetAttr(m, j, aq)
	a = m.M
	if at == 0 {
		o = f
		goto b
	}
	u = at
	goto g
}
func Fn810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, w, Z, j, x, p, y, q, z, aa, ab, r, A, s, B int32
	var k, ac, ad, ae, af, ag, C, t, u, D, ah, E, F, v, c, d int32
	var ai, aj, ak, al, G, am, H, e, f, an, I, ao, ap, J, K, L int32
	var N, O, g, P, Q, R, S, h, l, aq, ar, as, n, T, U, o int32
	var V, W, X, i int32
	var at int64
	_, _ = ae, as
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	at = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 20997
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+99579, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn589(m, X+76157, 1162, X+2522)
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
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 20997
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+99579, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	am = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[5])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(an)+76))
	if I == 0 {
		goto q
	}
	ao = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, H, e)
	a = m.M
	J = ao
r:
	if -1 < J {
		goto s
	}
	K = m.G1
	Fn589(m, K+76157, 1163, K+2522)
	a = m.M
	g = 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		i = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = g
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto t
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
u:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto u
	}
	v = E
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = v
	d = b + 72 + v<<2
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		h = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	af = m.G1
	ag = Fn729(m, l3, x, b+56, b+72, l2, j, af+76841)
	a = m.M
	if ag < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aa = m.G1
	ab = Fn729(m, l3, x, b+56, b+72, l2, j, aa+76841)
	a = m.M
	if ab < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto v
	}
	goto e
q:
	ap = m.Env.PyObject_SetAttr(m, f, H, e)
	a = m.M
	J = ap
	goto r
s:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		g = L
		goto i
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	g = O
	goto i
}
func Fn1173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G34
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G34
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G12
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G12
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G12
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G9
	if c == V {
		goto d
	}
	W = m.G10
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G9
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G14
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G34
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G9
	if d == ag {
		goto e
	}
	ah = m.G10
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G9
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G13
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G14
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G36
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G13
	if N == aq {
		ar = Fn1174(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G36
	if N != as {
		goto c
	}
	at = Fn1175(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G36
	if O == av {
		aw = Fn1176(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G13
	if O != ax {
		goto c
	}
	ay = Fn1177(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G9
	if e == az {
		goto f
	}
	aA = m.G10
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G9
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn1264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, w, Z, j, x, p, y, q, z, aa, ab, r, A, s, B int32
	var k, ac, ad, ae, af, ag, C, t, u, D, ah, E, F, v, c, d int32
	var ai, aj, ak, al, G, am, H, e, f, an, I, ao, ap, J, K, L int32
	var N, O, g, P, Q, R, S, h, l, aq, ar, as, n, T, U, o int32
	var V, W, X, i int32
	var at int64
	_, _ = ae, as
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	at = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 20997
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+99579, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn942(m, X+72167, 910, X+1742)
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
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 20997
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+99579, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	am = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[8])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(an)+76))
	if I == 0 {
		goto q
	}
	ao = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, H, e)
	a = m.M
	J = ao
r:
	if -1 < J {
		goto s
	}
	K = m.G1
	Fn942(m, K+72167, 911, K+1742)
	a = m.M
	g = 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		i = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = g
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto t
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
u:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto u
	}
	v = E
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = v
	d = b + 72 + v<<2
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		h = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	af = m.G1
	ag = Fn1153(m, l3, x, b+56, b+72, l2, j, af+76841)
	a = m.M
	if ag < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aa = m.G1
	ab = Fn1153(m, l3, x, b+56, b+72, l2, j, aa+76841)
	a = m.M
	if ab < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto v
	}
	goto e
q:
	ap = m.Env.PyObject_SetAttr(m, f, H, e)
	a = m.M
	J = ap
	goto r
s:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		g = L
		goto i
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	g = O
	goto i
}
func Fn1274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, w, Z, j, x, p, y, q, z, aa, ab, r, A, s, B int32
	var k, ac, ad, ae, af, ag, C, t, u, D, ah, E, F, v, c, d int32
	var ai, aj, ak, al, G, am, H, e, f, an, I, ao, ap, J, K, L int32
	var N, O, g, P, Q, R, S, h, l, aq, ar, as, n, T, U, o int32
	var V, W, X, i int32
	var at int64
	_, _ = ae, as
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	at = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 20997
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+99579, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn942(m, X+72085, 954, X+1742)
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
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 20997
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+99579, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	am = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[8])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(an)+76))
	if I == 0 {
		goto q
	}
	ao = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, H, e)
	a = m.M
	J = ao
r:
	if -1 < J {
		goto s
	}
	K = m.G1
	Fn942(m, K+72085, 955, K+1742)
	a = m.M
	g = 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		i = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = g
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto t
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
u:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto u
	}
	v = E
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = v
	d = b + 72 + v<<2
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		h = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	af = m.G1
	ag = Fn1153(m, l3, x, b+56, b+72, l2, j, af+76841)
	a = m.M
	if ag < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aa = m.G1
	ab = Fn1153(m, l3, x, b+56, b+72, l2, j, aa+76841)
	a = m.M
	if ab < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto v
	}
	goto e
q:
	ap = m.Env.PyObject_SetAttr(m, f, H, e)
	a = m.M
	J = ap
	goto r
s:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		g = L
		goto i
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	g = O
	goto i
}
func Fn1458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G34
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G34
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G12
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G12
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G12
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G9
	if c == V {
		goto d
	}
	W = m.G10
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G9
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G14
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G34
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G9
	if d == ag {
		goto e
	}
	ah = m.G10
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G9
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G13
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G14
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G36
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G13
	if N == aq {
		ar = Fn1459(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G36
	if N != as {
		goto c
	}
	at = Fn1460(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G36
	if O == av {
		aw = Fn1461(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G13
	if O != ax {
		goto c
	}
	ay = Fn1462(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G9
	if e == az {
		goto f
	}
	aA = m.G10
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G9
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn1691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, Z, b, aa, q, r, z, s, ab, ac, f, n, ad, ae, af, o int32
	var A, d, B, ag, t, ah, h, C, p, ai, aj, ak, D, E, F, al int32
	var am, an, G, e, H, ao, u, ap, i, I, J, aq, ar, as, K, g int32
	var v, at, au, L, av, aw, ax, N, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, O, c, P, Q, R, S, T, w, U, x, V, j, k, W int32
	var X, Y, l int32
	var aI int64
	_, _ = af, ak
	y = 0
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	aa = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == y {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 58587
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 100125
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, p+99579, b)
	a = m.M
a:
	Y = m.G1
	Fn1535(m, Y+58569, 158, Y+1545)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
d:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		l = j
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		l = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = j
	goto c
e:
	Fn1505(m, w)
	a = m.M
	U = m.G1
	Fn1535(m, U+58569, 159, U+1545)
	a = m.M
	x = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == x {
		l = x
		goto c
	}
	j = x
	k = V
	goto d
j:
	w = 0
	goto e
f:
	H = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[10])))
	u = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[12])))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ao, u, ap)
	a = m.M
	if i == 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		g = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	g = i
k:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(v)+84))
	au = m.G44
	L = m.G9
	if v == au {
		c = L
		goto b
	}
	if at&100663296 != 0 {
		c = L
		goto b
	}
	av = m.G9
	aw = m.G44
	ax = m.Env.PyType_IsSubtype(m, v, aw)
	a = m.M
	if ax != 0 {
		c = av
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = m.G45
	az = m.G9
	if N == ay {
		c = az
		goto b
	}
	aA = m.G9
	aB = m.G45
	aC = m.Env.PyType_IsSubtype(m, N, aB)
	a = m.M
	if aC != 0 {
		c = aA
		goto b
	}
	aD = m.G9
	aE = m.Env.PyObject_IsInstance(m, d, e)
	a = m.M
	if aE != 0 {
		c = aD
		goto b
	}
	aF = m.G10
	aG = m.G9
	aH = m.Env.PyObject_IsInstance(m, d, g)
	a = m.M
	if aH != 0 {
		goto q
	}
	O = aF
r:
	c = O
b:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		j = c
		k = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	j = c
	k = d
	goto d
s:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto t
	}
	al = m.G18
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_GivenExceptionMatches(m, F, am)
	a = m.M
	if an == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	G = Fn1538(m, t)
	a = m.M
	if G == 0 {
		goto j
	}
	e = G
	goto f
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
g:
	B = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10])))
	t = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[11])))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ag, t, ah)
	a = m.M
	if h == 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		e = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	e = h
	goto f
h:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto g
i:
	s = 0
	ab = m.G1
	ac = Fn1673(m, l3, l1+l2<<2, b+64, s, b+76, l2, q, ab+58587, s)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac < s {
		goto u
	}
	if l2 != 0 {
		d = f
		goto g
	}
	if f != 0 {
		d = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 58587
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 100125
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, n+99579, b+32)
	a = m.M
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
p:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto x
	}
	aq = m.G18
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_GivenExceptionMatches(m, J, ar)
	a = m.M
	if as == 0 {
		w = e
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	K = Fn1538(m, u)
	a = m.M
	if K == 0 {
		w = e
		goto e
	}
	g = K
	goto k
q:
	O = aG
	goto r
}
func Fn1737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 20997
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+99579, b)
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
	Fn1535(m, Z+71716, 430, Z+1545)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 20997
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+99579, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[15])))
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
	Fn1535(m, N+71716, 431, N+1545)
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
	ai = Fn1673(m, l3, z, b+56, u, b+72, l2, j, ah+76841, u)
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
	ad = Fn1673(m, l3, z, b+56, r, b+72, l2, j, ac+76841, r)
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
func Fn1981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G34
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G34
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G12
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G12
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G12
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G9
	if c == aa {
		goto e
	}
	ab = m.G10
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G9
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G14
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G14
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G34
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G9
	if d == al {
		goto f
	}
	am = m.G10
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G9
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G13
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G13
	if S != av {
		goto F
	}
	aw = Fn1982(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G36
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G36
	if T != aA {
		goto G
	}
	aB = Fn1984(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G36
	if S != ax {
		goto c
	}
	ay = Fn1983(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G13
	if T != aC {
		goto c
	}
	aD = Fn1985(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G9
	if e == aE {
		goto g
	}
	aF = m.G10
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G9
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn2038(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G34
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G34
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G12
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G12
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G12
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G9
	if c == V {
		goto d
	}
	W = m.G10
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G9
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G14
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G34
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G9
	if d == ag {
		goto e
	}
	ah = m.G10
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G9
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G13
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G14
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G36
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G13
	if N == aq {
		ar = Fn2044(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G36
	if N != as {
		goto c
	}
	at = Fn2045(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G36
	if O == av {
		aw = Fn2046(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G13
	if O != ax {
		goto c
	}
	ay = Fn2047(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G9
	if e == az {
		goto f
	}
	aA = m.G10
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G9
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn2925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 48604
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 20997
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+99579, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn2794(m, U+48549, 308, U+779)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 48604
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 20997
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+99579, b+32)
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
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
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
	Fn2794(m, K+48549, 317, K+779)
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
	u = b + 72 + l2<<2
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
	e = b + 72 + v<<2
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
	ad = Fn2901(m, l3, x, b+56, b+72, l2, j, ac+48604)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn2901(m, l3, x, b+56, b+72, l2, j, X+48604)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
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
func Fn2960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 48604
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 20997
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+99579, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn2794(m, U+48467, 598, U+779)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 48604
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 20997
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+99579, b+32)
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
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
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
	Fn2794(m, K+48467, 603, K+779)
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
	u = b + 72 + l2<<2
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
	e = b + 72 + v<<2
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
	ad = Fn2901(m, l3, x, b+56, b+72, l2, j, ac+48604)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	X = m.G1
	Y = Fn2901(m, l3, x, b+56, b+72, l2, j, X+48604)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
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
func Fn3818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, w, Z, j, x, p, y, q, z, aa, ab, r, A, s, B int32
	var k, ac, ad, ae, af, ag, C, t, u, D, ah, E, F, v, c, d int32
	var ai, aj, ak, al, G, am, H, e, f, an, I, ao, ap, J, K, L int32
	var N, O, g, P, Q, R, S, h, l, aq, ar, as, n, T, U, o int32
	var V, W, X, i int32
	var at int64
	_, _ = ae, as
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	at = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 20997
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+99579, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn3764(m, X+74318, 63, X+1116)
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
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 20997
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+99579, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	am = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[21])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(an)+76))
	if I == 0 {
		goto q
	}
	ao = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, H, e)
	a = m.M
	J = ao
r:
	if -1 < J {
		goto s
	}
	K = m.G1
	Fn3764(m, K+74318, 64, K+1116)
	a = m.M
	g = 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		i = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = g
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto t
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
u:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto u
	}
	v = E
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = v
	d = b + 72 + v<<2
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		h = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	af = m.G1
	ag = Fn3804(m, l3, x, b+56, b+72, l2, j, af+76841)
	a = m.M
	if ag < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aa = m.G1
	ab = Fn3804(m, l3, x, b+56, b+72, l2, j, aa+76841)
	a = m.M
	if ab < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto v
	}
	goto e
q:
	ap = m.Env.PyObject_SetAttr(m, f, H, e)
	a = m.M
	J = ap
	goto r
s:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		g = L
		goto i
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	g = O
	goto i
}
func Fn3848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G34
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G34
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G12
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G12
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G12
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G9
	if c == aa {
		goto e
	}
	ab = m.G10
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G9
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G14
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G14
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G34
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G9
	if d == al {
		goto f
	}
	am = m.G10
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G9
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G13
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G13
	if S != av {
		goto F
	}
	aw = Fn3849(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G36
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G36
	if T != aA {
		goto G
	}
	aB = Fn3851(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G36
	if S != ax {
		goto c
	}
	ay = Fn3850(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G13
	if T != aC {
		goto c
	}
	aD = Fn3852(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G9
	if e == aE {
		goto g
	}
	aF = m.G10
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G9
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn4007(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G34
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G34
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G12
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G12
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G12
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G9
	if c == V {
		goto d
	}
	W = m.G10
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G9
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G14
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G34
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G9
	if d == ag {
		goto e
	}
	ah = m.G10
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G9
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G13
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G14
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G36
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G13
	if N == aq {
		ar = Fn4009(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G36
	if N != as {
		goto c
	}
	at = Fn4010(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G36
	if O == av {
		aw = Fn4011(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G13
	if O != ax {
		goto c
	}
	ay = Fn4012(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G9
	if e == az {
		goto f
	}
	aA = m.G10
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G9
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn4008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G34
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G34
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G12
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G12
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G12
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G9
	if c == aa {
		goto e
	}
	ab = m.G10
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G9
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G14
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G14
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G34
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G9
	if d == al {
		goto f
	}
	am = m.G10
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G9
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G13
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G13
	if S != av {
		goto F
	}
	aw = Fn4013(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G36
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G36
	if T != aA {
		goto G
	}
	aB = Fn4015(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G36
	if S != ax {
		goto c
	}
	ay = Fn4014(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G13
	if T != aC {
		goto c
	}
	aD = Fn4016(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G9
	if e == aE {
		goto g
	}
	aF = m.G10
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G9
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn4200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G34
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G34
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G12
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G12
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G12
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G9
	if c == V {
		goto d
	}
	W = m.G10
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G9
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G14
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G34
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G9
	if d == ag {
		goto e
	}
	ah = m.G10
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G9
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G13
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G14
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G36
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G13
	if N == aq {
		ar = Fn4206(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G36
	if N != as {
		goto c
	}
	at = Fn4207(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G36
	if O == av {
		aw = Fn4208(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G13
	if O != ax {
		goto c
	}
	ay = Fn4209(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G9
	if e == az {
		goto f
	}
	aA = m.G10
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G9
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn4240(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G34
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G34
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G12
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G12
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G12
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G9
	if c == aa {
		goto e
	}
	ab = m.G10
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G9
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G14
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G14
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G34
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G9
	if d == al {
		goto f
	}
	am = m.G10
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G9
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G13
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G13
	if S != av {
		goto F
	}
	aw = Fn4241(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G36
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G36
	if T != aA {
		goto G
	}
	aB = Fn4243(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G36
	if S != ax {
		goto c
	}
	ay = Fn4242(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G13
	if T != aC {
		goto c
	}
	aD = Fn4244(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G9
	if e == aE {
		goto g
	}
	aF = m.G10
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G9
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn4288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, ae, b, B, C, t, u, D, v, E, w, F, af, G, ag, H int32
	var f, I, g, ah, x, ai, h, J, y, z, K, A, L, i, N, c int32
	var aj, O, P, ak, al, am, d, an, ao, j, k, Q, R, l, S, T int32
	var n, U, V, W, o, ap, aq, ar, p, X, Y, q, Z, aa, r, ab int32
	var ac, ad, e int32
	var as, at int64
	_, _, _ = aj, am, ar
	s = 0
	ae = m.G0
	b = ae - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == s {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 46225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 20997
	aj = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	O = c + 4790
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if l2 < 2 {
		goto s
	}
	P = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, c+99579, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	ad = m.G1
	Fn4056(m, ad+46218, 883, ad+2134)
	a = m.M
	e = 0
c:
	m.G0 = b + 96
	return e
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 46225
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 20997
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, o+99579, b+32)
	a = m.M
	goto d
a:
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	j = Fn4289(m, an, ao, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if n == 0 {
		e = j
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		e = j
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		e = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = j
	goto c
i:
	switch l2 + -2 {
	case 0:
		y = s
		goto n
	case 1:
		goto u
	default:
		goto p
	}
j:
	af = m.G1
	G = 0
	ag = Fn4199(m, l3, l1+l2<<2, b+64, b+80, l2, t, af+46225, G)
	a = m.M
	if ag < G {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H != 0 {
		g = H
		goto v
	}
	f = *(*int32)(unsafe.Add(a, uint32(C)+8))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	g = f
v:
	if 1 < uint32(l2) {
		d = g
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ah == 0 {
		W = l2
		goto m
	}
	x = l2 + 1
	if x == 2 {
		d = g
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+80+x<<2)))
	if ai == 0 {
		W = x
		goto m
	}
	d = g
	goto a
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	goto j
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	goto k
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	if y != 0 {
		d = y
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(C)+8))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	d = i
	goto a
u:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	y = h
	goto n
q:
	O = c + 5543
	goto r
s:
	P = 2
	goto t
}
func Fn4324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, c, i, S, d, T, U, V, j, W, X, Y, Z, k, l, aa int32
	var n, o, ab, p, ac, q, ad, r, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, e, ao, s, ap, t, u, v, aq, w, x, ar, as, y, at int32
	var z, A, au, av, B, aw, ax, C, D, ay, E, az, F, aA, G, aB int32
	var H, I, J, aC, K, aD, L, aE, aF, f, aG, aH, N, aI, b int32
	var aJ, aK, O, P, g, aL, h, Q float64
	_ = am
	R = m.G0
	c = R - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = m.G34
	if i != S {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = m.G34
	if d != T {
		goto l
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_mul(aJ, aK))
	a = m.M
	b = U
a:
	m.G0 = c + 16
	return b
d:
	Q = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_ne(Q, float64(0)) != 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N <= 1073741823 {
		goto n
	}
	b = l0
	goto a
k:
	an = m.G12
	if i != an {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = m.G12
	if e != ao {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(s) {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = ap * (1 - s&3)
	if t != 0 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto s
	}
	b = l0
	goto a
l:
	V = m.G12
	if d != V {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(j) {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = base.F64_convert_i32_s(W * (1 - j&3))
	goto d
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if Y&1 == 0 {
		goto e
	}
	Z = m.G34
	k = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l == 0 {
		goto e
	}
	aa = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = aa
	goto a
u:
	O = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(O, float64(-1)) != 0 {
		h = O
		goto d
	}
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		h = float64(-1)
		goto d
	}
	b = 0
	goto a
e:
	n = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o == 0 {
		goto b
	}
	ab = m.G35
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ab != p {
		b = p
		goto a
	}
	ac = m.G35
	q = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < q {
		goto b
	}
	ad = m.G35
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = r
	if r != 0 {
		goto b
	}
	ae = m.G35
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 42
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, aj+99970, c)
	a = m.M
	b = 0
	goto a
f:
	aL = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aH = m.Env.PyFloat_FromDouble(m, base.F64_mul(g, aL))
	a = m.M
	b = aH
	goto a
g:
	aG = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	b = aG
	goto a
o:
	aF = m.Env.PyNumber_Multiply(m, l0, l1)
	a = m.M
	b = aF
	goto a
h:
	C = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D == 0 {
		goto c
	}
	ay = m.G35
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ay != E {
		b = E
		goto a
	}
	az = m.G35
	F = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < F {
		goto c
	}
	aA = m.G35
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = G
	if G != 0 {
		goto c
	}
	aB = m.G35
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if H == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if I == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(J) {
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = aC * (1 - J&3)
	goto g
p:
	av = m.G34
	if e != av {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(B) {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = base.F64_convert_i32_s(aw * (1 - B&3))
	goto f
j:
	at = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(at)+48))
	if z == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A == 0 {
		goto h
	}
	au = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = au
	goto a
q:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if as&1 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y <= 1073741823 {
		goto x
	}
	b = l1
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(v) {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = aq * (1 - v&3)
	if w != 0 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x <= 1073741823 {
		goto z
	}
	b = l1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
y:
	ar = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(w)*base.I64_extend_i32_s(t))
	a = m.M
	b = ar
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
	b = l1
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + 1
	b = l1
	goto a
w:
	P = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(P, float64(-1)) != 0 {
		g = P
		goto f
	}
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		g = float64(-1)
		goto f
	}
	b = 0
	goto a
i:
	L = 0
	aE = m.G1
	Fn4220(m, l0, l1, aE+99495, L)
	a = m.M
	b = L
	goto a
v:
	K = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	if K != -1 {
		f = K
		goto g
	}
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		f = -1
		goto g
	}
	b = 0
	goto a
m:
	aI = m.Env.PyFloat_FromDouble(m, base.F64_mul(h, Q))
	a = m.M
	b = aI
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = N + 1
	b = l0
	goto a
}
func Fn4604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, w, ac, x, q, r, y, s, z, ad, ae, A, g, B, t int32
	var af, h, ag, ah, ai, i, C, D, j, E, u, v, F, k, G, c int32
	var aj, H, ak, al, l, I, J, K, L, N, O, P, d, am, Q, R int32
	var S, an, ao, ap, n, T, U, V, W, e, o, X, Y, p, Z, aa int32
	var f int32
	var aq int64
	_, _, _ = ai, am, ap
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	aq = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 50439
	am = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto p
	}
	Q = d + 4790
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
	S = d + 20997
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, d+99579, b)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	V = m.G1
	Fn4474(m, V+50425, 512, V+858)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		f = e
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		f = e
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = e
	goto b
v:
	W = m.G1
	Fn4474(m, W+50425, 514, W+858)
	a = m.M
	e = 0
	goto f
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, al, b+56, int32(-2147483646), int32(0))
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
	if l == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		e = N
		goto f
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	e = P
	goto f
h:
	switch l2 + -1 {
	case 0:
		u = 0
		goto m
	case 1:
		goto x
	default:
		goto o
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
i:
	ad = m.G1
	ae = Fn4553(m, l3, l1+l2<<2, b+56, b+72, l2, q, ad+50439)
	a = m.M
	if ae < 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A != 0 {
		t = A
		goto y
	}
	g = *(*int32)(unsafe.Add(a, uint32(x)+8))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	t = g
y:
	if l2 != 0 {
		c = t
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af != 0 {
		c = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 50439
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 100125
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, h+99579, b+32)
	a = m.M
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	goto i
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto j
m:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	if u != 0 {
		c = u
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(x)+8))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	c = k
	goto c
x:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = j
	goto m
p:
	Q = d + 5543
	goto q
r:
	R = 1
	goto s
t:
	S = d + 100125
	goto u
}
func Fn4616(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G34
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G34
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G12
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G12
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G12
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G9
	if c == V {
		goto d
	}
	W = m.G10
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G9
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G14
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G34
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G9
	if d == ag {
		goto e
	}
	ah = m.G10
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G9
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G13
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G14
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G36
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G13
	if N == aq {
		ar = Fn4617(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G36
	if N != as {
		goto c
	}
	at = Fn4618(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G36
	if O == av {
		aw = Fn4619(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G13
	if O != ax {
		goto c
	}
	ay = Fn4620(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G9
	if e == az {
		goto f
	}
	aA = m.G10
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G9
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn4624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G34
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G34
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G12
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G12
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G12
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G9
	if c == aa {
		goto e
	}
	ab = m.G10
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G9
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G14
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G14
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G34
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G9
	if d == al {
		goto f
	}
	am = m.G10
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G9
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G13
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G13
	if S != av {
		goto F
	}
	aw = Fn4626(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G36
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G36
	if T != aA {
		goto G
	}
	aB = Fn4628(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G36
	if S != ax {
		goto c
	}
	ay = Fn4627(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G13
	if T != aC {
		goto c
	}
	aD = Fn4629(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G9
	if e == aE {
		goto g
	}
	aF = m.G10
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G9
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn4862(m *base.Module) int32 {
	a := m.M
	var s, b, c, t, h, d, u, v, i, j, k, e, w, x, l, n int32
	var y, o, f, z, A, p, g, B, C, q, r int32
	var D, E int64
	s = m.G0
	b = s - 16
	m.G0 = b
	c = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	D = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	h = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = h
	if h == 0 {
		goto a
	}
	d = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	i = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))) = i
	if i == 0 {
		goto a
	}
	j = m.G1
	E = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	k = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34]))) = k
	if k == 0 {
		goto a
	}
	e = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	l = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39]))) = o
	if o == 0 {
		goto a
	}
	f = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))) = p
	if p == 0 {
		goto a
	}
	g = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44]))) = q
	if q != 0 {
		r = 0
		goto b
	}
a:
	r = -1
b:
	m.G0 = b + 16
	return r
}
func Fn5034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, w, Z, j, x, p, y, q, z, aa, ab, r, A, s, B int32
	var k, ac, ad, ae, af, ag, C, t, u, D, ah, E, F, v, c, d int32
	var ai, aj, ak, al, G, am, H, e, f, an, I, ao, ap, J, K, L int32
	var N, O, g, P, Q, R, S, h, l, aq, ar, as, n, T, U, o int32
	var V, W, X, i int32
	var at int64
	_, _ = ae, as
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	at = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 20997
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+99579, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn4880(m, X+72998, 86, X+1518)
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
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 20997
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+99579, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	am = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[42])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(an)+76))
	if I == 0 {
		goto q
	}
	ao = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, H, e)
	a = m.M
	J = ao
r:
	if -1 < J {
		goto s
	}
	K = m.G1
	Fn4880(m, K+72998, 87, K+1518)
	a = m.M
	g = 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		i = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = g
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto t
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
u:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto u
	}
	v = E
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = v
	d = b + 72 + v<<2
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		h = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	af = m.G1
	ag = Fn5020(m, l3, x, b+56, b+72, l2, j, af+76841)
	a = m.M
	if ag < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aa = m.G1
	ab = Fn5020(m, l3, x, b+56, b+72, l2, j, aa+76841)
	a = m.M
	if ab < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto v
	}
	goto e
q:
	ap = m.Env.PyObject_SetAttr(m, f, H, e)
	a = m.M
	J = ap
	goto r
s:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		g = L
		goto i
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	g = O
	goto i
}
func Fn5549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G34
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G34
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G12
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G12
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G12
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G9
	if c == V {
		goto d
	}
	W = m.G10
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G9
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G14
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G34
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G9
	if d == ag {
		goto e
	}
	ah = m.G10
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G9
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G13
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G14
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G36
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G13
	if N == aq {
		ar = Fn5553(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G36
	if N != as {
		goto c
	}
	at = Fn5554(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G36
	if O == av {
		aw = Fn5555(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G13
	if O != ax {
		goto c
	}
	ay = Fn5556(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G9
	if e == az {
		goto f
	}
	aA = m.G10
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G9
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn5591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[48])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 20997
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+99579, b)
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
	Fn5423(m, Z+71612, 235, Z+1681)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 20997
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+99579, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[49])))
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
	Fn5423(m, N+71612, 236, N+1681)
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
	ai = Fn5541(m, l3, z, b+56, u, b+72, l2, j, ah+76841, u)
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
	ad = Fn5541(m, l3, z, b+56, r, b+72, l2, j, ac+76841, r)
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
func Fn5627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G34
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G34
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G12
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G12
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G12
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G9
	if c == aa {
		goto e
	}
	ab = m.G10
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G9
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G14
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G14
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G34
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G9
	if d == al {
		goto f
	}
	am = m.G10
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G9
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G13
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G13
	if S != av {
		goto F
	}
	aw = Fn5628(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G36
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G36
	if T != aA {
		goto G
	}
	aB = Fn5630(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G36
	if S != ax {
		goto c
	}
	ay = Fn5629(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G13
	if T != aC {
		goto c
	}
	aD = Fn5631(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G9
	if e == aE {
		goto g
	}
	aF = m.G10
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G9
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn5893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, w, Z, j, x, p, y, q, z, aa, ab, r, A, s, B int32
	var k, ac, ad, ae, af, ag, C, t, u, D, ah, E, F, v, c, d int32
	var ai, aj, ak, al, G, am, H, e, f, an, I, ao, ap, J, K, L int32
	var N, O, g, P, Q, R, S, h, l, aq, ar, as, n, T, U, o int32
	var V, W, X, i int32
	var at int64
	_, _ = ae, as
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	at = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 20997
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+99579, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn5784(m, X+73738, 68, X+1243)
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
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 20997
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+99579, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	am = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[52])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(an)+76))
	if I == 0 {
		goto q
	}
	ao = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, H, e)
	a = m.M
	J = ao
r:
	if -1 < J {
		goto s
	}
	K = m.G1
	Fn5784(m, K+73738, 69, K+1243)
	a = m.M
	g = 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		i = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = g
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto t
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
u:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto u
	}
	v = E
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = v
	d = b + 72 + v<<2
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		h = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	af = m.G1
	ag = Fn5888(m, l3, x, b+56, b+72, l2, j, af+76841)
	a = m.M
	if ag < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aa = m.G1
	ab = Fn5888(m, l3, x, b+56, b+72, l2, j, aa+76841)
	a = m.M
	if ab < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto v
	}
	goto e
q:
	ap = m.Env.PyObject_SetAttr(m, f, H, e)
	a = m.M
	J = ap
	goto r
s:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		g = L
		goto i
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	g = O
	goto i
}
func Fn6803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G34
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G34
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G12
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G12
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G12
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G9
	if c == aa {
		goto e
	}
	ab = m.G10
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G9
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G14
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G14
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G34
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G9
	if d == al {
		goto f
	}
	am = m.G10
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G9
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G13
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G13
	if S != av {
		goto F
	}
	aw = Fn6809(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G36
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G36
	if T != aA {
		goto G
	}
	aB = Fn6811(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G36
	if S != ax {
		goto c
	}
	ay = Fn6810(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G13
	if T != aC {
		goto c
	}
	aD = Fn6812(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G9
	if e == aE {
		goto g
	}
	aF = m.G10
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G9
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn6825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ac, b, ad, t, u, A, ae, af, e, n, ag, ah, ai, o, B int32
	var d, C, p, D, aj, E, F, f, ak, q, al, am, an, G, H, ao int32
	var I, J, K, L, N, g, O, ap, j, aq, ar, as, at, au, c, P int32
	var Q, av, aw, R, k, S, v, T, U, V, W, ax, r, w, X, s int32
	var Y, x, Z, h, i, aa, ab, l int32
	var ay, y int64
	_, _, _ = ai, ak, an
	z = 0
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	ad = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == z {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 18934
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 100125
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, q+99579, b)
	a = m.M
a:
	N = m.G1
	Fn6649(m, N+18908, 229, N+1841)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
b:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		l = i
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = i
	goto c
d:
	Fn6621(m, s)
	a = m.M
	Y = m.G1
	Fn6649(m, Y+18908, 230, Y+1841)
	a = m.M
	x = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == x {
		l = x
		goto c
	}
	h = Z
	i = x
	goto b
i:
	if 1073741823 < w {
		h = d
		i = r
		goto b
	}
	X = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		h = d
		i = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = d
	i = r
	goto b
o:
	W = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if W == 0 {
		s = c
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	r = W
	w = ax
	goto i
p:
	V = R + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	r = c
	w = V
	goto i
e:
	S = m.G1
	Fn6649(m, S+23879, 230, S+1841)
	a = m.M
	v = 0
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		s = v
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		s = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	s = v
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
q:
	ap = m.G2
	j = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	c = Fn6788(m, aq, ap+3623, ar, g, as, at, au)
	a = m.M
	if c == 0 {
		k = g
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G32
	if av != aw {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R <= 1073741823 {
		goto p
	}
	h = d
	i = c
	goto b
l:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+152))
	I = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if I != 0 {
		g = I
		goto j
	}
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		k = J
		goto e
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	k = L
	goto e
r:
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
f:
	C = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[54])))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[55])))
	if D < 1 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aj != 28 {
		goto l
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[55]))) = F
	f = *(*int32)(unsafe.Add(a, uint32(E+892308+F<<2)+1252))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	y = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(f))) = y
	ak = m.Env.PyObject_Init(m, f, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	g = f
	goto j
g:
	if l2 != 1 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto f
h:
	ae = m.G1
	af = Fn6781(m, l3, l1+l2<<2, b+64, b+76, l2, t, ae+18934)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af < 0 {
		goto r
	}
	if l2 != 0 {
		d = e
		goto f
	}
	if e != 0 {
		d = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 18934
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 100125
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+99579, b+32)
	a = m.M
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto h
}
func Fn6928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, w, Z, j, x, p, y, q, z, aa, ab, r, A, s, B int32
	var k, ac, ad, ae, af, ag, C, t, u, D, ah, E, F, v, c, d int32
	var ai, aj, ak, al, G, am, H, e, f, an, I, ao, ap, J, K, L int32
	var N, O, g, P, Q, R, S, h, l, aq, ar, as, n, T, U, o int32
	var V, W, X, i int32
	var at int64
	_, _ = ae, as
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	at = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 20997
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+99579, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn6841(m, X+75324, 7, X+892)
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
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 20997
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+99579, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	am = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[63])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(an)+76))
	if I == 0 {
		goto q
	}
	ao = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, H, e)
	a = m.M
	J = ao
r:
	if -1 < J {
		goto s
	}
	K = m.G1
	Fn6841(m, K+75324, 8, K+892)
	a = m.M
	g = 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		i = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = g
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto t
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
u:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto u
	}
	v = E
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = v
	d = b + 72 + v<<2
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		h = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	af = m.G1
	ag = Fn6929(m, l3, x, b+56, b+72, l2, j, af+76841)
	a = m.M
	if ag < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aa = m.G1
	ab = Fn6929(m, l3, x, b+56, b+72, l2, j, aa+76841)
	a = m.M
	if ab < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto v
	}
	goto e
q:
	ap = m.Env.PyObject_SetAttr(m, f, H, e)
	a = m.M
	J = ap
	goto r
s:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		g = L
		goto i
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	g = O
	goto i
}
func Fn7055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G34
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G34
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G12
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G12
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G12
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G9
	if c == V {
		goto d
	}
	W = m.G10
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G9
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G14
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G34
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G9
	if d == ag {
		goto e
	}
	ah = m.G10
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G9
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G13
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G14
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G36
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G13
	if N == aq {
		ar = Fn7057(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G36
	if N != as {
		goto c
	}
	at = Fn7058(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G36
	if O == av {
		aw = Fn7059(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G13
	if O != ax {
		goto c
	}
	ay = Fn7060(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G9
	if e == az {
		goto f
	}
	aA = m.G10
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G9
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn7497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, b int32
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
	b = 0
a:
	return b
}
func Fn7639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, w, Z, j, x, p, y, q, z, aa, ab, r, A, s, B int32
	var k, ac, ad, ae, af, ag, C, t, u, D, ah, E, F, v, c, d int32
	var ai, aj, ak, al, G, am, H, e, f, an, I, ao, ap, J, K, L int32
	var N, O, g, P, Q, R, S, h, l, aq, ar, as, n, T, U, o int32
	var V, W, X, i int32
	var at int64
	_, _ = ae, as
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	at = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 20997
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+99579, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn7374(m, X+75971, 299, X+1651)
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
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 20997
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+99579, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	am = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[66])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(an)+76))
	if I == 0 {
		goto q
	}
	ao = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, H, e)
	a = m.M
	J = ao
r:
	if -1 < J {
		goto s
	}
	K = m.G1
	Fn7374(m, K+75971, 300, K+1651)
	a = m.M
	g = 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		i = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = g
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto t
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
u:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto u
	}
	v = E
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = v
	d = b + 72 + v<<2
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		h = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	af = m.G1
	ag = Fn7584(m, l3, x, b+56, b+72, l2, j, af+76841)
	a = m.M
	if ag < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aa = m.G1
	ab = Fn7584(m, l3, x, b+56, b+72, l2, j, aa+76841)
	a = m.M
	if ab < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto v
	}
	goto e
q:
	ap = m.Env.PyObject_SetAttr(m, f, H, e)
	a = m.M
	J = ap
	goto r
s:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		g = L
		goto i
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	g = O
	goto i
}
func Fn7643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G34
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G34
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G12
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G12
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G12
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G9
	if c == aa {
		goto e
	}
	ab = m.G10
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G9
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G14
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G14
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G34
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G9
	if d == al {
		goto f
	}
	am = m.G10
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G9
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G13
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G13
	if S != av {
		goto F
	}
	aw = Fn7644(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G36
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G36
	if T != aA {
		goto G
	}
	aB = Fn7646(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G36
	if S != ax {
		goto c
	}
	ay = Fn7645(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G13
	if T != aC {
		goto c
	}
	aD = Fn7647(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G9
	if e == aE {
		goto g
	}
	aF = m.G10
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G9
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn7996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G34
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G34
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G12
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G12
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G12
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G9
	if c == aa {
		goto e
	}
	ab = m.G10
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G9
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G14
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G14
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G34
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G9
	if d == al {
		goto f
	}
	am = m.G10
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G9
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G13
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G13
	if S != av {
		goto F
	}
	aw = Fn7997(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G36
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G36
	if T != aA {
		goto G
	}
	aB = Fn7999(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G36
	if S != ax {
		goto c
	}
	ay = Fn7998(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G13
	if T != aC {
		goto c
	}
	aD = Fn8000(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G9
	if e == aE {
		goto g
	}
	aF = m.G10
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G9
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn8024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G34
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G34
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G12
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G12
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G12
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G9
	if c == V {
		goto d
	}
	W = m.G10
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G9
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G14
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G34
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G9
	if d == ag {
		goto e
	}
	ah = m.G10
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G9
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G13
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G14
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G36
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G13
	if N == aq {
		ar = Fn8025(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G36
	if N != as {
		goto c
	}
	at = Fn8026(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G36
	if O == av {
		aw = Fn8027(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G13
	if O != ax {
		goto c
	}
	ay = Fn8028(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G9
	if e == az {
		goto f
	}
	aA = m.G10
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G9
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn8043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[68])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 20997
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+99579, b)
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
	Fn7746(m, Z+73209, 559, Z+2212)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 20997
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+99579, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[69])))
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
	Fn7746(m, N+73209, 560, N+2212)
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
	ai = Fn7943(m, l3, z, b+56, u, b+72, l2, j, ah+76841, u)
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
	ad = Fn7943(m, l3, z, b+56, r, b+72, l2, j, ac+76841, r)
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
func Fn8050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[71])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 20997
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+99579, b)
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
	Fn7746(m, Z+73953, 587, Z+2212)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 20997
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+99579, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[72])))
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
	Fn7746(m, N+73953, 588, N+2212)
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
	ai = Fn7943(m, l3, z, b+56, u, b+72, l2, j, ah+76841, u)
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
	ad = Fn7943(m, l3, z, b+56, r, b+72, l2, j, ac+76841, r)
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
func Fn8556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G34
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G34
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G12
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G12
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G12
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G9
	if c == V {
		goto d
	}
	W = m.G10
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G9
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G14
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G34
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G9
	if d == ag {
		goto e
	}
	ah = m.G10
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G9
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G13
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G14
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G36
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G13
	if N == aq {
		ar = Fn8560(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G36
	if N != as {
		goto c
	}
	at = Fn8561(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G36
	if O == av {
		aw = Fn8562(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G13
	if O != ax {
		goto c
	}
	ay = Fn8563(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G9
	if e == az {
		goto f
	}
	aA = m.G10
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G9
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn8576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G34
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G34
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G12
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G12
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G12
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G9
	if c == aa {
		goto e
	}
	ab = m.G10
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G9
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G14
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G14
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G34
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G9
	if d == al {
		goto f
	}
	am = m.G10
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G9
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G13
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G13
	if S != av {
		goto F
	}
	aw = Fn8577(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G36
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G36
	if T != aA {
		goto G
	}
	aB = Fn8579(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G36
	if S != ax {
		goto c
	}
	ay = Fn8578(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G13
	if T != aC {
		goto c
	}
	aD = Fn8580(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G9
	if e == aE {
		goto g
	}
	aF = m.G10
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G9
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn8701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[74])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 20997
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+99579, b)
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
	Fn8629(m, Z+74791, 111, Z+2648)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 20997
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+99579, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[75])))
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
	Fn8629(m, N+74791, 112, N+2648)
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
	ai = Fn8691(m, l3, z, b+56, u, b+72, l2, j, ah+76841, u)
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
	ad = Fn8691(m, l3, z, b+56, r, b+72, l2, j, ac+76841, r)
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
func Fn8852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G34
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G34
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G12
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G12
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G12
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G9
	if c == aa {
		goto e
	}
	ab = m.G10
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G9
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G14
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G14
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G34
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G9
	if d == al {
		goto f
	}
	am = m.G10
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G9
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G13
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G13
	if S != av {
		goto F
	}
	aw = Fn8854(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G36
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G36
	if T != aA {
		goto G
	}
	aB = Fn8856(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G36
	if S != ax {
		goto c
	}
	ay = Fn8855(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G13
	if T != aC {
		goto c
	}
	aD = Fn8857(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G9
	if e == aE {
		goto g
	}
	aF = m.G10
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G9
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn9051(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G34
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G34
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G12
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G12
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G12
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G9
	if c == aa {
		goto e
	}
	ab = m.G10
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G9
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G14
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G14
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G34
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G9
	if d == al {
		goto f
	}
	am = m.G10
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G9
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G13
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G13
	if S != av {
		goto F
	}
	aw = Fn9052(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G36
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G36
	if T != aA {
		goto G
	}
	aB = Fn9054(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G36
	if S != ax {
		goto c
	}
	ay = Fn9053(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G13
	if T != aC {
		goto c
	}
	aD = Fn9055(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G9
	if e == aE {
		goto g
	}
	aF = m.G10
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G9
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn9461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G34
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G34
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G12
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G12
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G12
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G9
	if c == V {
		goto d
	}
	W = m.G10
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G9
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G14
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G34
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G9
	if d == ag {
		goto e
	}
	ah = m.G10
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G9
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G13
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G14
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G36
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G13
	if N == aq {
		ar = Fn9462(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G36
	if N != as {
		goto c
	}
	at = Fn9463(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G36
	if O == av {
		aw = Fn9464(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G13
	if O != ax {
		goto c
	}
	ay = Fn9465(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G9
	if e == az {
		goto f
	}
	aA = m.G10
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G9
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn9468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G34
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G34
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G12
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G12
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G12
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G9
	if c == aa {
		goto e
	}
	ab = m.G10
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G9
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G14
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G14
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G34
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G9
	if d == al {
		goto f
	}
	am = m.G10
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G9
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G13
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G13
	if S != av {
		goto F
	}
	aw = Fn9470(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G36
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G36
	if T != aA {
		goto G
	}
	aB = Fn9472(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G36
	if S != ax {
		goto c
	}
	ay = Fn9471(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G13
	if T != aC {
		goto c
	}
	aD = Fn9473(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G9
	if e == aE {
		goto g
	}
	aF = m.G10
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G9
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn9842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G34
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G34
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G12
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G12
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G12
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G9
	if c == V {
		goto d
	}
	W = m.G10
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G9
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G14
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G34
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G9
	if d == ag {
		goto e
	}
	ah = m.G10
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G9
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G13
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G14
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G36
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G13
	if N == aq {
		ar = Fn9843(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G36
	if N != as {
		goto c
	}
	at = Fn9844(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G36
	if O == av {
		aw = Fn9845(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G13
	if O != ax {
		goto c
	}
	ay = Fn9846(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G9
	if e == az {
		goto f
	}
	aA = m.G10
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G9
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn10149(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G34
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G34
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G12
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G12
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G12
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G9
	if c == V {
		goto d
	}
	W = m.G10
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G9
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G14
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G34
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G9
	if d == ag {
		goto e
	}
	ah = m.G10
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G9
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G13
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G14
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G36
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G13
	if N == aq {
		ar = Fn10150(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G36
	if N != as {
		goto c
	}
	at = Fn10151(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G36
	if O == av {
		aw = Fn10152(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G13
	if O != ax {
		goto c
	}
	ay = Fn10153(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G9
	if e == az {
		goto f
	}
	aA = m.G10
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G9
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn11118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, w, Z, j, x, p, y, q, z, aa, ab, r, A, s, B int32
	var k, ac, ad, ae, af, ag, C, t, u, D, ah, E, F, v, c, d int32
	var ai, aj, ak, al, G, am, H, e, f, an, I, ao, ap, J, K, L int32
	var N, O, g, P, Q, R, S, h, l, aq, ar, as, n, T, U, o int32
	var V, W, X, i int32
	var at int64
	_, _ = ae, as
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	at = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 41426
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 20997
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+99579, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn10885(m, X+41410, 492, X+2805)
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
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 41426
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 20997
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+99579, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	am = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[78])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(an)+76))
	if I == 0 {
		goto q
	}
	ao = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, H, e)
	a = m.M
	J = ao
r:
	if -1 < J {
		goto s
	}
	K = m.G1
	Fn10885(m, K+41410, 494, K+2805)
	a = m.M
	g = 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		i = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = g
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto t
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
u:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto u
	}
	v = E
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = v
	d = b + 72 + v<<2
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		h = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	af = m.G1
	ag = Fn11038(m, l3, x, b+56, b+72, l2, j, af+41426)
	a = m.M
	if ag < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aa = m.G1
	ab = Fn11038(m, l3, x, b+56, b+72, l2, j, aa+41426)
	a = m.M
	if ab < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto v
	}
	goto e
q:
	ap = m.Env.PyObject_SetAttr(m, f, H, e)
	a = m.M
	J = ap
	goto r
s:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		g = L
		goto i
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	g = O
	goto i
}
func Fn11391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, l, b, aB, aC, x, aD, aE, aF, e, N, aG, aH, aI, n, aJ int32
	var aK, O, P, y, o, Q, aL, R, p, z, S, T, aM, f, A, d int32
	var aN, U, aO, B, V, C, W, X, D, E, Y, h, F, Z, aa, aP int32
	var aQ, aR, ab, i, ac, ad, q, ae, af, ag, aS, G, aT, k, ah, ai int32
	var aU, aV, aW, aj, c, aX, ak, aY, al, aZ, a0, g, am, an, a1, ao int32
	var ap, aq, r, ar, as, j, at, au, av, aw, ax, H, I, J, s, ay int32
	var t, u, v, K, a2, az, w, L int32
	_ = aI
	aA = m.G0
	l = aA - 16
	m.G0 = l
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		L = 0
	}
j:
	m.G0 = l + 16
	return L
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11301(m, l0)
	a = m.M
	L = w
	goto j
b:
	Fn11269(m, u)
	a = m.M
	Fn11269(m, t)
	a = m.M
	Fn11269(m, v)
	a = m.M
	K = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a2 == K {
		w = K
		goto a
	}
	az = m.G1
	Fn11384(m)
	a = m.M
	Fn11290(m, az+25400, 115, az+2615)
	a = m.M
	w = K
	goto a
c:
	ay = 0
	t = s
	u = ay
	v = ay
	goto b
e:
	t = I
	u = J
	v = 0
	goto b
f:
	I = 0
	J = H
	goto e
d:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		w = av
		goto a
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	w = ax
	goto a
u:
	m.Env.PyErr_Clear(m)
	a = m.M
	j = h
	goto d
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[79])))
	G = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[80])))
	aT = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aS, G, aT)
	a = m.M
	if k == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		c = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 1
	c = k
m:
	aX = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[81])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if al == 0 {
		goto w
	}
	aZ = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	g = aZ
x:
	if g == 0 {
		I = c
		J = i
		goto e
	}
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
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = Fn11392(m, a1, g)
	a = m.M
	if ao != 0 {
		goto y
	}
	t = 0
	u = i
	v = g
	goto b
o:
	Z = m.T0[F].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if Z != 0 {
		ab = Y
		i = h
		ac = Z
		ad = F
		goto l
	}
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		j = h
		goto d
	}
	aP = m.G27
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn11312(m, aa, aQ)
	a = m.M
	if aR != 0 {
		goto u
	}
	H = h
	goto f
h:
	aN = m.G31
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A != aN {
		goto z
	}
	if U <= f {
		j = d
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(aO+f<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if V < 1073741824 {
		X = V
		D = B
		goto p
	}
	E = B
q:
	ab = f + 1
	i = d
	ac = E
	ad = 0
	goto l
t:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	if l2 == z {
		I = z
		J = p
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if T != 0 {
		Y = S
		h = p
		F = T
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = S
	A = aM
	d = p
	goto h
s:
	aC = m.G5
	if l2 == aC {
		goto A
	}
	x = 0
	if l2 == x {
		s = x
		goto c
	}
	aD = m.G1
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+25810)
	a = m.M
	s = x
	goto c
A:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(l))) = N + 93017
		aG = m.G39
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, N+7102, l)
		a = m.M
		s = 0
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = m.G31
	if n == aJ {
		goto B
	}
	aK = m.G32
	if n != aK {
		goto C
	}
B:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		f = O
		A = n
		d = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
	f = O
	A = n
	d = e
	goto h
C:
	y = 0
	o = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if o == y {
		s = y
		goto c
	}
	Q = 0
	aL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if R == Q {
		t = y
		u = o
		v = Q
		goto b
	}
	Y = -1
	h = o
	F = R
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
	E = D
	goto q
z:
	if U <= f {
		j = d
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+f<<2+16)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		E = C
		goto q
	}
	X = W
	D = C
	goto p
v:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto D
	}
	aU = m.G18
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		H = i
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	aj = Fn11297(m, G)
	a = m.M
	if aj == 0 {
		H = i
		goto f
	}
	c = aj
	goto m
w:
	a0 = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	g = a0
	goto x
y:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	L = ao
	goto j
}
