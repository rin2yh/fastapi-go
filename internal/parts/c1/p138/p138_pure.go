//go:build !arm64 && !amd64

package p138

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p137"
	"math"
	"unsafe"
)

func Fn256(m *base.Module, l0 int32) int32 {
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
	v = m.Env.PyObject_GetAttrString(m, l0, aj+94677)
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
	l = m.Env.PyObject_GetAttrString(m, l0, an+87318)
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
	m.Env.PyErr_SetString(m, at, ar+94633)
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
	aJ = m.G19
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
	aG = m.G9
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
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
func Fn616(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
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
	ak = m.G27
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G27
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
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+106916, c)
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
	aw = m.G39
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G39
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G39
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G39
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
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+106916, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G25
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
	aq = m.G27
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
func Fn724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, X, b, Y, r, s, w, Z, aa, c, k, ab, ac, ad, l, x int32
	var f, y, n, z, ae, A, B, d, af, o, ag, ah, ai, C, D, aj int32
	var E, F, G, H, I, e, J, ak, g, al, am, an, ao, ap, h, K int32
	var L, aq, ar, N, O, P, i, Q, R, S, T, t, U, p, q, V int32
	var W, j int32
	var as, u int64
	_, _, _ = ad, af, ai
	v = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	Y = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 44773
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107136
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, o+106516, b)
	a = m.M
a:
	I = m.G1
	Fn619(m, I+44752, 92, I+2155)
	a = m.M
	j = 0
b:
	m.G0 = b + 64
	return j
h:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		j = q
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		j = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
	goto b
c:
	T = m.G1
	Fn619(m, T+44752, 93, T+2155)
	a = m.M
	t = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U == t {
		j = t
		goto b
	}
	p = U
	q = t
	goto h
d:
	Q = m.G1
	Fn619(m, Q+35292, 93, Q+2155)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
o:
	ak = m.G2
	g = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	h = Fn721(m, al, ak+218, am, e, an, ao, ap)
	a = m.M
	if h == 0 {
		i = e
		goto d
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	N = Fn611(m, ar, b+60, -2147483647)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if N == 0 {
		goto c
	}
	p = f
	q = N
	goto h
l:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		e = E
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
p:
	if c == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	if z < 1 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ae != 28 {
		goto l
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3]))) = B
	d = *(*int32)(unsafe.Add(a, uint32(A+910228+B<<2)+772))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(d))) = u
	af = m.Env.PyObject_Init(m, d, n)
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
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	f = l
	goto e
g:
	Z = m.G1
	aa = Fn705(m, l3, l1+l2<<2, b+56, b+52, l2, r, Z+44773)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aa < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 44773
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107136
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, k+106516, b+32)
	a = m.M
	goto a
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto g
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
	au = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[10])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 14970
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107136
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, o+106516, b)
	a = m.M
a:
	W = m.G1
	Fn780(m, W+14924, 957, W+2244)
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
	Fn780(m, U+14924, 958, U+2244)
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
	aa = Fn927(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, Z+14970, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 14970
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107136
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, l+106516, b+32)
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
	al = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[11])))
	w = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[12])))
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
	av = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[13])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 53664
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 107136
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, k+106516, b)
	a = m.M
a:
	S = m.G1
	Fn1193(m, S+53633, 471, S+2429)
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
	E = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[15])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ai)+64))
	if F == 0 {
		goto o
	}
	aj = m.G1
	ak = m.Env.Py_EnterRecursiveCall(m, aj+14034)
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
	Fn1193(m, O+53633, 473, O+2429)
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
	A = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[14])))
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
	W = Fn1234(m, l3, l1+l2<<2, b+64, b+76, l2, q, V+53664)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 53664
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107136
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, i+106516, b+32)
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
	u = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[16])))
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
	m.Env.PyErr_SetString(m, ao, am+53068)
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
func Fn2024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, R, b, S, o, p, v, T, U, f, i, V, W, X, j, w int32
	var d, x, y, Y, Z, c, z, A, B, k, aa, ab, ac, C, D, ad int32
	var h, ae, af, q, ag, ah, ai, aj, E, e, ak, al, am, an, ao, r int32
	var F, G, H, ap, aq, I, s, J, ar, K, L, l, t, N, g, O int32
	var P, Q, n int32
	var as int64
	_, _ = X, ac
	u = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	S = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 81870
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 107136
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+106516, b)
	a = m.M
a:
	Q = m.G1
	Fn1914(m, Q+81837, 129, Q+2217)
	a = m.M
	n = 0
e:
	m.G0 = b + 64
	return n
b:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		n = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = g
	goto e
p:
	ad = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[19])))
	ae = m.G5
	if h != ae {
		goto q
	}
	af = m.G5
	if c != af {
		goto c
	}
f:
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	I = 0
	Fn1948(m, aq, I, I)
	a = m.M
	s = 132
i:
	J = m.G1
	Fn1914(m, J+81837, s, J+2217)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	l = 0
	t = ar
r:
	if 1073741823 < t {
		g = l
		goto b
	}
	N = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		g = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = l
	goto b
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
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
t:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, Z, b+56, int32(-2147483647), y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto j
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c != 0 {
		goto p
	}
	B = m.G1
	Fn1914(m, B+81837, 130, B+2217)
	a = m.M
	g = 0
	goto b
g:
	if l2 != 1 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		d = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
	d = j
	goto d
h:
	T = m.G1
	U = Fn2001(m, l3, l1+l2<<2, b+56, b+52, l2, o, T+81870)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U < 0 {
		goto s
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 81870
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107136
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, i+106516, b+32)
	a = m.M
	goto a
n:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
v:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K <= 1073741823 {
		goto w
	}
	g = c
	goto b
k:
	if H == 0 {
		goto v
	}
	goto f
c:
	E = 131
	e = m.Env.PyObject_RichCompare(m, c, h, int32(2))
	a = m.M
	if e == 0 {
		s = E
		goto i
	}
	ak = m.G26
	if e == ak {
		goto l
	}
	al = m.G14
	if e == al {
		goto l
	}
	am = m.G5
	if e != am {
		goto x
	}
l:
	an = m.G26
	r = base.B2i32(e == an)
y:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto m
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if r < 0 {
		s = E
		goto i
	}
	H = r
	goto k
q:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = m.G25
	if q == ag {
		goto c
	}
	ah = m.G27
	if q != ah {
		goto z
	}
	if c == h {
		goto f
	}
	goto c
z:
	ai = m.G33
	if q != ai {
		goto c
	}
	if c == h {
		goto f
	}
	aj = m.Env.PyUnicode_Equal(m, c, h)
	a = m.M
	H = base.B2i32(aj != 0)
	goto k
x:
	ao = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	r = ao
	goto y
w:
	L = K + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	l = c
	t = L
	goto r
}
func Fn2221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, X, b, Y, r, s, w, Z, aa, e, n, ab, ac, ad, o, x int32
	var f, ae, y, af, z, ag, p, ah, ai, aj, A, B, ak, d, i, al int32
	var C, am, D, an, ao, c, E, F, ap, G, aq, H, ar, as, t, I int32
	var at, au, av, aw, u, J, q, K, L, N, O, P, Q, R, g, h int32
	var S, T, j, k, U, V, W, l int32
	var ax int64
	_, _ = ad, aj
	v = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	Y = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	if l3 == v {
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 48131
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107136
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, p+106516, b)
	a = m.M
a:
	W = m.G1
	Fn2071(m, W+48102, 444, W+2406)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
g:
	i = 0
	if d == i {
		g = i
		h = i
		goto b
	}
	al = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[22])))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if D == 0 {
		goto o
	}
	an = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, C)
	a = m.M
	c = an
p:
	if c != 0 {
		goto q
	}
	g = 0
	h = d
b:
	Fn2049(m, h)
	a = m.M
	Fn2049(m, g)
	a = m.M
	S = m.G1
	Fn2071(m, S+48102, 445, S+2406)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		l = i
		goto c
	}
	j = T
	k = i
h:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		l = k
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = k
	goto c
r:
	ak = m.Env.PyObject_GetAttr(m, f, y)
	a = m.M
	d = ak
	goto g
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
d:
	ae = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[21])))
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if z == 0 {
		goto r
	}
	ag = m.T0[z].(func(*base.Module, int32, int32) int32)(m, f, y)
	a = m.M
	d = ag
	goto g
e:
	if l2 != 1 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	f = o
	goto d
f:
	Z = m.G1
	aa = Fn2161(m, l3, l1+l2<<2, b+64, b+76, l2, r, Z+48131)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa < 0 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 48131
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107136
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, n+106516, b+32)
	a = m.M
	goto a
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto f
o:
	ao = m.Env.PyObject_GetAttr(m, d, C)
	a = m.M
	c = ao
	goto p
q:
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
	ap = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[23])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aq)+64))
	if H == 0 {
		goto v
	}
	ar = m.G1
	as = m.Env.Py_EnterRecursiveCall(m, ar+14034)
	a = m.M
	if as == 0 {
		goto w
	}
	g = c
	h = 0
	goto b
j:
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
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		j = f
		k = P
		goto h
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	j = f
	k = R
	goto h
v:
	u = 0
	J = m.Env.PyObject_Call(m, c, G, u)
	a = m.M
	if J == u {
		g = c
		h = u
		goto b
	}
	q = J
	goto j
