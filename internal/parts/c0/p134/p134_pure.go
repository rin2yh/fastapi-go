//go:build !arm64 && !amd64

package p134

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p133"
	"unsafe"
)

func Fn237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 3
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G13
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, F, r, G, H, I, i, J, K, s, L, N, O, t, P, h int32
	var j, u, v, w, x, e, Q, y, k, l, n, R, S, o, z, T int32
	var p, U, V, A, W, X, Y, Z, aa, ab, ac, ad, B, ae, af, C int32
	var ag, ah, ai, aj, ak, al, D, am, an, ao, ap, aq, ar, as, at, q int32
	var au, av, c, E, b int32
	var aw, ax, f, g float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G35
	if d != F {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = m.G35
	if r != G {
		goto h
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	H = m.G31
	if base.F64_ne(ax, aw) != 0 {
		goto a
	}
	b = H
b:
	return b
d:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
	return c
e:
	av = m.G30
	c = av
	goto d
f:
	au = m.G31
	if q == 0 {
		c = au
		goto d
	}
	goto e
a:
	at = m.G30
	return at
i:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = ar - as
	goto f
c:
	aq = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	b = aq
	goto b
g:
	N = m.G36
	if d != N {
		goto j
	}
	O = m.G31
	if l0 == l1 {
		b = O
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G36
	if t != P {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != j {
		goto l
	}
	e = int32(uint32(h) >> 3)
m:
	Q = m.G31
	if e == 0 {
		c = Q
		goto d
	}
	if e == 1 {
		goto i
	}
	y = e<<2 + 8
	k = l0 + y
	l = l1 + y
	n = e
n:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	o = R - S
	if uint32(n) < 2 {
		q = o
		goto f
	}
	z = -4
	if o == 0 {
		k = k + z
		l = l + z
		n = n + -1
		goto n
	}
	q = o
	goto f
h:
	I = m.G36
	if r != I {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = m.G31
	if base.F64_ne(f, base.F64_convert_i32_s(J*(1-i&3))) != 0 {
		goto a
	}
	b = K
	goto b
o:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(f)<<1) {
		goto a
	}
	s = i & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto p
	}
	if 1 < uint32(s) {
		goto a
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		goto a
	}
q:
	L = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	return L
p:
	if s == 0 {
		goto a
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto q
j:
	X = m.G17
	if d != X {
		goto r
	}
	Y = m.G31
	if l0 == l1 {
		b = Y
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = m.G17
	if Z != aa {
		goto c
	}
	ab = m.G30
	ac = m.G31
	ad = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	if ad != 0 {
		goto s
	}
	B = ab
t:
	return B
k:
	T = m.G35
	if t != T {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = m.G31
	if base.F64_eq(g, base.F64_convert_i32_s(U*(1-p&3))) != 0 {
		b = V
		goto b
	}
	goto a
l:
	u = 3
	v = h & u
	if v != j&u {
		goto e
	}
	w = 3
	x = int32(uint32(h) >> (uint(w) % 32))
	if base.B2i32(x-int32(uint32(j)>>(uint(w)%32)) != 0)&base.B2i32(v != 1) != 0 {
		goto e
	}
	e = x
	goto m
u:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(g)<<1) {
		goto a
	}
	A = p & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto v
	}
	if 1 < uint32(A) {
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto a
	}
w:
	W = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	return W
v:
	if A == 0 {
		goto a
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto w
r:
	ae = m.G37
	if d != ae {
		goto x
	}
	af = m.G31
	if l0 == l1 {
		b = af
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G37
	if C != ag {
		goto y
	}
	ah = Fn713(m, l0, l1)
	a = m.M
	return ah
s:
	B = ac
	goto t
x:
	ak = m.G38
	if d != ak {
		goto c
	}
	al = m.G31
	if l0 == l1 {
		b = al
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G38
	if D != am {
		goto z
	}
	an = Fn715(m, l0, l1)
	a = m.M
	return an
y:
	ai = m.G38
	if C != ai {
		goto c
	}
	aj = Fn714(m, l0, l1)
	a = m.M
	return aj
z:
	ao = m.G37
	if D != ao {
		goto c
	}
	ap = Fn716(m, l0, l1)
	a = m.M
	return ap
}
func Fn721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, u, S, n, o, v, p, w, q, T, U, x, V, y, W int32
	var z, r, X, e, Y, Z, aa, f, A, B, g, C, s, t, D, ab int32
	var E, ac, F, h, ad, i, j, G, H, k, I, J, c, ae, K, L int32
	var N, af, ag, ah, l, O, P, Q, d int32
	var ai int64
	_, _, _ = aa, ae, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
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
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 7503
	ae = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto m
	}
	K = c + 6360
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
	N = c + 30796
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, c+124823, b)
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
	Fn389(m, Q+7484, 2781, Q+2451)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = Fn722(m, ad, h)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		d = i
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		d = i
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		d = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = i
	goto b
g:
	switch l2 + -1 {
	case 0:
		s = 0
		goto j
	case 1:
		goto s
	default:
		goto l
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
h:
	q = 0
	T = m.G1
	U = Fn526(m, l3, l1+l2<<2, b+56, q, b+72, l2, n, T+7503, q)
	a = m.M
	if U < q {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x != 0 {
		r = x
		goto t
	}
	V = m.G5
	y = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < y {
		goto u
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = y + 1
u:
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	r = z
t:
	if l2 != 0 {
		h = r
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X != 0 {
		h = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 7503
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, e+124823, b+32)
	a = m.M
	goto d
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	goto h
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < v {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = v + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	if s != 0 {
		h = s
		goto c
	}
	ab = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < E {
		goto y
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = E + 1
y:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	h = F
	goto c
s:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	s = g
	goto j
m:
	K = c + 7330
	goto n
o:
	L = 1
	goto p
q:
	N = c + 125401
	goto r
}
func Fn737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, u, S, n, o, v, p, w, q, T, U, x, V, y, W int32
	var z, r, X, e, Y, Z, aa, f, A, B, g, C, s, t, D, ab int32
	var E, ac, F, h, ad, i, j, G, H, k, I, J, c, ae, K, L int32
	var N, af, ag, ah, l, O, P, Q, d int32
	var ai int64
	_, _, _ = aa, ae, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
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
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 42674
	ae = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto m
	}
	K = c + 6360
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
	N = c + 30796
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, c+124823, b)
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
	Fn389(m, Q+42655, 3101, Q+2451)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = Fn738(m, ad, h)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		d = i
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		d = i
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		d = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = i
	goto b
g:
	switch l2 + -1 {
	case 0:
		s = 0
		goto j
	case 1:
		goto s
	default:
		goto l
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
h:
	q = 0
	T = m.G1
	U = Fn526(m, l3, l1+l2<<2, b+56, q, b+72, l2, n, T+42674, q)
	a = m.M
	if U < q {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x != 0 {
		r = x
		goto t
	}
	V = m.G5
	y = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < y {
		goto u
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = y + 1
u:
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	r = z
t:
	if l2 != 0 {
		h = r
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X != 0 {
		h = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 42674
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, e+124823, b+32)
	a = m.M
	goto d
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	goto h
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < v {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = v + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	if s != 0 {
		h = s
		goto c
	}
	ab = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < E {
		goto y
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = E + 1
y:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	h = F
	goto c
s:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	s = g
	goto j
m:
	K = c + 7330
	goto n
o:
	L = 1
	goto p
q:
	N = c + 125401
	goto r
}
func Fn1163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 3
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[4])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[5])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn1540(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, F, r, G, H, I, i, J, K, s, L, N, O, t, P, h int32
	var j, u, v, w, x, e, Q, y, k, l, n, R, S, o, z, T int32
	var p, U, V, A, W, X, Y, Z, aa, ab, ac, ad, B, ae, af, C int32
	var ag, ah, ai, aj, ak, al, D, am, an, ao, ap, aq, ar, as, at, q int32
	var au, av, c, E, b int32
	var aw, ax, f, g float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G35
	if d != F {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = m.G35
	if r != G {
		goto h
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	H = m.G31
	if base.F64_ne(ax, aw) != 0 {
		goto a
	}
	b = H
b:
	return b
d:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
	return c
e:
	av = m.G30
	c = av
	goto d
f:
	au = m.G31
	if q == 0 {
		c = au
		goto d
	}
	goto e
a:
	at = m.G30
	return at
i:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = ar - as
	goto f
c:
	aq = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	b = aq
	goto b
g:
	N = m.G36
	if d != N {
		goto j
	}
	O = m.G31
	if l0 == l1 {
		b = O
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G36
	if t != P {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != j {
		goto l
	}
	e = int32(uint32(h) >> 3)
m:
	Q = m.G31
	if e == 0 {
		c = Q
		goto d
	}
	if e == 1 {
		goto i
	}
	y = e<<2 + 8
	k = l0 + y
	l = l1 + y
	n = e
n:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	o = R - S
	if uint32(n) < 2 {
		q = o
		goto f
	}
	z = -4
	if o == 0 {
		k = k + z
		l = l + z
		n = n + -1
		goto n
	}
	q = o
	goto f
h:
	I = m.G36
	if r != I {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = m.G31
	if base.F64_ne(f, base.F64_convert_i32_s(J*(1-i&3))) != 0 {
		goto a
	}
	b = K
	goto b
o:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(f)<<1) {
		goto a
	}
	s = i & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto p
	}
	if 1 < uint32(s) {
		goto a
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		goto a
	}
q:
	L = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	return L
p:
	if s == 0 {
		goto a
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto q
j:
	X = m.G17
	if d != X {
		goto r
	}
	Y = m.G31
	if l0 == l1 {
		b = Y
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = m.G17
	if Z != aa {
		goto c
	}
	ab = m.G30
	ac = m.G31
	ad = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	if ad != 0 {
		goto s
	}
	B = ab
t:
	return B
k:
	T = m.G35
	if t != T {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = m.G31
	if base.F64_eq(g, base.F64_convert_i32_s(U*(1-p&3))) != 0 {
		b = V
		goto b
	}
	goto a
l:
	u = 3
	v = h & u
	if v != j&u {
		goto e
	}
	w = 3
	x = int32(uint32(h) >> (uint(w) % 32))
	if base.B2i32(x-int32(uint32(j)>>(uint(w)%32)) != 0)&base.B2i32(v != 1) != 0 {
		goto e
	}
	e = x
	goto m
u:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(g)<<1) {
		goto a
	}
	A = p & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto v
	}
	if 1 < uint32(A) {
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto a
	}
w:
	W = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	return W
v:
	if A == 0 {
		goto a
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto w
r:
	ae = m.G37
	if d != ae {
		goto x
	}
	af = m.G31
	if l0 == l1 {
		b = af
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G37
	if C != ag {
		goto y
	}
	ah = Fn1541(m, l0, l1)
	a = m.M
	return ah
s:
	B = ac
	goto t
x:
	ak = m.G38
	if d != ak {
		goto c
	}
	al = m.G31
	if l0 == l1 {
		b = al
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G38
	if D != am {
		goto z
	}
	an = Fn1543(m, l0, l1)
	a = m.M
	return an
y:
	ai = m.G38
	if C != ai {
		goto c
	}
	aj = Fn1542(m, l0, l1)
	a = m.M
	return aj
z:
	ao = m.G37
	if D != ao {
		goto c
	}
	ap = Fn1544(m, l0, l1)
	a = m.M
	return ap
}
func Fn1870(m *base.Module) int32 {
	a := m.M
	var D, b, p, c, f, E, F, G, H, I, J, K, q, d, L, N int32
	var O, P, Q, R, S, r, h, T, U, V, W, X, s, i, Y, Z int32
	var aa, ab, ac, t, g, ad, ae, af, ag, ah, ai, aj, u, e, ak, al int32
	var am, an, ao, ap, aq, v, j, ar, as, at, au, av, w, k, aw, ax int32
	var ay, az, aA, x, y, z, n, A, o, B, C, l int32
	var aB, aC int64
	D = m.G0
	b = D - 64
	m.G0 = b
	p = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		l = p
		goto b
	}
	f = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	q = Fn1885(m, b+28, b+32, I, J, K, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))) = q
	if q == 0 {
		goto a
	}
	d = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	aB = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aB
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	r = Fn1885(m, b+24, b+32, Q, R, S, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	s = Fn1885(m, b+20, b+32, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23]))) = s
	if s == 0 {
		goto a
	}
	i = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	t = Fn1885(m, b+16, b+32, aa, ab, ac, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = t
	if t == 0 {
		goto a
	}
	g = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	u = Fn1885(m, b+12, b+32, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))) = u
	if u == 0 {
		goto a
	}
	e = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	aC = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aC
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	am = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	v = Fn1885(m, b+8, b+32, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35]))) = v
	if v == 0 {
		goto a
	}
	j = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	w = Fn1885(m, b+4, b+32, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38]))) = w
	if w == 0 {
		goto a
	}
	k = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	az = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	x = Fn1885(m, b, b+32, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41]))) = x
	if x == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		l = 0
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	n = 0
	if z == n {
		C = n
		goto c
	}
	l = n
b:
	m.G0 = b + 64
	return l
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = C
	goto b
a:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		l = p
		goto b
	}
	o = -1
	B = A + o
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		l = o
		goto b
	}
	C = o
	goto c
}
func Fn3589(m *base.Module, l0 int32) {
	a := m.M
	var T, U, V, W, X, Y, Z, b, q, r, c, s, t, d, u, v int32
	var e, w, x, f, y, z, g, A, B, h, C, D, i, E, F, j int32
	var G, H, k, I, J, l, K, L, n, N, O, o, P, Q, aa, R int32
	var p, ab, S, ac int32
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+196))
	if U == 0 {
		goto a
	}
	V = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if V != 0 {
		goto a
	}
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if Y != W+2098 {
		goto a
	}
	Z = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if Z != 0 {
		goto o
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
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
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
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
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto f
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	aa = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[42])))
	if 7 < p {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if ab != 60 {
		goto p
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[42]))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(S+942068+p<<2+2420))) = l0
	return
