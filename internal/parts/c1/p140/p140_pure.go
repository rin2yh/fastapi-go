//go:build !arm64 && !amd64

package p140

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p139"
	"math"
	"unsafe"
)

func Fn506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, n, b, as, at, w, au, av, aw, h, K, ax, ay, az, L, o int32
	var aA, aB, N, O, x, p, aC, P, q, y, Q, R, aD, i, z, d int32
	var aE, S, aF, A, T, B, U, C, V, D, W, j, E, X, Y, aG int32
	var aH, aI, Z, r, l, aa, s, ab, ac, aJ, c, aK, aL, F, ad, aM int32
	var aN, aO, aP, ae, aQ, e, G, af, ag, ah, ai, H, t, aj, ak, k int32
	var al, am, an, ao, ap, I, f, g, u, aR, aq, v, J int32
	_ = az
	ar = m.G0
	n = ar - 16
	m.G0 = n
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch as {
	case 0:
		goto q
	case 1:
		goto r
	default:
		J = 0
	}
g:
	m.G0 = n + 16
	return J
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn294(m, l0)
	a = m.M
	J = v
	goto g
a:
	Fn236(m, g)
	a = m.M
	u = 0
	Fn236(m, u)
	a = m.M
	Fn236(m, f)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aR == u {
		v = u
		goto b
	}
	aq = m.G1
	Fn475(m)
	a = m.M
	Fn277(m, aq+37302, 901, aq+2009)
	a = m.M
	v = u
	goto b
d:
	f = I
	g = 0
	goto a
c:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		v = an
		goto b
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	v = ap
	goto b
s:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = j
	goto c
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if s == 0 {
		c = r
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		c = r
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = aJ
j:
	aK = m.G5
	if c != aK {
		goto u
	}
	aL = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[0])))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		H = F
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[0])))
	H = aN
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	J = H
	goto g
l:
	X = m.T0[E].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if X != 0 {
		Z = W
		r = X
		l = j
		aa = E
		goto i
	}
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		k = j
		goto c
	}
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = Fn276(m, Y, aH)
	a = m.M
	if aI != 0 {
		goto s
	}
	f = 0
	g = j
	goto a
f:
	aE = m.G11
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z != aE {
		goto v
	}
	if S <= i {
		k = d
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aF+i<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if T < 1073741824 {
		C = A
		V = T
		goto m
	}
	D = A
n:
	Z = i + 1
	r = D
	l = d
	aa = 0
	goto i
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	if l2 == y {
		f = y
		g = q
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R != 0 {
		W = Q
		j = q
		E = R
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = Q
	z = aD
	d = q
	goto f
q:
	at = m.G5
	if l2 == at {
		goto w
	}
	w = 0
	if l2 == w {
		I = w
		goto d
	}
	au = m.G1
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+38944)
	a = m.M
	I = w
	goto d
w:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == 0 {
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(n))) = K + 99089
		ax = m.G43
		ay = *(*int32)(unsafe.Add(a, uint32(ax)))
		az = m.Env.PyErr_Format(m, ay, K+10711, n)
		a = m.M
		L = 0
		f = L
		g = L
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = m.G11
	if o == aA {
		goto x
	}
	aB = m.G13
	if o != aB {
		goto y
	}
x:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		i = N
		z = o
		d = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
	i = N
	z = o
	d = h
	goto f
y:
	x = 0
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if p == x {
		I = x
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	if P == 0 {
		f = x
		g = p
		goto a
	}
	W = -1
	j = p
	E = P
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
	D = C
	goto n
v:
	if S <= i {
		k = d
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+i<<2+16)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		D = B
		goto n
	}
	C = B
	V = U
	goto m
u:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = m.G33
	if aO != aP {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		e = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
	e = c
o:
	G = 0
	if e == G {
		f = G
		g = l
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if af != -1 {
		goto A
	}
	f = e
	g = l
	goto a
z:
	aQ = m.Env.PyObject_Str(m, c)
	a = m.M
	e = aQ
	goto o
A:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ai = m.Env.PyLong_FromSsize_t(m, af)
	a = m.M
	if ai == 0 {
		f = G
		g = l
		goto a
	}
	H = ai
	goto k
}
func Fn509(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, K, s, L, N, O, j, P, Q, R, t, S, T, U, V, W int32
	var u, X, g, k, Y, v, l, w, x, y, z, h, Z, A, n, o int32
	var p, aa, ab, q, B, ac, r, ad, ae, af, C, ag, ah, ai, aj, ak int32
	var al, am, D, an, ao, ap, E, aq, ar, F, as, at, au, av, aw, ax int32
	var G, ay, az, aA, aB, aC, aD, aE, aF, i, aG, H, I, aH, aI, c int32
	var J, b int32
	var aJ, aK, d, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = m.G25
	if f != K {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = m.G25
	if s != L {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	N = m.G26
	if base.F64_le(aK, aJ) == 0 {
		goto b
	}
	b = N
a:
	return b
d:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	return c
f:
	aI = m.G14
	c = aI
	goto d
g:
	aH = m.G26
	if I < 1 {
		c = aH
		goto d
	}
	goto f
e:
	aG = m.G26
	if i == 0 {
		c = aG
		goto d
	}
	if g&2 != 0 {
		goto k
	}
	H = i
l:
	I = H
	goto g
b:
	aF = m.G14
	return aF
m:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = aD - aE
	goto e
c:
	aC = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	b = aC
	goto a
i:
	V = m.G27
	if f != V {
		goto n
	}
	W = m.G26
	if l0 == l1 {
		b = W
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G27
	if u != X {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != k {
		goto p
	}
	h = int32(uint32(g) >> 3)
q:
	Z = m.G26
	if h == 0 {
		c = Z
		goto d
	}
	if h == 1 {
		goto m
	}
	A = h<<2 + 8
	n = l0 + A
	o = l1 + A
	p = h
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	q = aa - ab
	if uint32(p) < 2 {
		i = q
		goto e
	}
	B = -4
	if q == 0 {
		n = n + B
		o = o + B
		p = p + -1
		goto r
	}
	i = q
	goto e
j:
	O = m.G27
	if s != O {
		goto c
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(j) {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = m.G26
	if base.F64_le(d, base.F64_convert_i32_s(P*(1-j&3))) == 0 {
		goto b
	}
	b = Q
	goto a
s:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto t
	}
	R = m.G26
	if base.F64_le(d, float64(0)) == 0 {
		goto b
	}
	b = R
	goto a
t:
	t = j & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto u
	}
	if 1 < uint32(t) {
		goto b
	}
	S = m.G26
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		b = S
		goto a
	}
v:
	U = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	return U
u:
	T = m.G26
	if t == 0 {
		b = T
		goto a
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto v
n:
	aj = m.G33
	if f != aj {
		goto w
	}
	ak = m.G26
	if l0 == l1 {
		b = ak
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G33
	if al != am {
		goto c
	}
	D = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if D != -1 {
		goto h
	}
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto h
	}
	return 0
o:
	ac = m.G25
	if u != ac {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = m.G26
	if base.F64_ge(e, base.F64_convert_i32_s(ad*(1-r&3))) != 0 {
		b = ae
		goto a
	}
	goto b
p:
	Y = m.G26
	v = 3
	l = g & v
	w = k & v
	if uint32(w) < uint32(l) {
		c = Y
		goto d
	}
	if uint32(l) < uint32(w) {
		goto f
	}
	x = 3
	y = int32(uint32(g) >> (uint(x) % 32))
	z = (y - int32(uint32(k)>>(uint(x)%32))) * (1 - l)
	if z != 0 {
		I = z
		goto g
	}
	h = y
	goto q
x:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto y
	}
	af = m.G26
	if base.F64_ge(e, float64(0)) == 0 {
		goto b
	}
	b = af
	goto a
y:
	C = r & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto z
	}
	ag = m.G26
	if 1 < uint32(C) {
		b = ag
		goto a
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		goto b
	}
A:
	ai = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	return ai
z:
	if C == 0 {
		goto b
	}
	ah = m.G26
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		b = ah
		goto a
	}
	goto A
w:
	aq = m.G42
	if f != aq {
		goto B
	}
	ar = m.G26
	if l0 == l1 {
		b = ar
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G42
	if F != as {
		goto C
	}
	at = Fn510(m, l0, l1)
	a = m.M
	return at
h:
	ao = m.G14
	ap = m.G26
	if D < 1 {
		goto D
	}
	E = ao
E:
	return E
D:
	E = ap
	goto E
B:
	aw = m.G38
	if f != aw {
		goto c
	}
	ax = m.G26
	if l0 == l1 {
		b = ax
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = m.G38
	if G != ay {
		goto F
	}
	az = Fn512(m, l0, l1)
	a = m.M
	return az
C:
	au = m.G38
	if F != au {
		goto c
	}
	av = Fn511(m, l0, l1)
	a = m.M
	return av
F:
	aA = m.G42
	if G != aA {
		goto c
	}
	aB = Fn513(m, l0, l1)
	a = m.M
	return aB
k:
	H = 0 - i
	goto l
}
func Fn566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, d, j, w, x, y, z, A, ad, ae, af, g, ag, B, C, D int32
	var p, k, E, q, h, ah, ai, i, e, aj, ak, l, r, s, F, G int32
	var t, H, I, al, J, am, u, K, an, L, N, ao, O, ap, aq, ar int32
	var P, as, at, au, av, Q, aw, ax, R, S, ay, az, f, T, U, b int32
	var v, V, W, n, aA, aB, aC, aD, aE, X, Y, o, Z, aa, ab, c int32
	ac = m.G0
	d = ac - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if j == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
	c = j
a:
	m.G0 = d + 16
	return c
k:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	y = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if y == x {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto c
	}
	A = 0
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[1])))
	af = m.Env.PyDict_GetItemRef(m, z, ae, d+4)
	a = m.M
	if af < A {
		c = A
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g == 0 {
		goto l
	}
	ag = m.G5
	if g != ag {
		goto m
	}
l:
	if g == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if D != 0 {
		k = D
		goto h
	}
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto n
	}
	c = 0
	goto a
m:
	q = 0
	h = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if h == q {
		b = q
		goto e
	}
	ah = m.G1
	ai = m.Env.Py_EnterRecursiveCall(m, ah+88045)
	a = m.M
	if ai != 0 {
		b = q
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = m.G22
	ak = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	if e == aj {
		goto b
	}
	if e == l {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if r != 0 {
		goto o
	}
	s = e
p:
	if s == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if F != l {
		s = F
		goto p
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if N&8 == 0 {
		goto f
	}
	if N&32 != 0 {
		O = 0
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	O = ao
r:
	ap = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aq = m.G1
	ar = m.Env.Py_EnterRecursiveCall(m, aq+14230)
	a = m.M
	if ar == 0 {
		goto s
	}
	f = 0
d:
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		b = f
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		b = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = f
e:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	n = 0
	if b == n {
		c = n
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+87)))
	if aB&32 != 0 {
		goto t
	}
	aC = m.G1
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+13675)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		c = n
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = n
	goto a
h:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	c = k
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = p
	k = p
	goto h
f:
	Q = d + 12
	if e != l {
		goto u
	}
	R = 24
v:
	S = *(*int32)(unsafe.Add(a, uint32(i+R)))
	if S == 0 {
		goto j
	}
	ay = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, Q, -2147483647, 0)
	a = m.M
	f = ay
	goto d
q:
	am = m.G23
	if l == am {
		goto b
	}
	u = e
w:
	if u == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+128))
	an = m.G22
	if K != an {
		u = K
		goto w
	}
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if G < 1 {
		goto f
	}
	t = r + 16
	H = G
x:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if I == l {
		goto b
	}
	al = m.G22
	if I == al {
		goto b
	}
	J = H + -1
	if J == 0 {
		goto f
	}
	t = t + 4
	H = J
	goto x
s:
	P = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, O, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if P != 0 {
		f = P
		goto d
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		f = 0
		goto d
	}
	at = m.G1
	au = m.G24
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	m.Env.PyErr_SetString(m, av, at+53532)
	a = m.M
	f = 0
	goto d
j:
	az = m.Env.PyObject_VectorcallDict(m, i, Q, int32(-2147483647), int32(0))
	a = m.M
	f = az
	goto d
u:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if aw&8 == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+28))
	R = ax
	goto v
t:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	if o == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	c = b
	goto a
}
func Fn1029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, R, b, S, q, r, w, s, T, U, h, k, V, W, X, l int32
	var x, c, Y, y, Z, z, aa, n, ab, ac, ad, A, B, ae, d, o int32
	var af, ag, ah, ai, C, D, E, F, t, e, aj, G, ak, H, al, am int32
	var i, I, J, an, u, K, ao, ap, p, L, N, f, g, O, P, Q int32
	var j int32
	var aq int64
	_, _ = X, ad
	v = 0
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	S = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	if l3 == v {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 44734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107899
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, n+107279, b)
	a = m.M
a:
	Q = m.G1
	Fn780(m, Q+44697, 693, Q+2244)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
h:
	o = 0
	if d == o {
		p = o
		goto d
	}
	af = m.G26
	if d == af {
		goto i
	}
	ag = m.G14
	if d == ag {
		goto i
	}
	ah = m.G5
	if d != ah {
		goto m
	}
i:
	ai = m.G26
	D = base.B2i32(d == ai)
n:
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
	if D == 0 {
		goto o
	}
	t = 0
	e = Fn948(m, c, 1, t)
	a = m.M
	if e == t {
		p = t
		goto d
	}
	aj = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[6])))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if H == 0 {
		goto p
	}
	al = m.T0[H].(func(*base.Module, int32, int32) int32)(m, e, G)
	a = m.M
	i = al
q:
	if i != 0 {
		goto r
	}
	p = e
d:
	Fn746(m, p)
	a = m.M
	L = m.G1
	Fn780(m, L+44697, 697, L+2244)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		j = o
		goto c
	}
	f = N
	g = o
b:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		j = g
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = g
	goto c
s:
	ae = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	d = ae
	goto h
t:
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
e:
	Y = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4])))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	if z == 0 {
		goto s
	}
	aa = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	d = aa
	goto h
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	c = l
	goto e
g:
	s = 0
	T = m.G1
	U = Fn927(m, l3, l1+l2<<2, b+64, s, b+76, l2, q, T+44734, s)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U < s {
		goto t
	}
	if l2 != 0 {
		c = h
		goto e
	}
	if h != 0 {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 44734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107899
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, k+107279, b+32)
	a = m.M
	goto a
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto g
m:
	C = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= C {
		D = C
		goto n
	}
	p = d
	goto d
o:
	an = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[5])))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		f = c
		g = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[5])))
	f = c
	g = ap
	goto b
p:
	am = m.Env.PyObject_GetAttr(m, e, G)
	a = m.M
	i = am
	goto q
r:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(I <= 1073741823) {
		f = c
		g = i
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		f = c
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = c
	g = i
	goto b
}
func Fn1059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, X, b, Y, s, t, B, u, Z, aa, e, l, ab, ac, ad, n int32
	var C, c, ae, af, ag, ah, o, ai, aj, ak, D, E, v, F, G, H int32
	var I, h, d, J, al, w, am, i, K, L, an, ao, ap, N, f, O int32
	var P, Q, R, S, aq, ar, p, T, j, k, U, as, x, q, at, y int32
	var r, z, V, W, g int32
	var au int64
	_, _ = ad, ak
	A = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	Y = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == A {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 15166
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107899
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, o+107279, b)
	a = m.M
a:
	W = m.G1
	Fn780(m, W+15120, 957, W+2244)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
g:
	if 1073741823 < z {
		g = r
		goto b
	}
	V = z + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	if V != 0 {
		g = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g = r
	goto b
h:
	if q != 0 {
		goto p
	}
	g = x
	goto b
c:
	Fn746(m, j)
	a = m.M
	Fn746(m, k)
	a = m.M
	U = m.G1
	Fn780(m, U+15120, 958, U+2244)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+76))
	x = 0
	q = as
	goto h
i:
	if G != 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = c
		goto b
	}
	I = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	y = c
	r = c
	z = I
	goto g
r:
	v = 0
	F = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if F < v {
		j = v
		k = v
		goto c
	}
	G = F
	goto i
s:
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
d:
	ae = m.G26
	if c == ae {
		goto j
	}
	af = m.G14
	if c == af {
		goto j
	}
	ag = m.G5
	if c != ag {
		goto r
	}
j:
	ah = m.G26
	G = base.B2i32(c == ah)
	goto i
e:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	c = n
	goto d