w:
	t = 0
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, c, G, t)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if I != 0 {
		q = I
		goto j
	}
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at != 0 {
		g = c
		h = t
		goto b
	}
	au = m.G1
	av = m.G24
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+53068)
	a = m.M
	g = c
	h = t
	goto b
}
func Fn2372(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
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
	ak = m.G27
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G27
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
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+106916, c)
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
	aw = m.G39
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G39
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G39
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G39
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
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+106916, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G25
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
	aq = m.G27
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
func Fn3039(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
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
	ak = m.G27
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G27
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
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+106916, c)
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
	aw = m.G39
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G39
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G39
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G39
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
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+106916, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G25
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
	aq = m.G27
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
func Fn3247(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[24])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 58079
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
	ak = Fn3264(m, e)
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
	an = Fn3251(m, l0, H, l1, I)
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
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[24])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 11390
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 58107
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
	ad = 11422
	goto t
}
func Fn3257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G34
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto r
	}
	G = 58079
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
	aS = Fn3264(m, c)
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
	av = Fn3251(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if av != 1 {
		goto A
	}
	e = aw
	goto a
r:
	G = 58107
	goto s
f:
	Fn3266(m, l1, l2, l3, 0)
	a = m.M
	goto z
y:
	ac = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[25])))
	if D == aT {
		goto B
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[24])))
	if D != aU {
		goto C
	}
B:
	ad = Fn3257(m, c, l1, l2, l3)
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
	Fn3252(m, l0)
	a = m.M
	goto f
C:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[26])))
	if D == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn3257(m, aX, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		g = ae
		goto e
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[27])))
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
	p = Fn3260(m, j, b|4, ai+base.B2i32(l3 != 0)|-2147483648)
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
	a4 = Fn3265(m, a3, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = 0
	aq = Fn3251(m, l0, k, b+28, ap)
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
	Fn3255(m, aq, au, 0)
	a = m.M
	e = at
	goto a
A:
	Fn3255(m, av, aw, 0)
	a = m.M
	e = l
	goto a
}
func Fn3264(m *base.Module, l0 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[25])))
	if h != w {
		y = m.G1
		z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
		if h != z {
			B = m.G1
			C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[26])))
			if h != C {
				E = m.G1
				F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[28])))
				G = m.Env.PyObject_GetOptionalAttr(m, l0, F, b+8)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if d != 0 {
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
					n = Fn3260(m, d, b+8|4, -2147483648)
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
				e = Fn3247(m, D, b+8)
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
			A = Fn3247(m, l0, b+4)
			a = m.M
			c = A
		}
	} else {
		x = Fn3247(m, l0, b+4)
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
	az = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[29])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = m.G34
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aA == az {
		goto r
	}
	F = 58079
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
	F = 58107
	goto s
f:
	Fn3844(m, l1, l2, l3)
	a = m.M
	goto z
y:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[29])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[30])))
	if ab == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn3836(m, aW, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		g = ad
		goto e
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[31])))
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
func Fn3997(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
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
	ak = m.G27
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G27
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
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+106916, c)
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
	aw = m.G39
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G39
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G39
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G39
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
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+106916, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G25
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
	aq = m.G27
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
	az = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[32])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = m.G34
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aA == az {
		goto r
	}
	F = 58079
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
	F = 58107
	goto s
f:
	Fn4375(m, l1, l2, l3)
	a = m.M
	goto z
y:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[32])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[33])))
	if ab == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn4367(m, aW, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		g = ad
		goto e
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[34])))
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
	aq = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 54051
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107136
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, r+106516, b)
	a = m.M
a:
	V = m.G1
	Fn4497(m, V+54023, 29, V+1938)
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
	ad = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[36])))
	u = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[37])))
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
	H = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[38])))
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
	Fn4497(m, P+54023, g, P+1938)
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
	Z = Fn4584(m, l3, l1+l2<<2, b+64, b+76, l2, s, Y+54051)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 54051
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107136
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+106516, b+32)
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
func Fn4954(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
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
	ak = m.G27
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G27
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
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+106916, c)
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
	aw = m.G39
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G39
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G39
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G39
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
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+106916, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G25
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
	aq = m.G27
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
func Fn5012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, g, c, am, an, ao, ap, aq, h, B, ar, as, at, C, au, av int32
	var D, E, l, aw, F, G, s, ax, ay, t, b, k, d, az, aA, H int32
	var aB, u, I, v, J, K, w, x, L, N, aC, aD, aE, O, P, Q int32
	var R, S, y, T, n, U, V, aF, e, aG, W, X, aH, aI, aJ, Y int32
	var Z, aa, z, ab, aK, ac, o, ad, ae, i, j, p, q, af, ag, f int32
	var ah, ai, aL, aj, ak, r, A int32
	_, _ = at, aJ
	al = m.G0
	g = al - 32
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch am {
	case 0:
		goto o
	case 1:
		goto p
	default:
		A = 0
	}
i:
	m.G0 = g + 32
	return A
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	A = r
	goto i
a:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aL != 0 {
		goto q
	}
	r = 0
	goto c
d:
	if f == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
j:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		f = p
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		f = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = p
	goto d
b:
	if j == 0 {
		f = i
		goto d
	}
	p = i
	q = j
	goto j
f:
	d = t
r:
	if k != 0 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = m.G11
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if az != aA {
		goto t
	}
	if H <= d {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(aB+d<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if I < 1073741824 {
		K = I
		w = u
		goto k
	}
	x = u
l:
	y = d + 1
	T = x
u:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	if n == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = Fn4965(m, aF, 1, 0)
	a = m.M
	if e != 0 {
		goto v
	}
	i = 0
	j = b
	goto b
p:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	if l2 == s {
		i = s
		j = G
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	t = ay
	b = G
	k = ax
	goto f
o:
	an = m.G5
	if l2 == an {
		goto w
	}
	if l2 == 0 {
		goto a
	}
	ao = m.G1
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+38801)
	a = m.M
	goto a
w:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		B = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = B + 98326
		ar = m.G43
		as = *(*int32)(unsafe.Add(a, uint32(ar)))
		at = m.Env.PyErr_Format(m, as, B+10539, g)
		a = m.M
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = m.G11
	if C == au {
		goto x
	}
	av = m.G13
	if C != av {
		goto y
	}
x:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		E = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	E = 0
z:
	t = 0
	b = h
	k = E
	goto f
y:
	l = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if l == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aw)+112))
	if F != 0 {
		t = -1
		b = l
		k = F
		goto f
	}
	p = 0
	q = l
	goto j
A:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ab {
		ac = z
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ab + 1
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = aK
B:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	A = ac
	goto i
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
m:
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		r = Q
		goto c
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	r = S
	goto c
s:
	L = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if L != 0 {
		y = d
		T = L
		goto u
	}
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto e
	}
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = Fn4694(m, N, aD)
	a = m.M
	if aE != 0 {
		goto C
	}
	i = 0
	j = b
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
	x = w
	goto l
t:
	if H <= d {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		x = v
		goto l
	}
	K = J
	w = v
	goto k
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
v:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if W == 0 {
		X = m.G1
		*(*int32)(unsafe.Add(a, uint32(g)+16)) = X + 21381
		aH = m.G17
		aI = *(*int32)(unsafe.Add(a, uint32(aH)))
		aJ = m.Env.PyErr_Format(m, aI, X+67619, g+16)
		a = m.M
		i = e
		j = b
		goto b
	}
	Y = m.Env.PySequence_Contains(m, W, e)
	a = m.M
	if Y < 0 {
		i = e
		j = b
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if Y != 1 {
		d = y
		goto r
	}
	goto A
q:
	aj = 0
	Fn4949(m, aj)
	a = m.M
	ak = m.G1
	Fn4659(m, ak+37159, 1029, ak+1823)
	a = m.M
	r = aj
	goto c
}
func Fn5019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, g, c, am, an, ao, ap, aq, h, B, ar, as, at, C, au, av int32
	var D, E, l, aw, F, G, s, ax, ay, t, b, k, d, az, aA, H int32
	var aB, u, I, v, J, K, w, x, L, N, aC, aD, aE, O, P, Q int32
	var R, S, y, T, n, U, V, aF, e, aG, W, X, aH, aI, aJ, Y int32
	var Z, aa, z, ab, aK, ac, o, ad, ae, i, j, p, q, af, ag, f int32
	var ah, ai, aL, aj, ak, r, A int32
	_, _ = at, aJ
	al = m.G0
	g = al - 32
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch am {
	case 0:
		goto o
	case 1:
		goto p
	default:
		A = 0
	}
i:
	m.G0 = g + 32
	return A
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	A = r
	goto i
a:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aL != 0 {
		goto q
	}
	r = 0
	goto c
d:
	if f == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
j:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		f = p
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		f = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = p
	goto d
b:
	if j == 0 {
		f = i
		goto d
	}
	p = i
	q = j
	goto j
f:
	d = t
r:
	if k != 0 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = m.G11
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if az != aA {
		goto t
	}
	if H <= d {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(aB+d<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if I < 1073741824 {
		K = I
		w = u
		goto k
	}
	x = u
l:
	y = d + 1
	T = x
u:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	if n == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = Fn4965(m, aF, 1, 0)
	a = m.M
	if e != 0 {
		goto v
	}
	i = 0
	j = b
	goto b
p:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	if l2 == s {
		i = s
		j = G
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	t = ay
	b = G
	k = ax
	goto f
o:
	an = m.G5
	if l2 == an {
		goto w
	}
	if l2 == 0 {
		goto a
	}
	ao = m.G1
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+38801)
	a = m.M
	goto a
w:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		B = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = B + 98326
		ar = m.G43
		as = *(*int32)(unsafe.Add(a, uint32(ar)))
		at = m.Env.PyErr_Format(m, as, B+10539, g)
		a = m.M
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = m.G11
	if C == au {
		goto x
	}
	av = m.G13
	if C != av {
		goto y
	}
x:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		E = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	E = 0
z:
	t = 0
	b = h
	k = E
	goto f
y:
	l = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if l == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aw)+112))
	if F != 0 {
		t = -1
		b = l
		k = F
		goto f
	}
	p = 0
	q = l
	goto j
A:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ab {
		ac = z
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ab + 1
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = aK
B:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	A = ac
	goto i
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
m:
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		r = Q
		goto c
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	r = S
	goto c
s:
	L = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if L != 0 {
		y = d
		T = L
		goto u
	}
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto e
	}
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = Fn4694(m, N, aD)
	a = m.M
	if aE != 0 {
		goto C
	}
	i = 0
	j = b
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
	x = w
	goto l