o:
	return
p:
	ac = *(*int32)(unsafe.Add(a, uint32(R)+160))
	m.T0[ac].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto o
}
func Fn4386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[43])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[43])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[44])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn4629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[45])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[45])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[46])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn5030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[47])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[47])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[48])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn5058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, b, f, ai, B, aj, C, D, o, ak, p, al, E, c, am, q int32
	var F, an, d, G, H, j, I, k, l, J, ao, K, ap, aq, ar, r int32
	var L, N, s, t, O, as, P, Q, g, R, at, u, v, w, S, au int32
	var T, x, U, av, V, W, aw, ax, X, ay, Y, Z, y, az, z, aA int32
	var aa, h, ab, ac, i, A, ad, n, ae, af, ag, e int32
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
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[49])))
	if B < 1 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != 8 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[49]))) = D
	o = *(*int32)(unsafe.Add(a, uint32(C+953284+D<<2)+492))
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	ak = m.Env.PyObject_Init(m, o, l0)
	a = m.M
	e = o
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
	p = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, p)
	a = m.M
	if E == p {
		e = p
		goto a
	}
	e = E
	goto a
k:
	q = c + f
	if q < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, q<<2)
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
	j = H
	I = H
m:
	k = d + j
	l = l1 + j
	J = 16
	ao = *(*int32)(unsafe.Add(a, uint32(l+J)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	K = 4
	ap = *(*int32)(unsafe.Add(a, uint32(l+20)))
	*(*int32)(unsafe.Add(a, uint32(k+K))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l+24)))
	*(*int32)(unsafe.Add(a, uint32(k+8))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l+28)))
	*(*int32)(unsafe.Add(a, uint32(k+12))) = ar
	r = I + K
	if c&2147483644 != r {
		j = j + J
		I = r
		goto m
	}
	if G == 0 {
		goto f
	}
	L = r