f:
	u = 0
	Z = m.G1
	aa = Fn927(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, Z+15166, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa < u {
		goto s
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 15166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107899
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, l+107279, b+32)
	a = m.M
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
q:
	h = 0
	d = Fn948(m, c, h, h)
	a = m.M
	if d == 0 {
		j = 0
		k = h
		goto c
	}
	J = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[7])))
	w = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[8])))
	am = *(*int32)(unsafe.Add(a, uint32(w)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, al, w, am)
	a = m.M
	if i == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		f = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	f = i
k:
	O = m.Env.PySequence_Contains(m, f, d)
	a = m.M
	if 0 <= O {
		goto w
	}
	j = d
	k = f
	goto c
v:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto x
	}
	an = m.G20
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, L, ao)
	a = m.M
	if ap == 0 {
		j = d
		k = h
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	N = Fn783(m, w)
	a = m.M
	if N == 0 {
		j = d
		k = h
		goto c
	}
	f = N
	goto k
w:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aq = m.G14
	ar = m.G26
	if O == 1 {
		goto y
	}
	p = aq
z:
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = T + 1
A:
	x = p
	q = c
	goto h
y:
	p = ar
	goto z
p:
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	y = q
	r = x
	z = at
	goto g
}
func Fn1302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, T, b, U, q, r, y, V, W, e, i, X, Y, Z, j, z int32
	var f, aa, A, ab, B, ac, k, ad, ae, af, C, D, ag, c, g, ah int32
	var E, ai, F, aj, ak, s, G, al, am, an, ao, t, H, d, I, J int32
	var ap, u, aq, K, ar, as, at, au, v, L, N, w, l, n, O, P int32
	var o, p, Q, R, S, h int32
	var av int64
	_, _ = Z, af
	x = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	U = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == x {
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 54128
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 107899
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, k+107279, b)
	a = m.M
a:
	S = m.G1
	Fn1193(m, S+54097, 471, S+2429)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
h:
	g = 0
	if c == g {
		l = g
		n = g
		goto c
	}
	ah = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[11])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ai)+64))
	if F == 0 {
		goto o
	}
	aj = m.G1
	ak = m.Env.Py_EnterRecursiveCall(m, aj+14230)
	a = m.M
	if ak == 0 {
		goto p
	}
	l = c
	n = 0
c:
	Fn1179(m, l)
	a = m.M
	Fn1179(m, n)
	a = m.M
	O = m.G1
	Fn1193(m, O+54097, 473, O+2429)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		h = g
		goto b
	}
	o = P
	p = g
q:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		h = p
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		h = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = p
	goto b
r:
	ag = m.Env.PyObject_GetAttr(m, f, A)
	a = m.M
	c = ag
	goto h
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
d:
	aa = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[10])))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if B == 0 {
		goto r
	}
	ac = m.T0[B].(func(*base.Module, int32, int32) int32)(m, f, A)
	a = m.M
	c = ac
	goto h
f:
	if l2 != 1 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	f = j
	goto d
g:
	V = m.G1
	W = Fn1234(m, l3, l1+l2<<2, b+64, b+76, l2, q, V+54128)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < 0 {
		goto s
	}
	if l2 != 0 {
		f = e
		goto d
	}
	if e != 0 {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 54128
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107899
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, i+107279, b+32)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto g
e:
	l = c
	n = w
	goto c
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto j
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	ap = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[12])))
	aq = m.G5
	if u == aq {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(K)+84))
	as = m.G33
	if K == as {
		goto k
	}
	if ar&268435456 == 0 {
		goto k
	}
v:
	at = m.Env.PyNumber_Remainder(m, u, d)
	a = m.M
	v = at
w:
	if v != 0 {
		goto x
	}
	l = 0
	n = d
	goto c
o:
	t = 0
	H = m.Env.PyObject_Call(m, c, E, t)
	a = m.M
	if H == t {
		w = t
		goto e
	}
	d = H
	goto i
p:
	s = 0
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, c, E, s)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if G != 0 {
		d = G
		goto i
	}
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al != 0 {
		w = s
		goto e
	}
	am = m.G1
	an = m.G24
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	m.Env.PyErr_SetString(m, ao, am+53532)
	a = m.M
	w = s
	goto e
k:
	au = m.Env.PyUnicode_Format(m, u, d)
	a = m.M
	v = au
	goto w
x:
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
	o = f
	p = v
	goto q
}
func Fn1320(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 726216
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[13]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+726216)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[14])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+67744, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17]))) = T | 768
	u = m.Env.PyType_Ready(m, d+726216)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G16
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+67783, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[13])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[13])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G18
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn1436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, x, U, f, y, n, z, o, A, p, V, W, q, B, r int32
	var C, g, X, Y, Z, s, aa, ab, D, t, u, E, ac, F, G, v int32
	var c, d, ad, ae, af, ag, H, ah, ai, w, I, h, J, K, i, L int32
	var N, e, j, aj, ak, al, k, O, P, l, Q, R, S int32
	var am int64
	_, _ = Z, al
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	am = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	if l3 == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto h
	}
	y = l1 + l2<<2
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 64945
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29282
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, g+107279, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	S = m.G1
	Fn1332(m, S+64873, 237, S+2799)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 64945
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 29282
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, j+107279, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G55
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	w = 0
	Fn1364(m, ai, w, w)
	a = m.M
	I = m.G1
	Fn1332(m, I+64873, 245, I+2799)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == w {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	E = D
q:
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if ac == 0 {
		e = t
		goto a
	}
	F = t + 1
	G = E + -1
	if G != 0 {
		t = F
		u = u + 4
		E = G
		goto q
	}
	v = F
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	s = 0
	aa = m.G1
	ab = Fn1408(m, l3, y, b+56, s, b+72, l2, f, aa+64945, s)
	a = m.M
	if ab < s {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	p = 0
	V = m.G1
	W = Fn1408(m, l3, y, b+56, p, b+72, l2, f, V+64945, p)
	a = m.M
	if W < p {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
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
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn2240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, P, b, Q, n, o, s, R, S, e, i, T, U, V, j, t int32
	var d, f, W, X, Y, k, Z, aa, ab, u, v, w, x, y, l, p int32
	var ac, ad, ae, z, A, af, ag, c, B, C, D, E, ah, ai, F, G int32
	var q, H, I, J, K, g, L, N, O, h int32
	var aj int64
	_, _ = V, ab
	r = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	Q = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 9266
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 107899
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+107279, b)
	a = m.M
a:
	O = m.G1
	Fn2071(m, O+9240, 581, O+2406)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
h:
	if d == 0 {
		h = g
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		h = g
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
	goto b
d:
	K = m.G1
	Fn2071(m, K+9240, 582, K+2406)
	a = m.M
	g = 0
	goto h
m:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	x = b + 68
	y = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[21])))
	p = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
	if p != ac {
		goto o
	}
	z = 24
p:
	A = *(*int32)(unsafe.Add(a, uint32(l+z)))
	if A == 0 {
		goto i
	}
	af = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, x, -2147483646, 0)
	a = m.M
	c = af
q:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto j
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if c == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
r:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, ai, b+64, int32(-2147483647), E)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto e
	}
	q = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		I = q
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto e
	}
	I = H
s:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if F != 0 {
		g = F
		goto h
	}
	goto d
t:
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
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto m
	}
	W = m.G1
	X = m.G6
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+53379)
	a = m.M
	goto d
f:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		d = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	d = j
	goto c
g:
	R = m.G1
	S = Fn2161(m, l3, l1+l2<<2, b+64, b+60, l2, n, R+9266)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S < 0 {
		goto t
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 9266
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107899
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, i+107279, b+32)
	a = m.M
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < s {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = s + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	goto g
i:
	ag = m.Env.PyObject_VectorcallDict(m, l, x, int32(-2147483646), int32(0))
	a = m.M
	c = ag
	goto q
o:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p)+85)))
	if ad&8 == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)+28))
	z = ae
	goto p
}
func Fn2775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, R, b, S, p, q, u, r, T, U, e, i, V, W, X, j int32
	var v, c, w, x, Y, Z, d, y, z, A, k, aa, ab, ac, B, C int32
	var D, E, ad, ae, f, F, G, s, l, n, H, I, J, K, g, L int32
	var N, h, O, P, Q, o int32
	var af int64
	_, _ = X, ac
	t = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	S = m.G1
	af = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 66851
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 107899
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+107279, b)
	a = m.M
a:
	Q = m.G1
	Fn2591(m, Q+66829, 632, Q+2886)
	a = m.M
	o = 0
d:
	m.G0 = b + 64
	return o
b:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		o = h
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		o = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = h
	goto d
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
o:
	E = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, ae, b+56, int32(-2147483646), int32(0))
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if f == 0 {
		goto p
	}
	s = 0
	l = Fn2708(m, f, s, s)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == s {
		goto q
	}
	if 1073741823 < n {
		g = l
		goto e
	}
	H = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		g = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = l
e:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		h = g
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
	goto b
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
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
s:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, Z, b+56, int32(-2147483647), x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if d != 0 {
		goto n
	}
	A = m.G1
	Fn2591(m, A+66829, 638, A+2886)
	a = m.M
	h = 0
	goto b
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
	r = 0
	T = m.G1
	U = Fn2694(m, l3, l1+l2<<2, b+56, r, b+52, l2, p, T+66851, r)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U < r {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 66851
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107899
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, i+107279, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto g
j:
	g = 0
	goto e
p:
	K = m.G1
	Fn2591(m, K+66829, 639, K+2886)
	a = m.M
	goto j
q:
	if 1073741823 < n {
		goto k
	}
	I = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	J = m.G1
	Fn2591(m, J+66829, 639, J+2886)
	a = m.M
	goto j
}
func Fn2776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, R, b, S, p, q, t, r, T, U, e, i, V, W, X, j int32
	var u, c, v, w, Y, Z, d, x, y, z, k, aa, ab, ac, A, B int32
	var C, D, ad, ae, f, E, F, G, l, n, H, I, J, K, g, L int32
	var N, h, O, P, Q, o int32
	var af int64
	_, _ = X, ac
	s = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	S = m.G1
	af = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	if l3 == s {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 66942
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 107899
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+107279, b)
	a = m.M
a:
	Q = m.G1
	Fn2591(m, Q+66920, 641, Q+2886)
	a = m.M
	o = 0
d:
	m.G0 = b + 64
	return o
b:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		o = h
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		o = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = h
	goto d
n:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
o:
	D = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, ae, b+56, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if f == 0 {
		goto p
	}
	G = 0
	l = Fn2708(m, f, 1, G)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == G {
		goto q
	}
	if 1073741823 < n {
		g = l
		goto e
	}
	H = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		g = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = l
e:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		h = g
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
	goto b
r:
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
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
s:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, Z, b+56, int32(-2147483647), w)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto i
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if d != 0 {
		goto n
	}
	z = m.G1
	Fn2591(m, z+66920, 647, z+2886)
	a = m.M
	h = 0
	goto b
f:
	if l2 != 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto c
g:
	r = 0
	T = m.G1
	U = Fn2694(m, l3, l1+l2<<2, b+56, r, b+52, l2, p, T+66942, r)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U < r {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 66942
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107899
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, i+107279, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < t {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto g
j:
	g = 0
	goto e
p:
	K = m.G1
	Fn2591(m, K+66920, 648, K+2886)
	a = m.M
	goto j
q:
	if 1073741823 < n {
		goto k
	}
	I = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	J = m.G1
	Fn2591(m, J+66920, 648, J+2886)
	a = m.M
	goto j
}
func Fn3360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, O, j, P, Q, R, S, T, U, o, p, V, q, r, s int32
	var t, W, X, Y, Z, u, aa, ab, h, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, d, ap, k, aq, ar, as, at, au, l, v int32
	var w, av, aw, ax, ay, az, aA, n, x, y, b, aB, z, aC, aD, aE int32
	var aF, aG, aH, A, B, aI, C, D, g, E, F, aJ, G, aK, H, I int32
	var aL, aM, i, J, K, L, f, c int32
	_, _ = ao, au
	N = m.G0
	e = N - 32
	m.G0 = e
	O = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[28])))
	if j != P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = m.G6
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+4460)
	a = m.M
	c = -1
a:
	m.G0 = e + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	c = 1
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto e
	}
	W = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = W
c:
	if d != 0 {
		goto l
	}
	Fn3362(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn3248(m, l1, U, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if q == 0 {
		f = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	f = l1
	goto b
d:
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[28])))
	if z != aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		goto o
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+4460)
	a = m.M
	g = -1
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		L = g
		goto g
	}
	c = g
	goto a
e:
	X = m.G59
	if j != X {
		goto h
	}
	Y = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+25)))
	if Z&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[29])))
	h = m.Env.PyObject_VectorcallMethod(m, ab, e+28, int32(-2147483647), int32(0))
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	ac = m.G4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_ExceptionMatches(m, ad)
	a = m.M
	if ae == 0 {
		d = h
		goto c
	}
	af = m.G1
	ag = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[29])))
	ai = m.Env.PyObject_HasAttr(m, l1, ah)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ag)
	a = m.M
	if ai != 0 {
		d = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = m.G1
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+49952, e+16)
	a = m.M
	c = -1
	goto a
l:
	ap = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+107628, e)
	a = m.M
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = l
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
p:
	av = m.G60
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[28])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+68956)
	a = m.M
	n = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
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
	c = L
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+112))
	G = m.T0[aJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if H == 0 {
		f = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	f = b
	goto b
o:
	aH = m.G5
	A = Fn3248(m, b, aH, l2)
	a = m.M
	if A != 1 {
		g = A
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if C == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
r:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = Fn3265(m, aL, l2)
	a = m.M
	if aM != 0 {
		goto t
	}
	i = 0
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = i
		goto a
	}
	L = i
	goto g
t:
	i = -1
	goto u
}
func Fn3662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, Y, b, Z, q, r, y, aa, ab, f, j, ac, ad, ae, k, z int32
	var g, af, A, ag, B, ah, l, ai, aj, ak, C, D, al, d, E, F int32
	var am, G, an, H, ao, ap, c, I, J, aq, ar, as, at, au, av, K int32
	var L, s, t, u, N, O, P, Q, R, S, T, n, h, aw, o, v int32
	var w, U, e, p, V, W, X, i int32
	var ax int64
	_, _ = ae, ak
	x = 0
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	Z = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	if l3 == x {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 28843
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 107899
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+107279, b)
	a = m.M
a:
	X = m.G1
	Fn3552(m, X+28813, 125, X+3459)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
g:
	E = 127
	if d != 0 {
		goto p
	}
	F = 0
	s = F
	t = F
	u = E
h:
	Fn3529(m, s)
	a = m.M
	N = m.G1
	Fn3552(m, N+28813, u, N+3459)
	a = m.M
	n = 0
	h = t
i:
	if h == 0 {
		e = n
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	o = n
	v = aw
	w = h
q:
	if 1073741823 < v {
		e = o
		goto c
	}
	U = v + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = U
	if U != 0 {
		e = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = o
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		i = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		i = e
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		i = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = e
	goto b
r:
	al = m.Env.PyObject_GetAttr(m, g, A)
	a = m.M
	d = al
	goto g
s:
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
	af = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[31])))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	if B == 0 {
		goto r
	}
	ah = m.T0[B].(func(*base.Module, int32, int32) int32)(m, g, A)
	a = m.M
	d = ah
	goto g
e:
	if l2 != 1 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	g = k
	goto d
f:
	aa = m.G1
	ab = Fn3650(m, l3, l1+l2<<2, b+64, b+76, l2, q, aa+28843)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab < 0 {
		goto s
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 28843
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 107899
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, j+107279, b+32)
	a = m.M
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto f
j:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		n = R
		h = c
		goto i
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	n = T
	h = c
	goto i
k:
	if O == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P <= 1073741823 {
		goto v
	}
	e = c
	goto c
p:
	am = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[32])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if H == 0 {
		goto w
	}
	ao = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	c = ao
x:
	if c != 0 {
		goto y
	}
	s = d
	t = 0
	u = E
	goto h
w:
	ap = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	c = ap
	goto x
y:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+87)))
	if ar&16 == 0 {
		goto j
	}
	as = m.G26
	if c == as {
		goto m
	}
	at = m.G14
	if c == at {
		goto m
	}
	au = m.G5
	if c != au {
		goto z
	}
m:
	av = m.G26
	O = base.B2i32(c == av)
	goto k
z:
	K = 0
	L = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if K <= L {
		O = L
		goto k
	}
	s = K
	t = c
	u = 128
	goto h
v:
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	o = c
	v = Q
	w = c
	goto q
}
func Fn3826(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[33])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 58699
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
	ak = Fn3842(m, e)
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
	al = m.G35
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn3830(m, l0, H, l1, I)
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
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[33])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 11586
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 58727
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
	ao = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G15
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
	at = m.G23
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
	au = m.G23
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
	av = m.G23
	c = base.B2i32(d == av)
	goto a