t:
	if H <= d {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		x = v
		goto l
	}
	K = J
	w = v
	goto k
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
v:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if W == 0 {
		X = m.G1
		*(*int32)(unsafe.Add(a, uint32(g)+16)) = X + 21381
		aH = m.G17
		aI = *(*int32)(unsafe.Add(a, uint32(aH)))
		aJ = m.Env.PyErr_Format(m, aI, X+67619, g+16)
		a = m.M
		i = e
		j = b
		goto b
	}
	Y = m.Env.PySequence_Contains(m, W, e)
	a = m.M
	if Y < 0 {
		i = e
		j = b
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if Y != 1 {
		d = y
		goto r
	}
	goto A
q:
	aj = 0
	Fn4949(m, aj)
	a = m.M
	ak = m.G1
	Fn4659(m, ak+37159, 1089, ak+1823)
	a = m.M
	r = aj
	goto c
}
func Fn5065(m *base.Module) int32 {
	a := m.M
	var D, b, p, d, g, E, F, G, H, I, q, f, J, K, L, N int32
	var O, P, r, h, Q, R, S, T, U, s, i, V, W, X, Y, Z int32
	var t, j, aa, ab, ac, ad, ae, u, k, af, ag, ah, ai, aj, v, e int32
	var ak, al, am, an, ao, ap, aq, ar, w, c, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, x, y, z, n, A, o, B, C, l int32
	var aR, aS int64
	D = m.G0
	b = D - 144
	m.G0 = b
	p = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		l = p
		goto b
	}
	g = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	q = Fn5079(m, b+28, b+32, G, H, I, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44]))) = q
	if q == 0 {
		goto a
	}
	f = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	r = Fn5079(m, b+24, b+32, N, O, P, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	s = Fn5079(m, b+20, b+32, S, T, U, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54]))) = s
	if s == 0 {
		goto a
	}
	i = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	t = Fn5079(m, b+16, b+32, X, Y, Z, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58]))) = t
	if t == 0 {
		goto a
	}
	j = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41])))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	u = Fn5079(m, b+12, b+32, ac, ad, ae, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61]))) = u
	if u == 0 {
		goto a
	}
	k = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41])))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	v = Fn5079(m, b+8, b+32, ah, ai, aj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64]))) = v
	if v == 0 {
		goto a
	}
	e = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	am = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	w = Fn5079(m, b+4, b+32, ap, aq, ar, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72]))) = w
	if w == 0 {
		goto a
	}
	c = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	aR = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aR
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	aS = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(aS, int64(32))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	x = Fn5079(m, b, b+32, aP, aO, aN, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))) = x
	if x == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		l = 0
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	n = 0
	if z == n {
		C = n
		goto c
	}
	l = n
b:
	m.G0 = b + 144
	return l
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = C
	goto b
a:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		l = p
		goto b
	}
	o = -1
	B = A + o
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		l = o
		goto b
	}
	C = o
	goto c
}
func Fn5294(m *base.Module) int32 {
	a := m.M
	var F, b, q, c, d, G, H, I, J, K, L, N, O, r, h, P int32
	var Q, R, S, T, U, V, s, e, W, X, Y, Z, aa, ab, ac, ad int32
	var t, l, ae, af, ag, ah, ai, u, k, aj, ak, al, am, an, ao, v int32
	var i, ap, aq, ar, as, at, au, av, w, f, aw, ax, ay, az, aA, aB int32
	var aC, aD, x, j, aE, aF, aG, aH, aI, aJ, aK, y, g, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, z, A, B, o, C, p, D, E, n int32
	F = m.G0
	b = F - 64
	m.G0 = b
	q = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		n = q
		goto b
	}
	d = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	r = Fn5308(m, b+44, b+48, L, N, O, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	s = Fn5308(m, b+40, b+48, T, U, V, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112]))) = s
	if s == 0 {
		goto a
	}
	e = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	t = Fn5308(m, b+36, b+48, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118]))) = t
	if t == 0 {
		goto a
	}
	l = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113])))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[120])))
	u = Fn5308(m, b+32, b+48, ag, ah, ai, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[121]))) = u
	if u == 0 {
		goto a
	}
	k = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	v = Fn5308(m, b+28, b+48, am, an, ao, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126]))) = v
	if v == 0 {
		goto a
	}
	i = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	w = Fn5308(m, b+24, b+48, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132]))) = w
	if w == 0 {
		goto a
	}
	f = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	x = Fn5308(m, b+20, b+48, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136]))) = x
	if x == 0 {
		goto a
	}
	j = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138])))
	y = Fn5308(m, b+16, b+48, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139]))) = y
	if y == 0 {
		goto a
	}
	g = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	z = Fn5308(m, b+12, b+48, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141]))) = z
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
	m.G0 = b + 64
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
func Fn5296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, I, b, g, l, J, n, o, h, p, q, r, i, s, t, K int32
	var j, e, c, u, L, v, w, x, y, z, A, k, B, C, d, D int32
	var E, F, G, f int32
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[142])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, J)
	a = m.M
	if n != 0 {
		goto h
	}
	o = 6
i:
	if n == -1 {
		goto j
	}
	h = o
k:
	if h == 0 {
		goto l
	}
	switch h + -5 {
	default:
	case 1:
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q <= 1073741823 {
		goto n
	}
	return 0
a:
	return f
e:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	f = G
	goto a
b:
	j = 0
	e = m.Env.PyFrozenDict_New(m, j)
	a = m.M
	if e == j {
		f = j
		goto a
	}
	c = m.Env.PyList_New(m, l2)
	a = m.M
	if c != 0 {
		goto o
	}
	d = 0
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		f = d
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		f = d
		goto a
	}
	F = e
	G = d
	goto e
f:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto b
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
p:
	return b
l:
	p = l + -1
	if p != 0 {
		g = g + 4
		l = p
		goto g
	}
	goto p
h:
	o = 0
	goto i
j:
	h = 5
	goto k
n:
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	i = 0
	if r == i {
		F = b
		G = i
		goto e
	}
	f = i
	goto a
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, L, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
s:
	if l2 == 2 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
d:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, I, e, c, int32(0))
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		d = k
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		d = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto c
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
	Fn5720(m, am+37159, d, am+1906)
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
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ae + 25834
	aH = m.G17
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, ae+67619, h+16)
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
	m.Env.PyErr_SetString(m, as, aq+38801)
	a = m.M
	c = u
	d = E
	goto a
t:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		F = m.G1
		*(*int32)(unsafe.Add(a, uint32(h))) = F + 98326
		at = m.G43
		au = *(*int32)(unsafe.Add(a, uint32(at)))
		av = m.Env.PyErr_Format(m, au, F+10539, h)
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
func Fn5852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, c, ab, t, d, ac, u, ad, ae, af, v, b, o, w, p, x int32
	var ag, y, ah, q, z, ai, aj, A, ak, r, B, al, am, C, h, s int32
	var g, D, E, an, ao, F, ap, aq, ar, as, i, G, H, at, j, I int32
	var au, av, aw, J, ax, ay, K, az, aA, aB, e, aC, L, N, O, P int32
	var aD, Q, aE, R, aF, S, aG, aH, T, U, V, W, X, k, l, n int32
	var aI, Y, f, Z int32
	_, _, _ = af, as, aw
	aa = m.G0
	c = aa - 48
	m.G0 = c
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ab != 0 {
		Z = 0
		goto j
	}
	t = 0
	if l2 != 0 {
		goto k
	}
	o = 511
e:
	w = 0
	k = w
	l = o
	n = w
b:
	Fn5701(m, k)
	a = m.M
	Fn5701(m, n)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aI == 0 {
		f = t
		goto a
	}
	Y = m.G1
	Fn5830(m)
	a = m.M
	Fn5720(m, Y+37159, l, Y+1906)
	a = m.M
	f = t
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5731(m, l0)
	a = m.M
	Z = f
j:
	m.G0 = c + 48
	return Z
l:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < x {
		y = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = x + 1
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = ag
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	ah = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[143])))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		A = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[143])))
	A = aj
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	ak = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[144])))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		C = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[144])))
	C = am
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
	if h == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	s = 16
p:
	g = *(*int32)(unsafe.Add(a, uint32(b+s)))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
q:
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = m.G33
	if E == an {
		goto f
	}
	ao = m.G5
	if g == ao {
		goto f
	}
	F = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F + 29334
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ap
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, F+28825, c+32)
	a = m.M
	k = g
	l = v
	n = b
	goto b
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ac == 0 {
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = u + 98326
		ad = m.G43
		ae = *(*int32)(unsafe.Add(a, uint32(ad)))
		af = m.Env.PyErr_Format(m, ae, u+10539, c)
		a = m.M
		o = 512
		goto e
	}
	v = 512
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b != 0 {
		goto l
	}
	o = v
	goto e
r:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
g:
	V = m.G14
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		f = V
		goto a
	}
	X = m.G14
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	f = X
	goto a
h:
	aD = m.G26
	Q = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < Q {
		goto s
	}
	aE = m.G26
	*(*int32)(unsafe.Add(a, uint32(aE))) = Q + 1
s:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	aF = m.G26
	if 1073741823 < R {
		f = aF
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	aG = m.G26
	if S != 0 {
		f = aG
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aH = m.G26
	f = aH
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	if i == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if j != 0 {
		goto t
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I + 49320
	au = m.G17
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, I+67619, c+16)
	a = m.M
u:
	k = 0
	l = 511
	n = b
	goto b
v:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = m.Env.PySequence_Contains(m, e, aC)
	a = m.M
	if 0 <= L {
		goto w
	}
	k = e
	l = 511
	n = b
	goto b
t:
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ax = m.G9
	ay = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[145])))
	if J == ax {
		goto x
	}
	az = m.G10
	if J != az {
		goto y
	}
x:
	aA = Fn5833(m, j, K)
	a = m.M
	e = aA
z:
	if e != 0 {
		goto v
	}
	goto u