l:
	N = L << 2
	s = d + N
	t = N + l1 + 16
	O = G
n:
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	P = 4
	Q = O + -1
	if Q != 0 {
		s = s + P
		t = t + P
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
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	if n == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
c:
	ag = ad + 1
	if ag < q {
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
	u = g + 16
	v = d + c<<2
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < S {
		T = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = S + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = au
t:
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < U {
		V = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = av
u:
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	W = 4
	aw = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if aw != 0 {
		u = u + W
		v = v + W
		goto s
	}
r:
	ax = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[49])))
	if X < 1 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay != 8 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[49]))) = Z
	y = *(*int32)(unsafe.Add(a, uint32(Y+953284+Z<<2)+492))
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	az = m.Env.PyObject_Init(m, y, l0)
	a = m.M
	h = y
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
func Fn5126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[50])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[50])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[51])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn5717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[52])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[52])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[53])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn6169(m *base.Module) int32 {
	a := m.M
	var F, b, q, c, e, G, H, I, J, K, r, f, L, N, O, P int32
	var Q, s, g, R, S, T, U, V, t, d, W, X, Y, Z, aa, ab int32
	var u, h, ac, ad, ae, af, ag, v, i, ah, ai, aj, ak, al, w, j int32
	var am, an, ao, ap, aq, x, k, ar, as, at, au, av, y, l, aw, ax int32
	var ay, az, aA, z, A, B, o, C, p, D, E, n int32
	F = m.G0
	b = F - 48
	m.G0 = b
	q = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		n = q
		goto b
	}
	e = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	r = Fn6182(m, b+36, b+40, I, J, K, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59]))) = r
	if r == 0 {
		goto a
	}
	f = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	s = Fn6182(m, b+32, b+40, O, P, Q, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63]))) = s
	if s == 0 {
		goto a
	}
	g = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	t = Fn6182(m, b+28, b+40, T, U, V, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	u = Fn6182(m, b+24, b+40, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))) = u
	if u == 0 {
		goto a
	}
	h = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	v = Fn6182(m, b+20, b+40, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76]))) = v
	if v == 0 {
		goto a
	}
	i = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	w = Fn6182(m, b+16, b+40, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	x = Fn6182(m, b+12, b+40, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	y = Fn6182(m, b+8, b+40, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[88]))) = y
	if y == 0 {
		goto a
	}
	l = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[90])))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	z = Fn6182(m, b+4, b+40, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[91]))) = z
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
	m.G0 = b + 48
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
func Fn6179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 3
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[92])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[92])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[93])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn6198(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, aq, b, o, C, D, p, c, E, d, F, e, G, ar, g, i int32
	var j, H, I, J, K, L, N, as, at, u, O, v, P, w, Q, k int32
	var R, S, T, au, U, x, V, W, y, X, av, Y, z, Z, aw, l int32
	var aa, ax, ay, ab, ac, az, aA, aB, aC, aD, A, ad, ae, af, n, ag int32
	var aE, q, ah, ai, h, aF, aj, aG, f, ak, al, am, an, aH, r, s int32
	var ao, ap, t int32
	B = 0
	aq = m.G0
	b = aq - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == B {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	if D != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == E {
		goto q
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
r:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
g:
	ar = m.G22
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	if d != g {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != d {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
u:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		f = j
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J == 0 {
		T = j
		goto h
	}
	f = j
a:
	if e == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aH = Fn6199(m, l0, f, l1, 0)
	a = m.M
	r = aH
	s = f
v:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		t = r
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		t = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	t = r
f:
	m.G0 = b + 16
	return t
j:
	aj = 0
	aG = Fn6199(m, l0, aj, l1, aj)
	a = m.M
	t = aG
	goto f
b:
	aF = Fn6199(m, l0, h, l1, 0)
	a = m.M
	r = aF
	s = h
	goto v
k:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ab == ac {
		goto l
	}
	az = m.Env.PyType_IsSubtype(m, ab, ac)
	a = m.M
	if az != 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6207(m, p, aA, aB, aC)
	a = m.M
	goto j
w:
	U = 1
	if i == g {
		l = U
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if x == 0 {
		goto x
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if W < 1 {
		l = V
		goto c
	}
	y = x + 16
	X = W
y:
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if av == g {
		goto z
	}
	Y = X + -1
	if Y == 0 {
		l = V
		goto c
	}
	y = y + 4
	X = Y
	goto y
s:
	au = Fn6211(m, d, g)
	a = m.M
	if au != 0 {
		goto k
	}
	Fn6207(m, p, d, c, e)
	a = m.M
	goto j
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = T
	goto a
t:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if as&4 == 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at < 1 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if O < 1073741824 {
		w = u
		Q = O
		goto m
	}
	k = u
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = k
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = k
		goto a
	}
	T = k
	goto h
q:
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		h = K
		goto b
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	h = N
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
	k = w
	goto n
A:
	v = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		k = v
		goto n
	}
	w = v
	Q = P
	goto m
o:
	if aa == 0 {
		f = c
		goto a
	}
	goto k
c:
	aa = l
	goto o
x:
	z = i
B:
	if z == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z)+128))
	if Z != g {
		z = Z
		goto B
	}
	l = U
	goto c
z:
	aa = 1
	goto o
C:
	aw = m.G14
	l = base.B2i32(g == aw)
	goto c
l:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6165(m, aD)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		q = af
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aE
D:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		h = n
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = n
	goto b
}
func Fn6327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, aq, b, o, C, D, p, c, E, d, F, e, G, ar, g, i int32
	var j, H, I, J, K, L, N, as, at, u, O, v, P, w, Q, k int32
	var R, S, T, au, U, x, V, W, y, X, av, Y, z, Z, aw, l int32
	var aa, ax, ay, ab, ac, az, aA, aB, aC, aD, A, ad, ae, af, n, ag int32
	var aE, q, ah, ai, h, aF, aj, aG, f, ak, al, am, an, aH, r, s int32
	var ao, ap, t int32
	B = 0
	aq = m.G0
	b = aq - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == B {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	if D != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == E {
		goto q
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
r:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
g:
	ar = m.G22
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	if d != g {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != d {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
u:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		f = j
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J == 0 {
		T = j
		goto h
	}
	f = j
a:
	if e == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aH = Fn6328(m, l0, f, l1, 0)
	a = m.M
	r = aH
	s = f
v:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		t = r
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		t = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	t = r
f:
	m.G0 = b + 16
	return t
j:
	aj = 0
	aG = Fn6328(m, l0, aj, l1, aj)
	a = m.M
	t = aG
	goto f
b:
	aF = Fn6328(m, l0, h, l1, 0)
	a = m.M
	r = aF
	s = h
	goto v
k:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ab == ac {
		goto l
	}
	az = m.Env.PyType_IsSubtype(m, ab, ac)
	a = m.M
	if az != 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6336(m, p, aA, aB, aC)
	a = m.M
	goto j
w:
	U = 1
	if i == g {
		l = U
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if x == 0 {
		goto x
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if W < 1 {
		l = V
		goto c
	}
	y = x + 16
	X = W
y:
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if av == g {
		goto z
	}
	Y = X + -1
	if Y == 0 {
		l = V
		goto c
	}
	y = y + 4
	X = Y
	goto y
s:
	au = Fn6341(m, d, g)
	a = m.M
	if au != 0 {
		goto k
	}
	Fn6336(m, p, d, c, e)
	a = m.M
	goto j
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = T
	goto a
t:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if as&4 == 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at < 1 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if O < 1073741824 {
		w = u
		Q = O
		goto m
	}
	k = u
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = k
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = k
		goto a
	}
	T = k
	goto h
q:
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		h = K
		goto b
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	h = N
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
	k = w
	goto n
A:
	v = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		k = v
		goto n
	}
	w = v
	Q = P
	goto m
o:
	if aa == 0 {
		f = c
		goto a
	}
	goto k
c:
	aa = l
	goto o
x:
	z = i
B:
	if z == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z)+128))
	if Z != g {
		z = Z
		goto B
	}
	l = U
	goto c
z:
	aa = 1
	goto o
C:
	aw = m.G14
	l = base.B2i32(g == aw)
	goto c
l:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6285(m, aD)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		q = af
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aE
D:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		h = n
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = n
	goto b
}
func Fn6333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b, aq, ar, B, as, at, au, av, C, c, D, aw, d, ax, ay int32
	var az, aA, E, aB, F, p, G, q, r, H, I, s, J, aC, h, K int32
	var t, u, L, aD, N, v, f, aE, aF, aG, l, w, O, x, P, aH int32
	var Q, y, R, aI, S, i, z, aJ, A, aK, T, U, V, n, W, X int32
	var aL, Y, aM, Z, aN, aO, aP, aa, aQ, aR, aS, j, ab, ac, aT, ad int32
	var ae, af, o, ag, ah, g, ai, aj, aU, ak, al, am, k, an, ao, e int32
	_ = aS
	ap = m.G0
	b = ap - 32
	m.G0 = b
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ar)
	if aq == 0 {
		goto o
	}
	B = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[94])))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = m.G25
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if at == as {
		goto p
	}
	C = 62585