s:
	ad = 11618
	goto t
}
func Fn3836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, ax, ay, E, az, aA, aB, aC, F, c, G, aD, d, aE, aF int32
	var aG, aH, H, aI, I, r, J, s, t, K, L, u, N, aJ, h, O int32
	var v, w, P, aK, Q, x, f, aL, aM, aN, n, y, R, z, S, aO int32
	var T, A, U, aP, V, i, B, aQ, C, aR, W, X, Y, o, Z, aa int32
	var aS, ab, aT, ac, aU, aV, aW, ad, aX, aY, aZ, j, ae, af, a0, ag int32
	var ah, p, ai, aj, g, ak, al, a1, D, q, am, an, a2, a3, k, ao int32
	var ap, aq, ar, as, at, l, au, av, e int32
	_, _ = aZ, a3
	aw = m.G0
	b = aw - 32
	m.G0 = b
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ay)
	if ax == 0 {
		goto q
	}
	E = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[33])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = m.G34
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aA == az {
		goto r
	}
	F = 58699
s:
	m.Env.PyErr_SetString(m, aC, E+F)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
t:
	aD = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	if l1 == d {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < aF {
		goto g
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aG&64 == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if -1 < H {
		goto k
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aI&64 == 0 {
		goto k
	}
	I = 1
	if l1 == d {
		h = I
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= J {
		goto w
	}
	O = 0
x:
	C = O
l:
	if C == 0 {
		goto y
	}
u:
	aR = Fn3842(m, c)
	a = m.M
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
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == Y {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if 0 <= aR {
		goto f
	}
z:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	au = Fn3830(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if au != 1 {
		goto A
	}
	e = av
	goto a
r:
	F = 58727
	goto s
f:
	Fn3844(m, l1, l2, l3)
	a = m.M
	goto z
y:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[33])))
	if ab != aT {
		goto B
	}
	ac = Fn3836(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	g = ac
e:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto C
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a1)
	e = g
	goto a
g:
	aQ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aQ
	goto l
k:
	if H&67108864 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto D
	}
	B = 0
o:
	C = B
	goto l
b:
	O = h
	goto x
v:
	u = l1
E:
	if u == 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if N != d {
		u = N
		goto E
	}
	h = I
	goto b
w:
	s = r + 16
	t = J + -1
G:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	L = base.B2i32(K == d)
	if K == d {
		h = L
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto G
	}
	h = L
	goto b
F:
	aJ = m.G23
	h = base.B2i32(d == aJ)
	goto b
D:
	w = d + 16
	P = v
H:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aK {
		goto I
	}
	Q = P + -1
	if Q != 0 {
		w = w + 4
		P = Q
		goto H
	}
	x = 0
J:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if -1 < aM {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aN&64 == 0 {
		goto c
	}
	n = 1
	if l1 == f {
		i = n
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if R < 1 {
		goto c
	}
	z = y + 16
	S = R
L:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if aO == f {
		i = n
		goto d
	}
	T = S + -1
	if T == 0 {
		goto c
	}
	z = z + 4
	S = T
	goto L
I:
	B = 1
	goto o
d:
	B = i
	goto o
M:
	i = 0
	goto d
c:
	V = x + 1
	if V != v {
		x = V
		goto J
	}
	goto M
K:
	A = l1
N:
	if A == 0 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if U != f {
		A = U
		goto N
	}
	i = n
	goto d
O:
	aP = m.G23
	if f == aP {
		i = n
		goto d
	}
	goto c
P:
	Fn3831(m, l0)
	a = m.M
	goto f
B:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[34])))
	if ab == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn3836(m, aW, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		g = ad
		goto e
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[35])))
	aZ = m.Env.PyObject_GetOptionalAttr(m, c, aY, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto P
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	e = ag
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto R
	}
	ah = 1
S:
	p = Fn3796(m, j, b|4, ah+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		g = p
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		g = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = p
	goto e
R:
	ah = 2
	goto S
C:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a3 = Fn3843(m, a2, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = 0
	ap = Fn3830(m, l0, k, b+28, ao)
	a = m.M
	if k == ao {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ap == 1 {
		e = at
		goto a
	}
	Fn3834(m, ap, at, 0)
	a = m.M
	e = as
	goto a
A:
	Fn3834(m, au, av, 0)
	a = m.M
	e = l
	goto a
}
func Fn3842(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[33])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[34])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn3826(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn3826(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[36])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn3796(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn4006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, O, j, P, Q, R, S, T, U, o, p, V, q, r, s int32
	var t, W, X, Y, Z, u, aa, ab, h, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, d, ap, k, aq, ar, as, at, au, l, v int32
	var w, av, aw, ax, ay, az, aA, n, x, y, b, aB, z, aC, aD, aE int32
	var aF, aG, aH, A, B, aI, C, D, g, E, F, aJ, G, aK, H, I int32
	var aL, aM, i, J, K, L, f, c int32
	_, _ = ao, au
	N = m.G0
	e = N - 32
	m.G0 = e
	O = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[33])))
	if j != P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = m.G6
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+4460)
	a = m.M
	c = -1
a:
	m.G0 = e + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	c = 1
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto e
	}
	W = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = W
c:
	if d != 0 {
		goto l
	}
	Fn4007(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn3827(m, l1, U, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if q == 0 {
		f = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	f = l1
	goto b
d:
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[33])))
	if z != aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		goto o
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+4460)
	a = m.M
	g = -1
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		L = g
		goto g
	}
	c = g
	goto a
e:
	X = m.G59
	if j != X {
		goto h
	}
	Y = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+25)))
	if Z&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[37])))
	h = m.Env.PyObject_VectorcallMethod(m, ab, e+28, int32(-2147483647), int32(0))
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	ac = m.G4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_ExceptionMatches(m, ad)
	a = m.M
	if ae == 0 {
		d = h
		goto c
	}
	af = m.G1
	ag = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[37])))
	ai = m.Env.PyObject_HasAttr(m, l1, ah)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ag)
	a = m.M
	if ai != 0 {
		d = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = m.G1
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+49952, e+16)
	a = m.M
	c = -1
	goto a
l:
	ap = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+107628, e)
	a = m.M
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = l
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
p:
	av = m.G60
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[33])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+68956)
	a = m.M
	n = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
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
	c = L
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+112))
	G = m.T0[aJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if H == 0 {
		f = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	f = b
	goto b
o:
	aH = m.G5
	A = Fn3827(m, b, aH, l2)
	a = m.M
	if A != 1 {
		g = A
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if C == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
r:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = Fn3843(m, aL, l2)
	a = m.M
	if aM != 0 {
		goto t
	}
	i = 0
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = i
		goto a
	}
	L = i
	goto g
t:
	i = -1
	goto u
}
func Fn4066(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 58699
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
	ak = Fn4081(m, e)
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
	al = m.G35
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn4070(m, l0, H, l1, I)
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
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[38])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 11586
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 58727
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
	ao = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G15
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
	at = m.G23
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
	au = m.G23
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
	av = m.G23
	c = base.B2i32(d == av)
	goto a
s:
	ad = 11618
	goto t
}
func Fn4081(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[38])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[39])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn4066(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn4066(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[40])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn4045(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn4358(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[41])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 58699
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
	ak = Fn4373(m, e)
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
	al = m.G35
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn4362(m, l0, H, l1, I)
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
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[41])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 11586
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 58727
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
	ao = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G15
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
	at = m.G23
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
	au = m.G23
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
	av = m.G23
	c = base.B2i32(d == av)
	goto a
s:
	ad = 11618
	goto t
}
func Fn4367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, ax, ay, E, az, aA, aB, aC, F, c, G, aD, d, aE, aF int32
	var aG, aH, H, aI, I, r, J, s, t, K, L, u, N, aJ, h, O int32
	var v, w, P, aK, Q, x, f, aL, aM, aN, n, y, R, z, S, aO int32
	var T, A, U, aP, V, i, B, aQ, C, aR, W, X, Y, o, Z, aa int32
	var aS, ab, aT, ac, aU, aV, aW, ad, aX, aY, aZ, j, ae, af, a0, ag int32
	var ah, p, ai, aj, g, ak, al, a1, D, q, am, an, a2, a3, k, ao int32
	var ap, aq, ar, as, at, l, au, av, e int32
	_, _ = aZ, a3
	aw = m.G0
	b = aw - 32
	m.G0 = b
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ay)
	if ax == 0 {
		goto q
	}
	E = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[41])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = m.G34
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aA == az {
		goto r
	}
	F = 58699
s:
	m.Env.PyErr_SetString(m, aC, E+F)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
t:
	aD = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	if l1 == d {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < aF {
		goto g
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aG&64 == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if -1 < H {
		goto k
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aI&64 == 0 {
		goto k
	}
	I = 1
	if l1 == d {
		h = I
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= J {
		goto w
	}
	O = 0
x:
	C = O
l:
	if C == 0 {
		goto y
	}
u:
	aR = Fn4373(m, c)
	a = m.M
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
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == Y {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if 0 <= aR {
		goto f
	}
z:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	au = Fn4362(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if au != 1 {
		goto A
	}
	e = av
	goto a
r:
	F = 58727
	goto s
f:
	Fn4375(m, l1, l2, l3)
	a = m.M
	goto z
y:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[41])))
	if ab != aT {
		goto B
	}
	ac = Fn4367(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	g = ac
e:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto C
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a1)
	e = g
	goto a
g:
	aQ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aQ
	goto l
k:
	if H&67108864 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto D
	}
	B = 0
o:
	C = B
	goto l
b:
	O = h
	goto x
v:
	u = l1
E:
	if u == 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if N != d {
		u = N
		goto E
	}
	h = I
	goto b
w:
	s = r + 16
	t = J + -1
G:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	L = base.B2i32(K == d)
	if K == d {
		h = L
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto G
	}
	h = L
	goto b
F:
	aJ = m.G23
	h = base.B2i32(d == aJ)
	goto b
D:
	w = d + 16
	P = v
H:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aK {
		goto I
	}
	Q = P + -1
	if Q != 0 {
		w = w + 4
		P = Q
		goto H
	}
	x = 0
J:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if -1 < aM {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aN&64 == 0 {
		goto c
	}
	n = 1
	if l1 == f {
		i = n
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if R < 1 {
		goto c
	}
	z = y + 16
	S = R
L:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if aO == f {
		i = n
		goto d
	}
	T = S + -1
	if T == 0 {
		goto c
	}
	z = z + 4
	S = T
	goto L
I:
	B = 1
	goto o
d:
	B = i
	goto o
M:
	i = 0
	goto d
c:
	V = x + 1
	if V != v {
		x = V
		goto J
	}
	goto M
K:
	A = l1
N:
	if A == 0 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if U != f {
		A = U
		goto N
	}
	i = n
	goto d
O:
	aP = m.G23
	if f == aP {
		i = n
		goto d
	}
	goto c
P:
	Fn4363(m, l0)
	a = m.M
	goto f
B:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[42])))
	if ab == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn4367(m, aW, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		g = ad
		goto e
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[43])))
	aZ = m.Env.PyObject_GetOptionalAttr(m, c, aY, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto P
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	e = ag
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto R
	}
	ah = 1
S:
	p = Fn4342(m, j, b|4, ah+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		g = p
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		g = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = p
	goto e
R:
	ah = 2
	goto S
C:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a3 = Fn4374(m, a2, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = 0
	ap = Fn4362(m, l0, k, b+28, ao)
	a = m.M
	if k == ao {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ap == 1 {
		e = at
		goto a
	}
	Fn4365(m, ap, at, 0)
	a = m.M
	e = as
	goto a
A:
	Fn4365(m, au, av, 0)
	a = m.M
	e = l
	goto a
}
func Fn4373(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[41])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[42])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn4358(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn4358(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn4342(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn4456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, O, j, P, Q, R, S, T, U, o, p, V, q, r, s int32
	var t, W, X, Y, Z, u, aa, ab, h, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, d, ap, k, aq, ar, as, at, au, l, v int32
	var w, av, aw, ax, ay, az, aA, n, x, y, b, aB, z, aC, aD, aE int32
	var aF, aG, aH, A, B, aI, C, D, g, E, F, aJ, G, aK, H, I int32
	var aL, aM, i, J, K, L, f, c int32
	_, _ = ao, au
	N = m.G0
	e = N - 32
	m.G0 = e
	O = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[41])))
	if j != P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = m.G6
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+4460)
	a = m.M
	c = -1
a:
	m.G0 = e + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	c = 1
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto e
	}
	W = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = W
c:
	if d != 0 {
		goto l
	}
	Fn4458(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn4359(m, l1, U, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if q == 0 {
		f = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	f = l1
	goto b
d:
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[41])))
	if z != aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		goto o
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+4460)
	a = m.M
	g = -1
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		L = g
		goto g
	}
	c = g
	goto a
e:
	X = m.G59
	if j != X {
		goto h
	}
	Y = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+25)))
	if Z&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[45])))
	h = m.Env.PyObject_VectorcallMethod(m, ab, e+28, int32(-2147483647), int32(0))
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	ac = m.G4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_ExceptionMatches(m, ad)
	a = m.M
	if ae == 0 {
		d = h
		goto c
	}
	af = m.G1
	ag = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[45])))
	ai = m.Env.PyObject_HasAttr(m, l1, ah)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ag)
	a = m.M
	if ai != 0 {
		d = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = m.G1
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+49952, e+16)
	a = m.M
	c = -1
	goto a
l:
	ap = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+107628, e)
	a = m.M
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = l
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
p:
	av = m.G60
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[41])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+68956)
	a = m.M
	n = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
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
	c = L
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+112))
	G = m.T0[aJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if H == 0 {
		f = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	f = b
	goto b
o:
	aH = m.G5
	A = Fn4359(m, b, aH, l2)
	a = m.M
	if A != 1 {
		g = A
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if C == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
r:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = Fn4374(m, aL, l2)
	a = m.M
	if aM != 0 {
		goto t
	}
	i = 0
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = i
		goto a
	}
	L = i
	goto g
t:
	i = -1
	goto u
}
func Fn4589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, W, b, X, s, t, y, Y, Z, e, l, aa, ab, ac, n, z int32
	var h, A, c, B, ad, u, ae, i, C, D, af, ag, ah, E, d, F int32
	var o, G, ai, H, aj, I, ak, al, j, J, K, L, N, v, O, g int32
	var P, am, p, w, Q, f, q, R, S, T, U, r, an, ao, ap, V int32
	var k int32
	var aq int64
	_, _ = ac, ap
	x = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	X = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	if l3 == x {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 54515
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107899
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, r+107279, b)
	a = m.M
a:
	V = m.G1
	Fn4497(m, V+54487, 29, V+1938)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
n:
	if e == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
o:
	c = h
e:
	B = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[47])))
	u = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[48])))
	ae = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ad, u, ae)
	a = m.M
	if i == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		d = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
	d = i
i:
	F = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if F == -1 {
		goto q
	}
	if 1073741823 < o {
		goto j
	}
	G = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if F == 0 {
		goto r
	}
	ai = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[49])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if I == 0 {
		goto s
	}
	ak = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	j = ak
t:
	if j != 0 {
		goto u
	}
	g = 31
b:
	P = m.G1
	Fn4497(m, P+54487, g, P+1938)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	p = 0
	w = am
v:
	if 1073741823 < w {
		f = p
		goto f
	}
	Q = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		f = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		k = f
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		k = f
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = f
	goto c
g:
	if l2 != 1 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	h = n
	goto d
h:
	Y = m.G1
	Z = Fn4584(m, l3, l1+l2<<2, b+64, b+76, l2, s, Y+54515)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < 0 {
		goto n
	}
	if l2 != 0 {
		h = e
		goto d
	}
	if e != 0 {
		h = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 54515
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107899
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+107279, b+32)
	a = m.M
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto h
q:
	v = 30
	if 1073741823 < o {
		g = v
		goto b
	}
	O = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = v
	goto b
r:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L <= 1073741823 {
		goto y
	}
	f = c
	goto f
p:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto k
	}
	af = m.G20
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_GivenExceptionMatches(m, D, ag)
	a = m.M
	if ah != 0 {
		goto z
	}
	g = 30
	goto b
k:
	E = Fn4500(m, u)
	a = m.M
	if E != 0 {
		d = E
		goto i
	}
	g = 30
	goto b
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
s:
	al = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	j = al
	goto t
u:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		c = j
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		c = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = j
	goto e