y:
	aB = m.Env.PyObject_GetItem(m, j, K)
	a = m.M
	e = aB
	goto z
w:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if L == 1 {
		goto h
	}
	P = s + 4
	if P == 28 {
		goto r
	}
	s = P
	goto p
	goto h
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
	ao = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[147])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 20334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 29060
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, e+106516, b)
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
	Fn6104(m, T+20303, 17, T+2023)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 20334
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 29060
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, h+106516, b+32)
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
	W = Fn6148(m, l3, l1+l2<<2, b+64, b+80, l2, n, V+20334)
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
func Fn6238(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, d, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, c, bl, e, bm, bn, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(28))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	k = m.G5
	l = m.Env.PyDict_SetItem(m, b, j, k)
	a = m.M
	if l < 0 {
		goto a
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[149])))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	r = m.Env.PyDict_SetItem(m, b, o, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[150])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[151])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[152])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[153])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[154])))
	K = m.G5
	L = m.Env.PyDict_SetItem(m, b, J, K)
	a = m.M
	if L < 0 {
		goto a
	}
	d = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[157])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[158])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[159])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[160])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[161])))
	ai = m.G5
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[162])))
	am = m.G5
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[163])))
	aq = m.G5
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[164])))
	au = m.G26
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[165])))
	ay = m.G14
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[166])))
	aC = m.G14
	aD = m.Env.PyDict_SetItem(m, b, aB, aC)
	a = m.M
	if aD < 0 {
		goto a
	}
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[167])))
	aG = m.G14
	aH = m.Env.PyDict_SetItem(m, b, aF, aG)
	a = m.M
	if aH < 0 {
		goto a
	}
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[168])))
	aK = m.G26
	aL = m.Env.PyDict_SetItem(m, b, aJ, aK)
	a = m.M
	if aL < 0 {
		goto a
	}
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[169])))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aQ = m.Env.PyDict_SetItem(m, b, aN, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[170])))
	aT = m.G5
	aU = m.Env.PyDict_SetItem(m, b, aS, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[171])))
	aX = m.G5
	aY = m.Env.PyDict_SetItem(m, b, aW, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[172])))
	a1 = m.G5
	a2 = m.Env.PyDict_SetItem(m, b, a0, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[173])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	a7 = m.Env.PyDict_SetItem(m, b, a4, a6)
	a = m.M
	if a7 < 0 {
		goto a
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[174])))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	bc = m.Env.PyDict_SetItem(m, b, a9, bb)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[175])))
	bf = m.G5
	bg = m.Env.PyDict_SetItem(m, b, be, bf)
	a = m.M
	if bg < 0 {
		goto a
	}
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[176])))
	bj = m.G5
	bk = m.Env.PyDict_SetItem(m, b, bi, bj)
	a = m.M
	if bk < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	bl = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e {
		goto c
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bn
	return c
b:
	h = m.G1
	Fn6255(m, h+87896, 1085, h+2714)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn6239(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, c, bh, e, bi, bj, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(27))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
	q = m.G5
	r = m.Env.PyDict_SetItem(m, b, p, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[152])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[153])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[154])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[157])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[158])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[159])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[160])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[161])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[162])))
	ai = m.G5
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[163])))
	am = m.G5
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[164])))
	aq = m.G26
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[165])))
	au = m.G14
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[166])))
	ay = m.G14
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[167])))
	aC = m.G14
	aD = m.Env.PyDict_SetItem(m, b, aB, aC)
	a = m.M
	if aD < 0 {
		goto a
	}
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[168])))
	aG = m.G26
	aH = m.Env.PyDict_SetItem(m, b, aF, aG)
	a = m.M
	if aH < 0 {
		goto a
	}
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[169])))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aM = m.Env.PyDict_SetItem(m, b, aJ, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[170])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[171])))
	aT = m.G5
	aU = m.Env.PyDict_SetItem(m, b, aS, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[172])))
	aX = m.G5
	aY = m.Env.PyDict_SetItem(m, b, aW, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[173])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[174])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[176])))
	bb = m.G5
	bc = m.Env.PyDict_SetItem(m, b, ba, bb)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[177])))
	bf = m.G5
	bg = m.Env.PyDict_SetItem(m, b, be, bf)
	a = m.M
	if bg < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	bh = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e {
		goto c
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bj
	return c
b:
	h = m.G1
	Fn6255(m, h+87896, 1292, h+2714)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn6244(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, c, bh, e, bi, bj, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(27))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
	q = m.G5
	r = m.Env.PyDict_SetItem(m, b, p, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[152])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[153])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[154])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[157])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[158])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[160])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[161])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[162])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[163])))
	ai = m.G5
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[164])))
	am = m.G26
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[165])))
	aq = m.G14
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[166])))
	au = m.G14
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[167])))
	ay = m.G14
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[168])))
	aC = m.G26
	aD = m.Env.PyDict_SetItem(m, b, aB, aC)
	a = m.M
	if aD < 0 {
		goto a
	}
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[169])))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aI = m.Env.PyDict_SetItem(m, b, aF, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[159])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[178])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[171])))
	aT = m.G5
	aU = m.Env.PyDict_SetItem(m, b, aS, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[172])))
	aX = m.G5
	aY = m.Env.PyDict_SetItem(m, b, aW, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[173])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[174])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[176])))
	bb = m.G5
	bc = m.Env.PyDict_SetItem(m, b, ba, bb)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[177])))
	bf = m.G5
	bg = m.Env.PyDict_SetItem(m, b, be, bf)
	a = m.M
	if bg < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	bh = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e {
		goto c
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bj
	return c
b:
	h = m.G1
	Fn6255(m, h+87896, 3401, h+2714)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn6419(m *base.Module, l0 int32) {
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
	if ah != af+3416 {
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
	s = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[179])))
	if 7 < s {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if ak != 72 {
		goto s
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[179]))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(ab+960100+s<<2)+uint32(_consts[180]))) = l0
	return
r:
	return
s:
	al = *(*int32)(unsafe.Add(a, uint32(aa)+160))
	m.T0[al].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto r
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
	s = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[181])))
	if 7 < s {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if ak != 72 {
		goto s
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[181]))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(ab+960100+s<<2)+uint32(_consts[182]))) = l0
	return
r:
	return
s:
	al = *(*int32)(unsafe.Add(a, uint32(aa)+160))
	m.T0[al].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto r
}
func Fn6825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, o, U, p, q, u, r, V, W, v, X, w, Y, x, c int32
	var Z, d, e, s, aa, ab, ac, ad, g, ae, af, ag, h, ah, ai, aj int32
	var f, t, y, z, A, B, C, D, E, F, G, H, ak, al, am, an int32
	var ao, i, I, J, j, K, L, k, N, O, l, P, Q, R, n int32
	var S, ap, aq int64
	_, _, _, _ = ad, ag, aj, ao
	T = m.G0
	b = T - 144
	m.G0 = b
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	o = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	ap = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	if l3 == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g + 61987
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g + 107136
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, g+106516, b+16)
	a = m.M
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if j == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if k == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if l == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	R = m.G1
	Fn6255(m, R+61948, 1593, R+2714)
	a = m.M
	n = 0
f:
	m.G0 = b + 144
	return n
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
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
j:
	H = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 61987
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, H+96628, b+80)
	a = m.M
	goto a
o:
	f = *(*int32)(unsafe.Add(a, uint32(b)+128))
	t = Fn6826(m, f, d, e, c)
	a = m.M
	if f == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto k
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto l
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		n = t
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		n = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = t
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h + 61987
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h + 107136
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, h+106516, b+48)
	a = m.M
	goto a
h:
	if l2 != 1 {
		goto n
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 61987
	aa = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, s+96628, b)
	a = m.M
	goto a
i:
	r = 0
	V = m.G1
	W = Fn6687(m, l3, l1+l2<<2, b+96, r, b+128, l2, p, V+61987, r)
	a = m.M
	if W < r {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if v != 0 {
		c = v
		goto q
	}
	X = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < w {
		goto r
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = w + 1
r:
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	c = x
q:
	if l2 != 0 {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if Z == 0 {
		goto p
	}
s:
	d = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d != 0 {
		goto t
	}
	G = b + 96 | 4
	goto j
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = u + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	goto i
t:
	e = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if e != 0 {
		goto o
	}
	G = b + 96 | 8
	goto j
}
func Fn7847(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[187])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 58079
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
	ak = Fn7863(m, e)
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
	an = Fn7851(m, l0, H, l1, I)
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
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[187])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 11390
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 58107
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
	ad = 11422
	goto t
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
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[187])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G34
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto r
	}
	G = 58079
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
	G = 58107
	goto s
f:
	Fn7865(m, l1, l2, l3)
	a = m.M
	goto z
y:
	ac = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[188])))
	if D == aT {
		goto B
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[187])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[189])))
	if D == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn7857(m, aX, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		g = ae
		goto e
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[190])))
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
func Fn7863(m *base.Module, l0 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[188])))
	if h != w {
		y = m.G1
		z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[187])))
		if h != z {
			B = m.G1
			C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[189])))
			if h != C {
				E = m.G1
				F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[191])))
				G = m.Env.PyObject_GetOptionalAttr(m, l0, F, b+8)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if d != 0 {
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
					n = Fn7829(m, d, b+8|4, -2147483648)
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
				e = Fn7847(m, D, b+8)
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
			A = Fn7847(m, l0, b+4)
			a = m.M
			c = A
		}
	} else {
		x = Fn7847(m, l0, b+4)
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
func Fn8176(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[192])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 58079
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
	ak = Fn8192(m, e)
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
	an = Fn8180(m, l0, H, l1, I)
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
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[192])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 11390
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 58107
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
	ad = 11422
	goto t
}
func Fn8186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, az, aA, F, aB, aC, aD, aE, G, c, H, aF, d, aG, aH int32
	var aI, aJ, I, aK, J, r, K, s, t, L, N, u, O, aL, h, P int32
	var v, w, Q, aM, R, x, f, aN, aO, aP, n, y, S, z, T, aQ int32
	var U, A, V, aR, W, i, B, aS, C, aT, X, Y, Z, o, aa, ab int32
	var ac, D, aU, aV, ad, aW, aX, aY, ae, aZ, a0, a1, j, af, ag, a2 int32
	var ah, ai, aj, p, ak, al, g, am, an, a3, E, q, ao, ap, a4, a5 int32
	var k, aq, ar, as, at, au, av, l, aw, ax, e int32
	_, _ = a1, a5
	ay = m.G0
	b = ay - 32
	m.G0 = b
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aA)
	if az == 0 {
		goto q
	}
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[192])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = m.G34
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aC == aB {
		goto r
	}
	G = 58079
