//go:build !arm64 && !amd64

package p125

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p124"
	"unsafe"
)

func Fn393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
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
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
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
	T = m.G36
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
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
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
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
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
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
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
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn418(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn419(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn420(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn421(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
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
func Fn632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G35
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G35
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
	af = m.G36
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G36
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
	Y = m.G36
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
	aa = m.G31
	if c == aa {
		goto e
	}
	ab = m.G30
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G31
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
	aq = m.G17
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G17
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G35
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
	al = m.G31
	if d == al {
		goto f
	}
	am = m.G30
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G31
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
	au = m.G37
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G37
	if S != av {
		goto F
	}
	aw = Fn633(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G38
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G38
	if T != aA {
		goto G
	}
	aB = Fn635(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G38
	if S != ax {
		goto c
	}
	ay = Fn634(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G37
	if T != aC {
		goto c
	}
	aD = Fn636(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G31
	if e == aE {
		goto g
	}
	aF = m.G30
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G31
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
func Fn1510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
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
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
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
	T = m.G36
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
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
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
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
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
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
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
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn1519(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn1520(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn1521(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn1522(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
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
func Fn3225(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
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
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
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
	T = m.G36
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
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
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
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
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
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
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
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn3226(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn3227(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn3228(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn3229(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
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
func Fn3669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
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
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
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
	T = m.G36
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
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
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
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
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
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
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
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn3674(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn3675(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn3676(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn3677(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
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
func Fn3701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, w, aj, t, x, ak, al, e, am, y, an, z, u, A, ao int32
	var B, ap, C, aq, k, ar, D, as, v, l, at, au, av, E, F, n int32
	var G, H, I, g, h, J, o, K, aw, L, N, f, ax, ay, O, P int32
	var Q, R, c, S, T, az, p, aA, aB, U, aC, q, V, W, i, X int32
	var Y, Z, aa, ab, ac, d, r, ad, ae, s, af, ag, j int32
	var aD, ah int64
	_, _ = av, ax
	ai = m.G0
	b = ai - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	w = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	aD = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	if l3 == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t <= -1 {
		goto a
	}
	if t == 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	x = 0
	ak = m.G1
	al = Fn3645(m, l3, l1+l2<<2, b+24, b+40, x, t, ak+17205)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if al < x {
		goto m
	}
	if e != 0 {
		u = e
		goto n
	}
	am = m.G5
	y = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < y {
		goto o
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = y + 1
o:
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	u = z
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if A != 0 {
		g = A
		h = u
		goto i
	}
	ao = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < B {
		goto p
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = B + 1
p:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	g = C
	h = u
i:
	J = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[2])))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[3])))
	if K < 1 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aw != 20 {
		goto j
	}
	L = m.G1
	N = K + -1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3]))) = N
	f = *(*int32)(unsafe.Add(a, uint32(L+942068+N<<2)+2348))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
	ax = m.Env.PyObject_Init(m, f, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = T + 1
s:
	az = m.G2
	p = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	U = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	q = Fn3656(m, aA, az+2120, aB, c, U, U, aC)
	a = m.M
	if q == 0 {
		i = c
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		d = q
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W == 0 {
		ab = q
		ac = c
		goto k
	}
	d = q
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if r == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if s == 0 {
		j = d
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		j = d
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = d
c:
	m.G0 = b + 48
	return j
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if n == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	I = m.G1
	Fn3449(m, I+17122, 586, I+1025)
	a = m.M
	j = 0
	goto c
m:
	if e == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 17205
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, l+124823, b)
	a = m.M
	goto a
g:
	if l2 != 0 {
		goto h
	}
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(aq)))
	if k < 1073741824 {
		goto t
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
l:
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	g = v
	h = v
	goto i
t:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(D))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	if k == 1073741823 {
		goto l
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = k + 2
	goto l
k:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = ab
	goto b
d:
	X = m.G1
	Fn3449(m, X+17122, 586, X+1025)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		d = 0
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	aa = 0
	if Z != 0 {
		d = aa
		goto b
	}
	ab = aa
	ac = i
	goto k
j:
	ay = *(*int32)(unsafe.Add(a, uint32(o)+152))
	O = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if O != 0 {
		c = O
		goto q
	}
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		i = P
		goto d
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	i = R
	goto d
}
func Fn3716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G35
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G35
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
	af = m.G36
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G36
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
	Y = m.G36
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
	aa = m.G31
	if c == aa {
		goto e
	}
	ab = m.G30
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G31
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
	aq = m.G17
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G17
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G35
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
	al = m.G31
	if d == al {
		goto f
	}
	am = m.G30
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G31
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
	au = m.G37
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G37
	if S != av {
		goto F
	}
	aw = Fn3717(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G38
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G38
	if T != aA {
		goto G
	}
	aB = Fn3719(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G38
	if S != ax {
		goto c
	}
	ay = Fn3718(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G37
	if T != aC {
		goto c
	}
	aD = Fn3720(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G31
	if e == aE {
		goto g
	}
	aF = m.G30
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G31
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
func Fn4240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, X, b, Y, o, p, s, Z, aa, e, h, ab, ac, ad, i, t int32
	var c, ae, u, af, v, ag, j, ah, ai, aj, w, x, ak, f, y, z int32
	var al, A, am, B, C, an, ao, ap, aq, D, ar, E, F, as, at, d int32
	var G, H, I, au, av, k, J, q, K, L, N, O, P, Q, R, S int32
	var l, T, g, U, V, W, n int32
	var aw int64
	_, _ = ad, aj
	r = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	Y = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	if l3 == r {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 15120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 125401
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+124823, b)
	a = m.M
a:
	W = m.G1
	Fn4009(m, W+15052, 139, W+2358)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
i:
	if f != 0 {
		goto n
	}
	l = 140
d:
	T = m.G1
	Fn4009(m, T+15052, l, T+2358)
	a = m.M
	g = 0
j:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		n = g
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		n = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = g
	goto c
o:
	ak = m.Env.PyObject_GetAttr(m, c, u)
	a = m.M
	f = ak
	goto i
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
b:
	ae = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[9])))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if v == 0 {
		goto o
	}
	ag = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, u)
	a = m.M
	f = ag
	goto i
g:
	if l2 != 1 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
	c = i
	goto b
h:
	Z = m.G1
	aa = Fn4222(m, l3, l1+l2<<2, b+56, b+52, l2, o, Z+15120)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aa < 0 {
		goto p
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 15120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 125401
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, h+124823, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < s {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = s + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
n:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto k
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	al = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != al {
		goto r
	}
	am = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[12])))
	C = *(*int32)(unsafe.Add(a, uint32(A)+76))
	if C == 0 {
		goto s
	}
	an = m.G31
	ao = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, c, B, an)
	a = m.M
	D = ao
t:
	if !(0 <= D) {
		l = 141
		goto d
	}
e:
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		g = Q
		goto j
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	g = S
	goto j
r:
	ar = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[10])))
	F = *(*int32)(unsafe.Add(a, uint32(A)+72))
	if F == 0 {
		goto u
	}
	as = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	d = as
v:
	G = 143
	if d == 0 {
		l = G
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
w:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	k = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483647), I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto f
	}
	q = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		L = q
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto f
	}
	L = K
x:
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if k == 0 {
		l = G
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto e
s:
	ap = m.G31
	aq = m.Env.PyObject_SetAttr(m, c, B, ap)
	a = m.M
	D = aq
	goto t
u:
	at = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	d = at
	goto v
}
func Fn4564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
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
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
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
	T = m.G36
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
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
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
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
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
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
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
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn4565(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn4566(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn4567(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn4568(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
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
func Fn5903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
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
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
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
	T = m.G36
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
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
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
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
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
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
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
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn5907(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn5908(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn5909(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn5910(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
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
func Fn5904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G35
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G35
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
	af = m.G36
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G36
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
	Y = m.G36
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
	aa = m.G31
	if c == aa {
		goto e
	}
	ab = m.G30
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G31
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
	aq = m.G17
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G17
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G35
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
	al = m.G31
	if d == al {
		goto f
	}
	am = m.G30
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G31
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
	au = m.G37
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G37
	if S != av {
		goto F
	}
	aw = Fn5912(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G38
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G38
	if T != aA {
		goto G
	}
	aB = Fn5914(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G38
	if S != ax {
		goto c
	}
	ay = Fn5913(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G37
	if T != aC {
		goto c
	}
	aD = Fn5915(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G31
	if e == aE {
		goto g
	}
	aF = m.G30
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G31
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
func Fn6735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	at = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[14])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+124823, b)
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
	Fn6553(m, X+100893, 180, X+2799)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+124823, b+32)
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
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[15])))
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
	Fn6553(m, K+100893, 181, K+2799)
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
	ag = Fn6710(m, l3, x, b+56, b+72, l2, j, af+104311)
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
	ab = Fn6710(m, l3, x, b+56, b+72, l2, j, aa+104311)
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
func Fn6743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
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
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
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
	T = m.G36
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
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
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
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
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
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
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
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn6744(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn6745(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn6746(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn6747(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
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
func Fn7414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, b, c, al, am, an, ao, ap, y, z, aq, ar, as, j, at, A int32
	var B, s, au, e, t, C, D, av, aw, ax, E, F, G, H, I, k int32
	var J, K, L, ay, u, az, h, N, O, aA, aB, aC, P, d, aD, aE int32
	var Q, aF, aG, aH, aI, aJ, v, w, R, S, T, U, g, V, i, W int32
	var aK, aL, X, Y, Z, aa, ab, l, ac, ad, n, o, p, q, ae, af int32
	var f, ag, ah, aM, ai, aj, r, x int32
	_, _ = as, aH
	ak = m.G0
	b = ak - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch al {
	case 0:
		goto p
	case 1:
		goto q
	default:
		x = 0
	}
i:
	m.G0 = b + 32
	return x
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7081(m, l0)
	a = m.M
	x = r
	goto i
a:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aM != 0 {
		goto r
	}
	r = 0
	goto b
c:
	if f == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
j:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		f = p
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		f = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = p
	goto c
e:
	if o == 0 {
		f = n
		goto c
	}
	p = n
	q = o
	goto j
k:
	C = m.T0[t].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if C != 0 {
		goto s
	}
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto t
	}
	av = m.G22
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = Fn7105(m, D, aw)
	a = m.M
	if ax == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto l
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	G = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		r = G
		goto b
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	r = I
	goto b
q:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	if l2 == s {
		n = s
		o = B
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e = B
	t = au
	goto k
p:
	am = m.G5
	if l2 == am {
		goto u
	}
	if l2 == 0 {
		goto a
	}
	an = m.G1
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+34698)
	a = m.M
	goto a
u:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == 0 {
		z = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = z + 117654
		aq = m.G27
		ar = *(*int32)(unsafe.Add(a, uint32(aq)))
		as = m.Env.PyErr_Format(m, ar, z+11197, b)
		a = m.M
		goto a
	}
	j = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if j == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	A = *(*int32)(unsafe.Add(a, uint32(at)+112))
	if A != 0 {
		e = j
		t = A
		goto k
	}
	p = 0
	q = j
	goto j
d:
	n = 0
	o = e
	goto e
s:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	if k == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	L = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[16])))
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[17])))
	az = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ay, u, az)
	a = m.M
	if h == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		d = h
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	d = h
m:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if aE != 0 {
		goto w
	}
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q + 34580
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, Q+77819, b+16)
	a = m.M
	n = d
	o = e
	goto e
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto x
	}
	aA = m.G11
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_GivenExceptionMatches(m, O, aB)
	a = m.M
	if aC == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	P = Fn7071(m, u)
	a = m.M
	if P == 0 {
		goto d
	}
	d = P
	goto m
w:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = m.G43
	if aI == aJ {
		goto y
	}
	g = 0
	V = b + 28
	i = d
	W = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL
	X = Fn7060(m, i, V, W)
	a = m.M
	if g == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if X == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	x = X
	goto i
y:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
A:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = S + 1
B:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	g = w
	V = b + 24
	i = v
	W = 2
	goto z
r:
	ai = 0
	Fn7332(m, ai)
	a = m.M
	aj = m.G1
	Fn7068(m, aj+33882, 572, aj+1506)
	a = m.M
	r = ai
	goto b
}
func Fn7768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	at = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[19])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+124823, b)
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
	Fn7613(m, X+103994, 202, X+2708)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+124823, b+32)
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
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[20])))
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
	Fn7613(m, K+103994, 207, K+2708)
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
	ag = Fn7734(m, l3, x, b+56, b+72, l2, j, af+104311)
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
	ab = Fn7734(m, l3, x, b+56, b+72, l2, j, aa+104311)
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
func Fn8583(m *base.Module) int32 {
	a := m.M
	var u, b, d, v, w, g, h, x, i, e, y, j, k, z, l, n int32
	var o, p, A, q, c, B, C, D, r, f, E, F, s, t int32
	var G, H int64
	u = m.G0
	b = u - 16
	m.G0 = b
	d = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	g = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	i = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25]))) = i
	if i == 0 {
		goto a
	}
	e = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	G = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	j = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	o = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[32]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[34]))) = q
	if q == 0 {
		goto a
	}
	c = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	r = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = r
	if r == 0 {
		goto a
	}
	f = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))) = s
	if s != 0 {
		t = 0
		goto b
	}