y:
	N = L + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	p = c
	w = N
	goto v
}
func Fn5022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var am, k, c, an, ao, r, ap, aq, ar, d, D, as, at, au, E, F int32
	var av, aw, G, H, s, l, ax, I, J, t, ay, az, n, b, g, e int32
	var aA, aB, K, aC, u, L, v, N, O, w, x, P, Q, aD, aE, aF int32
	var R, S, T, U, V, y, W, o, X, Y, Z, aG, z, aH, j, aa int32
	var ab, aI, aJ, aK, ac, f, aL, ad, ae, af, A, ag, aM, ah, p, ai int32
	var aj, B, h, i, aN, ak, al, q, C int32
	_ = au
	am = m.G0
	k = am - 16
	m.G0 = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch an {
	case 0:
		goto o
	case 1:
		goto p
	default:
		C = 0
	}
i:
	m.G0 = k + 16
	return C
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	C = q
	goto i
a:
	Fn4616(m, i)
	a = m.M
	Fn4616(m, h)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aN != 0 {
		goto q
	}
	q = 0
	goto b
e:
	h = B
	i = 0
	goto a
c:
	e = n
r:
	if g != 0 {
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = m.G11
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aA != aB {
		goto t
	}
	if K <= e {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(aC+e<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L < 1073741824 {
		O = L
		w = u
		goto j
	}
	x = u
k:
	y = e + 1
	W = x
u:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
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
	aG = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[50])))
	z = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[51])))
	aH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aG, z, aH)
	a = m.M
	if j == 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		f = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
	f = j
l:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = m.Env.PyObject_IsInstance(m, aL, f)
	a = m.M
	if ad == -1 {
		h = f
		i = b
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if ad == 0 {
		e = y
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ag {
		ah = A
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ag + 1
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = aM
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	C = ah
	goto i
p:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	if l2 == t {
		h = t
		i = J
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = az
	b = J
	g = ay
	goto c
o:
	ao = m.G5
	if l2 == ao {
		goto x
	}
	r = 0
	if l2 == r {
		B = r
		goto e
	}
	ap = m.G1
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.Env.PyErr_SetString(m, ar, ap+38944)
	a = m.M
	B = r
	goto e
x:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 0 {
		D = m.G1
		*(*int32)(unsafe.Add(a, uint32(k))) = D + 99089
		as = m.G43
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		au = m.Env.PyErr_Format(m, at, D+10711, k)
		a = m.M
		E = 0
		h = E
		i = E
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = m.G11
	if F == av {
		goto y
	}
	aw = m.G13
	if F != aw {
		goto z
	}
y:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G <= 1073741823 {
		goto A
	}
	n = 0
	b = d
	g = 0
	goto c
z:
	s = 0
	l = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if l == s {
		B = s
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ax)+112))
	if I == 0 {
		h = s
		i = l
		goto a
	}
	n = -1
	b = l
	g = I
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
	H = 0
	n = H
	b = d
	g = H
	goto c
h:
	h = 0
	i = b
	goto a
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		q = T
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	q = V
	goto b
s:
	P = m.T0[g].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if P != 0 {
		y = e
		W = P
		goto u
	}
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto d
	}
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = Fn4694(m, Q, aE)
	a = m.M
	if aF == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
	x = w
	goto k
t:
	if K <= e {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+16+e<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		x = v
		goto k
	}
	O = N
	w = v
	goto j
v:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto B
	}
	aI = m.G20
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_GivenExceptionMatches(m, ab, aJ)
	a = m.M
	if aK == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	ac = Fn4666(m, z)
	a = m.M
	if ac != 0 {
		f = ac
		goto l
	}
	goto h
q:
	ak = 0
	Fn4949(m, ak)
	a = m.M
	al = m.G1
	Fn4659(m, al+37302, 1136, al+1823)
	a = m.M
	q = ak
	goto b
}
func Fn5186(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[52])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 58699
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
	ak = Fn5202(m, e)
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
	al = m.G35
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn5190(m, l0, H, l1, I)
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
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[52])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 11586
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 58727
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
	ao = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G15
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
	at = m.G23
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
	au = m.G23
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
	av = m.G23
	c = base.B2i32(d == av)
	goto a
s:
	ad = 11618
	goto t
}
func Fn5202(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[52])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[53])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn5186(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn5186(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[54])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn5198(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn5404(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[55])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 58699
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
	ak = Fn5420(m, e)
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
	al = m.G35
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn5408(m, l0, H, l1, I)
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
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[55])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 11586
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 58727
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
	ao = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G15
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
	at = m.G23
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
	au = m.G23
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
	av = m.G23
	c = base.B2i32(d == av)
	goto a
s:
	ad = 11618
	goto t
}
func Fn5420(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[55])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[56])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn5404(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn5404(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[57])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn5416(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn5486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, O, j, P, Q, R, S, T, U, o, p, V, q, r, s int32
	var t, W, X, Y, Z, u, aa, ab, h, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, d, ap, k, aq, ar, as, at, au, l, v int32
	var w, av, aw, ax, ay, az, aA, n, x, y, b, aB, z, aC, aD, aE int32
	var aF, aG, aH, A, B, aI, C, D, g, E, F, aJ, G, aK, H, I int32
	var aL, aM, i, J, K, L, f, c int32
	_, _ = ao, au
	N = m.G0
	e = N - 32
	m.G0 = e
	O = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[55])))
	if j != P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = m.G6
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+4460)
	a = m.M
	c = -1
a:
	m.G0 = e + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	c = 1
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto e
	}
	W = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = W
c:
	if d != 0 {
		goto l
	}
	Fn5488(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn5405(m, l1, U, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if q == 0 {
		f = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	f = l1
	goto b
d:
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[55])))
	if z != aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		goto o
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+4460)
	a = m.M
	g = -1
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		L = g
		goto g
	}
	c = g
	goto a
e:
	X = m.G59
	if j != X {
		goto h
	}
	Y = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+25)))
	if Z&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[58])))
	h = m.Env.PyObject_VectorcallMethod(m, ab, e+28, int32(-2147483647), int32(0))
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	ac = m.G4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_ExceptionMatches(m, ad)
	a = m.M
	if ae == 0 {
		d = h
		goto c
	}
	af = m.G1
	ag = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[58])))
	ai = m.Env.PyObject_HasAttr(m, l1, ah)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ag)
	a = m.M
	if ai != 0 {
		d = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = m.G1
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+49952, e+16)
	a = m.M
	c = -1
	goto a
l:
	ap = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+107628, e)
	a = m.M
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = l
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
p:
	av = m.G60
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[55])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+68956)
	a = m.M
	n = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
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
	c = L
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+112))
	G = m.T0[aJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if H == 0 {
		f = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	f = b
	goto b
o:
	aH = m.G5
	A = Fn5405(m, b, aH, l2)
	a = m.M
	if A != 1 {
		g = A
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if C == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
r:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = Fn5421(m, aL, l2)
	a = m.M
	if aM != 0 {
		goto t
	}
	i = 0
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = i
		goto a
	}
	L = i
	goto g
t:
	i = -1
	goto u
}
func Fn5820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, h, b, ao, ap, u, E, aq, ar, as, f, F, at, au, av, l int32
	var aw, ax, G, H, I, n, o, ay, J, K, L, az, g, v, e, aA int32
	var N, aB, w, O, x, P, Q, y, z, R, i, A, S, T, aC, aD int32
	var aE, j, U, V, W, X, Y, Z, p, aa, ab, q, ac, ad, aF, aG int32
	var ae, aH, aI, aJ, k, B, af, aK, ag, aL, C, ah, aM, aN, ai, aO int32
	var aj, aP, aQ, r, ak, al, c, d, s, aR, am, t, D int32
	_, _ = av, aJ
	an = m.G0
	h = an - 32
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ao {
	case 0:
		goto m
	case 1:
		goto n
	default:
		D = 0
	}
g:
	m.G0 = h + 32
	return D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5731(m, l0)
	a = m.M
	D = t
	goto g
a:
	Fn5701(m, c)
	a = m.M
	s = 0
	Fn5701(m, s)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aR == s {
		t = s
		goto b
	}
	am = m.G1
	Fn5830(m)
	a = m.M
	Fn5720(m, am+37302, d, am+1906)
	a = m.M
	t = s
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	if q == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if aG != 0 {
		goto o
	}
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ae + 26056
	aH = m.G17
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, ae+68239, h+16)
	a = m.M
	c = p
	d = 126
	goto a
c:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto i
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		t = W
		goto b
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	t = Y
	goto b
j:
	S = m.T0[A].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if S != 0 {
		Z = R
		p = i
		aa = S
		ab = A
		goto h
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		j = i
		goto c
	}
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = Fn5742(m, T, aD)
	a = m.M
	if aE != 0 {
		goto p
	}
	c = i
	d = 127
	goto a
e:
	aA = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v != aA {
		goto q
	}
	if N <= g {
		j = e
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	w = *(*int32)(unsafe.Add(a, uint32(aB+g<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if O < 1073741824 {
		Q = O
		y = w
		goto k
	}
	z = w
l:
	Z = g + 1
	p = e
	aa = z
	ab = 0
	goto h
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if L != 0 {
		R = K
		i = o
		A = L
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = K
	v = az
	e = o
	goto e
s:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ay)+112))
	if J != 0 {
		R = -1
		i = n
		A = J
		goto j
	}
	c = n
	d = I
	goto a
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if l2 != 0 {
		goto r
	}
	c = o
	d = 126
	goto a
m:
	ap = m.G5
	if l2 == ap {
		goto t
	}
	u = 0
	E = 126
	if l2 == u {
		c = u
		d = E
		goto a
	}
	aq = m.G1
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+38944)
	a = m.M
	c = u
	d = E
	goto a
t:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		F = m.G1
		*(*int32)(unsafe.Add(a, uint32(h))) = F + 99089
		at = m.G43
		au = *(*int32)(unsafe.Add(a, uint32(at)))
		av = m.Env.PyErr_Format(m, au, F+10711, h)
		a = m.M
		c = 0
		d = 127
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = m.G11
	if l == aw {
		goto u
	}
	ax = m.G13
	if l != ax {
		goto v
	}
u:
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		g = G
		v = l
		e = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
	g = G
	v = l
	e = f
	goto e
v:
	I = 127
	n = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if n != 0 {
		goto s
	}
	c = 0
	d = I
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
	z = y
	goto l
q:
	if N <= g {
		j = e
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		z = x
		goto l
	}
	Q = P
	y = x
	goto k
p:
	m.Env.PyErr_Clear(m)
	a = m.M
	j = i
	goto c
o:
	k = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if k == 0 {
		c = p
		d = 126
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		ag = B
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = af + 1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ag = aK
w:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ag
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		ai = C
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	ai = aN
x:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ai
	aO = m.G14
	aj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aj {
		goto y
	}
	aP = m.G14
	*(*int32)(unsafe.Add(a, uint32(aP))) = aj + 1
y:
	aQ = m.G14
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	D = k
	goto g
}
func Fn5847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, W, b, q, r, X, Y, Z, v, aa, w, ab, x, d, c, e int32
	var f, g, i, y, ac, ad, ae, af, ag, h, z, A, s, ah, ai, aj int32
	var ak, t, B, C, D, E, F, G, H, I, J, K, j, al, am, an int32
	var k, L, N, l, O, P, n, Q, R, o, S, T, U, p int32
	var V, ao, ap, aq int64
	_, _, _ = ag, ak, an
	u = 0
	W = m.G0
	b = W - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	q = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	if l3 == u {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
	X = m.G1
	Y = Fn5817(m, l3, l1+l2<<2, b+64, b+96, 0, r, X+57274)
	a = m.M
	if -1 < Y {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	h = Z
o:
	if h == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if k == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	U = m.G1
	Fn5720(m, U+57252, 303, U+1906)
	a = m.M
	p = 0
f:
	m.G0 = b + 128
	return p
i:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 57274
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 29282
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, j+107279, b+16)
	a = m.M
	goto a
p:
	t = Fn5848(m, c, e, f, g, d)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto j
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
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
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto l
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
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
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		p = t
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		p = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = t
	goto f
h:
	if l2 != 0 {
		goto i
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 57274
	ah = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, s+97391, b)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v != 0 {
		d = v
		goto q
	}
	aa = m.G26
	w = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < w {
		goto r
	}
	ab = m.G26
	*(*int32)(unsafe.Add(a, uint32(ab))) = w + 1
r:
	x = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	d = x
q:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c != 0 {
		goto s
	}
	i = b + 64
g:
	y = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y + 57274
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, y+97391, b+48)
	a = m.M
	h = c
	goto o
s:
	e = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if e == 0 {
		i = b + 64 | 4
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if f == 0 {
		i = b + 64 | 8
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if g != 0 {
		goto p
	}
	i = b + 64 | 12
	goto g
}
func Fn5916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, d, j, w, x, y, z, A, ad, ae, af, g, ag, B, C, D int32
	var p, k, E, q, h, ah, ai, i, e, aj, ak, l, r, s, F, G int32
	var t, H, I, al, J, am, u, K, an, L, N, ao, O, ap, aq, ar int32
	var P, as, at, au, av, Q, aw, ax, R, S, ay, az, f, T, U, b int32
	var v, V, W, n, aA, aB, aC, aD, aE, X, Y, o, Z, aa, ab, c int32
	ac = m.G0
	d = ac - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if j == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
	c = j
a:
	m.G0 = d + 16
	return c
k:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	y = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if y == x {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto c
	}
	A = 0
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[63])))
	af = m.Env.PyDict_GetItemRef(m, z, ae, d+4)
	a = m.M
	if af < A {
		c = A
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g == 0 {
		goto l
	}
	ag = m.G5
	if g != ag {
		goto m
	}
l:
	if g == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if D != 0 {
		k = D
		goto h
	}
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto n
	}
	c = 0
	goto a
m:
	q = 0
	h = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if h == q {
		b = q
		goto e
	}
	ah = m.G1
	ai = m.Env.Py_EnterRecursiveCall(m, ah+88045)
	a = m.M
	if ai != 0 {
		b = q
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = m.G22
	ak = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[64])))
	if e == aj {
		goto b
	}
	if e == l {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if r != 0 {
		goto o
	}
	s = e
p:
	if s == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if F != l {
		s = F
		goto p
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if N&8 == 0 {
		goto f
	}
	if N&32 != 0 {
		O = 0
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	O = ao
r:
	ap = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aq = m.G1
	ar = m.Env.Py_EnterRecursiveCall(m, aq+14230)
	a = m.M
	if ar == 0 {
		goto s
	}
	f = 0
d:
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		b = f
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		b = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = f
e:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	n = 0
	if b == n {
		c = n
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+87)))
	if aB&32 != 0 {
		goto t
	}
	aC = m.G1
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+13675)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		c = n
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = n
	goto a
h:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	c = k
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = p
	k = p
	goto h
f:
	Q = d + 12
	if e != l {
		goto u
	}
	R = 24
v:
	S = *(*int32)(unsafe.Add(a, uint32(i+R)))
	if S == 0 {
		goto j
	}
	ay = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, Q, -2147483647, 0)
	a = m.M
	f = ay
	goto d
q:
	am = m.G23
	if l == am {
		goto b
	}
	u = e
w:
	if u == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+128))
	an = m.G22
	if K != an {
		u = K
		goto w
	}
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if G < 1 {
		goto f
	}
	t = r + 16
	H = G
x:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if I == l {
		goto b
	}
	al = m.G22
	if I == al {
		goto b
	}
	J = H + -1
	if J == 0 {
		goto f
	}
	t = t + 4
	H = J
	goto x
s:
	P = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, O, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if P != 0 {
		f = P
		goto d
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		f = 0
		goto d
	}
	at = m.G1
	au = m.G24
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	m.Env.PyErr_SetString(m, av, at+53532)
	a = m.M
	f = 0
	goto d
j:
	az = m.Env.PyObject_VectorcallDict(m, i, Q, int32(-2147483647), int32(0))
	a = m.M
	f = az
	goto d
u:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if aw&8 == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+28))
	R = ax
	goto v
t:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	if o == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	c = b
	goto a
}
func Fn6147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, U, b, u, n, o, v, p, w, V, W, x, X, y, Y, z int32
	var d, Z, q, aa, r, A, s, B, ab, C, ac, D, e, ad, ae, af int32
	var c, ag, E, ah, f, F, G, g, H, I, J, ai, K, aj, ak, L int32
	var h, al, am, an, i, N, O, j, P, Q, k, R, S, T, l int32
	var ao, ap int64
	_, _ = af, an
	t = 0
	U = m.G0
	b = U - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	u = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == t {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 20530
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 29282
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, e+107279, b)
	a = m.M
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	T = m.G1
	Fn6104(m, T+20499, 17, T+2023)
	a = m.M
	l = 0