s:
	m.Env.PyErr_SetString(m, aE, F+G)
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
	aF = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aF)))
	if l1 == d {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if -1 < aH {
		goto g
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aI&64 == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aJ)+84))
	if -1 < I {
		goto k
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aK&64 == 0 {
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
	aT = Fn8192(m, c)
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
	if 0 <= aT {
		goto f
	}
z:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	aw = Fn8180(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if aw != 1 {
		goto A
	}
	e = ax
	goto a
r:
	G = 58107
	goto s
f:
	Fn8194(m, l1, l2, l3)
	a = m.M
	goto z
y:
	ac = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[193])))
	if D == aU {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[192])))
	if D != aV {
		goto C
	}
B:
	ad = Fn8186(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	g = ad
e:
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
	if g == 0 {
		goto D
	}
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a3)
	e = g
	goto a
g:
	aS = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aS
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
	aL = m.G23
	h = base.B2i32(d == aL)
	goto b
E:
	w = d + 16
	Q = v
I:
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aM {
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
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	if -1 < aO {
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aP&64 == 0 {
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
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aQ == f {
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
	aR = m.G23
	if f == aR {
		i = n
		goto d
	}
	goto c
Q:
	Fn8181(m, l0)
	a = m.M
	goto f
C:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[194])))
	if D == aX {
		aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn8186(m, aY, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		g = ae
		goto e
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[195])))
	a1 = m.Env.PyObject_GetOptionalAttr(m, c, a0, b)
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
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto Q
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ah)
	e = ah
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto S
	}
	ai = 1
T:
	aj = 0
	p = Fn8154(m, j, b|4, ai+base.B2i32(l3 != aj)|-2147483648, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		g = p
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	a4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a5 = Fn8193(m, a4, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = 0
	ar = Fn8180(m, l0, k, b+28, aq)
	a = m.M
	if k == aq {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ar == 1 {
		e = av
		goto a
	}
	Fn8184(m, ar, av, 0)
	a = m.M
	e = au
	goto a
A:
	Fn8184(m, aw, ax, 0)
	a = m.M
	e = l
	goto a
}
func Fn8192(m *base.Module, l0 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[193])))
	if h != x {
		z = m.G1
		A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[192])))
		if h != A {
			C = m.G1
			D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[194])))
			if h != D {
				F = m.G1
				G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[196])))
				H = m.Env.PyObject_GetOptionalAttr(m, l0, G, b+8)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if d != 0 {
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
					n = 0
					o = Fn8154(m, d, b+8|4, -2147483648, n)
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
				e = Fn8176(m, E, b+8)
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
			B = Fn8176(m, l0, b+4)
			a = m.M
			c = B
		}
	} else {
		y = Fn8176(m, l0, b+4)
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
func Fn9078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, S, b, T, q, r, v, s, U, V, e, i, W, X, Y, j int32
	var w, c, Z, x, aa, y, ab, k, ac, ad, ae, z, A, af, f, B int32
	var C, ag, ah, g, D, ai, aj, d, E, F, l, ak, G, al, H, am int32
	var an, I, n, J, ao, K, ap, L, aq, ar, t, N, h, O, o, P int32
	var Q, R, p int32
	var as int64
	_, _ = Y, ae
	u = 0
	S = m.G0
	b = S - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	T = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 81697
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 107136
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+106516, b)
	a = m.M
a:
	R = m.G1
	Fn8862(m, R+81601, 284, R+1770)
	a = m.M
	p = 0
d:
	m.G0 = b + 64
	return p
h:
	if f != 0 {
		goto m
	}
	h = 285
b:
	O = m.G1
	Fn8862(m, O+81601, h, O+1770)
	a = m.M
	o = 0
n:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		p = o
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		p = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = o
	goto d
o:
	af = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	f = af
	goto h
p:
	if e == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	Z = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[198])))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	if y == 0 {
		goto o
	}
	ab = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	f = ab
	goto h
f:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
	c = j
	goto c
g:
	s = 0
	U = m.G1
	V = Fn9023(m, l3, l1+l2<<2, b+56, s, b+52, l2, q, U+81697, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if V < s {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 81697
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107136
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, i+106516, b+32)
	a = m.M
	goto a
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = v + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto g
m:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	ag = m.G5
	if f != ag {
		goto e
	}
	ah = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[199])))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, aj, b+56, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	l = 286
	if d == 0 {
		h = l
		goto b
	}
	ak = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[198])))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(al)+76))
	if H == 0 {
		goto s
	}
	am = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, c, G, d)
	a = m.M
	I = am
t:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if I < 0 {
		goto u
	}
	if 1073741823 < n {
		goto e
	}
	J = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	ao = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[198])))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if L == 0 {
		goto v
	}
	aq = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	t = aq
w:
	if t != 0 {
		o = t
		goto n
	}
	h = 287
	goto b
u:
	if 1073741823 < n {
		h = l
		goto b
	}
	N = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		h = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = l
	goto b
s:
	an = m.Env.PyObject_SetAttr(m, c, G, d)
	a = m.M
	I = an
	goto t
v:
	ar = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	t = ar
	goto w
}
func Fn9107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, X, b, Y, s, t, z, u, Z, aa, e, l, ab, ac, ad, n int32
	var A, h, B, c, C, ae, v, af, i, D, E, ag, ah, ai, F, d int32
	var G, o, H, aj, I, ak, J, al, am, j, K, L, N, O, w, P int32
	var g, Q, an, p, x, R, f, q, S, T, U, V, r, ao, ap, aq int32
	var W, k int32
	var ar int64
	_, _ = ad, aq
	y = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	Y = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	if l3 == y {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 54072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107136
	ao = m.G16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, r+106516, b)
	a = m.M
a:
	W = m.G1
	Fn8862(m, W+54062, 500, W+1770)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
n:
	if e == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
o:
	c = h
e:
	C = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[202])))
	v = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203])))
	af = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ae, v, af)
	a = m.M
	if i == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		d = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = D + 1
	d = i
i:
	G = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if G == -1 {
		goto q
	}
	if 1073741823 < o {
		goto j
	}
	H = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if G == 0 {
		goto r
	}
	aj = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[204])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if J == 0 {
		goto s
	}
	al = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	j = al
t:
	if j != 0 {
		goto u
	}
	g = 502
b:
	Q = m.G1
	Fn8862(m, Q+54062, g, Q+1770)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	p = 0
	x = an
v:
	if 1073741823 < x {
		f = p
		goto f
	}
	R = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		k = f
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	h = n
	goto d
h:
	u = 0
	Z = m.G1
	aa = Fn9023(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, Z+54072, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa < u {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 54072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107136
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, l+106516, b+32)
	a = m.M
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto h
q:
	w = 501
	if 1073741823 < o {
		g = w
		goto b
	}
	P = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		g = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = w
	goto b
r:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N <= 1073741823 {
		goto y
	}
	f = c
	goto f
p:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto k
	}
	ag = m.G20
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_GivenExceptionMatches(m, E, ah)
	a = m.M
	if ai != 0 {
		goto z
	}
	g = 501
	goto b
k:
	F = Fn8860(m, v)
	a = m.M
	if F != 0 {
		d = F
		goto i
	}
	g = 501
	goto b
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
s:
	am = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	j = am
	goto t
u:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		c = j
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		c = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = j
	goto e
y:
	O = N + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	p = c
	x = O
	goto v
}
func Fn9110(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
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
	ak = m.G27
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G27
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
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 15659
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+106916, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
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
	aw = m.G39
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G39
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G39
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G39
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 15659
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+106916, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G25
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
	aq = m.G27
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
func Fn9121(m *base.Module, l0 int32, l1 int32) int32 {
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
	at = Fn9123(m, l0, l1)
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
	az = Fn9125(m, l0, l1)
	a = m.M
	return az
C:
	au = m.G38
	if F != au {
		goto c
	}
	av = Fn9124(m, l0, l1)
	a = m.M
	return av
F:
	aA = m.G42
	if G != aA {
		goto c
	}
	aB = Fn9126(m, l0, l1)
	a = m.M
	return aB
k:
	H = 0 - i
	goto l
}
func Fn9540(m *base.Module, l0 int32) int32 {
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
	v = m.Env.PyObject_GetAttrString(m, l0, aj+94677)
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
	l = m.Env.PyObject_GetAttrString(m, l0, an+87318)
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
	m.Env.PyErr_SetString(m, at, ar+94633)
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
	aJ = m.G19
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
	aG = m.G9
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[205])))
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
func Fn10302(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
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
	ak = m.G27
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G27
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
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+106916, c)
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
	aw = m.G39
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G39
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G39
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G39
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
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+106916, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G25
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
	aq = m.G27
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
func Fn10453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, w, V, i, x, p, y, q, z, W, X, r, A, s, B int32
	var j, Y, Z, aa, ab, ac, C, t, u, D, ad, E, F, v, e, f int32
	var ae, af, ag, ah, G, c, d, H, I, J, k, K, L, N, O, g int32
	var l, ai, aj, ak, n, P, Q, o, R, S, T, h int32
	var al int64
	_, _ = aa, ak
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	al = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 73291
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 29060
	Y = m.G16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+106516, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	T = m.G1
	Fn10311(m, T+73228, 495, T+2132)
	a = m.M
	h = 0