q:
	m.Env.PyErr_SetString(m, av, B+C)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
r:
	aw = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(aw)))
	if l1 == d {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+84))
	if -1 < ay {
		goto g
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if az&64 == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	if -1 < E {
		goto i
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aB&64 == 0 {
		goto i
	}
	F = 1
	if l1 == d {
		h = F
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= G {
		goto u
	}
	K = 0
v:
	A = K
j:
	if A == 0 {
		goto w
	}
s:
	aK = Fn6339(m, c)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == V {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if 0 <= aK {
		goto f
	}
x:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	an = Fn6328(m, l0, k, b, k)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(k)
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if an != 1 {
		goto y
	}
	e = ao
	goto a
p:
	C = 62613
	goto q
f:
	Fn6340(m, l1, l2, l3)
	a = m.M
	goto x
w:
	aL = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[94])))
	if Y != aM {
		goto z
	}
	Z = Fn6333(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	g = Z
e:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto l
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if g == 0 {
		goto A
	}
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	e = g
	goto a
g:
	aJ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aJ
	goto j
i:
	if E&67108864 == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto B
	}
	z = 0
m:
	A = z
	goto j
b:
	K = h
	goto v
t:
	s = l1
C:
	if s == 0 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if J != d {
		s = J
		goto C
	}
	h = F
	goto b
u:
	q = p + 16
	r = G + -1
E:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = base.B2i32(H == d)
	if H == d {
		h = I
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto E
	}
	h = I
	goto b
D:
	aC = m.G14
	h = base.B2i32(d == aC)
	goto b
B:
	u = d + 16
	L = t
F:
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == aD {
		goto G
	}
	N = L + -1
	if N != 0 {
		u = u + 4
		L = N
		goto F
	}
	v = 0
H:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < aF {
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aG&64 == 0 {
		goto c
	}
	l = 1
	if l1 == f {
		i = l
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto I
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if O < 1 {
		goto c
	}
	x = w + 16
	P = O
J:
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if aH == f {
		i = l
		goto d
	}
	Q = P + -1
	if Q == 0 {
		goto c
	}
	x = x + 4
	P = Q
	goto J
G:
	z = 1
	goto m
d:
	z = i
	goto m
K:
	i = 0
	goto d
c:
	S = v + 1
	if S != t {
		v = S
		goto H
	}
	goto K
I:
	y = l1
L:
	if y == 0 {
		goto M
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != f {
		y = R
		goto L
	}
	i = l
	goto d
M:
	aI = m.G14
	if f == aI {
		i = l
		goto d
	}
	goto c
N:
	Fn6329(m, l0)
	a = m.M
	goto f
z:
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[95])))
	if Y == aO {
		aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
		aa = Fn6333(m, aP, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
		g = aa
		goto e
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[96])))
	aS = m.Env.PyObject_GetOptionalAttr(m, c, aR, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto O
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto N
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ad)
	e = ad
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto P
	}
	ae = 1