a:
	t = -1
b:
	m.G0 = b + 16
	return t
}
func Fn9007(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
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
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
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
	T = m.G36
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
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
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
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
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
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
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
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn9013(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn9014(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn9015(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn9016(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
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
func Fn9025(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = m.G35
	if i != S {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = m.G35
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
	an = m.G36
	if i != an {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = m.G36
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
	V = m.G36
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
	Z = m.G35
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
	ab = m.G41
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ab != p {
		b = p
		goto a
	}
	ac = m.G41
	q = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < q {
		goto b
	}
	ad = m.G41
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = r
	if r != 0 {
		goto b
	}
	ae = m.G41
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
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, aj+125184, c)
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
	ay = m.G41
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ay != E {
		b = E
		goto a
	}
	az = m.G41
	F = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < F {
		goto c
	}
	aA = m.G41
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = G
	if G != 0 {
		goto c
	}
	aB = m.G41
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
	av = m.G35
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
	at = m.G36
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
	Fn9003(m, l0, l1, aE+124782, L)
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
func Fn9030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, d, b, az, aA, z, aB, aC, aD, f, K, aE, aF, aG, o, aH int32
	var aI, L, N, A, p, O, aJ, P, q, B, Q, R, aK, g, C, e int32
	var aL, S, aM, D, T, E, U, V, F, G, W, h, H, X, Y, aN int32
	var aO, aP, Z, aa, i, ab, r, ac, ad, ae, c, af, aQ, aR, aS, ag int32
	var aT, ah, aU, ai, aj, aV, aW, aX, aY, j, ak, al, s, am, an, ao int32
	var t, ap, aq, k, ar, as, at, au, av, l, n, u, aw, v, w, x int32
	var I, aZ, ax, y, J int32
	_, _, _ = aG, aS, aX
	ay = m.G0
	d = ay - 48
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch az {
	case 0:
		goto q
	case 1:
		goto r
	default:
		J = 0
	}
i:
	m.G0 = d + 48
	return J
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8884(m, l0)
	a = m.M
	J = y
	goto i
c:
	Fn8847(m, w)
	a = m.M
	Fn8847(m, v)
	a = m.M
	Fn8847(m, x)
	a = m.M
	I = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aZ == I {
		y = I
		goto b
	}
	ax = m.G1
	Fn9035(m)
	a = m.M
	Fn8873(m, ax+33882, 213, ax+775)
	a = m.M
	y = I
	goto b
d:
	aw = 0
	v = u
	w = aw
	x = aw
	goto c
a:
	v = l
	w = n
	x = 0
	goto c
e:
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
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		y = at
		goto b
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	y = av
	goto b
s:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = h
	goto e
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	if r == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if c != 0 {
		goto t
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = af + 56596
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, af+77819, d+16)
	a = m.M
	l = 0
	n = i
	goto a
l:
	X = m.T0[H].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if X != 0 {
		Z = W
		aa = X
		i = h
		ab = H
		goto k
	}
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		k = h
		goto e
	}
	aN = m.G22
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = Fn8895(m, Y, aO)
	a = m.M
	if aP != 0 {
		goto s
	}
	l = 0
	n = h
	goto a
g:
	aL = m.G20
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C != aL {
		goto u
	}
	if S <= g {
		k = e
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aM+g<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if T < 1073741824 {
		V = T
		F = D
		goto m
	}
	G = D
n:
	Z = g + 1
	aa = G
	i = e
	ab = 0
	goto k
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	if l2 == B {
		l = B
		n = q
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if R != 0 {
		W = Q
		h = q
		H = R
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = Q
	C = aK
	e = q
	goto g
q:
	aA = m.G5
	if l2 == aA {
		goto v
	}
	z = 0
	if l2 == z {
		u = z
		goto d
	}
	aB = m.G1
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+34698)
	a = m.M
	u = z
	goto d
v:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = K + 117654
		aE = m.G27
		aF = *(*int32)(unsafe.Add(a, uint32(aE)))
		aG = m.Env.PyErr_Format(m, aF, K+11197, d)
		a = m.M
		u = 0
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = m.G20
	if o == aH {
		goto w
	}
	aI = m.G21
	if o != aI {
		goto x
	}
w:
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		g = L
		C = o
		e = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
	g = L
	C = o
	e = f
	goto g
x:
	A = 0
	p = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if p == A {
		u = A
		goto d
	}
	O = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aJ)+112))
	if P == O {
		v = A
		w = p
		x = O
		goto c
	}
	W = -1
	h = p
	H = P
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
	G = F
	goto n
u:
	if S <= g {
		k = e
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		G = E
		goto n
	}
	V = U
	F = E
	goto m
t:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		ah = ae
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = aT
y:
	aU = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if ai == 0 {
		aj = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = aj + 20235
		aV = m.G15
		aW = *(*int32)(unsafe.Add(a, uint32(aV)))
		aX = m.Env.PyErr_Format(m, aW, aj+77819, d+32)
		a = m.M
		l = c
		n = i
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = Fn9024(m, ai, aY, c)
	a = m.M
	if j == 0 {
		l = c
		n = i
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	s = 0
	am = Fn9019(m, j, s, s)
	a = m.M
	if am == s {
		v = s
		w = i
		x = j
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	J = am
	goto i
}
func Fn9061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G35
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G35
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
	af = m.G36
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G36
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
	Y = m.G36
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
	aa = m.G31
	if c == aa {
		goto e
	}
	ab = m.G30
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G31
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
	aq = m.G17
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G17
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G35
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
	al = m.G31
	if d == al {
		goto f
	}
	am = m.G30
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G31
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
	au = m.G37
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G37
	if S != av {
		goto F
	}
	aw = Fn9068(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G38
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G38
	if T != aA {
		goto G
	}
	aB = Fn9070(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G38
	if S != ax {
		goto c
	}
	ay = Fn9069(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G37
	if T != aC {
		goto c
	}
	aD = Fn9071(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G31
	if e == aE {
		goto g
	}
	aF = m.G30
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G31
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
func Fn9078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 36892
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+124823, b)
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
	Fn8873(m, Z+36888, 635, Z+775)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 36892
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+124823, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[44])))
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
	Fn8873(m, N+36888, 636, N+775)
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
	ai = Fn8992(m, l3, z, b+56, u, b+72, l2, j, ah+36892, u)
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
	ad = Fn8992(m, l3, z, b+56, r, b+72, l2, j, ac+36892, r)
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
func Fn9401(m *base.Module, l0 int32) {
	a := m.M
	var af, ag, ah, ai, aj, ak, al, b, u, v, c, w, x, d, y, z int32
	var e, A, B, f, C, D, g, E, F, h, G, H, i, I, J, j int32
	var K, L, k, N, O, l, P, Q, n, R, S, o, T, U, p, V int32
	var W, q, X, Y, r, Z, aa, s, ab, ac, am, ad, t, an, ae, ao int32
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+196))
	if ag == 0 {
		goto a
	}
	ah = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ah != 0 {
		goto a
	}
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	if ak != ai+5739 {
		goto a
	}
	al = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if al != 0 {
		goto s
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto f
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto g
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	am = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[45])))
	if 7 < t {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if an != 88 {
		goto t
	}
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[45]))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(ae+981428+t<<2)+uint32(_consts[46]))) = l0
	return
s:
	return
t:
	ao = *(*int32)(unsafe.Add(a, uint32(ad)+160))
	m.T0[ao].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto s
}
func Fn9500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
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
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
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
	T = m.G36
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
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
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
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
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
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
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
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn9501(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn9502(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn9503(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn9504(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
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
func Fn9508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G35
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G35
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
	af = m.G36
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G36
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
	Y = m.G36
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
	aa = m.G31
	if c == aa {
		goto e
	}
	ab = m.G30
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G31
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
	aq = m.G17
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G17
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G35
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
	al = m.G31
	if d == al {
		goto f
	}
	am = m.G30
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G31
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
	au = m.G37
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G37
	if S != av {
		goto F
	}
	aw = Fn9510(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G38
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G38
	if T != aA {
		goto G
	}
	aB = Fn9512(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G38
	if S != ax {
		goto c
	}
	ay = Fn9511(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G37
	if T != aC {
		goto c
	}
	aD = Fn9513(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G31
	if e == aE {
		goto g
	}
	aF = m.G30
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G31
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
func Fn9536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, z, Y, g, A, o, B, p, C, q, Z, aa, r, D, s int32
	var E, h, ab, ac, ad, t, ae, af, F, u, v, G, ag, H, I, w int32
	var c, d, ah, ai, aj, ak, J, x, al, am, an, ao, e, y, K, L int32
	var N, i, O, P, j, Q, R, f, k, ap, aq, ar, l, S, T, n int32
	var U, V, W int32
	var as int64
	_, _ = ad, ar
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	as = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 84440
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30796
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, h+124823, b)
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
	Fn9193(m, W+84302, 232, W+967)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 84440
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 30796
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+124823, b+32)
	a = m.M
	goto c
o:
	f = c + 2
	goto a
p:
	f = c + 3
	goto a
b:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	an = m.G6
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	e = Fn9203(m, ao, b+60, -2147483647, x)
	a = m.M
	if e == x {
		goto g
	}
	y = 0
	Fn9242(m, e, y, y, y)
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
	Fn9193(m, N+84302, 233, N+967)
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
		f = u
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
	af = Fn9492(m, l3, A, b+56, t, b+72, l2, g, ae+84440, t)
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
	aa = Fn9492(m, l3, A, b+56, q, b+72, l2, g, Z+84440, q)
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
func Fn9540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, z, Y, g, A, o, B, p, C, q, Z, aa, r, D, s int32
	var E, h, ab, ac, ad, t, ae, af, F, u, v, G, ag, H, I, w int32
	var c, d, ah, ai, aj, ak, J, x, al, am, an, ao, e, y, K, L int32
	var N, i, O, P, j, Q, R, f, k, ap, aq, ar, l, S, T, n int32
	var U, V, W int32
	var as int64
	_, _ = ad, ar
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	as = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 88707
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30796
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, h+124823, b)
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
	Fn9193(m, W+88620, 258, W+967)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 88707
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 30796
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+124823, b+32)
	a = m.M
	goto c
o:
	f = c + 2
	goto a
p:
	f = c + 3
	goto a
b:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	an = m.G6
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	e = Fn9203(m, ao, b+60, -2147483647, x)
	a = m.M
	if e == x {
		goto g
	}
	y = 0
	Fn9242(m, e, y, y, y)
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
	Fn9193(m, N+88620, 259, N+967)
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
		f = u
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
	af = Fn9492(m, l3, A, b+56, t, b+72, l2, g, ae+88707, t)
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
	aa = Fn9492(m, l3, A, b+56, q, b+72, l2, g, Z+88707, q)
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
func Fn9934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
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
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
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
	T = m.G36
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
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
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
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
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
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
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
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn9946(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn9947(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn9948(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn9949(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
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
func Fn9963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[54])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 54267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+124823, b)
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
	Fn9822(m, Z+53952, 90, Z+1085)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 54267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+124823, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[55])))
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
	Fn9822(m, N+53952, 91, N+1085)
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
	ai = Fn9933(m, l3, z, b+56, u, b+72, l2, j, ah+54267, u)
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
	ad = Fn9933(m, l3, z, b+56, r, b+72, l2, j, ac+54267, r)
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
func Fn10003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[57])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 84440
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+124823, b)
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
	Fn9822(m, Z+84177, 305, Z+1085)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 84440
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+124823, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[58])))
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
	Fn9822(m, N+84177, 306, N+1085)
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
	ai = Fn9933(m, l3, z, b+56, u, b+72, l2, j, ah+84440, u)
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
	ad = Fn9933(m, l3, z, b+56, r, b+72, l2, j, ac+84440, r)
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
func Fn10512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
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
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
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
	T = m.G36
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
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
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
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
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
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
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
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn10513(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn10514(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn10515(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn10516(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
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
func Fn10520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G35
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G35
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
	af = m.G36
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G36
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
	Y = m.G36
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
	aa = m.G31
	if c == aa {
		goto e
	}
	ab = m.G30
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G31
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
	aq = m.G17
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G17
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G35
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
	al = m.G31
	if d == al {
		goto f
	}
	am = m.G30
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G31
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
	au = m.G37
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G37
	if S != av {
		goto F
	}
	aw = Fn10521(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G38
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G38
	if T != aA {
		goto G
	}
	aB = Fn10523(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G38
	if S != ax {
		goto c
	}
	ay = Fn10522(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G37
	if T != aC {
		goto c
	}
	aD = Fn10524(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G31
	if e == aE {
		goto g
	}
	aF = m.G30
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G31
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
func Fn11291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, Y, b, Z, p, q, v, aa, ab, f, j, ac, ad, ae, k, w int32
	var c, x, y, af, ag, e, z, A, ah, ai, aj, ak, l, al, am, an int32
	var B, C, D, E, F, G, r, H, ao, I, ap, J, aq, ar, d, as int32
	var at, au, av, K, L, N, O, aw, ax, n, P, o, Q, R, S, s int32
	var T, U, t, g, h, V, W, X, i int32
	var ay int64
	_, _ = ae, an
	u = 0
	Y = m.G0
	b = Y - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	Z = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	if l3 == u {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 64831
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 125401
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+124823, b)
	a = m.M
a:
	X = m.G1
	Fn11032(m, X+64640, 848, X+933)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
d:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		i = g
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = g
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
	g = t
	h = c
	goto d
b:
	S = m.G1
	Fn11032(m, S+64640, 849, S+933)
	a = m.M
	s = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T == s {
		i = s
		goto c
	}
	g = s
	h = T
	goto d
i:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
j:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if E == 0 {
		goto r
	}
	r = m.G30
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741824 <= H {
		g = r
		h = c
		goto d
	}
	U = H
	t = r
	goto h
s:
	D = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if D < 0 {
		o = e
		goto i
	}
	E = D
	goto j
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
u:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, ag, b+56, int32(-2147483647), y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto l
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if e == 0 {
		goto b
	}
	ah = m.G31
	if e == ah {
		goto m
	}
	ai = m.G30
	if e == ai {
		goto m
	}
	aj = m.G5
	if e != aj {
		goto s
	}
m:
	ak = m.G31
	E = base.B2i32(e == ak)
	goto j
f:
	if l2 != 1 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	c = k
	goto e
g:
	aa = m.G1
	ab = Fn11199(m, l3, l1+l2<<2, b+56, b+52, l2, p, aa+64831)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab < 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 64831
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125401
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, j+124823, b+32)
	a = m.M
	goto a
p:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto g
r:
	ao = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[61])))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if J == 0 {
		goto x
	}
	aq = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	d = aq
y:
	if d == 0 {
		goto b
	}
	as = m.G31
	if d == as {
		goto n
	}
	at = m.G30
	if d == at {
		goto n
	}
	au = m.G5
	if d != au {
		goto z
	}
n:
	av = m.G31
	L = base.B2i32(d == av)
A:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto o
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aw = m.G31
	ax = m.G30
	if L != 0 {
		goto B
	}
	n = aw
C:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if P < 1073741824 {
		U = P
		t = n
		goto h
	}
	g = n
	h = c
	goto d
x:
	ar = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	d = ar
	goto y
z:
	K = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if K < 0 {
		o = d
		goto i
	}
	L = K
	goto A
B:
	n = ax
	goto C
}
func Fn11480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G35
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G35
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
	af = m.G36
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G36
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
	Y = m.G36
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
	aa = m.G31
	if c == aa {
		goto e
	}
	ab = m.G30
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G31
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
	aq = m.G17
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G17
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G35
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
	al = m.G31
	if d == al {
		goto f
	}
	am = m.G30
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G31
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
	au = m.G37
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G37
	if S != av {
		goto F
	}
	aw = Fn11482(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G38
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G38
	if T != aA {
		goto G
	}
	aB = Fn11484(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G38
	if S != ax {
		goto c
	}
	ay = Fn11483(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G37
	if T != aC {
		goto c
	}
	aD = Fn11485(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G31
	if e == aE {
		goto g
	}
	aF = m.G30
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G31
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
func Fn11481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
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
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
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
	T = m.G36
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
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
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
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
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
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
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
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn11486(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn11487(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn11488(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn11489(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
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
func Fn12146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, z, Y, g, A, o, B, p, C, q, Z, aa, r, D, s int32
	var E, h, ab, ac, ad, t, ae, af, F, u, v, G, ag, H, I, w int32
	var c, d, ah, ai, aj, ak, J, x, al, am, an, ao, e, y, K, L int32
	var N, i, O, P, j, Q, R, f, k, ap, aq, ar, l, S, T, n int32
	var U, V, W int32
	var as int64
	_, _ = ad, ar
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	as = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 11501
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30796
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, h+124823, b)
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
	Fn11952(m, W+11439, 152, W+1743)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 11501
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 30796
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+124823, b+32)
	a = m.M
	goto c
o:
	f = c + 2
	goto a
p:
	f = c + 3
	goto a
b:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	an = m.G6
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	e = Fn11940(m, ao, b+60, -2147483647, x)
	a = m.M
	if e == x {
		goto g
	}
	y = 0
	Fn11986(m, e, y, y, y)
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
	Fn11952(m, N+11439, 153, N+1743)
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
		f = u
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
	af = Fn12121(m, l3, A, b+56, t, b+72, l2, g, ae+11501, t)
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
	aa = Fn12121(m, l3, A, b+56, q, b+72, l2, g, Z+11501, q)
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
func Fn12147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, z, Y, g, A, o, B, p, C, q, Z, aa, r, D, s int32
	var E, h, ab, ac, ad, t, ae, af, F, u, v, G, ag, H, I, w int32
	var c, d, ah, ai, aj, ak, J, x, al, am, an, ao, e, y, K, L int32
	var N, i, O, P, j, Q, R, f, k, ap, aq, ar, l, S, T, n int32
	var U, V, W int32
	var as int64
	_, _ = ad, ar
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	as = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 50015
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30796
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, h+124823, b)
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
	Fn11952(m, W+49950, 155, W+1743)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 50015
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 30796
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+124823, b+32)
	a = m.M
	goto c
o:
	f = c + 2
	goto a
p:
	f = c + 3
	goto a
b:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	an = m.G6
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	e = Fn11940(m, ao, b+60, -2147483647, x)
	a = m.M
	if e == x {
		goto g
	}
	y = 0
	Fn11986(m, e, y, y, y)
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
	Fn11952(m, N+49950, 156, N+1743)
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
		f = u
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
	af = Fn12121(m, l3, A, b+56, t, b+72, l2, g, ae+50015, t)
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
	aa = Fn12121(m, l3, A, b+56, q, b+72, l2, g, Z+50015, q)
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
func Fn12166(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G35
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G35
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
	af = m.G36
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G36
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
	Y = m.G36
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
	aa = m.G31
	if c == aa {
		goto e
	}
	ab = m.G30
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G31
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
	aq = m.G17
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G17
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G35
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
	al = m.G31
	if d == al {
		goto f
	}
	am = m.G30
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G31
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
	au = m.G37
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G37
	if S != av {
		goto F
	}
	aw = Fn12170(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G38
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G38
	if T != aA {
		goto G
	}
	aB = Fn12172(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G38
	if S != ax {
		goto c
	}
	ay = Fn12171(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G37
	if T != aC {
		goto c
	}
	aD = Fn12173(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G31
	if e == aE {
		goto g
	}
	aF = m.G30
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G31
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
func Fn12216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, Z, b, aa, x, y, B, z, ab, ac, g, r, ad, ae, af, s int32
	var C, k, D, t, E, ag, F, G, l, ah, u, ai, aj, ak, H, I int32
	var al, J, K, L, N, O, P, c, Q, v, d, am, an, ao, ap, n int32
	var R, aq, ar, as, at, e, o, p, S, T, i, j, U, f, h, V int32
	var W, w, X, Y, q int32
	var au int64
	_, _, _ = af, ah, ak
	A = 0
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	aa = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == A {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 291
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 125401
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, u+124823, b)
	a = m.M
a:
	P = m.G1
	Fn11952(m, P+277, 1042, P+1743)
	a = m.M
	q = 0
d:
	m.G0 = b + 80
	return q
c:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = f
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		q = f
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	if Y != 0 {
		q = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = f
	goto d
b:
	U = m.G1
	Fn11952(m, U+277, j, U+1743)
	a = m.M
	f = 0
	h = i
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
o:
	v = 1062
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		i = c
		j = v
		goto b
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[71])))
	ao = m.G31
	ap = m.Env.PyDict_SetItem(m, d, an, ao)
	a = m.M
	if ap < 0 {
		goto k
	}
	n = m.G1
	R = 0
	aq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[73])))
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74])))
	at = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[75])))
	e = Fn11941(m, n+874896, R, aq, c, ar, as, at)
	a = m.M
	if e == R {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= p {
		f = e
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		f = e
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		f = e
		h = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	h = c
	goto c
l:
	al = *(*int32)(unsafe.Add(a, uint32(t)+152))
	J = m.T0[al].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if J != 0 {
		c = J
		goto j
	}
	K = 1042
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		i = L
		j = K
		goto b
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	i = O
	j = K
	goto b
p:
	if g == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
f:
	D = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[69])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[70])))
	if E < 1 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if ag != 12 {
		goto l
	}
	F = m.G1
	G = E + -1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[70]))) = G
	l = *(*int32)(unsafe.Add(a, uint32(F+1003508+G<<2)+2600))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	ah = m.Env.PyObject_Init(m, l, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	c = l
	goto j
g:
	if l2 != 1 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	k = s
	goto f
h:
	z = 0
	ab = m.G1
	ac = Fn12121(m, l3, l1+l2<<2, b+64, z, b+76, l2, x, ab+291, z)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac < z {
		goto p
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 291
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, r+124823, b+32)
	a = m.M
	goto a
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < B {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = B + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto h
k:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		i = c
		j = v
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		i = c
		j = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = c
	j = v
	goto b
}
func Fn12460(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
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
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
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
	T = m.G36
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
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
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
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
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
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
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
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn12461(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn12462(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn12463(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn12464(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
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
func Fn12642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[77])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+124823, b)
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
	Fn12603(m, Z+100784, 15, Z+2472)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+124823, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[78])))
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
	Fn12603(m, N+100784, 16, N+2472)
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
	ai = Fn12643(m, l3, z, b+56, u, b+72, l2, j, ah+104311, u)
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
	ad = Fn12643(m, l3, z, b+56, r, b+72, l2, j, ac+104311, r)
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
func Fn12868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G35
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G35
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
	af = m.G36
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G36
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
	Y = m.G36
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
	aa = m.G31
	if c == aa {
		goto e
	}
	ab = m.G30
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G31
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
	aq = m.G17
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G17
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G35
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
	al = m.G31
	if d == al {
		goto f
	}
	am = m.G30
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G31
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
	au = m.G37
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G37
	if S != av {
		goto F
	}
	aw = Fn12869(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G38
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G38
	if T != aA {
		goto G
	}
	aB = Fn12871(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G38
	if S != ax {
		goto c
	}
	ay = Fn12870(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G37
	if T != aC {
		goto c
	}
	aD = Fn12872(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G31
	if e == aE {
		goto g
	}
	aF = m.G30
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G31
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
func Fn12907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[80])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 54267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+124823, b)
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
	Fn12702(m, Z+54224, 582, Z+903)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 54267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+124823, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[81])))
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
	Fn12702(m, N+54224, 583, N+903)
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
	ai = Fn12822(m, l3, z, b+56, u, b+72, l2, j, ah+54267, u)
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
	ad = Fn12822(m, l3, z, b+56, r, b+72, l2, j, ac+54267, r)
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
func Fn12930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[80])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 54267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+124823, b)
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
	Fn12702(m, Z+54167, 793, Z+903)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 54267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+124823, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[81])))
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
	Fn12702(m, N+54167, 794, N+903)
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
	ai = Fn12822(m, l3, z, b+56, u, b+72, l2, j, ah+54267, u)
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
	ad = Fn12822(m, l3, z, b+56, r, b+72, l2, j, ac+54267, r)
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
func Fn13302(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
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
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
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
	T = m.G36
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
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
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
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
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
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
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
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn13312(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn13313(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn13314(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn13315(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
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
func Fn13403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, V, b, W, o, p, u, q, X, Y, e, g, Z, aa, ab, h int32
	var v, d, ac, w, ad, x, ae, af, i, ag, ah, ai, y, z, aj, ak int32
	var A, f, al, am, an, B, C, D, j, r, ao, ap, aq, E, F, ar int32
	var as, c, G, H, I, J, K, at, au, L, N, s, O, P, Q, k int32
	var R, l, S, T, U, n int32
	var av int64
	_, _ = ab, ai
	t = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	W = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == t {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 74971
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 125401
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, i+124823, b)
	a = m.M
a:
	U = m.G1
	Fn13344(m, U+74654, 59, U+1379)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
h:
	if 0 <= A {
		goto m
	}
	k = 60
d:
	R = m.G1
	Fn13344(m, R+74654, k, R+1379)
	a = m.M
	l = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		n = l
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = l
	goto c
o:
	aj = m.G5
	ak = m.Env.PyObject_SetAttr(m, d, w, aj)
	a = m.M
	A = ak
	goto h
p:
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
b:
	ac = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[83])))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ad)+76))
	if x == 0 {
		goto o
	}
	ae = m.G5
	af = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, d, w, ae)
	a = m.M
	A = af
	goto h