f:
	m.G0 = b + 96
	return l
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 20530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 29282
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, h+107279, b+32)
	a = m.M
	goto c
b:
	ag = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < E {
		goto o
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = E + 1
o:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if g == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto h
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = m.G5
	if 1073741823 < J {
		l = ai
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	aj = m.G5
	if K != 0 {
		l = aj
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ak = m.G5
	l = ak
	goto f
i:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	ab = m.G62
	C = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < C {
		goto r
	}
	ac = m.G62
	*(*int32)(unsafe.Add(a, uint32(ac))) = C + 1
r:
	D = m.G62
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	c = D
	goto b
j:
	V = m.G1
	W = Fn6148(m, l3, l1+l2<<2, b+64, b+80, l2, n, V+20530)
	a = m.M
	if W < 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x != 0 {
		d = x
		goto s
	}
	X = m.G62
	y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < y {
		goto t
	}
	Y = m.G62
	*(*int32)(unsafe.Add(a, uint32(Y))) = y + 1
t:
	z = m.G62
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	d = z
s:
	if 1 < uint32(l2) {
		c = d
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if Z == 0 {
		L = l2
		goto l
	}
	q = l2 + 1
	if q == 2 {
		c = d
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+80+q<<2)))
	if aa == 0 {
		L = q
		goto l
	}
	c = d
	goto b
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	goto j
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < v {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = v + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	goto k
}
func Fn6153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, U, b, u, n, o, v, p, w, V, W, x, X, y, Y, z int32
	var d, Z, q, aa, r, A, s, B, ab, C, ac, D, e, ad, ae, af int32
	var c, ag, E, ah, f, F, G, g, H, I, J, ai, K, aj, ak, L int32
	var h, al, am, an, i, N, O, j, P, Q, k, R, S, T, l int32
	var ao, ap int64
	_, _ = af, an
	t = 0
	U = m.G0
	b = U - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	u = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == t {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 20530
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 29282
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, e+107279, b)
	a = m.M
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	T = m.G1
	Fn6104(m, T+20461, 24, T+2023)
	a = m.M
	l = 0
f:
	m.G0 = b + 96
	return l
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 20530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 29282
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, h+107279, b+32)
	a = m.M
	goto c
b:
	ag = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < E {
		goto o
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = E + 1
o:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if g == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto h
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = m.G5
	if 1073741823 < J {
		l = ai
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	aj = m.G5
	if K != 0 {
		l = aj
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ak = m.G5
	l = ak
	goto f
i:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	ab = m.G62
	C = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < C {
		goto r
	}
	ac = m.G62
	*(*int32)(unsafe.Add(a, uint32(ac))) = C + 1
r:
	D = m.G62
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	c = D
	goto b
j:
	V = m.G1
	W = Fn6148(m, l3, l1+l2<<2, b+64, b+80, l2, n, V+20530)
	a = m.M
	if W < 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x != 0 {
		d = x
		goto s
	}
	X = m.G62
	y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < y {
		goto t
	}
	Y = m.G62
	*(*int32)(unsafe.Add(a, uint32(Y))) = y + 1
t:
	z = m.G62
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	d = z
s:
	if 1 < uint32(l2) {
		c = d
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if Z == 0 {
		L = l2
		goto l
	}
	q = l2 + 1
	if q == 2 {
		c = d
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+80+q<<2)))
	if aa == 0 {
		L = q
		goto l
	}
	c = d
	goto b
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	goto j
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < v {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = v + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	goto k
}
func Fn6455(m *base.Module, l0 int32) {
	a := m.M
	var ac, ad, ae, af, ag, ah, ai, b, t, u, c, v, w, d, x, y int32
	var e, z, A, f, B, C, g, D, E, h, F, G, i, H, I, j int32
	var J, K, k, L, N, l, O, P, n, Q, R, o, S, T, p, U int32
	var V, q, W, X, r, Y, Z, aj, aa, s, ak, ab, al int32
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+196))
	if ad == 0 {
		goto a
	}
	ae = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ae != 0 {
		goto a
	}
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if ah != af+3430 {
		goto a
	}
	ai = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ai != 0 {
		goto r
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto g
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto o
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aj = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[69])))
	if 7 < s {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if ak != 72 {
		goto s
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[69]))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(ab+965924+s<<2)+uint32(_consts[70]))) = l0
	return
r:
	return
s:
	al = *(*int32)(unsafe.Add(a, uint32(aa)+160))
	m.T0[al].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto r
}
func Fn6784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, X, b, Y, s, t, x, u, Z, aa, f, l, ab, ac, ad, n int32
	var y, h, z, o, A, ae, B, C, c, af, p, ag, ah, ai, D, E int32
	var aj, F, G, H, I, J, d, v, K, L, ak, i, al, am, an, ao int32
	var ap, q, N, O, j, P, Q, R, S, T, U, e, r, V, W, k int32
	var aq, g int64
	_, _, _ = ad, af, ai
	w = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	Y = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 46225
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107899
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, p+107279, b)
	a = m.M
a:
	J = m.G1
	Fn6255(m, J+46033, 858, J+2714)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = e
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		k = e
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = e
	goto c
h:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	e = T
	goto b
d:
	P = m.G1
	Fn6255(m, P+46033, 858, P+2714)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		e = 0
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	S = 0
	if R != 0 {
		e = S
		goto b
	}
	T = S
	U = j
	goto h
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
m:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = h
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
n:
	ak = m.G2
	i = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	q = Fn6695(m, al, ak+3527, am, d, an, ao, ap)
	a = m.M
	if q == 0 {
		j = d
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		e = q
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O == 0 {
		T = q
		U = d
		goto h
	}
	e = q
	goto b
j:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+152))
	F = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if F != 0 {
		d = F
		goto i
	}
	G = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		j = G
		goto d
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	j = I
	goto d
o:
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
	z = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[72])))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[73])))
	if A < 1 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ae != 56 {
		goto j
	}
	B = m.G1
	C = A + -1
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[73]))) = C
	c = *(*int32)(unsafe.Add(a, uint32(B+965924+C<<2)+uint32(_consts[79])))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	af = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	h = n
	goto e
g:
	u = 0
	Z = m.G1
	aa = Fn6687(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, Z+46225, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa < u {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 46225
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107899
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, l+107279, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn7024(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[80])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 58699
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
	ak = Fn7039(m, e)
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
	al = m.G35
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn7028(m, l0, H, l1, I)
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
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[80])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 11586
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 58727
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
	ao = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G15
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
	at = m.G23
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
	au = m.G23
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
	av = m.G23
	c = base.B2i32(d == av)
	goto a
s:
	ad = 11618
	goto t
}
func Fn7039(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[80])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn7024(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn7024(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[82])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn7012(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn7171(m *base.Module, l0 int32, l1 int32) int32 {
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
	ai = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 58699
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
	ak = Fn7186(m, e)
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
	al = m.G35
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn7175(m, l0, H, l1, I)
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
	ad = 11586
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 58727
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
	ao = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G15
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
	at = m.G23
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
	au = m.G23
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
	av = m.G23
	c = base.B2i32(d == av)
	goto a
s:
	ad = 11618
	goto t
}
func Fn7186(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[83])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[84])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn7171(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn7171(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[85])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn7159(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn7327(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[86])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 58699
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
	ak = Fn7342(m, e)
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
	al = m.G35
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn7331(m, l0, H, l1, I)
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
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[86])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 11586
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 58727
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
	ao = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G15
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
	at = m.G23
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
	au = m.G23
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
	av = m.G23
	c = base.B2i32(d == av)
	goto a
s:
	ad = 11618
	goto t
}
func Fn7342(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[86])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[87])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn7327(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn7327(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[88])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn7310(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn7472(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[89])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 58699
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
	ak = Fn7487(m, e)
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
	al = m.G35
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn7476(m, l0, H, l1, I)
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
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[89])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 11586
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 58727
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
	ao = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G15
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
	at = m.G23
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
	au = m.G23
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
	av = m.G23
	c = base.B2i32(d == av)
	goto a
s:
	ad = 11618
	goto t
}
func Fn7487(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[89])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[90])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn7472(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn7472(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[91])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn7460(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn7578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, d, j, w, x, y, z, A, ad, ae, af, g, ag, B, C, D int32
	var p, k, E, q, h, ah, ai, i, e, aj, ak, l, r, s, F, G int32
	var t, H, I, al, J, am, u, K, an, L, N, ao, O, ap, aq, ar int32
	var P, as, at, au, av, Q, aw, ax, R, S, ay, az, f, T, U, b int32
	var v, V, W, n, aA, aB, aC, aD, aE, X, Y, o, Z, aa, ab, c int32
	ac = m.G0
	d = ac - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if j == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
	c = j
a:
	m.G0 = d + 16
	return c
k:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	y = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if y == x {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto c
	}
	A = 0
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[92])))
	af = m.Env.PyDict_GetItemRef(m, z, ae, d+4)
	a = m.M
	if af < A {
		c = A
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g == 0 {
		goto l
	}
	ag = m.G5
	if g != ag {
		goto m
	}
l:
	if g == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if D != 0 {
		k = D
		goto h
	}
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto n
	}
	c = 0
	goto a
m:
	q = 0
	h = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if h == q {
		b = q
		goto e
	}
	ah = m.G1
	ai = m.Env.Py_EnterRecursiveCall(m, ah+88045)
	a = m.M
	if ai != 0 {
		b = q
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = m.G22
	ak = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[93])))
	if e == aj {
		goto b
	}
	if e == l {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if r != 0 {
		goto o
	}
	s = e
p:
	if s == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if F != l {
		s = F
		goto p
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if N&8 == 0 {
		goto f
	}
	if N&32 != 0 {
		O = 0
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	O = ao
r:
	ap = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aq = m.G1
	ar = m.Env.Py_EnterRecursiveCall(m, aq+14230)
	a = m.M
	if ar == 0 {
		goto s
	}
	f = 0
d:
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		b = f
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		b = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = f
e:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	n = 0
	if b == n {
		c = n
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+87)))
	if aB&32 != 0 {
		goto t
	}
	aC = m.G1
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+13675)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		c = n
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = n
	goto a
h:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	c = k
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = p
	k = p
	goto h
f:
	Q = d + 12
	if e != l {
		goto u
	}
	R = 24
v:
	S = *(*int32)(unsafe.Add(a, uint32(i+R)))
	if S == 0 {
		goto j
	}
	ay = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, Q, -2147483647, 0)
	a = m.M
	f = ay
	goto d
q:
	am = m.G23
	if l == am {
		goto b
	}
	u = e
w:
	if u == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+128))
	an = m.G22
	if K != an {
		u = K
		goto w
	}
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if G < 1 {
		goto f
	}
	t = r + 16
	H = G
x:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if I == l {
		goto b
	}
	al = m.G22
	if I == al {
		goto b
	}
	J = H + -1
	if J == 0 {
		goto f
	}
	t = t + 4
	H = J
	goto x
s:
	P = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, O, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if P != 0 {
		f = P
		goto d
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		f = 0
		goto d
	}
	at = m.G1
	au = m.G24
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	m.Env.PyErr_SetString(m, av, at+53532)
	a = m.M
	f = 0
	goto d
j:
	az = m.Env.PyObject_VectorcallDict(m, i, Q, int32(-2147483647), int32(0))
	a = m.M
	f = az
	goto d
u:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if aw&8 == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+28))
	R = ax
	goto v
t:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	if o == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	c = b
	goto a
}
func Fn7857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, ay, az, F, aA, aB, aC, aD, G, c, H, aE, d, aF, aG int32
	var aH, aI, I, aJ, J, r, K, s, t, L, N, u, O, aK, h, P int32
	var v, w, Q, aL, R, x, f, aM, aN, aO, n, y, S, z, T, aP int32
	var U, A, V, aQ, W, i, B, aR, C, aS, X, Y, Z, o, aa, ab int32
	var ac, D, aT, aU, ad, aV, aW, aX, ae, aY, aZ, a0, j, af, ag, a1 int32
	var ah, ai, p, aj, ak, g, al, am, a2, E, q, an, ao, a3, a4, k int32
	var ap, aq, ar, as, at, au, l, av, aw, e int32
	_, _ = a0, a4
	ax = m.G0
	b = ax - 32
	m.G0 = b
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(az)
	if ay == 0 {
		goto q
	}
	F = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[94])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G34
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto r
	}
	G = 58699
s:
	m.Env.PyErr_SetString(m, aD, F+G)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
t:
	aE = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	if l1 == d {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto g
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aH&64 == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < I {
		goto k
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aJ&64 == 0 {
		goto k
	}
	J = 1
	if l1 == d {
		h = J
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= K {
		goto w
	}
	P = 0
x:
	C = P
l:
	if C == 0 {
		goto y
	}
u:
	aS = Fn7863(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == Z {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if 0 <= aS {
		goto f
	}
z:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	av = Fn7851(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if av != 1 {
		goto A
	}
	e = aw
	goto a
r:
	G = 58727
	goto s
f:
	Fn7865(m, l1, l2, l3)
	a = m.M
	goto z
y:
	ac = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[95])))
	if D == aT {
		goto B
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[94])))
	if D != aU {
		goto C
	}
B:
	ad = Fn7857(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	g = ad
e:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto D
	}
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a2)
	e = g
	goto a
g:
	aR = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aR
	goto l
k:
	if I&67108864 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto E
	}
	B = 0
o:
	C = B
	goto l
b:
	P = h
	goto x
v:
	u = l1
F:
	if u == 0 {
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if O != d {
		u = O
		goto F
	}
	h = J
	goto b
w:
	s = r + 16
	t = K + -1
H:
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	N = base.B2i32(L == d)
	if L == d {
		h = N
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto H
	}
	h = N
	goto b
G:
	aK = m.G23
	h = base.B2i32(d == aK)
	goto b
E:
	w = d + 16
	Q = v
I:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aL {
		goto J
	}
	R = Q + -1
	if R != 0 {
		w = w + 4
		Q = R
		goto I
	}
	x = 0
K:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if -1 < aN {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aO&64 == 0 {
		goto c
	}
	n = 1
	if l1 == f {
		i = n
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto L
	}
	S = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if S < 1 {
		goto c
	}
	z = y + 16
	T = S
M:
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if aP == f {
		i = n
		goto d
	}
	U = T + -1
	if U == 0 {
		goto c
	}
	z = z + 4
	T = U
	goto M
J:
	B = 1
	goto o
d:
	B = i
	goto o
N:
	i = 0
	goto d
c:
	W = x + 1
	if W != v {
		x = W
		goto K
	}
	goto N
L:
	A = l1
O:
	if A == 0 {
		goto P
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if V != f {
		A = V
		goto O
	}
	i = n
	goto d
P:
	aQ = m.G23
	if f == aQ {
		i = n
		goto d
	}
	goto c
Q:
	Fn7852(m, l0)
	a = m.M
	goto f
C:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[96])))
	if D == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn7857(m, aX, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		g = ae
		goto e
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[97])))
	a0 = m.Env.PyObject_GetOptionalAttr(m, c, aZ, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto Q
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ah)
	e = ah
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto S
	}
	ai = 1
T:
	p = Fn7829(m, j, b|4, ai+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		g = p
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		g = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = p
	goto e
S:
	ai = 2
	goto T
D:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == E {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	a3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a4 = Fn7864(m, a3, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = 0
	aq = Fn7851(m, l0, k, b+28, ap)
	a = m.M
	if k == ap {
		goto j
	}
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
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aq == 1 {
		e = au
		goto a
	}
	Fn7855(m, aq, au, 0)
	a = m.M
	e = at
	goto a
A:
	Fn7855(m, av, aw, 0)
	a = m.M
	e = l
	goto a
}
func Fn7989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, O, j, P, Q, R, S, T, U, o, p, V, q, r, s int32
	var t, W, X, Y, Z, u, aa, ab, h, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, d, ap, k, aq, ar, as, at, au, l, v int32
	var w, av, aw, ax, ay, az, aA, n, x, y, b, aB, z, aC, aD, aE int32
	var aF, aG, aH, A, B, aI, C, D, g, E, F, aJ, G, aK, H, I int32
	var aL, aM, i, J, K, L, f, c int32
	_, _ = ao, au
	N = m.G0
	e = N - 32
	m.G0 = e
	O = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[94])))
	if j != P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = m.G6
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+4460)
	a = m.M
	c = -1
a:
	m.G0 = e + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	c = 1
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto e
	}
	W = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = W
c:
	if d != 0 {
		goto l
	}
	Fn7990(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn7848(m, l1, U, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if q == 0 {
		f = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	f = l1
	goto b
d:
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[94])))
	if z != aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		goto o
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+4460)
	a = m.M
	g = -1
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		L = g
		goto g
	}
	c = g
	goto a