Q:
	af = 0
	o = Fn6300(m, j, b|4, ae+base.B2i32(l3 != af)|-2147483648, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		g = o
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		g = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = o
	goto e
P:
	ae = 2
	goto Q
A:
	ak = 0
	al = Fn6327(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ak)
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if al == 1 {
		e = am
		goto a
	}
	Fn6331(m, al, am, 0)
	a = m.M
	e = ak
	goto a
y:
	Fn6331(m, an, ao, 0)
	a = m.M
	e = k
	goto a
}
func Fn6526(m *base.Module) int32 {
	a := m.M
	var K, b, i, L, j, k, N, l, d, O, n, o, P, p, q, Q int32
	var r, s, R, t, e, S, T, u, f, U, V, v, c, W, X, Y int32
	var Z, aa, ab, w, x, y, z, ac, A, ad, ae, B, af, ag, C, g int32
	var ah, ai, D, h, aj, ak, E, F, al, G, am, H, an, I, J int32
	var ao, ap int64
	K = m.G0
	b = K - 32
	m.G0 = b
	i = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	j = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100]))) = l
	if l == 0 {
		goto a
	}
	d = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	ao = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	n = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	r = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[107]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[109]))) = t
	if t == 0 {
		goto a
	}
	e = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	u = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	v = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115]))) = v
	if v == 0 {
		goto a
	}
	c = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	w = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[123]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[125]))) = A
	if A == 0 {
		goto a
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = m.G1
	B = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[126]))) = B
	if B == 0 {
		goto a
	}
	af = m.G30
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = m.G1
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[127]))) = C
	if C == 0 {
		goto a
	}
	g = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130]))) = D
	if D == 0 {
		goto a
	}
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[133]))) = G
	if G == 0 {
		goto a
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	H = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[135]))) = I
	if I != 0 {
		J = 0
		goto b
	}
a:
	J = -1
b:
	m.G0 = b + 32
	return J
}
func Fn6546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[136])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[136])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[137])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn6812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[138])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[138])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[139])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn7060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[140])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[140])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[141])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn7186(m *base.Module, l0 int32) {
	a := m.M
	var T, U, V, W, X, Y, Z, b, q, r, c, s, t, d, u, v int32
	var e, w, x, f, y, z, g, A, B, h, C, D, i, E, F, j int32
	var G, H, k, I, J, l, K, L, n, N, O, o, P, Q, aa, R int32
	var p, ab, S, ac int32
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+196))
	if U == 0 {
		goto a
	}
	V = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if V != 0 {
		goto a
	}
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if Y != W+4433 {
		goto a
	}
	Z = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if Z != 0 {
		goto o
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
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
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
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
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto f
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	aa = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[142])))
	if 7 < p {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if ab != 64 {
		goto p
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[142]))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(S+966500+p<<2+1740))) = l0
	return
o:
	return
p:
	ac = *(*int32)(unsafe.Add(a, uint32(R)+160))
	m.T0[ac].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto o
}
func Fn7436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[143])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[143])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[144])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn7610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[145])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[145])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[146])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn7787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[147])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[147])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[148])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn7972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[149])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[149])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[150])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn8190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[151])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[151])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[152])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn8255(m *base.Module, l0 int32) {
	a := m.M
	var T, U, V, W, X, Y, Z, b, q, r, c, s, t, d, u, v int32
	var e, w, x, f, y, z, g, A, B, h, C, D, i, E, F, j int32
	var G, H, k, I, J, l, K, L, n, N, O, o, P, Q, aa, R int32
	var p, ab, S, ac int32
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+196))
	if U == 0 {
		goto a
	}
	V = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if V != 0 {
		goto a
	}
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if Y != W+5136 {
		goto a
	}
	Z = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if Z != 0 {
		goto o
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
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
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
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
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto f
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	aa = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[153])))
	if 7 < p {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if ab != 60 {
		goto p
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[153]))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(S+974228+p<<2+1412))) = l0
	return
o:
	return
p:
	ac = *(*int32)(unsafe.Add(a, uint32(R)+160))
	m.T0[ac].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto o
}
func Fn8437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[154])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[154])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[155])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn8592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[156])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[156])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[157])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn8749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[158])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[158])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[159])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn9636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, R, b, l, S, T, p, U, V, W, c, q, r, X, n, Y int32
	var g, s, t, Z, aa, ab, u, d, ac, v, ad, w, ae, af, f, x int32
	var y, ag, ah, ai, aj, ak, h, z, A, B, C, D, E, F, G, j int32
	var H, I, J, i, K, L, k, N, O, e, al, P, am, Q int32
	o = 0
	R = m.G0
	b = R - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch S {
	case 0:
		goto m
	case 1:
		goto n
	default:
		Q = o
	}