f:
	if l2 != 1 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	d = h
	goto b
g:
	q = 0
	X = m.G1
	Y = Fn13391(m, l3, l1+l2<<2, b+64, q, b+60, l2, o, X+74971, q)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y < q {
		goto p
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 74971
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 125401
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, g+124823, b+32)
	a = m.M
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < u {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = u + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	goto g
m:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		al = m.G1
		am = m.G6
		an = *(*int32)(unsafe.Add(a, uint32(am)))
		m.Env.PyErr_SetString(m, an, al+55529)
		a = m.M
		k = 61
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	C = b + 68
	D = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[84])))
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[85])))
	if r != ao {
		goto s
	}
	E = 24
t:
	F = *(*int32)(unsafe.Add(a, uint32(j+E)))
	if F == 0 {
		goto i
	}
	ar = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, C, -2147483646, 0)
	a = m.M
	c = ar
u:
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
	I = 61
	if c == 0 {
		k = I
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
v:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	L = m.Env.PyObject_VectorcallMethod(m, au, b+64, int32(-2147483647), K)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto e
	}
	s = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		P = s
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto e
	}
	P = O
w:
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if L != 0 {
		l = L
		goto n
	}
	k = I
	goto d
i:
	as = m.Env.PyObject_VectorcallDict(m, j, C, int32(-2147483646), int32(0))
	a = m.M
	c = as
	goto u
s:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(r)+85)))
	if ap&8 == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)+28))
	E = aq
	goto t
}
func Fn13418(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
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
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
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
	T = m.G36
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
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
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
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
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
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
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
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn13421(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn13422(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn13423(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn13424(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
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
func Fn13609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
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
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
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
	T = m.G36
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
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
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
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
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
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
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
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn13612(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn13613(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn13614(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn13615(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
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
func Fn13617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G35
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G35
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
	af = m.G36
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G36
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
	Y = m.G36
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
	aa = m.G31
	if c == aa {
		goto e
	}
	ab = m.G30
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G31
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
	aq = m.G17
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G17
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G35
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
	al = m.G31
	if d == al {
		goto f
	}
	am = m.G30
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G31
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
	au = m.G37
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G37
	if S != av {
		goto F
	}
	aw = Fn13619(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G38
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G38
	if T != aA {
		goto G
	}
	aB = Fn13621(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G38
	if S != ax {
		goto c
	}
	ay = Fn13620(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G37
	if T != aC {
		goto c
	}
	aD = Fn13622(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G31
	if e == aE {
		goto g
	}
	aF = m.G30
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G31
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
func Fn13772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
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
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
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
	T = m.G36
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
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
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
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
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
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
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
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn13774(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn13775(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn13776(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn13777(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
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
func Fn13977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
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
	aa = m.G36
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G36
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
	T = m.G36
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
	V = m.G31
	if c == V {
		goto d
	}
	W = m.G30
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G31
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
	al = m.G17
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G35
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
	ag = m.G31
	if d == ag {
		goto e
	}
	ah = m.G30
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G31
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
	ap = m.G37
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G17
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G38
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G37
	if N == aq {
		ar = Fn13982(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G38
	if N != as {
		goto c
	}
	at = Fn13983(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G38
	if O == av {
		aw = Fn13984(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G37
	if O != ax {
		goto c
	}
	ay = Fn13985(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G31
	if e == az {
		goto f
	}
	aA = m.G30
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G31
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
func Fn14165(m *base.Module, l0 int32) {
	a := m.M
	var af, ag, ah, ai, aj, ak, al, b, u, v, c, w, x, d, y, z int32
	var e, A, B, f, C, D, g, E, F, h, G, H, i, I, J, j int32
	var K, L, k, N, O, l, P, Q, n, R, S, o, T, U, p, V int32
	var W, q, X, Y, r, Z, aa, s, ab, ac, am, ad, t, an, ae, ao int32
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+196))
	if ag == 0 {
		goto a
	}
	ah = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ah != 0 {
		goto a
	}
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	if ak != ai+8551 {
		goto a
	}
	al = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if al != 0 {
		goto s
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto f
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto g
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	am = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[87])))
	if 7 < t {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if an != 76 {
		goto t
	}
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[87]))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(ae+1019348+t<<2+2032))) = l0
	return
s:
	return
t:
	ao = *(*int32)(unsafe.Add(a, uint32(ad)+160))
	m.T0[ao].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto s
}
func Fn14186(m *base.Module, l0 int32) {
	a := m.M
	var af, ag, ah, ai, aj, ak, al, b, u, v, c, w, x, d, y, z int32
	var e, A, B, f, C, D, g, E, F, h, G, H, i, I, J, j int32
	var K, L, k, N, O, l, P, Q, n, R, S, o, T, U, p, V int32
	var W, q, X, Y, r, Z, aa, s, ab, ac, am, ad, t, an, ae, ao int32
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+196))
	if ag == 0 {
		goto a
	}
	ah = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ah != 0 {
		goto a
	}
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	if ak != ai+8559 {
		goto a
	}
	al = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if al != 0 {
		goto s
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto f
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto g
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	am = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[88])))
	if 7 < t {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if an != 76 {
		goto t
	}
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[88]))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(ae+1019348+t<<2+2176))) = l0
	return
s:
	return
t:
	ao = *(*int32)(unsafe.Add(a, uint32(ad)+160))
	m.T0[ao].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto s
}
func Fn14381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[90])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+124823, b)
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
	Fn14065(m, Z+103302, 421, Z+2827)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+124823, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[91])))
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
	Fn14065(m, N+103302, 422, N+2827)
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
	ai = Fn14322(m, l3, z, b+56, u, b+72, l2, j, ah+104311, u)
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
	ad = Fn14322(m, l3, z, b+56, r, b+72, l2, j, ac+104311, r)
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
func Fn14384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	av = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[90])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+124823, b)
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
	Fn14065(m, Z+103273, 447, Z+2827)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30796
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+124823, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[91])))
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
	Fn14065(m, N+103273, 448, N+2827)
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
	ai = Fn14322(m, l3, z, b+56, u, b+72, l2, j, ah+104311, u)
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
	ad = Fn14322(m, l3, z, b+56, r, b+72, l2, j, ac+104311, r)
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
func Fn14621(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G35
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G35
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
	af = m.G36
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G36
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
	Y = m.G36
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
	aa = m.G31
	if c == aa {
		goto e
	}
	ab = m.G30
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G31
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
	aq = m.G17
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G17
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G35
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
	al = m.G31
	if d == al {
		goto f
	}
	am = m.G30
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G31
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
	au = m.G37
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G37
	if S != av {
		goto F
	}
	aw = Fn14622(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G38
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G38
	if T != aA {
		goto G
	}
	aB = Fn14624(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G38
	if S != ax {
		goto c
	}
	ay = Fn14623(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G37
	if T != aC {
		goto c
	}
	aD = Fn14625(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G31
	if e == aE {
		goto g
	}
	aF = m.G30
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G31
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