d:
	m.G0 = b + 80
	return h
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 73291
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29060
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+106516, b+32)
	a = m.M
	goto b
n:
	g = e + 2
	goto a
o:
	g = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d != 0 {
		goto p
	}
	H = m.G1
	Fn10311(m, H+73228, 502, H+2132)
	a = m.M
q:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if c == 0 {
		h = d
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		h = d
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		h = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = d
	goto d
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto r
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
s:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if ad == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto s
	}
	v = E
r:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = v
	f = b + 72 + v<<2
t:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if ae == 0 {
		g = e
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if af != 0 {
		goto u
	}
	g = e + 1
	goto a
k:
	ab = m.G1
	ac = Fn10403(m, l3, x, b+56, b+72, l2, i, ab+73291)
	a = m.M
	if ac < 0 {
		goto b
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	W = m.G1
	X = Fn10403(m, l3, x, b+56, b+72, l2, i, W+73291)
	a = m.M
	if X < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
u:
	ag = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ag == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ah == 0 {
		goto o
	}
	G = e + 4
	if G != 2 {
		e = G
		f = f + 16
		goto t
	}
	goto e
p:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	goto q
}
func Fn10702(m *base.Module) int32 {
	a := m.M
	var B, b, l, C, n, D, o, E, F, G, H, I, J, e, K, p int32
	var L, q, N, O, P, Q, R, S, f, T, r, U, s, V, W, X int32
	var Y, Z, aa, g, ab, t, ac, u, ad, ae, af, ag, ah, ai, h, aj int32
	var v, ak, w, al, am, an, ao, ap, aq, i, ar, x, as, y, at, au int32
	var av, aw, ax, ay, j, az, z, aA, A, aB, aC, aD, aE, aF, aG, c int32
	var k, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = D, I, L, R, U, Z, ac, ah, ak, ap, as, ax, aA, aF
	B = m.G0
	b = B - 112
	m.G0 = b
	l = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[208])))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[209])))
	D = m.Env.PyObject_GetOptionalAttr(m, C, n, b+108)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210]))) = o
		K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
		p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
		L = m.Env.PyObject_GetOptionalAttr(m, K, p, b+108)
		a = m.M
		q = *(*int32)(unsafe.Add(a, uint32(b)+108))
		if q != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212]))) = q
			T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
			r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213])))
			U = m.Env.PyObject_GetOptionalAttr(m, T, r, b+108)
			a = m.M
			s = *(*int32)(unsafe.Add(a, uint32(b)+108))
			if s != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[214]))) = s
				ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[208])))
				t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215])))
				ac = m.Env.PyObject_GetOptionalAttr(m, ab, t, b+108)
				a = m.M
				u = *(*int32)(unsafe.Add(a, uint32(b)+108))
				if u != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216]))) = u
					aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
					v = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
					ak = m.Env.PyObject_GetOptionalAttr(m, aj, v, b+108)
					a = m.M
					w = *(*int32)(unsafe.Add(a, uint32(b)+108))
					if w != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[218]))) = w
						ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[208])))
						x = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[219])))
						as = m.Env.PyObject_GetOptionalAttr(m, ar, x, b+108)
						a = m.M
						y = *(*int32)(unsafe.Add(a, uint32(b)+108))
						if y != 0 {
							j = m.G1
							*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[220]))) = y
							az = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[208])))
							z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[221])))
							aA = m.Env.PyObject_GetOptionalAttr(m, az, z, b+108)
							a = m.M
							A = *(*int32)(unsafe.Add(a, uint32(b)+108))
							if A != 0 {
								c = m.G1
								k = m.G9
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222]))) = k
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[223]))) = k
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[224]))) = k
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225]))) = A
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[226]))) = c + 1020488
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[227]))) = c + 1020220
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228]))) = c + 1019956
								d = 0
							} else {
								aB = m.Env.PyErr_Occurred(m)
								a = m.M
								if aB != 0 {
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
									aC = m.G1
									aD = m.G17
									aE = *(*int32)(unsafe.Add(a, uint32(aD)))
									aF = m.Env.PyErr_Format(m, aE, aC+77550, b+96)
									a = m.M
								}
								aG = m.G1
								*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[225]))) = 0
								d = -1
							}
						} else {
							at = m.Env.PyErr_Occurred(m)
							a = m.M
							if at != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
								au = m.G1
								av = m.G17
								aw = *(*int32)(unsafe.Add(a, uint32(av)))
								ax = m.Env.PyErr_Format(m, aw, au+77550, b+80)
								a = m.M
							}
							ay = m.G1
							*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[220]))) = 0
							d = -1
						}
					} else {
						al = m.Env.PyErr_Occurred(m)
						a = m.M
						if al != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
							am = m.G1
							an = m.G17
							ao = *(*int32)(unsafe.Add(a, uint32(an)))
							ap = m.Env.PyErr_Format(m, ao, am+77550, b+64)
							a = m.M
						}
						aq = m.G1
						*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[218]))) = 0
						d = -1
					}
				} else {
					ad = m.Env.PyErr_Occurred(m)
					a = m.M
					if ad != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
						ae = m.G1
						af = m.G17
						ag = *(*int32)(unsafe.Add(a, uint32(af)))
						ah = m.Env.PyErr_Format(m, ag, ae+77550, b+48)
						a = m.M
					}
					ai = m.G1
					*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[216]))) = 0
					d = -1
				}
			} else {
				V = m.Env.PyErr_Occurred(m)
				a = m.M
				if V != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
					W = m.G1
					X = m.G17
					Y = *(*int32)(unsafe.Add(a, uint32(X)))
					Z = m.Env.PyErr_Format(m, Y, W+77550, b+32)
					a = m.M
				}
				aa = m.G1
				*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[214]))) = 0
				d = -1
			}
		} else {
			N = m.Env.PyErr_Occurred(m)
			a = m.M
			if N != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
				O = m.G1
				P = m.G17
				Q = *(*int32)(unsafe.Add(a, uint32(P)))
				R = m.Env.PyErr_Format(m, Q, O+77550, b+16)
				a = m.M
			}
			S = m.G1
			*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[212]))) = 0
			d = -1
		}
	} else {
		E = m.Env.PyErr_Occurred(m)
		a = m.M
		if E != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			F = m.G1
			G = m.G17
			H = *(*int32)(unsafe.Add(a, uint32(G)))
			I = m.Env.PyErr_Format(m, H, F+77550, b)
			a = m.M
		}
		J = m.G1
		*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[210]))) = 0
		d = -1
	}
	m.G0 = b + 112
	return d
}
func Fn10947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	an = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[229])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 76368
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 107136
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, j+106516, b)
	a = m.M
a:
	P = m.G1
	Fn10742(m, P+76339, 135, P+3421)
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
	Fn10742(m, N+76339, 137, N+3421)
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
	T = Fn10931(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, S+76368, q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 76368
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 107136
	U = m.G16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, h+106516, b+32)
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
	ae = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[231])))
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
	Fn10742(m, L+76339, 137, L+3421)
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
func Fn10987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10753(m, l0)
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
	Fn10943(m)
	a = m.M
	Fn10742(m, aq+37159, 363, aq+3421)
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af + 8040
	aK = m.G17
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, af+67619, c+16)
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
	aI = Fn10765(m, S, aH)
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
	m.Env.PyErr_SetString(m, aw, au+38801)
	a = m.M
	goto a
w:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		F = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = F + 98326
		ax = m.G43
		ay = *(*int32)(unsafe.Add(a, uint32(ax)))
		az = m.Env.PyErr_Format(m, ay, F+10539, c)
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[232])))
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
func Fn11006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, f, v, aj, q, ak, g, w, x, al, am, an, y, c, ao, z int32
	var ap, A, aq, ar, b, n, B, C, o, D, as, E, F, d, at, au int32
	var G, H, I, J, K, L, e, N, av, h, aw, ax, ay, az, aA, i int32
	var O, P, Q, R, aB, S, T, p, r, aC, j, U, V, W, X, Y int32
	var aD, aE, Z, aa, ab, s, ac, ad, t, ae, af, k, ag, ah, l int32
	var u int64
	_ = at
	ai = m.G0
	f = ai - 16
	m.G0 = f
	v = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[233])))
	q = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[234])))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aj, q, ak)
	a = m.M
	if g == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
	c = g
d:
	ao = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[235])))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if A == 0 {
		goto p
	}
	aq = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	b = aq
q:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto r
	}
	if 1073741823 < n {
		goto e
	}
	B = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	C = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[236])))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[237])))
	if D < 1 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if as != 28 {
		goto f
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[237]))) = F
	d = *(*int32)(unsafe.Add(a, uint32(E+1017588+F<<2)+3796))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(d))) = u
	at = m.Env.PyObject_Init(m, d, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	e = d
s:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 1
t:
	av = m.G2
	h = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[239])))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[241])))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[242])))
	i = Fn10942(m, aw, av+6100, ax, e, ay, az, aA)
	a = m.M
	if i == 0 {
		j = e
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	S = f + 8
	T = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[214])))
	r = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[243])))
	if r != aC {
		goto u
	}
	Z = 24
v:
	aa = *(*int32)(unsafe.Add(a, uint32(p+Z)))
	if aa == 0 {
		goto i
	}
	ab = 0
	s = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, S, -2147483646, ab)
	a = m.M
	if s == ab {
		ae = s
		goto j
	}
	k = s
k:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		l = k
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		l = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = k
b:
	m.G0 = f + 16
	return l
j:
	af = m.G1
	Fn10742(m, af+18977, 519, af+3421)
	a = m.M
	k = ae
	goto k
i:
	t = m.Env.PyObject_VectorcallDict(m, p, S, int32(-2147483646), int32(0))
	a = m.M
	if t != 0 {
		k = t
		goto k
	}
	ae = t
	goto j
a:
	ad = m.G1
	Fn10742(m, ad+18977, 517, ad+3421)
	a = m.M
	l = 0
	goto b
l:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto a
u:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+85)))
	if aD&8 == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)+28))
	Z = aE
	goto v
c:
	U = m.G1
	Fn10742(m, U+34240, 517, U+3421)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y == 0 {
		ac = b
		goto l
	}
	goto a
n:
	L = m.G1
	Fn10742(m, L+18977, 517, L+3421)
	a = m.M
	l = 0
	goto b
o:
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == 0 {
		goto w
	}
	al = m.G20
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_GivenExceptionMatches(m, x, am)
	a = m.M
	if an == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	y = Fn10749(m, q)
	a = m.M
	if y == 0 {
		goto n
	}
	c = y
	goto d
p:
	ar = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	b = ar
	goto q
r:
	if 1073741823 < n {
		goto a
	}
	K = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto a
	}
	ac = c
	goto l
f:
	au = *(*int32)(unsafe.Add(a, uint32(o)+152))
	G = m.T0[au].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if G != 0 {
		e = G
		goto s
	}
	H = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		j = H
		goto c
	}
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = I + 1
	j = J
	goto c
}
func Fn11032(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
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
	ak = m.G27
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G27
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
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+106916, c)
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
	aw = m.G39
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G39
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G39
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G39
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
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+106916, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G25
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
	aq = m.G27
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
func Fn11067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10753(m, l0)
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
	Fn10943(m)
	a = m.M
	Fn10742(m, aq+37159, 1004, aq+3421)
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af + 77400
	aK = m.G17
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, af+67619, c+16)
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
	aI = Fn10765(m, S, aH)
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
	m.Env.PyErr_SetString(m, aw, au+38801)
	a = m.M
	goto a
w:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		F = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = F + 98326
		ax = m.G43
		ay = *(*int32)(unsafe.Add(a, uint32(ax)))
		az = m.Env.PyErr_Format(m, ay, F+10539, c)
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[244])))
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
func Fn11170(m *base.Module, l0 int32) int32 {
	a := m.M
	var ah, g, ai, p, v, aj, ak, e, al, am, an, ao, w, x, y, ap int32
	var aq, f, z, l, A, B, C, ar, q, as, i, D, E, at, au, av int32
	var F, G, H, d, aw, I, ax, J, ay, az, b, n, K, j, aA, aB int32
	var r, s, L, N, O, P, Q, h, R, k, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, t, u, c, ae, o, af, ag int32
	ah = m.G0
	g = ah - 16
	m.G0 = g
	ai = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[245])))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		e = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[245])))
	e = ak
n:
	al = m.G26
	if l0 == al {
		goto g
	}
	am = m.G14
	if l0 == am {
		goto g
	}
	an = m.G5
	if l0 != an {
		goto o
	}
g:
	ao = m.G26
	x = base.B2i32(l0 == ao)
p:
	if x == 0 {
		goto q
	}
	y = 109
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[246])))
	f = m.Env.PyUnicode_Concat(m, aq, e)
	a = m.M
	if f == 0 {
		c = y
		goto a
	}
	z = m.Env.PySequence_Contains(m, l0, f)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if z < 0 {
		goto r
	}
	if 1073741823 < l {
		goto h
	}
	A = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if z != 0 {
		goto s
	}
q:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < B {
		o = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = B + 1
	o = l0
b:
	if e == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	m.G0 = g + 16
	return o
a:
	ae = m.G1
	Fn11110(m, ae+10811, c, ae+1381)
	a = m.M
	o = 0
	goto b
o:
	w = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if 0 <= w {
		x = w
		goto p
	}
	c = 109
	goto a
d:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	c = u
	goto a
e:
	aw = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[247])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if J == 0 {
		goto t
	}
	ay = m.T0[J].(func(*base.Module, int32, int32) int32)(m, d, I)
	a = m.M
	b = ay
u:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		goto v
	}
	if 1073741823 < n {
		goto i
	}
	K = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	j = m.Env.PyNumber_Add(m, e, l0)
	a = m.M
	if j == 0 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = m.G32
	if aA == aB {
		goto x
	}
	Q = g + 12
	h = 0
	R = -2147483647
	k = b
y:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	S = Fn11107(m, k, Q, R)
	a = m.M
	if h == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if S != 0 {
		o = S
		goto b
	}
	c = 111
	goto a
r:
	if 1073741823 < l {
		c = y
		goto a
	}
	G = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	H = 109
	if G == 0 {
		t = f
		u = H
		goto d
	}
	c = H
	goto a
s:
	C = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[248])))
	q = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[249])))
	as = *(*int32)(unsafe.Add(a, uint32(q)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ar, q, as)
	a = m.M
	if i == 0 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		d = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = D + 1
	d = i
	goto e
z:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto l
	}
	at = m.G20
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, E, au)
	a = m.M
	if av != 0 {
		goto A
	}
	c = 111
	goto a
l:
	F = Fn11112(m, q)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	c = 111
	goto a
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
t:
	az = m.Env.PyObject_GetAttr(m, d, I)
	a = m.M
	b = az
	goto u
w:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if ab <= 1073741823 {
		goto B
	}
	c = 111
	goto a
v:
	if n <= 1073741823 {
		goto C
	}
	c = 111
	goto a
x:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
D:
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
E:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
m:
	Q = g + 8
	h = s
	R = 2
	k = r
	goto y
C:
	Z = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	aa = 111
	if Z == 0 {
		t = d
		u = aa
		goto d
	}
	c = aa
	goto a
B:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = 111
	if ac != 0 {
		c = ad
		goto a
	}
	t = b
	u = ad
	goto d
}
func Fn11254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ad, b, ae, v, w, z, af, ag, e, o, ah, ai, aj, p, A int32
	var i, B, q, C, ak, D, E, j, al, r, am, an, ao, F, G, ap int32
	var H, I, J, K, L, N, c, O, s, k, P, aq, ar, as, at, d int32
	var au, Q, x, av, R, aw, ax, S, t, T, U, V, W, X, f, g int32
	var Y, h, l, Z, aa, u, ab, ac, n int32
	var ay int64
	_, _, _ = aj, al, ao
	y = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ae = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == y {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 59812
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107136
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, r+106516, b)
	a = m.M
a:
	N = m.G1
	Fn11202(m, N+59759, 24, N+1572)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		n = h
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		n = h
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		n = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = h
	goto c
b:
	Y = m.G1
	Fn11202(m, Y+59759, g, Y+1572)
	a = m.M
	h = 0
	l = f
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
n:
	s = 25
	k = m.G1
	P = 0
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[253])))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[254])))
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[255])))
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[256])))
	d = Fn11198(m, k+886624, P, aq, c, ar, as, at)
	a = m.M
	if d == P {
		f = c
		g = s
		goto b
	}
	au = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[257])))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(x)+4))
	R = *(*int32)(unsafe.Add(a, uint32(av)+76))
	if R == 0 {
		goto o
	}
	aw = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, x, Q, d)
	a = m.M
	S = aw
p:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if S < 0 {
		goto q
	}
	if 1073741823 < t {
		goto j
	}
	T = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		h = U
		l = c
		goto d
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	h = W
	l = c
	goto d
k:
	ap = *(*int32)(unsafe.Add(a, uint32(q)+152))
	H = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if H != 0 {
		c = H
		goto i
	}
	I = 24
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		f = J
		g = I
		goto b
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	f = L
	g = I
	goto b
r:
	if e == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	B = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[251])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[252])))
	if C < 1 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ak != 12 {
		goto k
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[252]))) = E
	j = *(*int32)(unsafe.Add(a, uint32(D+1022548+E<<2)+364))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	al = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	c = j
	goto i
f:
	if l2 != 1 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	i = p
	goto e
g:
	af = m.G1
	ag = Fn11249(m, l3, l1+l2<<2, b+64, b+76, l2, v, af+59812)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag < 0 {
		goto r
	}
	if l2 != 0 {
		i = e
		goto e
	}
	if e != 0 {
		i = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 59812
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107136
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, o+106516, b+32)
	a = m.M
	goto a
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = z + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto g
o:
	ax = m.Env.PyObject_SetAttr(m, x, Q, d)
	a = m.M
	S = ax
	goto p
q:
	if 1073741823 < t {
		f = c
		g = s
		goto b
	}
	X = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		f = c
		g = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = c
	g = s
	goto b
}
func Fn11264(m *base.Module) int32 {
	a := m.M
	var I, b, r, c, f, J, K, L, N, O, P, Q, s, g, R, S int32
	var T, U, V, W, t, i, X, Y, Z, aa, ab, u, j, ac, ad, ae int32
	var af, ag, v, k, ah, ai, aj, ak, al, w, l, am, an, ao, ap, aq int32
	var x, d, ar, as, at, au, av, aw, ax, ay, y, n, az, aA, aB, aC int32
	var aD, z, e, aE, aF, aG, A, aH, aI, aJ, aK, B, h, aL, aM, aN int32
	var aO, aP, aQ, C, D, E, p, F, q, G, H, o int32
	I = m.G0
	b = I - 80
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	f = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[262])))
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[263])))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[264])))
	s = Fn11276(m, b+44, b+48, O, P, Q, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[265]))) = s
	if s == 0 {
		goto a
	}
	g = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[262])))
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[269])))
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[270])))
	t = Fn11276(m, b+40, b+48, U, V, W, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[271]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[262])))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[273])))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[274])))
	u = Fn11276(m, b+36, b+48, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[275]))) = u
	if u == 0 {
		goto a
	}
	j = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[262])))
	af = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[277])))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[278])))
	v = Fn11276(m, b+32, b+48, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[279]))) = v
	if v == 0 {
		goto a
	}
	k = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[262])))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[281])))
	al = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[278])))
	w = Fn11276(m, b+28, b+48, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[282]))) = w
	if w == 0 {
		goto a
	}
	l = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[262])))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[284])))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[278])))
	x = Fn11276(m, b+24, b+48, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[285]))) = x
	if x == 0 {
		goto a
	}
	d = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[289])))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[290])))
	y = Fn11276(m, b+20, b+48, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[291]))) = y
	if y == 0 {
		goto a
	}
	n = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[262])))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[293])))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[294])))
	z = Fn11276(m, b+16, b+48, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[295]))) = z
	if z == 0 {
		goto a
	}
	e = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[299])))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[300])))
	B = Fn11276(m, b+12, b+48, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[301]))) = B
	if B == 0 {
		goto a
	}
	h = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[262])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[303])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[304])))
	C = Fn11276(m, b+8, b+48, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[305]))) = C
	if C == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		o = 0
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	p = 0
	if E == p {
		H = p
		goto c
	}
	o = p