o:
	m.G0 = b + 32
	return Q
d:
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Q = am
	goto o
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9221(m, l0)
	a = m.M
	goto d
a:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if al == 0 {
		goto b
	}
	P = m.G1
	Fn9526(m)
	a = m.M
	Fn9193(m, P+48588, e, P+967)
	a = m.M
	goto b
e:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	k = 946
	if i == 0 {
		e = k
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		e = k
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		e = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = k
	goto a
g:
	i = 0
	goto e
n:
	if l2 != 0 {
		goto p
	}
	e = 945
	goto a
m:
	T = m.G5
	if l2 == T {
		goto q
	}
	p = 944
	if l2 == 0 {
		e = p
		goto a
	}
	U = m.G1
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.Env.PyErr_SetString(m, W, U+79133)
	a = m.M
	e = p
	goto a
q:
	c = *(*int32)(unsafe.Add(a, uint32(l)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
r:
	r = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[160])))
	n = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[161])))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, X, n, Y)
	a = m.M
	if g == 0 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		d = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	d = g
h:
	ac = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[162])))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if w == 0 {
		goto t
	}
	ae = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	f = ae
u:
	if f == 0 {
		i = d
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto i
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	ag = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	h = m.Env.PyObject_VectorcallMethod(m, ak, b, int32(-2147483643), int32(0))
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
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto k
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	D = 945
	if h == 0 {
		e = D
		goto a
	}
	E = Fn9534(m, l0, h, b+28)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto l
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if E == 1 {
		goto v
	}
	if E != 0 {
		e = D
		goto a
	}
	goto b
s:
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t == 0 {
		goto w
	}
	Z = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_GivenExceptionMatches(m, t, aa)
	a = m.M
	if ab == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	u = Fn9213(m, n)
	a = m.M
	if u == 0 {
		goto g
	}
	d = u
	goto h
t:
	af = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	f = af
	goto u
v:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto d
p:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < J {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = J + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto b
}
func Fn9735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[164])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[164])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[165])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn9826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[166])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[166])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[167])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn10022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[168])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[168])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[169])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn10102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[170])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[170])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[171])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn10185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 3
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[172])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[172])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[173])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn10229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, P, b, Q, q, r, x, R, S, d, h, T, U, V, i, y int32
	var c, W, z, X, A, Y, j, Z, aa, ab, B, C, ac, k, e, ad int32
	var D, ae, E, af, ag, l, f, F, n, G, s, H, ah, I, t, u int32
	var v, J, K, o, p, L, N, O, g int32
	var ai int64
	_, _ = V, ab
	w = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	Q = m.G1
	ai = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	if l3 == w {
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
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 115055
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 125401
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, j+124823, b)
	a = m.M
a:
	O = m.G1
	Fn10183(m, O+114890, 43, O+1325)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
f:
	e = 0
	if k == e {
		t = e
		u = e
		v = e
		goto g
	}
	ad = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[176])))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if E == 0 {
		goto j
	}
	af = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	l = af
k:
	if l != 0 {
		goto l
	}
	F = 0
m:
	t = F
	u = 0
	v = k
g:
	Fn10169(m, v)
	a = m.M
	Fn10169(m, t)
	a = m.M
	Fn10169(m, u)
	a = m.M
	J = m.G1
	Fn10183(m, J+114890, 44, J+1325)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		g = e
		goto b
	}
	o = K
	p = e
n:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		g = p
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		g = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = p
	goto b
o:
	ac = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	k = ac
	goto f
p:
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
c:
	W = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[175])))
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if A == 0 {
		goto o
	}
	Y = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	k = Y
	goto f
d:
	if l2 != 1 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	c = i
	goto c
e:
	R = m.G1
	S = Fn10224(m, l3, l1+l2<<2, b+64, b+76, l2, q, R+115055)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S < 0 {
		goto p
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 115055
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 125401
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, h+124823, b+32)
	a = m.M
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = x + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto e
j:
	ag = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	l = ag
	goto k
s:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n != 0 {
		goto t
	}
	G = 0
	t = G
	u = f
	v = G
	goto g
l:
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f != 0 {
		goto s
	}
	F = l
	goto m
t:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		I = s
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = ah
u:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = I
	o = c
	p = n
	goto n
}
func Fn10269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[177])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[177])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[178])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn10555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[179])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[179])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[180])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn10629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 3
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[181])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[181])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[182])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn10705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[183])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[183])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[184])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn10891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[185])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[185])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[186])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn11037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[187])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[187])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[188])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn11369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[189])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[189])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[190])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn12264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[191])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[191])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[192])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn12350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[193])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[193])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[194])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn12369(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, aq, b, o, C, D, p, c, E, d, F, e, G, ar, g, i int32
	var j, H, I, J, K, L, N, as, at, u, O, v, P, w, Q, k int32
	var R, S, T, au, U, x, V, W, y, X, av, Y, z, Z, aw, l int32
	var aa, ax, ay, ab, ac, az, aA, aB, aC, aD, A, ad, ae, af, n, ag int32
	var aE, q, ah, ai, h, aF, aj, aG, f, ak, al, am, an, aH, r, s int32
	var ao, ap, t int32
	B = 0
	aq = m.G0
	b = aq - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == B {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	if D != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == E {
		goto q
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
r:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
g:
	ar = m.G22
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	if d != g {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != d {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
u:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		f = j
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J == 0 {
		T = j
		goto h
	}
	f = j
a:
	if e == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aH = Fn12370(m, l0, f, l1, 0)
	a = m.M
	r = aH
	s = f
v:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		t = r
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		t = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	t = r
f:
	m.G0 = b + 16
	return t
j:
	aj = 0
	aG = Fn12370(m, l0, aj, l1, aj)
	a = m.M
	t = aG
	goto f
b:
	aF = Fn12370(m, l0, h, l1, 0)
	a = m.M
	r = aF
	s = h
	goto v
k:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ab == ac {
		goto l
	}
	az = m.Env.PyType_IsSubtype(m, ab, ac)
	a = m.M
	if az != 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12378(m, p, aA, aB, aC)
	a = m.M
	goto j
w:
	U = 1
	if i == g {
		l = U
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if x == 0 {
		goto x
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if W < 1 {
		l = V
		goto c
	}
	y = x + 16
	X = W
y:
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if av == g {
		goto z
	}
	Y = X + -1
	if Y == 0 {
		l = V
		goto c
	}
	y = y + 4
	X = Y
	goto y
s:
	au = Fn12383(m, d, g)
	a = m.M
	if au != 0 {
		goto k
	}
	Fn12378(m, p, d, c, e)
	a = m.M
	goto j
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = T
	goto a
t:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if as&4 == 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at < 1 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if O < 1073741824 {
		w = u
		Q = O
		goto m
	}
	k = u
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = k
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = k
		goto a
	}
	T = k
	goto h
q:
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		h = K
		goto b
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	h = N
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
	k = w
	goto n
A:
	v = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		k = v
		goto n
	}
	w = v
	Q = P
	goto m
o:
	if aa == 0 {
		f = c
		goto a
	}
	goto k
c:
	aa = l
	goto o
x:
	z = i
B:
	if z == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z)+128))
	if Z != g {
		z = Z
		goto B
	}
	l = U
	goto c
z:
	aa = 1
	goto o
C:
	aw = m.G14
	l = base.B2i32(g == aw)
	goto c
l:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12333(m, aD)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		q = af
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aE
D:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		h = n
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = n
	goto b
}
func Fn12375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, ap, aq, B, ar, as, at, au, C, c, D, av, d, aw, ax int32
	var ay, az, E, aA, F, p, G, q, r, H, I, s, J, aB, h, K int32
	var t, u, L, aC, N, v, f, aD, aE, aF, l, w, O, x, P, aG int32
	var Q, y, R, aH, S, i, z, aI, A, aJ, T, U, V, n, W, X int32
	var aK, Y, aL, Z, aM, aN, aO, aa, aP, aQ, aR, j, ab, ac, aS, ad int32
	var ae, o, af, ag, g, ah, ai, aT, aj, ak, al, k, am, an, e int32
	_ = aR
	ao = m.G0
	b = ao - 32
	m.G0 = b
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	if ap == 0 {
		goto o
	}
	B = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[195])))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = m.G25
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if as == ar {
		goto p
	}
	C = 62585
q:
	m.Env.PyErr_SetString(m, au, B+C)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
r:
	av = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(av)))
	if l1 == d {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	if -1 < ax {
		goto g
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if ay&64 == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < E {
		goto i
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aA&64 == 0 {
		goto i
	}
	F = 1
	if l1 == d {
		h = F
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= G {
		goto u
	}
	K = 0
v:
	A = K
j:
	if A == 0 {
		goto w
	}
s:
	aJ = Fn12381(m, c)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == V {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if 0 <= aJ {
		goto f
	}
x:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	am = Fn12370(m, l0, k, b, k)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(k)
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if am != 1 {
		goto y
	}
	e = an
	goto a
p:
	C = 62613
	goto q
f:
	Fn12382(m, l1, l2, l3, 0)
	a = m.M
	goto x
w:
	aK = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[195])))
	if Y != aL {
		goto z
	}
	Z = Fn12375(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	g = Z
e:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if g == 0 {
		goto A
	}
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aT)
	e = g
	goto a
g:
	aI = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aI
	goto j
i:
	if E&67108864 == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto B
	}
	z = 0
m:
	A = z
	goto j
b:
	K = h
	goto v
t:
	s = l1
C:
	if s == 0 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if J != d {
		s = J
		goto C
	}
	h = F
	goto b
u:
	q = p + 16
	r = G + -1
E:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = base.B2i32(H == d)
	if H == d {
		h = I
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto E
	}
	h = I
	goto b
D:
	aB = m.G14
	h = base.B2i32(d == aB)
	goto b
B:
	u = d + 16
	L = t
F:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == aC {
		goto G
	}
	N = L + -1
	if N != 0 {
		u = u + 4
		L = N
		goto F
	}
	v = 0
H:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if -1 < aE {
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aF&64 == 0 {
		goto c
	}
	l = 1
	if l1 == f {
		i = l
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto I
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if O < 1 {
		goto c
	}
	x = w + 16
	P = O
J:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if aG == f {
		i = l
		goto d
	}
	Q = P + -1
	if Q == 0 {
		goto c
	}
	x = x + 4
	P = Q
	goto J
G:
	z = 1
	goto m
d:
	z = i
	goto m
K:
	i = 0
	goto d
c:
	S = v + 1
	if S != t {
		v = S
		goto H
	}
	goto K
I:
	y = l1
L:
	if y == 0 {
		goto M
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != f {
		y = R
		goto L
	}
	i = l
	goto d
M:
	aH = m.G14
	if f == aH {
		i = l
		goto d
	}
	goto c
N:
	Fn12371(m, l0)
	a = m.M
	goto f
z:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[196])))
	if Y == aN {
		aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
		aa = Fn12375(m, aO, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
		g = aa
		goto e
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[197])))
	aR = m.Env.PyObject_GetOptionalAttr(m, c, aQ, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto O
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto N
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ad)
	e = ad
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto P
	}
	ae = 1
Q:
	o = Fn12350(m, j, b|4, ae+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		g = o
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		g = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = o
	goto e
P:
	ae = 2
	goto Q
A:
	aj = 0
	ak = Fn12369(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ak == 1 {
		e = al
		goto a
	}
	Fn12373(m, ak, al, 0)
	a = m.M
	e = aj
	goto a
y:
	Fn12373(m, am, an, 0)
	a = m.M
	e = k
	goto a
}
func Fn12500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 3
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[198])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[198])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[199])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn12601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 3
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[200])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[200])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[201])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn12769(m *base.Module, l0 int32) {
	a := m.M
	var T, U, V, W, X, Y, Z, b, q, r, c, s, t, d, u, v int32
	var e, w, x, f, y, z, g, A, B, h, C, D, i, E, F, j int32
	var G, H, k, I, J, l, K, L, n, N, O, o, P, Q, aa, R int32
	var p, ab, S, ac int32
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+196))
	if U == 0 {
		goto a
	}
	V = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if V != 0 {
		goto a
	}
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if Y != W+7855 {
		goto a
	}
	Z = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if Z != 0 {
		goto o
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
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
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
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
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto f
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	aa = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[202])))
	if 7 < p {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if ab != 60 {
		goto p
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[202]))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(S+1008980+p<<2+2560))) = l0
	return
o:
	return