e:
	X = m.G59
	if j != X {
		goto h
	}
	Y = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+25)))
	if Z&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[98])))
	h = m.Env.PyObject_VectorcallMethod(m, ab, e+28, int32(-2147483647), int32(0))
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	ac = m.G4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_ExceptionMatches(m, ad)
	a = m.M
	if ae == 0 {
		d = h
		goto c
	}
	af = m.G1
	ag = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[98])))
	ai = m.Env.PyObject_HasAttr(m, l1, ah)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ag)
	a = m.M
	if ai != 0 {
		d = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = m.G1
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+49952, e+16)
	a = m.M
	c = -1
	goto a
l:
	ap = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+107628, e)
	a = m.M
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = l
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
p:
	av = m.G60
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[94])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+68956)
	a = m.M
	n = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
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
	c = L
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+112))
	G = m.T0[aJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if H == 0 {
		f = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	f = b
	goto b
o:
	aH = m.G5
	A = Fn7848(m, b, aH, l2)
	a = m.M
	if A != 1 {
		g = A
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if C == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
r:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = Fn7864(m, aL, l2)
	a = m.M
	if aM != 0 {
		goto t
	}
	i = 0
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = i
		goto a
	}
	L = i
	goto g
t:
	i = -1
	goto u
}
func Fn8131(m *base.Module) int32 {
	a := m.M
	var R, b, c, S, T, k, d, U, V, l, W, n, X, o, e, Y int32
	var Z, p, q, aa, r, s, ab, t, f, ac, ad, u, g, ae, af, v int32
	var ag, w, ah, x, y, ai, z, h, aj, ak, A, i, al, am, B, C int32
	var an, D, j, ao, ap, E, F, aq, G, H, ar, I, as, J, at, au int32
	var K, L, av, N, O, aw, P, Q int32
	R = m.G0
	b = R - 16
	m.G0 = b
	c = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	k = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))) = k
	if k == 0 {
		goto a
	}
	d = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	l = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104]))) = l
	if l == 0 {
		goto a
	}
	W = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	n = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	o = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106]))) = o
	if o == 0 {
		goto a
	}
	e = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	p = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	r = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[111]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	t = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[113]))) = t
	if t == 0 {
		goto a
	}
	f = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	u = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	v = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119]))) = v
	if v == 0 {
		goto a
	}
	ag = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	w = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	x = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[121]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	z = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[123]))) = z
	if z == 0 {
		goto a
	}
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	A = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	B = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	D = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[131]))) = D
	if D == 0 {
		goto a
	}
	j = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	E = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[135])))
	G = m.G5
	H = m.Env.PySlice_New(m, aq, G, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[136]))) = H
	if H == 0 {
		goto a
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	I = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	J = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[137]))) = J
	if J == 0 {
		goto a
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	au = m.G1
	K = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[138]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	N = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[139]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	P = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[140]))) = P
	if P != 0 {
		Q = 0
		goto b
	}
a:
	Q = -1
b:
	m.G0 = b + 16
	return Q
}
func Fn8516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, e, z, l, al, am, an, g, u, ao, ap, aq, ar, v, h, w int32
	var x, A, as, at, au, B, C, D, E, F, f, G, n, H, av, I int32
	var J, o, aw, ax, K, L, N, O, c, y, P, Q, j, p, q, r int32
	var s, ay, b, R, az, S, t, T, U, V, W, X, Y, k, Z, aa int32
	var ab, ac, ad, ae, i, af, ag, ah, ai, d int32
	var aj int64
	_, _ = an, aw
	ak = m.G0
	e = ak - 32
	m.G0 = e
	if l2 < 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e+16))) = l2
	z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 43438
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l + 29282
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+107279, e)
	a = m.M
	d = z
a:
	m.G0 = e + 32
	return d
m:
	if l3 == 0 {
		goto e
	}
	g = 0
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < g {
		d = g
		goto a
	}
	if u == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+87)))
	if ap&4 != 0 {
		v = u
		goto n
	}
	aq = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if aq == 0 {
		d = g
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	v = ar
n:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		d = g
		goto a
	}
	if v < 1 {
		f = h
		goto c
	}
	w = l1 + l2<<2
	x = l3 + 16
	A = v
o:
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	au = m.Env.PyDict_SetItem(m, h, as, at)
	a = m.M
	if au <= -1 {
		goto p
	}
	B = 4
	C = A + -1
	if C == 0 {
		f = h
		goto c
	}
	w = w + B
	x = x + B
	A = C
	goto o
f:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto a
c:
	G = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[141])))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[142])))
	if H < 1 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if av != 68 {
		goto g
	}
	I = m.G1
	J = H + -1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[142]))) = J
	o = *(*int32)(unsafe.Add(a, uint32(I+984276+J<<2)+3336))
	base.MemoryFill(m, o, int32(0), int32(68))
	aw = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
q:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
r:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
s:
	j = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
	q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	r = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	s = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	b = m.Env.X_PyObject_GC_New(m, ay)
	a = m.M
	if b == 0 {
		k = c
		goto d
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+67)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	az = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az + 4696
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
t:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(t)
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	if q == t {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	if r == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = U + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	if p == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = V + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	if s == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		i = b
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y == 0 {
		ad = c
		ae = b
		goto l
	}
	i = b
b:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		d = i
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		d = i
		goto a
	}
	ah = i
	ai = f
	goto f
e:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F != 0 {
		f = F
		goto c
	}
	d = 0
	goto a
p:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		d = g
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E == 0 {
		ah = g
		ai = h
		goto f
	}
	d = g
	goto a
l:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	i = ae
	goto b
d:
	Z = m.G1
	Fn8167(m, Z+43404, 543, Z+1010)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		i = 0
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	ac = 0
	if ab != 0 {
		i = ac
		goto b
	}
	ad = k
	ae = ac
	goto l
g:
	ax = *(*int32)(unsafe.Add(a, uint32(n)+152))
	K = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if K != 0 {
		c = K
		goto q
	}
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		k = L
		goto d
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	k = O
	goto d
}
func Fn8882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, X, t, u, w, Y, Z, d, k, aa, ab, ac, l, x int32
	var c, ad, y, ae, z, af, n, ag, ah, ai, A, B, aj, e, h, f int32
	var C, D, E, ak, F, al, G, am, an, g, i, H, I, J, K, L int32
	var N, O, P, Q, o, p, q, R, S, r, s, T, U, V, j int32
	var ao int64
	_, _ = ac, ai
	v = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	X = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 95467
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107899
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+107279, b)
	a = m.M
a:
	V = m.G1
	Fn8677(m, V+95448, 965, V+1614)
	a = m.M
	j = 0
b:
	m.G0 = b + 80
	return j
g:
	h = 0
	if e == h {
		o = h
		p = h
		q = h
		goto c
	}
	f = m.Env.PyNumber_Negative(m, e)
	a = m.M
	if f != 0 {
		goto n
	}
	C = 0
	o = e
	p = C
	q = C
c:
	Fn8648(m, o)
	a = m.M
	Fn8648(m, p)
	a = m.M
	Fn8648(m, q)
	a = m.M
	R = m.G1
	Fn8677(m, R+95448, 968, R+1614)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		j = h
		goto b
	}
	r = S
	s = h
o:
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		j = s
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if U != 0 {
		j = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = s
	goto b
p:
	aj = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	e = aj
	goto g
q:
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
	ad = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[149])))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if z == 0 {
		goto p
	}
	af = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	e = af
	goto g
e:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	c = l
	goto d
f:
	Y = m.G1
	Z = Fn8778(m, l3, l1+l2<<2, b+64, b+76, l2, t, Y+95467)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < 0 {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 95467
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107899
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+107279, b+32)
	a = m.M
	goto a
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto f
n:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	ak = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[150])))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if G == 0 {
		goto t
	}
	am = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	g = am
u:
	if g != 0 {
		goto v
	}
	P = f
	Q = 0
w:
	o = 0
	p = P
	q = Q
	goto c
t:
	an = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	g = an
	goto u
v:
	i = m.Env.PyNumber_FloorDivide(m, f, g)
	a = m.M
	if i == 0 {
		o = g
		p = f
		q = 0
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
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
	L = m.Env.PyNumber_Negative(m, i)
	a = m.M
	if L == 0 {
		P = 0
		Q = i
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	r = c
	s = L
	goto o
}
func Fn9212(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, K, s, L, N, O, j, P, Q, R, t, S, T, U, V, W int32
	var u, X, g, k, v, l, w, Y, x, y, z, h, Z, A, n, o int32
	var p, aa, ab, q, B, ac, r, ad, ae, af, C, ag, ah, ai, aj, ak int32
	var al, am, D, an, ao, ap, E, aq, ar, F, as, at, au, av, aw, ax int32
	var G, ay, az, aA, aB, aC, aD, aE, aF, i, aG, H, I, aH, aI, c int32
	var J, b int32
	var aJ, aK, d, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = m.G25
	if f != K {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = m.G25
	if s != L {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	N = m.G26
	if base.F64_ge(aK, aJ) == 0 {
		goto b
	}
	b = N
a:
	return b
d:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	return c
f:
	aI = m.G14
	c = aI
	goto d
g:
	aH = m.G26
	if -1 < I {
		c = aH
		goto d
	}
	goto f
e:
	aG = m.G26
	if i == 0 {
		c = aG
		goto d
	}
	if g&2 != 0 {
		goto k
	}
	H = i
l:
	I = H
	goto g
b:
	aF = m.G14
	return aF
m:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = aD - aE
	goto e
c:
	aC = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	b = aC
	goto a
i:
	V = m.G27
	if f != V {
		goto n
	}
	W = m.G26
	if l0 == l1 {
		b = W
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G27
	if u != X {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != k {
		goto p
	}
	h = int32(uint32(g) >> 3)
q:
	Z = m.G26
	if h == 0 {
		c = Z
		goto d
	}
	if h == 1 {
		goto m
	}
	A = h<<2 + 8
	n = l0 + A
	o = l1 + A
	p = h
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	q = aa - ab
	if uint32(p) < 2 {
		i = q
		goto e
	}
	B = -4
	if q == 0 {
		n = n + B
		o = o + B
		p = p + -1
		goto r
	}
	i = q
	goto e
j:
	O = m.G27
	if s != O {
		goto c
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(j) {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = m.G26
	if base.F64_ge(d, base.F64_convert_i32_s(P*(1-j&3))) == 0 {
		goto b
	}
	b = Q
	goto a
s:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto t
	}
	R = m.G26
	if base.F64_ge(d, float64(0)) == 0 {
		goto b
	}
	b = R
	goto a
t:
	t = j & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto u
	}
	S = m.G26
	if 1 < uint32(t) {
		b = S
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		goto b
	}
v:
	U = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	return U
u:
	if t == 0 {
		goto b
	}
	T = m.G26
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		b = T
		goto a
	}
	goto v
n:
	aj = m.G33
	if f != aj {
		goto w
	}
	ak = m.G26
	if l0 == l1 {
		b = ak
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G33
	if al != am {
		goto c
	}
	D = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if D != -1 {
		goto h
	}
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto h
	}
	return 0
o:
	ac = m.G25
	if u != ac {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = m.G26
	if base.F64_le(e, base.F64_convert_i32_s(ad*(1-r&3))) != 0 {
		b = ae
		goto a
	}
	goto b
p:
	v = 3
	l = g & v
	w = k & v
	if uint32(w) < uint32(l) {
		goto f
	}
	Y = m.G26
	if uint32(l) < uint32(w) {
		c = Y
		goto d
	}
	x = 3
	y = int32(uint32(g) >> (uint(x) % 32))
	z = (y - int32(uint32(k)>>(uint(x)%32))) * (1 - l)
	if z != 0 {
		I = z
		goto g
	}
	h = y
	goto q
x:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto y
	}
	af = m.G26
	if base.F64_le(e, float64(0)) == 0 {
		goto b
	}
	b = af
	goto a
y:
	C = r & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(C) {
		goto b
	}
	ag = m.G26
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		b = ag
		goto a
	}
A:
	ai = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	return ai
z:
	ah = m.G26
	if C == 0 {
		b = ah
		goto a
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto A
w:
	aq = m.G42
	if f != aq {
		goto B
	}
	ar = m.G26
	if l0 == l1 {
		b = ar
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G42
	if F != as {
		goto C
	}
	at = Fn9214(m, l0, l1)
	a = m.M
	return at
h:
	ao = m.G14
	ap = m.G26
	if -1 < D {
		goto D
	}
	E = ao
E:
	return E
D:
	E = ap
	goto E
B:
	aw = m.G38
	if f != aw {
		goto c
	}
	ax = m.G26
	if l0 == l1 {
		b = ax
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = m.G38
	if G != ay {
		goto F
	}
	az = Fn9216(m, l0, l1)
	a = m.M
	return az
C:
	au = m.G38
	if F != au {
		goto c
	}
	av = Fn9215(m, l0, l1)
	a = m.M
	return av
F:
	aA = m.G42
	if G != aA {
		goto c
	}
	aB = Fn9217(m, l0, l1)
	a = m.M
	return aB
k:
	H = 0 - i
	goto l
}
func Fn9225(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, l, as, h, B, at, au, av, C, aw, ax, D, E, n, ay, F int32
	var b, r, G, d, e, az, aA, H, aB, s, I, t, J, u, K, v int32
	var L, N, aC, aD, aE, O, P, Q, R, S, T, c, w, U, V, x int32
	var y, W, aF, X, aG, Y, aH, aI, f, Z, aa, ab, aJ, ac, aK, ad int32
	var aL, ae, aM, aN, af, ag, ah, i, o, p, g, ai, aj, ak, al, am int32
	var an, ao, z, A, j, k, ap, aq, q int32
	_ = av
	ar = m.G0
	l = ar - 16
	m.G0 = l
	as = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if h != 0 {
		goto p
	}
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 25915
	at = m.G17
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, B+68239, l)
	a = m.M
q:
	am = 0
	an = 845
r:
	ao = m.G1
	Fn8953(m, ao+66461, an, ao+1770)
	a = m.M
	z = am
	A = 0
s:
	if z == 0 {
		q = A
		goto c
	}
	j = z
	k = A
d:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		q = k
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		q = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = k
c:
	m.G0 = l + 16
	return q
a:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if g == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	am = p
	an = o
	goto r
h:
	i = af
	o = ag
	p = ah
	g = 0
	goto a
i:
	d = G
	e = 0
j:
	if r != 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = m.G11
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if az != aA {
		goto u
	}
	if H <= d {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(aB+d<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if I < 1073741824 {
		u = s
		K = I
		goto k
	}
	v = s
l:
	c = v
	w = d + 1
v:
	if e == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	x = 0
	y = 846
	W = Fn9227(m, l1, c)
	a = m.M
	if x <= W {
		goto w
	}
	i = b
	o = y
	p = c
	g = x
	goto a
x:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ay)+112))
	if F != 0 {
		b = n
		r = F
		G = -1
		goto i
	}
	af = n
	ag = 845
	ah = 0
	goto h
p:
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = m.G11
	if C == aw {
		goto y
	}
	ax = m.G13
	if C != ax {
		goto z
	}
y:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		E = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	E = 0
A:
	b = h
	r = E
	G = 0
	goto i
z:
	n = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if n != 0 {
		goto x
	}
	goto q
m:
	aJ = m.G26
	ac = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ac {
		goto B
	}
	aK = m.G26
	*(*int32)(unsafe.Add(a, uint32(aK))) = ac + 1
B:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	aL = m.G26
	if 1073741823 < ad {
		j = c
		k = aL
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	aM = m.G26
	if ae != 0 {
		j = c
		k = aM
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aN = m.G26
	j = c
	k = aN
	goto d
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	Q = m.G14
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		T = Q
		goto C
	}
	S = m.G14
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	T = S
C:
	z = e
	A = T
	goto s
t:
	L = m.T0[r].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if L != 0 {
		c = L
		w = d
		goto v
	}
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto b
	}
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = Fn8977(m, N, aD)
	a = m.M
	if aE != 0 {
		goto D
	}
	af = b
	ag = 845
	ah = e
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
	v = u
	goto l
u:
	if H <= d {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		v = t
		goto l
	}
	u = t
	K = J
	goto k
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
w:
	if W == 0 {
		d = w
		e = c
		goto j
	}
	aF = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[151])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if Y == 0 {
		goto E
	}
	aH = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	f = aH
F:
	if f != 0 {
		goto G
	}
	i = b
	o = y
	p = c
	g = x
	goto a
E:
	aI = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	f = aI
	goto F
G:
	Z = m.Env.PySequence_Contains(m, f, l1)
	a = m.M
	if !(0 <= Z) {
		i = b
		o = y
		p = c
		g = f
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if Z != 1 {
		d = w
		e = c
		goto j
	}
	goto m
	goto m
}
func Fn10268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, T, b, U, n, o, r, p, V, W, e, h, X, Y, Z, i int32
	var s, c, aa, t, ab, u, ac, j, ad, ae, af, v, w, ag, d, ah int32
	var x, ai, y, aj, ak, al, am, z, A, B, C, an, ao, k, D, E int32
	var F, G, H, I, J, K, L, N, g, O, P, f, Q, R, S, l int32
	var ap int64
	_, _ = Z, af
	q = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	U = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	if l3 == q {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 50233
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 107899
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, j+107279, b)
	a = m.M
a:
	S = m.G1
	Fn10121(m, S+50208, 449, S+1036)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
g:
	if d == 0 {
		goto m
	}
	ah = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[153])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ai)+76))
	if y == 0 {
		goto n
	}
	aj = m.G5
	ak = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, c, x, aj)
	a = m.M
	z = ak