b:
	m.G0 = b + 80
	return o
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = H
	goto b
a:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		o = r
		goto b
	}
	q = -1
	G = F + q
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		o = q
		goto b
	}
	H = q
	goto c
}
func Fn11665(m *base.Module) int32 {
	a := m.M
	var H, b, r, c, e, I, J, K, L, N, O, s, f, P, Q, R int32
	var S, T, U, t, g, V, W, X, Y, Z, aa, u, h, ab, ac, ad int32
	var ae, af, ag, v, l, ah, ai, aj, ak, al, w, i, am, an, ao, ap int32
	var aq, ar, x, j, as, at, au, av, aw, ax, y, n, ay, az, aA, aB int32
	var aC, z, k, aD, aE, aF, aG, aH, aI, A, d, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, B, C, D, p, E, q, F, G, o int32
	H = m.G0
	b = H - 64
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	e = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310])))
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[311])))
	s = Fn11678(m, b+44, b+48, L, N, O, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[312]))) = s
	if s == 0 {
		goto a
	}
	f = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[309])))
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[314])))
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[311])))
	t = Fn11678(m, b+40, b+48, S, T, U, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[315]))) = t
	if t == 0 {
		goto a
	}
	g = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[309])))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[317])))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[318])))
	u = Fn11678(m, b+36, b+48, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[319]))) = u
	if u == 0 {
		goto a
	}
	h = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[309])))
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[321])))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[318])))
	v = Fn11678(m, b+32, b+48, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[322]))) = v
	if v == 0 {
		goto a
	}
	l = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[309])))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[324])))
	al = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[325])))
	w = Fn11678(m, b+28, b+48, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[326]))) = w
	if w == 0 {
		goto a
	}
	i = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[309])))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[328])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[329])))
	x = Fn11678(m, b+24, b+48, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[330]))) = x
	if x == 0 {
		goto a
	}
	j = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[309])))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[332])))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[333])))
	y = Fn11678(m, b+20, b+48, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[334]))) = y
	if y == 0 {
		goto a
	}
	n = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[309])))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[336])))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[337])))
	z = Fn11678(m, b+16, b+48, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[338]))) = z
	if z == 0 {
		goto a
	}
	k = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[309])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[341])))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[342])))
	A = Fn11678(m, b+12, b+48, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[343]))) = A
	if A == 0 {
		goto a
	}
	d = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[309])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[348])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[349])))
	B = Fn11678(m, b+8, b+48, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[350]))) = B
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
	m.G0 = b + 64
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
func Fn12130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, T, b, U, o, p, v, V, W, c, h, X, Y, Z, i, w int32
	var d, aa, f, ab, ac, x, y, z, ad, ae, e, j, af, ag, ah, A int32
	var B, q, C, D, r, ai, aj, g, k, E, F, G, s, t, H, I int32
	var l, n, J, K, L, N, O, P, Q, R, S int32
	var ak int64
	_, _ = Z, ah
	u = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	U = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	if l3 == u {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 18584
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 107136
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, j+106516, b)
	a = m.M
a:
	S = m.G1
	Fn11799(m, S+18561, 776, S+1278)
	a = m.M
e:
	m.G0 = b + 80
	return 0
b:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
j:
	P = m.G1
	Fn11799(m, P+18561, 781, P+1278)
	a = m.M
	goto b
k:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	L = m.G1
	Fn11799(m, L+18561, l, L+1278)
	a = m.M
	if e == 0 {
		goto b
	}
	goto k
p:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto l
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = D
	if D != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	ai = m.G55
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	g = Fn11792(m, aj, b+68, -2147483647)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == r {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto g
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if g != 0 {
		goto q
	}
	G = m.G1
	Fn11799(m, G+18561, 782, G+1278)
	a = m.M
	goto k
r:
	if c == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
d:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = m.Env.PyObject_Str(m, aa)
	a = m.M
	if f == 0 {
		goto j
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[352])))
	x = m.Env.PyObject_Format(m, f, ac)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto m
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if x == 0 {
		goto j
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[353])))
	e = Fn11987(m, b+76, ae)
	a = m.M
	if e != 0 {
		goto p
	}
	l = 781
	goto c
h:
	if l2 != 1 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	d = i
	goto d
i:
	V = m.G1
	W = Fn11985(m, l3, l1+l2<<2, b+64, b+60, l2, o, V+18584)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W < 0 {
		goto r
	}
	if l2 != 0 {
		d = c
		goto d
	}
	if c != 0 {
		d = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 18584
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 107136
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+106516, b+32)
	a = m.M
	goto a
n:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	goto i
q:
	s = 0
	Fn11833(m, g, s, s, s)
	a = m.M
	t = 782
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		l = t
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = t
	goto c
}
func Fn12228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, T, b, U, p, q, v, V, W, f, k, X, Y, Z, l, w int32
	var e, aa, x, ab, y, ac, n, ad, ae, af, z, A, ag, d, ah, ai int32
	var B, aj, C, ak, al, r, am, D, an, E, ao, ap, c, F, aq, ar int32
	var as, at, G, H, I, J, au, av, i, K, L, s, t, N, h, O int32
	var P, g, o, Q, R, S, j int32
	var aw int64
	_, _ = Z, af
	u = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	U = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 54438
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107136
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, n+106516, b)
	a = m.M
a:
	S = m.G1
	Fn11799(m, S+54319, 2117, S+1278)
	a = m.M
	j = 0
b:
	m.G0 = b + 80
	return j
h:
	if d == 0 {
		goto n
	}
	ah = m.G5
	if d == ah {
		goto o
	}
	ai = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[356])))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if C == 0 {
		goto p
	}
	ak = m.T0[C].(func(*base.Module, int32, int32) int32)(m, d, B)
	a = m.M
	r = ak
q:
	if r != 0 {
		h = r
		goto c
	}
	s = 0
	t = 2134
i:
	Fn11758(m, s)
	a = m.M
	N = m.G1
	Fn11799(m, N+54319, t, N+1278)
	a = m.M
	h = 0
c:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		g = h
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		g = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = h
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		j = g
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		j = g
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		j = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = g
	goto b
r:
	ag = m.Env.PyObject_GetAttr(m, e, x)
	a = m.M
	d = ag
	goto h
s:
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
e:
	aa = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[354])))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if y == 0 {
		goto r
	}
	ac = m.T0[y].(func(*base.Module, int32, int32) int32)(m, e, x)
	a = m.M
	d = ac
	goto h
f:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	e = l
	goto e
g:
	V = m.G1
	W = Fn11985(m, l3, l1+l2<<2, b+64, b+76, l2, p, V+54438)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < 0 {
		goto s
	}
	if l2 != 0 {
		e = f
		goto e
	}
	if f != 0 {
		e = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 54438
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107136
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, k+106516, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto g
n:
	L = m.G1
	Fn11799(m, L+54319, 2132, L+1278)
	a = m.M
	g = 0
	goto d
o:
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[355])))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if E == 0 {
		goto v
	}
	ao = m.T0[E].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	c = ao
w:
	F = 2135
	if c != 0 {
		goto x
	}
	s = 0
	t = F
	goto i
p:
	al = m.Env.PyObject_GetAttr(m, d, B)
	a = m.M
	r = al
	goto q
v:
	ap = m.Env.PyObject_GetAttr(m, e, D)
	a = m.M
	c = ap
	goto w
x:
	aq = m.G26
	if c == aq {
		goto j
	}
	ar = m.G14
	if c == ar {
		goto j
	}
	as = m.G5
	if c != as {
		goto y
	}
j:
	at = m.G26
	H = base.B2i32(c == at)
z:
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
	au = m.G26
	av = m.G14
	if H != 0 {
		goto A
	}
	i = au
B:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		h = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	h = i
	goto c
y:
	G = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if G < 0 {
		s = c
		t = F
		goto i
	}
	H = G
	goto z
A:
	i = av
	goto B
}
func Fn12259(m *base.Module) int32 {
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
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[372])))
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[373])))
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[374])))
	o = Fn12268(m, b+28, b+32, Q, R, S, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[375]))) = o
	if o == 0 {
		goto a
	}
	d = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[372])))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[377])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[378])))
	p = Fn12268(m, b+24, b+32, af, ag, ah, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[379]))) = p
	if p == 0 {
		goto a
	}
	i = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[372])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[382])))
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[383])))
	q = Fn12268(m, b+20, b+32, aj, ak, al, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[384]))) = q
	if q == 0 {
		goto a
	}
	e = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	aP = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[386])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aP
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[390])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[391])))
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[372])))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	r = Fn12268(m, b+16, b+32, av, au, at, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[393]))) = r
	if r == 0 {
		goto a
	}
	f = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	aQ = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[386])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aQ
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[395])))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[396])))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[372])))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	s = Fn12268(m, b+12, b+32, aG, aF, aE, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[398]))) = s
	if s == 0 {
		goto a
	}
	h = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[372])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[402])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[403])))
	t = Fn12268(m, b+8, b+32, aL, aM, aN, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[404]))) = t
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
func Fn12353(m *base.Module, l0 int32) float64 {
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
	ba = Fn12371(m, l0)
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
func Fn12543(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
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
	ak = m.G27
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G27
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
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+106916, c)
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
	aw = m.G39
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G39
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G39
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G39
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
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+106916, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G25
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
	aq = m.G27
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