p:
	ac = *(*int32)(unsafe.Add(a, uint32(R)+160))
	m.T0[ac].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto o
}
func Fn12971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[203])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[203])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[204])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn13079(m *base.Module) int32 {
	a := m.M
	var v, b, k, e, f, w, x, y, z, A, B, C, D, E, l, c int32
	var F, G, H, I, J, K, L, N, O, P, n, g, Q, R, S, T int32
	var U, V, W, X, Y, o, d, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, p, q, r, i, s, j, t, u, h int32
	v = m.G0
	b = v - 48
	m.G0 = b
	k = -1
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		h = k
		goto a
	}
	f = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213])))
	l = Fn13089(m, b+12, b+16, C, D, E, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214]))) = l
	if l == 0 {
		goto b
	}
	c = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[211])))
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217])))
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218])))
	n = Fn13089(m, b+8, b+16, N, O, P, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219]))) = n
	if n == 0 {
		goto b
	}
	g = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[211])))
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221])))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[222])))
	o = Fn13089(m, b+4, b+16, W, X, Y, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[223]))) = o
	if o == 0 {
		goto b
	}
	d = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[225])))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	p = Fn13089(m, b, b+16, ag, ah, ai, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227]))) = p
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		h = 0
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	i = 0
	if r == i {
		u = i
		goto c
	}
	h = i
a:
	m.G0 = b + 48
	return h
c:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = u
	goto a
b:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		h = k
		goto a
	}
	j = -1
	t = s + j
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		h = j
		goto a
	}
	u = j
	goto c
}
func Fn13111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[228])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[228])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[229])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn13194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[230])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[230])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[231])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn13266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[232])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[232])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[233])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn13347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[234])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[234])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[235])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn13451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[236])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[236])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[237])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn13817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[238])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[238])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[239])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn13911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[240])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[240])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[241])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn14063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[242])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[242])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[243])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn14568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G13
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[244])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+19531)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[244])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G13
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+19531)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G14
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
	X = m.G13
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
	V = m.G13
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
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+56327)
	a = m.M
	return 0
p:
	aj = m.G14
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
	ak = m.G13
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
	ai = m.G13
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
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+56327)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[245])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+19531)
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
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56327)
	a = m.M
	return 0
}
func Fn14616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, N, b, O, q, r, w, P, Q, d, h, R, S, T, i, x int32
	var c, U, y, V, z, W, j, X, Y, Z, A, B, aa, k, e, ab int32
	var C, ac, D, ad, ae, l, f, E, n, F, af, G, ag, ah, s, t int32
	var u, H, I, o, p, J, K, L, g int32
	var ai int64
	_, _ = T, Z
	v = 0
	N = m.G0
	b = N - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	O = m.G1
	ai = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	if l3 == v {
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
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 4614
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 125401
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+124823, b)
	a = m.M
a:
	L = m.G1
	Fn14569(m, L+4606, 28, L+2579)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
f:
	e = 0
	if k == e {
		s = e
		t = e
		u = e
		goto g
	}
	ab = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[248])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if D == 0 {
		goto j
	}
	ad = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	l = ad
k:
	if l != 0 {
		goto l
	}
	E = 0
m:
	s = E
	t = 0
	u = k
g:
	Fn14559(m, u)
	a = m.M
	Fn14559(m, s)
	a = m.M
	Fn14559(m, t)
	a = m.M
	H = m.G1
	Fn14569(m, H+4606, 29, H+2579)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		g = e
		goto b
	}
	o = I
	p = e
n:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		g = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	if K != 0 {
		g = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = p
	goto b
o:
	aa = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	k = aa
	goto f
p:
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
c:
	U = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[247])))
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+72))
	if z == 0 {
		goto o
	}
	W = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	k = W
	goto f
d:
	if l2 != 1 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = x + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	c = i
	goto c
e:
	P = m.G1
	Q = Fn14609(m, l3, l1+l2<<2, b+64, b+76, l2, q, P+4614)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q < 0 {
		goto p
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 4614
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 125401
	R = m.G10
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+124823, b+32)
	a = m.M
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto e
j:
	ae = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	l = ae
	goto k
s:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n != 0 {
		goto t
	}
	F = 0
	s = F
	t = f
	u = F
	goto g
l:
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f != 0 {
		goto s
	}
	E = l
	goto m
t:
	af = m.G52
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto u
	}
	ag = m.G52
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
u:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = f
	ah = m.G52
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ah
	o = c
	p = n
	goto n
}
func Fn14619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, O, b, P, q, r, x, Q, R, d, h, S, T, U, i, y int32
	var c, V, z, W, A, X, j, Y, Z, aa, B, C, ab, k, e, ac int32
	var D, ad, E, ae, af, l, f, F, n, G, ag, s, H, t, u, v int32
	var I, J, o, p, K, L, N, g int32
	var ah int64
	_, _ = U, aa
	w = 0
	O = m.G0
	b = O - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	P = m.G1
	ah = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	if l3 == w {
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
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 38184
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+124823, b)
	a = m.M
a:
	N = m.G1
	Fn14569(m, N+38176, 39, N+2579)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
f:
	e = 0
	if k == e {
		t = e
		u = e
		v = e
		goto g
	}
	ac = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[251])))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if E == 0 {
		goto j
	}
	ae = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	l = ae
k:
	if l != 0 {
		goto l
	}
	F = 0
m:
	t = F
	u = 0
	v = k
g:
	Fn14559(m, v)
	a = m.M
	Fn14559(m, t)
	a = m.M
	Fn14559(m, u)
	a = m.M
	I = m.G1
	Fn14569(m, I+38176, 40, I+2579)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		g = e
		goto b
	}
	o = J
	p = e
n:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		g = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	if L != 0 {
		g = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = p
	goto b
o:
	ab = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	k = ab
	goto f
p:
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
c:
	V = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[250])))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(W)+72))
	if A == 0 {
		goto o
	}
	X = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	k = X
	goto f
d:
	if l2 != 1 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	c = i
	goto c
e:
	Q = m.G1
	R = Fn14609(m, l3, l1+l2<<2, b+64, b+76, l2, q, Q+38184)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R < 0 {
		goto p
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 38184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 125401
	S = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+124823, b+32)
	a = m.M
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = x + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto e
j:
	af = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	l = af
	goto k
s:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n != 0 {
		goto t
	}
	G = 0
	t = G
	u = f
	v = G
	goto g
l:
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f != 0 {
		goto s
	}
	F = l
	goto m
t:
	ag = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[252])))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
u:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
	o = c
	p = n
	goto n
}