o:
	A = 0
	if A <= z {
		goto p
	}
	L = 451
q:
	N = m.G1
	Fn10121(m, N+50208, L, N+1036)
	a = m.M
	g = A
h:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		f = g
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		l = f
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		l = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = f
	goto c
r:
	ag = m.Env.PyObject_GetAttr(m, c, t)
	a = m.M
	d = ag
	goto g
s:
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
	aa = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[153])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if u == 0 {
		goto r
	}
	ac = m.T0[u].(func(*base.Module, int32, int32) int32)(m, c, t)
	a = m.M
	d = ac
	goto g
e:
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
f:
	p = 0
	V = m.G1
	W = Fn10222(m, l3, l1+l2<<2, b+56, p, b+52, l2, n, V+50233, p)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W < p {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 50233
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 107899
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+107279, b+32)
	a = m.M
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < r {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = r + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	goto f
m:
	K = m.G1
	Fn10121(m, K+50208, 450, K+1036)
	a = m.M
	f = 0
	goto d
n:
	al = m.G5
	am = m.Env.PyObject_SetAttr(m, c, x, al)
	a = m.M
	z = am
	goto o
p:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
u:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	k = m.Env.PyObject_VectorcallMethod(m, ao, b+56, int32(-2147483647), C)
	a = m.M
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
	if k == 0 {
		L = 452
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	H = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		g = H
		goto h
	}
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = I + 1
	g = J
	goto h
}
func Fn11038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, Q, b, R, o, p, u, q, S, T, e, h, U, V, W, i int32
	var v, c, X, Y, Z, aa, j, ab, ac, ad, w, x, r, y, z, k int32
	var A, B, ae, af, d, C, D, ag, ah, ai, aj, E, F, G, H, ak int32
	var al, g, I, J, K, L, N, l, am, s, n, O, P, f int32
	var an int64
	_, _ = W, ad
	t = 0
	Q = m.G0
	b = Q - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	R = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 77098
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 107899
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, j+107279, b)
	a = m.M
a:
	P = m.G1
	Fn10833(m, P+77069, 135, P+3421)
	a = m.M
	f = 0
b:
	m.G0 = b + 64
	return f
h:
	if 1073741823 < s {
		f = n
		goto b
	}
	O = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		f = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = n
	goto b
c:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	s = am
	n = l
	goto h
p:
	N = m.G1
	Fn10833(m, N+77069, 137, N+3421)
	a = m.M
	if c == 0 {
		f = r
		goto b
	}
	l = r
	goto c
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if z != 0 {
		goto q
	}
	if k <= 1073741823 {
		goto r
	}
	f = c
	goto b
s:
	r = 0
	y = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if y < r {
		goto p
	}
	z = y
	goto i
t:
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
	X = m.G26
	if c == X {
		goto j
	}
	Y = m.G14
	if c == Y {
		goto j
	}
	Z = m.G5
	if c != Z {
		goto s
	}
j:
	aa = m.G26
	z = base.B2i32(c == aa)
	goto i
f:
	if l2 != 1 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v + 1
	c = i
	goto d
g:
	q = 0
	S = m.G1
	T = Fn11022(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, S+77098, q)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T < q {
		goto t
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 77098
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 107899
	U = m.G16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, h+107279, b+32)
	a = m.M
	goto a
n:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = u + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto g
q:
	if 1073741823 < k {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
v:
	B = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, af, b+56, int32(-2147483646), int32(0))
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto k
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		goto e
	}
	ag = m.G26
	if d == ag {
		goto l
	}
	ah = m.G14
	if d == ah {
		goto l
	}
	ai = m.G5
	if d != ai {
		goto w
	}
l:
	aj = m.G26
	F = base.B2i32(d == aj)
x:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto m
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ak = m.G26
	al = m.G14
	if F != 0 {
		goto y
	}
	g = ak
z:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		l = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
	l = g
	goto c
r:
	A = k + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	s = A
	n = c
	goto h
e:
	L = m.G1
	Fn10833(m, L+77069, 137, L+3421)
	a = m.M
	l = 0
	goto c
A:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
w:
	E = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if E < 0 {
		goto A
	}
	F = E
	goto x
y:
	g = al
	goto z
}
func Fn11078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, c, b, as, at, au, av, aw, e, F, ax, ay, az, k, aA, aB int32
	var G, H, l, aC, I, n, w, J, K, aD, f, x, d, aE, L, aF int32
	var y, N, z, O, P, A, B, Q, i, C, R, S, aG, aH, aI, j int32
	var T, U, V, W, X, Y, o, Z, aa, p, ab, ac, g, ad, aJ, ae int32
	var af, aK, aL, aM, aN, aO, ag, ah, ai, q, aj, ak, al, r, s, t int32
	var u, am, an, h, ao, ap, D, aP, aq, v, E int32
	_, _ = az, aM
	ar = m.G0
	c = ar - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch as {
	case 0:
		goto r
	case 1:
		goto s
	default:
		E = 0
	}
i:
	m.G0 = c + 32
	return E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10844(m, l0)
	a = m.M
	E = v
	goto i
a:
	D = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aP == D {
		v = D
		goto b
	}
	aq = m.G1
	Fn11034(m)
	a = m.M
	Fn10833(m, aq+37302, 363, aq+3421)
	a = m.M
	v = D
	goto b
c:
	if h == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
j:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		h = u
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		h = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = u
	goto c
e:
	if r == 0 {
		h = s
		goto c
	}
	t = r
	u = s
	goto j
k:
	r = al
	s = 0
	goto e
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	if p == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ad + 1
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if ae != 0 {
		goto u
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af + 8212
	aK = m.G17
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, af+68239, c+16)
	a = m.M
	r = o
	s = g
	goto e
d:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		v = V
		goto b
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	v = X
	goto b
n:
	R = m.T0[C].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if R != 0 {
		Y = Q
		o = i
		Z = R
		aa = C
		goto l
	}
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		j = i
		goto d
	}
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = Fn10856(m, S, aH)
	a = m.M
	if aI == 0 {
		al = i
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	j = i
	goto d
g:
	aE = m.G11
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x != aE {
		goto v
	}
	if L <= f {
		j = d
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aF+f<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if N < 1073741824 {
		P = N
		A = y
		goto o
	}
	B = y
p:
	Y = f + 1
	o = d
	Z = B
	aa = 0
	goto l
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	if l2 == w {
		r = n
		s = w
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K != 0 {
		Q = J
		i = n
		C = K
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = J
	x = aD
	d = n
	goto g
r:
	at = m.G5
	if l2 == at {
		goto w
	}
	if l2 == 0 {
		goto a
	}
	au = m.G1
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+38944)
	a = m.M
	goto a
w:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		F = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = F + 99089
		ax = m.G43
		ay = *(*int32)(unsafe.Add(a, uint32(ax)))
		az = m.Env.PyErr_Format(m, ay, F+10711, c)
		a = m.M
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = m.G11
	if k == aA {
		goto x
	}
	aB = m.G13
	if k != aB {
		goto y
	}
x:
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		f = G
		x = k
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	f = G
	x = k
	d = e
	goto g
y:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	if I != 0 {
		Q = -1
		i = l
		C = I
		goto n
	}
	t = l
	u = 0
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
	B = A
	goto p
v:
	if L <= f {
		j = d
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+f<<2+16)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		B = z
		goto p
	}
	P = O
	A = z
	goto o
u:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ae
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	ag = m.Env.PyObject_VectorcallMethod(m, aO, c+24, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if ag == 0 {
		al = o
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	E = ag
	goto i
}
func Fn11086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, x, U, g, y, o, z, p, A, q, V, W, r, B, s int32
	var C, h, X, Y, Z, t, aa, ab, D, u, v, E, ac, F, G, w int32
	var c, d, ad, ae, af, ag, H, ah, I, ai, i, J, K, aj, j, L int32
	var ak, N, al, am, e, k, an, ao, ap, l, O, P, n, Q, R, S int32
	var f int32
	var aq int64
	_, _ = Z, ap
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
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
	y = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 7191
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+107279, b)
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
	Fn10833(m, S+7072, 410, S+3421)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 7191
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29282
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+107279, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < I {
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = I + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aj = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = aj
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = m.G5
	if 1073741823 < L {
		f = ak
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	al = m.G5
	if N != 0 {
		f = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = m.G5
	f = am
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
r:
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac == 0 {
		e = u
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
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	t = 0
	aa = m.G1
	ab = Fn11022(m, l3, y, b+56, t, b+72, l2, g, aa+7191, t)
	a = m.M
	if ab < t {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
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
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	V = m.G1
	W = Fn11022(m, l3, y, b+56, q, b+72, l2, g, V+7191, q)
	a = m.M
	if W < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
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
func Fn11087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, x, U, g, y, o, z, p, A, q, V, W, r, B, s int32
	var C, h, X, Y, Z, t, aa, ab, D, u, v, E, ac, F, G, w int32
	var c, d, ad, ae, af, ag, H, ah, I, ai, i, J, K, aj, j, L int32
	var ak, N, al, am, e, k, an, ao, ap, l, O, P, n, Q, R, S int32
	var f int32
	var aq int64
	_, _ = Z, ap
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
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
	y = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 71200
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+107279, b)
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
	Fn10833(m, S+71168, 433, S+3421)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 71200
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29282
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+107279, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < I {
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = I + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aj = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = aj
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = m.G5
	if 1073741823 < L {
		f = ak
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	al = m.G5
	if N != 0 {
		f = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = m.G5
	f = am
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
r:
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac == 0 {
		e = u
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
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	t = 0
	aa = m.G1
	ab = Fn11022(m, l3, y, b+56, t, b+72, l2, g, aa+71200, t)
	a = m.M
	if ab < t {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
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
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	V = m.G1
	W = Fn11022(m, l3, y, b+56, q, b+72, l2, g, V+71200, q)
	a = m.M
	if W < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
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
func Fn11158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, c, b, as, at, au, av, aw, e, F, ax, ay, az, k, aA, aB int32
	var G, H, l, aC, I, n, w, J, K, aD, f, x, d, aE, L, aF int32
	var y, N, z, O, P, A, B, Q, i, C, R, S, aG, aH, aI, j int32
	var T, U, V, W, X, Y, o, Z, aa, p, ab, ac, g, ad, aJ, ae int32
	var af, aK, aL, aM, aN, aO, ag, ah, ai, q, aj, ak, al, r, s, t int32
	var u, am, an, h, ao, ap, D, aP, aq, v, E int32
	_, _ = az, aM
	ar = m.G0
	c = ar - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch as {
	case 0:
		goto r
	case 1:
		goto s
	default:
		E = 0
	}
i:
	m.G0 = c + 32
	return E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10844(m, l0)
	a = m.M
	E = v
	goto i
a:
	D = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aP == D {
		v = D
		goto b
	}
	aq = m.G1
	Fn11034(m)
	a = m.M
	Fn10833(m, aq+37302, 1004, aq+3421)
	a = m.M
	v = D
	goto b
c:
	if h == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
j:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		h = u
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		h = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = u
	goto c
e:
	if r == 0 {
		h = s
		goto c
	}
	t = r
	u = s
	goto j
k:
	r = al
	s = 0
	goto e
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	if p == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ad + 1
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if ae != 0 {
		goto u
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af + 78130
	aK = m.G17
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, af+68239, c+16)
	a = m.M
	r = o
	s = g
	goto e
d:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		v = V
		goto b
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	v = X
	goto b
n:
	R = m.T0[C].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if R != 0 {
		Y = Q
		o = i
		Z = R
		aa = C
		goto l
	}
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		j = i
		goto d
	}
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = Fn10856(m, S, aH)
	a = m.M
	if aI == 0 {
		al = i
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	j = i
	goto d
g:
	aE = m.G11
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x != aE {
		goto v
	}
	if L <= f {
		j = d
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aF+f<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if N < 1073741824 {
		P = N
		A = y
		goto o
	}
	B = y
p:
	Y = f + 1
	o = d
	Z = B
	aa = 0
	goto l
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	if l2 == w {
		r = n
		s = w
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K != 0 {
		Q = J
		i = n
		C = K
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = J
	x = aD
	d = n
	goto g
r:
	at = m.G5
	if l2 == at {
		goto w
	}
	if l2 == 0 {
		goto a
	}
	au = m.G1
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+38944)
	a = m.M
	goto a
w:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		F = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = F + 99089
		ax = m.G43
		ay = *(*int32)(unsafe.Add(a, uint32(ax)))
		az = m.Env.PyErr_Format(m, ay, F+10711, c)
		a = m.M
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = m.G11
	if k == aA {
		goto x
	}
	aB = m.G13
	if k != aB {
		goto y
	}
x:
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		f = G
		x = k
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	f = G
	x = k
	d = e
	goto g
y:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	if I != 0 {
		Q = -1
		i = l
		C = I
		goto n
	}
	t = l
	u = 0
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
	B = A
	goto p
v:
	if L <= f {
		j = d
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+f<<2+16)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		B = z
		goto p
	}
	P = O
	A = z
	goto o
u:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ae
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	ag = m.Env.PyObject_VectorcallMethod(m, aO, c+24, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if ag == 0 {
		al = o
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	E = ag
	goto i
}
func Fn11255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, Q, b, R, n, o, s, S, t, T, e, i, U, V, W, j int32
	var u, d, f, X, Y, Z, k, aa, ab, ac, v, w, x, y, z, l int32
	var p, ad, ae, af, A, B, ag, ah, c, C, D, E, F, ai, aj, G int32
	var H, q, I, J, K, L, g, N, O, P, h int32
	var ak int64
	_, _ = W, ac
	r = 0
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	R = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 91992
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 107899
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+107279, b)
	a = m.M
a:
	P = m.G1
	Fn11201(m, P+91852, 87, P+1381)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
h:
	if d == 0 {
		h = g
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		h = g
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
	goto b
d:
	L = m.G1
	Fn11201(m, L+91852, 88, L+1381)
	a = m.M
	g = 0
	goto h
m:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	y = b + 68
	z = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[165])))
	p = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[166])))
	if p != ad {
		goto o
	}
	A = 24
p:
	B = *(*int32)(unsafe.Add(a, uint32(l+A)))
	if B == 0 {
		goto i
	}
	ag = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, y, -2147483646, 0)
	a = m.M
	c = ag
q:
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
	if c == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
r:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, aj, b+64, int32(-2147483647), F)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto e
	}
	q = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		J = q
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto e
	}
	J = I
s:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if G != 0 {
		g = G
		goto h
	}
	goto d
t:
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
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto m
	}
	X = m.G1
	Y = m.G6
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.Env.PyErr_SetString(m, Z, X+53379)
	a = m.M
	goto d
f:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		d = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	d = j
	goto c
g:
	S = m.G1
	t = 0
	T = Fn11247(m, l3, l1+l2<<2, b+64, b+60, l2, n, S+91992, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T < t {
		goto t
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 91992
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107899
	U = m.G16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, i+107279, b+32)
	a = m.M
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < s {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = s + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	goto g
i:
	ah = m.Env.PyObject_VectorcallDict(m, l, y, int32(-2147483646), int32(0))
	a = m.M
	c = ah
	goto q
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p)+85)))
	if ae&8 == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+28))
	A = af
	goto p
}
func Fn11420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, w, aa, x, p, q, y, r, z, ab, ac, A, g, B, s int32
	var ad, h, ae, af, ag, i, C, D, j, E, t, u, F, k, G, e int32
	var ah, H, v, ai, I, aj, c, ak, J, K, L, al, am, an, l, N int32
	var O, P, ao, Q, R, S, T, U, d, n, V, W, o, X, Y, f int32
	var ap int64
	_, _, _ = ag, ak, an
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	ap = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 87756
	ak = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto o
	}
	J = c + 7868
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	if l2 < 1 {
		goto q
	}
	K = 2
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	if l2 < 1 {
		goto s
	}
	L = c + 29282
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, c+107279, b)
	a = m.M
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	P = m.G1
	Fn11366(m, P+85750, 44, P+896)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
j:
	if -1 < Q {
		goto u
	}
	R = m.G1
	Fn11366(m, R+85750, 45, R+896)
	a = m.M
	d = 0
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		f = d
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		f = d
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = d
	goto b
v:
	ao = m.Env.PyObject_SetAttr(m, v, H, e)
	a = m.M
	Q = ao
	goto j
c:
	ah = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[170])))
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ai = *(*int32)(unsafe.Add(a, uint32(v)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ai)+76))
	if I == 0 {
		goto v
	}
	aj = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, v, H, e)
	a = m.M
	Q = aj
	goto j
g:
	switch l2 + -1 {
	case 0:
		t = 0
		goto l
	case 1:
		goto w
	default:
		goto n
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
h:
	ab = m.G1
	ac = Fn11421(m, l3, l1+l2<<2, b+56, b+72, l2, p, ab+87756)
	a = m.M
	if ac < 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A != 0 {
		s = A
		goto x
	}
	g = *(*int32)(unsafe.Add(a, uint32(x)+8))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	s = g
x:
	if l2 != 0 {
		e = s
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad != 0 {
		e = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 107899
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+107279, b+32)
	a = m.M
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	goto h
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	if t != 0 {
		e = t
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(x)+8))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	e = k
	goto c
w:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	t = j
	goto l
o:
	J = c + 8549
	goto p
q:
	K = 1
	goto r
s:
	L = c + 107899
	goto t
u:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		d = S
		goto k
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	d = U
	goto k
}
func Fn11735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, c, d int32
	var ab, ac, ad, ae, F, af, G, ag, i, H, I, ah, j, J, ai, K int32
	var aj, ak, e, k, al, am, an, l, L, N, n, O, P, Q, f int32
	var ao int64
	_, _ = X, an
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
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
	w = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 89271
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+107279, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Q = m.G1
	Fn11690(m, Q+89230, 18, Q+3087)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 89271
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29282
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+107279, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto p
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ah = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = m.G5
	if 1073741823 < J {
		f = ai
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aj = m.G5
	if K != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ak = m.G5
	f = ak
	goto e
j:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == 0 {
		e = s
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
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn11730(m, l3, w, b+56, b+72, l2, g, Y+89271)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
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
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G1
	U = Fn11730(m, l3, w, b+56, b+72, l2, g, T+89271)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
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
func Fn11736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, c, d int32
	var ab, ac, ad, ae, F, af, G, ag, i, H, I, ah, j, J, ai, K int32
	var aj, ak, e, k, al, am, an, l, L, N, n, O, P, Q, f int32
	var ao int64
	_, _ = X, an
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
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
	w = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 93162
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+107279, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Q = m.G1
	Fn11690(m, Q+93121, 20, Q+3087)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 93162
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29282
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+107279, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto p
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ah = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = m.G5
	if 1073741823 < J {
		f = ai
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aj = m.G5
	if K != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ak = m.G5
	f = ak
	goto e
j:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == 0 {
		e = s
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
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn11730(m, l3, w, b+56, b+72, l2, g, Y+93162)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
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
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G1
	U = Fn11730(m, l3, w, b+56, b+72, l2, g, T+93162)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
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
func Fn11743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, c, d int32
	var ab, ac, ad, ae, F, af, G, ag, i, H, I, ah, j, J, ai, K int32
	var aj, ak, e, k, al, am, an, l, L, N, n, O, P, Q, f int32
	var ao int64
	_, _ = X, an
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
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
	w = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 56893
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+107279, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Q = m.G1
	Fn11690(m, Q+56857, 56, Q+3087)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 56893
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29282
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+107279, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto p
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ah = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = m.G5
	if 1073741823 < J {
		f = ai
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aj = m.G5
	if K != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ak = m.G5
	f = ak
	goto e
j:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == 0 {
		e = s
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
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn11730(m, l3, w, b+56, b+72, l2, g, Y+56893)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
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
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G1
	U = Fn11730(m, l3, w, b+56, b+72, l2, g, T+56893)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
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
func Fn11744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, c, d int32
	var ab, ac, ad, ae, F, af, G, ag, i, H, I, ah, j, J, ai, K int32
	var aj, ak, e, k, al, am, an, l, L, N, n, O, P, Q, f int32
	var ao int64
	_, _ = X, an
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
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
	w = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 82471
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+107279, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Q = m.G1
	Fn11690(m, Q+82435, 60, Q+3087)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 82471
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29282
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+107279, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto p
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ah = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = m.G5
	if 1073741823 < J {
		f = ai
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aj = m.G5
	if K != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ak = m.G5
	f = ak
	goto e
j:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == 0 {
		e = s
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
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn11730(m, l3, w, b+56, b+72, l2, g, Y+82471)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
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
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G1
	U = Fn11730(m, l3, w, b+56, b+72, l2, g, T+82471)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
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
func Fn12350(m *base.Module) int32 {
	a := m.M
	var z, b, n, g, c, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, o, d, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, p, i, ai, aj, ak, al, q, e int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, r, f, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, s, h, aI, aJ, aK, aL, aM, aN int32
	var t, u, v, k, w, l, x, y, j int32
	var aO, aP, aQ int64
	z = m.G0
	b = z - 96
	m.G0 = b
	n = -1
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		j = n
		goto b
	}
	c = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193])))
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	o = Fn12359(m, b+28, b+32, Q, R, S, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195]))) = o
	if o == 0 {
		goto a
	}
	d = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	p = Fn12359(m, b+24, b+32, af, ag, ah, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199]))) = p
	if p == 0 {
		goto a
	}
	i = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[192])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202])))
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[203])))
	q = Fn12359(m, b+20, b+32, aj, ak, al, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[204]))) = q
	if q == 0 {
		goto a
	}
	e = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	aP = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aP
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	r = Fn12359(m, b+16, b+32, av, au, at, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213]))) = r
	if r == 0 {
		goto a
	}
	f = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	aQ = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aQ
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[192])))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	s = Fn12359(m, b+12, b+32, aG, aF, aE, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218]))) = s
	if s == 0 {
		goto a
	}
	h = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[223])))
	t = Fn12359(m, b+8, b+32, aL, aM, aN, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[224]))) = t
	if t == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		j = 0
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	k = 0
	if v == k {
		y = k
		goto c
	}
	j = k
b:
	m.G0 = b + 96
	return j
c:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = y
	goto b
a:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		j = n
		goto b
	}
	l = -1
	x = w + l
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		j = l
		goto b
	}
	y = l
	goto c
}
func Fn12444(m *base.Module, l0 int32) float64 {
	a := m.M
	var aO, aa, b, aP, ab, j, u, aQ, d, f, g, ac, ad, q, ae, af int32
	var h, i, ag, v, ah, e, aR, aS, aT, aU, ai, aV, aj, aW, k, ak int32
	var aX, aY, aZ, a0, al, w, am, an, ao, ap, x, r, a1, s, a2, a3 int32
	var a4, y, z, aq, ar, A, as, at, a5, au, av, t, a6, B, C, D int32
	var E, aw, F, G, H, ax, I, l, ay, J, K, az, aA, L, a7, n int32
	var N, O, P, Q, aB, R, S, T, aC, U, o, aD, V, W, aE, aF int32
	var X, a8, a9, p, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, Y, Z, ba, c float64
	aO = m.G0
	aa = 64
	b = aO - aa
	m.G0 = b
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aP&aa == 0 {
		goto g
	}
	ab = 0
	j = m.Env.PyUnicode_AsUTF8AndSize(m, l0, b+12)
	a = m.M
	u = ab - j
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = ab
h:
	f = j + d
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(g+-9) < 5 {
		goto d
	}
	if g == 32 {
		goto d
	}
	ac = j + aQ
	ad = ac + -1
	if uint32(ad) <= uint32(f) {
		h = ac
		goto e
	}
	q = ad
i:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(ae+-9) < 5 {
		goto j
	}
	if ae != 32 {
		goto k
	}
j:
	af = q + -1
	if uint32(f) < uint32(af) {
		q = af
		goto i
	}
	h = f + 1
e:
	i = h + u - d
	if i < 1 {
		goto a
	}
	ag = base.B2i32(g == 43) | base.B2i32(g == 45)
	v = h - ag + u
	ah = v + -3
	e = j + ag + d
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch aR + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto l
	default:
	case 27, 59:
		goto m
	case 32, 64:
		goto n
	}
a:
	p = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if p != 0 {
		goto o
	}
	c = float64(-1)
b:
	m.G0 = b + 64
	return c
g:
	ba = Fn12462(m, l0)
	a = m.M
	c = ba
	goto b
d:
	d = d + 1
	goto h
k:
	h = q + 1
	goto e
l:
	al = 1
	if al < i {
		goto p
	}
	w = al
q:
	am = w & 3
	an = 0
	if i < 4 {
		aq = an
		ar = an
		goto r
	}
	ao = 0
	ap = ao
	x = ao
s:
	r = f + x
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = 95
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	y = ap + base.B2i32(a1 != s) + base.B2i32(a2 != s) + base.B2i32(a3 != s) + base.B2i32(a4 != s)
	z = x + 4
	if w&2147483644 != z {
		ap = y
		x = z
		goto s
	}
	if am == 0 {
		t = y
		goto t
	}
	aq = y
	ar = z
r:
	A = j + ar + d
	as = aq
	at = am
u:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	au = as + base.B2i32(a5 != 95)
	av = at + -1
	if av != 0 {
		A = A + 1
		as = au
		at = av
		goto u
	}
	t = au
t:
	if h-t+u != d {
		goto v
	}
	aL = m.Env.PyOS_string_to_double(m, f, b+60, int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a6 != h {
		Y = aL
		goto c
	}
	c = aL
	goto b
m:
	if uint32(v-d) < 3 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	ai = 223
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	aj = base.B2i32(aU&ai == 78) & base.B2i32(aV&ai == 70)
	if ah != d {
		goto f
	}
	if aj == 0 {
		goto f
	}
	if g == 45 {
		goto w
	}
	aJ = math.Float64frombits(uint64(0x7ff0000000000000))
x:
	c = aJ
	goto b
n:
	if ah != d {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if aS&223 != 65 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if aT&-33&255 != 78 {
		goto a
	}
	if g == 45 {
		goto y
	}
	aI = math.Float64frombits(uint64(0x7ff8000000000000))
z:
	c = aI
	goto b
y:
	aI = math.Float64frombits(uint64(0xfff8000000000000))
	goto z
f:
	if v+-8 != d {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	k = 223
	ak = 73
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	if aj&(base.B2i32(aW&k == ak)&base.B2i32(aX&k == 78)&base.B2i32(aY&k == ak)&base.B2i32(aZ&k == 84)&base.B2i32(a0&k == 89)) != 1 {
		goto a
	}
	if g == 45 {
		goto A
	}
	aK = math.Float64frombits(uint64(0x7ff0000000000000))
B:
	c = aK
	goto b
w:
	aJ = math.Float64frombits(uint64(0xfff0000000000000))
	goto x
A:
	aK = math.Float64frombits(uint64(0xfff0000000000000))
	goto B
p:
	w = i
	goto q
c:
	if base.F64_ne(Y, float64(-1)) != 0 {
		goto a
	}
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 != 0 {
		c = float64(-1)
		goto b
	}
	goto a
v:
	if 39 < uint32(t) {
		goto C
	}
	C = f
	E = b + 16
	F = i
	H = 0
	I = 1
	B = C
	D = E
	aw = F
	G = H
	ax = I
D:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(l)
	ay = 95
	J = base.B2i32(l == ay) | base.B2i32(l == 46) | base.B2i32(l&223 == 69)
	K = D + base.B2i32(l != ay)
	az = aw + -1
	if az != 0 {
		C = B + 1
		E = K
		F = az
		H = ax&J | G
		I = J
		B = C
		D = E
		aw = F
		G = H
		ax = I
		goto D
	}
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aA)
	if G|J != 0 {
		goto E
	}
	L = K
F:
	if L == 0 {
		goto a
	}
	aM = m.Env.PyOS_string_to_double(m, b+16, b+60, int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a7 != L {
		Y = aM
		goto c
	}
	c = aM
	goto b
C:
	n = m.Env.PyMem_Malloc(m, t+1)
	a = m.M
	if n == 0 {
		goto a
	}
	O = f
	Q = n
	R = i
	T = 0
	U = 1
	N = O
	P = Q
	aB = R
	S = T
	aC = U
G:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(o)
	aD = 95
	V = base.B2i32(o == aD) | base.B2i32(o == 46) | base.B2i32(o&223 == 69)
	W = P + base.B2i32(o != aD)
	aE = aB + -1
	if aE != 0 {
		O = N + 1
		Q = W
		R = aE
		T = aC&V | S
		U = V
		N = O
		P = Q
		aB = R
		S = T
		aC = U
		goto G
	}
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aF)
	if S|V != 0 {
		goto H
	}
	X = W
I:
	if X != 0 {
		goto J
	}
	m.Env.PyMem_Free(m, n)
	a = m.M
	goto a
E:
	L = aA
	goto F
J:
	aN = m.Env.PyOS_string_to_double(m, n, b+60, int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.Env.PyMem_Free(m, n)
	a = m.M
	if a8 == X {
		c = aN
		goto b
	}
	Y = aN
	goto c
H:
	X = aF
	goto I
o:
	Z = *(*float64)(unsafe.Add(a, uint32(p)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		c = Z
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		c = Z
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = Z
	goto b
}
func Fn12523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, V, b, W, x, y, B, X, Y, d, p, Z, aa, ab, q, C int32
	var c, ac, D, ad, E, ae, r, af, ag, ah, F, G, ai, s, e, aj int32
	var H, ak, I, al, am, g, h, an, J, ao, K, ap, aq, i, ar, L int32
	var as, N, at, au, t, O, P, f, u, z, j, k, l, n, Q, R int32
	var v, w, S, T, U, o int32
	var av int64
	_, _ = ab, ah
	A = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	W = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == A {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 96644
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107899
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, r+107279, b)
	a = m.M
a:
	U = m.G1
	Fn12438(m, U+96439, 42, U+2383)
	a = m.M
	o = 0
b:
	m.G0 = b + 80
	return o
g:
	e = 0
	if s == e {
		j = e
		k = e
		l = e
		n = e
		goto c
	}
	aj = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[227])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if I == 0 {
		goto j
	}
	al = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	g = al
k:
	h = 0
	if g == h {
		j = h
		k = h
		l = h
		n = h
		goto c
	}
	an = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[228])))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if K == 0 {
		goto l
	}
	ap = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	i = ap
m:
	if i != 0 {
		goto n
	}
	O = 0
o:
	P = 0
	j = O
	k = P
	l = P
	n = g
c:
	Fn12425(m, s)
	a = m.M
	Fn12425(m, n)
	a = m.M
	Fn12425(m, j)
	a = m.M
	Fn12425(m, l)
	a = m.M
	Fn12425(m, k)
	a = m.M
	Q = m.G1
	Fn12438(m, Q+96439, 43, Q+2383)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		o = e
		goto b
	}
	v = R
	w = e
p:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < S {
		o = w
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	if T != 0 {
		o = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = w
	goto b
q:
	ai = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	s = ai
	goto g
r:
	if d == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	ac = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[226])))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if E == 0 {
		goto q
	}
	ae = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	s = ae
	goto g
e:
	if l2 != 1 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	c = q
	goto d
f:
	X = m.G1
	Y = Fn12516(m, l3, l1+l2<<2, b+64, b+76, l2, x, X+96644)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < 0 {
		goto r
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 96644
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107899
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, p+107279, b+32)
	a = m.M
	goto a
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = B + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = s
	v = c
	w = u
	goto p
j:
	am = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	g = am
	goto k
l:
	aq = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	i = aq
	goto m
v:
	f = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if f != 0 {
		goto w
	}
	j = i
	k = 0
	l = t
	n = g
	goto c
n:
	ar = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[229])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if N == 0 {
		goto x
	}
	at = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	t = at
y:
	if t != 0 {
		goto v
	}
	O = i
	goto o
x:
	au = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	t = au
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u != 0 {
		goto u
	}
	z = 0
	j = z
	k = f
	l = z
	n = z
	goto c
}
