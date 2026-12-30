//go:build !arm64 && !amd64

package p133

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p132"
	"unsafe"
)

func Fn363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var as, d, y, at, q, au, i, z, A, av, aw, ax, B, e, ay, az int32
	var r, s, C, D, E, F, j, G, H, g, I, b, J, K, L, N int32
	var O, aA, t, aB, k, P, Q, aC, aD, aE, R, S, c, aF, aG, aH int32
	var aI, aJ, T, u, U, v, V, W, X, aK, w, aL, l, Y, Z, aM int32
	var aN, aO, aa, h, aP, aQ, o, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, f, aq, aR, p, x, ar, n int32
	as = m.G0
	d = as - 16
	m.G0 = d
	y = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[1])))
	au = *(*int32)(unsafe.Add(a, uint32(q)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, at, q, au)
	a = m.M
	if i == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		e = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
	e = i
f:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = m.G12
	if ay == az {
		goto s
	}
	j = e
	G = d + 12
	H = -2147483648
	g = 0
t:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn252(m, j, G, H)
	a = m.M
	if g == I {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if b == 0 {
		goto e
	}
	O = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[0])))
	t = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	aB = *(*int32)(unsafe.Add(a, uint32(t)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aA, t, aB)
	a = m.M
	if k == 0 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		c = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
	c = k
h:
	aF = m.G18
	if c == aF {
		goto i
	}
	aG = m.G17
	if c == aG {
		goto i
	}
	aH = m.G5
	if c != aH {
		goto v
	}
i:
	aI = m.G18
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	U = base.B2i32(c == aI)
	v = aJ
w:
	if 1073741823 < v {
		goto j
	}
	V = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if U == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 1
x:
	X = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[0])))
	w = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2])))
	aL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aK, w, aL)
	a = m.M
	if l == 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		h = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
	h = l
k:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	o = m.Env.PyObject_VectorcallMethod(m, aQ, d+8, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if o != 0 {
		goto z
	}
	f = 111
a:
	aq = m.G1
	Fn248(m, aq+5876, f, aq+3496)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	p = 0
	x = aR
A:
	if 1073741823 < x {
		n = p
		goto c
	}
	ar = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		n = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	n = p
c:
	m.G0 = d + 16
	return n
e:
	S = m.G1
	Fn248(m, S+5876, 109, S+3496)
	a = m.M
	n = 0
	goto c
r:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto B
	}
	av = m.G22
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, A, aw)
	a = m.M
	if ax == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	B = Fn268(m, q)
	a = m.M
	if B == 0 {
		goto e
	}
	e = B
	goto f
s:
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
C:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
D:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto n
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	j = r
	G = d + 8
	H = 1
	g = s
	goto t
u:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto o
	}
	aC = m.G22
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_GivenExceptionMatches(m, Q, aD)
	a = m.M
	if aE != 0 {
		goto E
	}
	f = 110
	goto a
o:
	R = Fn268(m, t)
	a = m.M
	if R != 0 {
		c = R
		goto h
	}
	f = 110
	goto a
E:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
p:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	f = ap
	goto a
F:
	am = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	an = 110
	if am != 0 {
		f = an
		goto a
	}
	ao = c
	ap = an
	goto p
q:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj <= 1073741823 {
		goto G
	}
	f = 111
	goto a
H:
	if u <= 1073741823 {
		goto F
	}
	f = 110
	goto a
v:
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if T < 0 {
		goto H
	}
	U = T
	v = u
	goto w
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if ah <= 1073741823 {
		goto I
	}
	n = b
	goto c
y:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto J
	}
	aM = m.G22
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, Z, aN)
	a = m.M
	if aO == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	aa = Fn268(m, w)
	a = m.M
	if aa == 0 {
		goto q
	}
	h = aa
	goto k
z:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
I:
	ai = ah + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	p = b
	x = ai
	goto A
G:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	al = 111
	if ak != 0 {
		f = al
		goto a
	}
	ao = b
	ap = al
	goto p
}
func Fn695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ah, b, ai, w, x, C, aj, ak, i, q, al, am, an, r, D int32
	var f, ao, E, ap, F, aq, s, ar, as, at, G, H, au, c, j, av int32
	var aw, I, J, K, L, ax, t, y, N, e, ay, O, az, P, aA, aB int32
	var d, aC, aD, Q, R, S, aE, z, u, T, g, h, U, V, W, X int32
	var aF, aG, aH, Y, Z, aa, ab, ac, k, l, n, ad, o, v, ae, af int32
	var ag, p int32
	var aI int64
	var aJ, aK, A float64
	_, _ = an, at
	B = 0
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	ai = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == B {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 94436
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 124857
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, s+124398, b)
	a = m.M
a:
	ag = m.G1
	Fn606(m, ag+94396, 317, ag+1887)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
i:
	j = 0
	if c == j {
		k = j
		l = j
		n = j
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G26
	if av != aw {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I <= 1073741823 {
		goto s
	}
	e = c
d:
	ay = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[6])))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if P == 0 {
		goto t
	}
	aA = m.T0[P].(func(*base.Module, int32, int32) int32)(m, f, O)
	a = m.M
	d = aA
u:
	if d != 0 {
		goto v
	}
	k = e
	l = 0
	n = j
b:
	Fn591(m, n)
	a = m.M
	Fn591(m, k)
	a = m.M
	Fn591(m, l)
	a = m.M
	ad = m.G1
	Fn606(m, ad+94396, 325, ad+1887)
	a = m.M
	o = 0
w:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		p = o
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ae {
		p = o
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = af
	if af != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = o
	goto c
x:
	au = m.Env.PyObject_GetAttr(m, f, E)
	a = m.M
	c = au
	goto i
y:
	if i == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
e:
	ao = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[5])))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if F == 0 {
		goto x
	}
	aq = m.T0[F].(func(*base.Module, int32, int32) int32)(m, f, E)
	a = m.M
	c = aq
	goto i
g:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	f = r
	goto e
h:
	aj = m.G1
	ak = Fn646(m, l3, l1+l2<<2, b+64, b+76, l2, w, aj+94436)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak < 0 {
		goto y
	}
	if l2 != 0 {
		f = i
		goto e
	}
	if i != 0 {
		f = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 94436
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 124857
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, q+124398, b+32)
	a = m.M
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto h
j:
	if 1073741823 < y {
		e = t
		goto d
	}
	N = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		e = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = t
	goto d
r:
	K = m.Env.PyNumber_Long(m, c)
	a = m.M
	if K != 0 {
		goto B
	}
	L = 0
	k = L
	l = L
	n = c
	goto b
s:
	J = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	t = c
	y = J
	goto j
B:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	t = K
	y = ax
	goto j
t:
	aB = m.Env.PyObject_GetAttr(m, f, O)
	a = m.M
	d = aB
	goto u
v:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = m.G26
	if aC != aD {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q <= 1073741823 {
		goto D
	}
	g = d
f:
	h = m.Env.PyNumber_TrueDivide(m, e, g)
	a = m.M
	if h == 0 {
		k = e
		l = g
		n = j
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aG = m.G10
	if aF != aG {
		goto E
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(h)+8))
	A = aJ
F:
	if base.F64_ne(A, float64(-1)) != 0 {
		goto m
	}
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto m
	}
	Y = 0
	k = Y
	l = Y
	n = h
	goto b
n:
	if 1073741823 < z {
		g = u
		goto f
	}
	T = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		g = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = u
	goto f
C:
	S = m.Env.PyNumber_Long(m, d)
	a = m.M
	if S != 0 {
		goto G
	}
	k = e
	l = 0
	n = d
	goto b
D:
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	z = R
	u = d
	goto n
G:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	z = aE
	u = S
	goto n
E:
	aK = m.Env.PyFloat_AsDouble(m, h)
	a = m.M
	A = aK
	goto F
m:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	ab = 0
	ac = m.Env.PyFloat_FromDouble(m, A)
	a = m.M
	if ac != 0 {
		o = ac
		goto w
	}
	k = ab
	l = ab
	n = j
	goto b
}
func Fn876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, l, z, r, A, s, B, ae, af, t, C, u, D int32
	var n, ag, ah, ai, aj, ak, E, v, w, F, al, G, H, x, f, g int32
	var am, an, ao, ap, I, aq, J, d, h, ar, K, as, at, c, L, N int32
	var O, P, au, av, aw, ax, i, Q, R, S, e, T, U, V, W, j int32
	var o, ay, az, aA, p, X, Y, q, Z, aa, ab, k int32
	var aB int64
	_, _ = ai, aA
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	aB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 102027
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ab = m.G1
	Fn761(m, ab+101742, 169, ab+3916)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 102027
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+124398, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[9])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto t
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = as
u:
	if c == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+52))
	O = *(*int32)(unsafe.Add(a, uint32(L)+56))
	if O == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto k
	}
	au = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = au
l:
	if i == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		e = i
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if d == 0 {
		k = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		k = e
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
n:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto v
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
w:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if al == 0 {
		j = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto w
	}
	x = G
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = x
	g = b + 72 + x<<2
x:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == 0 {
		j = f
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if an != 0 {
		goto y
	}
	j = f + 1
	goto a
o:
	aj = m.G1
	ak = Fn848(m, l3, z, b+56, b+72, l2, l, aj+102027)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ae = m.G1
	af = Fn848(m, l3, z, b+56, b+72, l2, l, ae+102027)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	ao = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ao == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ap == 0 {
		goto s
	}
	I = f + 4
	if I != 2 {
		f = I
		g = g + 16
		goto x
	}
	goto e
t:
	at = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = at
	goto u
j:
	Fn742(m, c)
	a = m.M
	S = m.G1
	Fn761(m, S+101742, 170, S+3916)
	a = m.M
	e = 0
	goto g
k:
	if N == 0 {
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if av != 0 {
		aw = Fn769(m, c, d)
		a = m.M
		i = aw
		goto l
	}
D:
	ax = Fn770(m, c, d)
	a = m.M
	i = ax
	goto l
}
func Fn1346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, k, z, q, A, r, B, ae, af, s, C, t, D int32
	var l, ag, ah, ai, aj, ak, E, u, v, F, al, G, H, w, d, e int32
	var am, an, ao, ap, I, aq, J, g, f, ar, K, as, at, c, L, au int32
	var av, N, O, x, P, Q, R, S, h, T, U, V, W, i, n, aw int32
	var ax, ay, o, X, Y, p, Z, aa, ab, j int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 54313
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+124398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn1300(m, ab+54192, 21, ab+1336)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 54313
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124398, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[12])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto q
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	c = as
r:
	if c == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	x = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		Q = x
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
u:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if N != 0 {
		h = N
		goto v
	}
s:
	S = m.G1
	Fn1300(m, S+54192, 28, S+1336)
	a = m.M
	h = 0
v:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		j = h
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		j = h
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 72 + l2<<2
	F = E
x:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if al == 0 {
		i = u
		goto a
	}
	G = u + 1
	H = F + -1
	if H != 0 {
		u = G
		v = v + 4
		F = H
		goto x
	}
	w = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		i = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	aj = m.G1
	ak = Fn1341(m, l3, z, b+56, b+72, l2, k, aj+54313)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ae = m.G1
	af = Fn1341(m, l3, z, b+56, b+72, l2, k, ae+54313)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto p
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
q:
	at = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	c = at
	goto r
}
func Fn1435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, D, ai, g, o, E, p, F, aj, ak, q, G, r, s, t int32
	var H, I, u, J, v, al, K, L, am, an, w, N, x, O, ao, P int32
	var ap, aq, Q, y, z, R, ar, S, T, A, c, d, as, at, au, av int32
	var U, B, V, C, W, h, aw, ax, ay, az, X, aA, i, Y, Z, aB int32
	var j, aa, aC, ab, aD, aE, e, k, aF, aG, aH, l, ac, ad, n, ae int32
	var af, ag, f int32
	var aI int64
	_, _ = ay, aH
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aI = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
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
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 10630
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27538
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, h+124398, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ag = m.G1
	Fn1382(m, ag+10594, 175, ag+4195)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 10630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27538
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, k+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	az = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < X {
		goto p
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = X + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aB = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		f = aB
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = m.G5
	if 1073741823 < aa {
		f = aC
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	aD = m.G5
	if ab != 0 {
		f = aD
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aE = m.G5
	f = aE
	goto e
h:
	if l2 != 2 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto b
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+87)))
	if ak&4 == 0 {
		goto s
	}
	q = l2 << 2
	G = l1 + q
	r = b + 64 + q
	s = 0
t:
	t = s << 2
	H = *(*int32)(unsafe.Add(a, uint32(l3+16+t)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if I == 0 {
		goto u
	}
	u = r + 4
	J = I
	v = b + 80 + q
v:
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if al == H {
		goto w
	}
	K = 4
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L != 0 {
		u = u + K
		J = L
		v = v + K
		goto v
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	am = m.G1
	an = Fn1429(m, H, b+64, r, b+92, am+10630)
	a = m.M
	switch an + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto x
	}
k:
	P = s + 1
	if P != g {
		s = P
		goto t
	}
y:
	if 1 < l2 {
		goto b
	}
	Q = (2 - l2) & 3
	if Q == 0 {
		A = l2
		goto z
	}
	y = l2
	z = b + 80 + l2<<2
	R = Q
A:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if ar == 0 {
		e = y
		goto a
	}
	S = y + 1
	T = R + -1
	if T != 0 {
		y = S
		z = z + 4
		R = T
		goto A
	}
	A = S
z:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = A
	d = b + 80 + A<<2
B:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as == 0 {
		e = c
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if at != 0 {
		goto C
	}
	e = c + 1
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	goto i
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	goto j
s:
	ap = m.G1
	aq = Fn1430(m, l3, b+64, b+80, l2, g, ap+10630, 1)
	a = m.M
	if aq < 0 {
		goto c
	}
	goto y
x:
	x = *(*int32)(unsafe.Add(a, uint32(G+t)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
F:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+80+ao<<2))) = x
	goto k
w:
	w = *(*int32)(unsafe.Add(a, uint32(G+t)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	goto k
C:
	au = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if au == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if av == 0 {
		goto o
	}
	U = c + 4
	if U != 2 {
		c = U
		d = d + 16
		goto B
	}
	goto b
	goto b
}
func Fn1439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, D, ai, g, o, E, p, F, aj, ak, q, G, r, s, t int32
	var H, I, u, J, v, al, K, L, am, an, w, N, x, O, ao, P int32
	var ap, aq, Q, y, z, R, ar, S, T, A, c, d, as, at, au, av int32
	var U, B, V, C, W, h, aw, ax, ay, az, X, aA, i, Y, Z, aB int32
	var j, aa, aC, ab, aD, aE, e, k, aF, aG, aH, l, ac, ad, n, ae int32
	var af, ag, f int32
	var aI int64
	_, _ = ay, aH
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aI = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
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
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 10630
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27538
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, h+124398, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ag = m.G1
	Fn1382(m, ag+10549, 241, ag+4195)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 10630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27538
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, k+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	az = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < X {
		goto p
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = X + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aB = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		f = aB
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = m.G5
	if 1073741823 < aa {
		f = aC
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	aD = m.G5
	if ab != 0 {
		f = aD
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aE = m.G5
	f = aE
	goto e
h:
	if l2 != 2 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto b
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+87)))
	if ak&4 == 0 {
		goto s
	}
	q = l2 << 2
	G = l1 + q
	r = b + 64 + q
	s = 0
t:
	t = s << 2
	H = *(*int32)(unsafe.Add(a, uint32(l3+16+t)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if I == 0 {
		goto u
	}
	u = r + 4
	J = I
	v = b + 80 + q
v:
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if al == H {
		goto w
	}
	K = 4
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L != 0 {
		u = u + K
		J = L
		v = v + K
		goto v
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	am = m.G1
	an = Fn1429(m, H, b+64, r, b+92, am+10630)
	a = m.M
	switch an + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto x
	}
k:
	P = s + 1
	if P != g {
		s = P
		goto t
	}
y:
	if 1 < l2 {
		goto b
	}
	Q = (2 - l2) & 3
	if Q == 0 {
		A = l2
		goto z
	}
	y = l2
	z = b + 80 + l2<<2
	R = Q
A:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if ar == 0 {
		e = y
		goto a
	}
	S = y + 1
	T = R + -1
	if T != 0 {
		y = S
		z = z + 4
		R = T
		goto A
	}
	A = S
z:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = A
	d = b + 80 + A<<2
B:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as == 0 {
		e = c
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if at != 0 {
		goto C
	}
	e = c + 1
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	goto i
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	goto j
s:
	ap = m.G1
	aq = Fn1430(m, l3, b+64, b+80, l2, g, ap+10630, 1)
	a = m.M
	if aq < 0 {
		goto c
	}
	goto y
x:
	x = *(*int32)(unsafe.Add(a, uint32(G+t)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
F:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+80+ao<<2))) = x
	goto k
w:
	w = *(*int32)(unsafe.Add(a, uint32(G+t)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	goto k
C:
	au = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if au == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if av == 0 {
		goto o
	}
	U = c + 4
	if U != 2 {
		c = U
		d = d + 16
		goto B
	}
	goto b
	goto b
}
func Fn1445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, D, ai, g, o, E, p, F, aj, ak, q, G, r, s, t int32
	var H, I, u, J, v, al, K, L, am, an, w, N, x, O, ao, P int32
	var ap, aq, Q, y, z, R, ar, S, T, A, c, d, as, at, au, av int32
	var U, B, V, C, W, h, aw, ax, ay, az, X, aA, i, Y, Z, aB int32
	var j, aa, aC, ab, aD, aE, e, k, aF, aG, aH, l, ac, ad, n, ae int32
	var af, ag, f int32
	var aI int64
	_, _ = ay, aH
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aI = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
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
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 10630
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27538
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, h+124398, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ag = m.G1
	Fn1382(m, ag+10503, 322, ag+4195)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 10630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27538
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, k+124398, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	az = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < X {
		goto p
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = X + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aB = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		f = aB
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = m.G5
	if 1073741823 < aa {
		f = aC
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	aD = m.G5
	if ab != 0 {
		f = aD
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aE = m.G5
	f = aE
	goto e
h:
	if l2 != 2 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto b
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+87)))
	if ak&4 == 0 {
		goto s
	}
	q = l2 << 2
	G = l1 + q
	r = b + 64 + q
	s = 0
t:
	t = s << 2
	H = *(*int32)(unsafe.Add(a, uint32(l3+16+t)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if I == 0 {
		goto u
	}
	u = r + 4
	J = I
	v = b + 80 + q
v:
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if al == H {
		goto w
	}
	K = 4
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L != 0 {
		u = u + K
		J = L
		v = v + K
		goto v
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	am = m.G1
	an = Fn1429(m, H, b+64, r, b+92, am+10630)
	a = m.M
	switch an + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto x
	}
k:
	P = s + 1
	if P != g {
		s = P
		goto t
	}
y:
	if 1 < l2 {
		goto b
	}
	Q = (2 - l2) & 3
	if Q == 0 {
		A = l2
		goto z
	}
	y = l2
	z = b + 80 + l2<<2
	R = Q
A:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if ar == 0 {
		e = y
		goto a
	}
	S = y + 1
	T = R + -1
	if T != 0 {
		y = S
		z = z + 4
		R = T
		goto A
	}
	A = S
z:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = A
	d = b + 80 + A<<2
B:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as == 0 {
		e = c
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if at != 0 {
		goto C
	}
	e = c + 1
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	goto i
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	goto j
s:
	ap = m.G1
	aq = Fn1430(m, l3, b+64, b+80, l2, g, ap+10630, 1)
	a = m.M
	if aq < 0 {
		goto c
	}
	goto y
x:
	x = *(*int32)(unsafe.Add(a, uint32(G+t)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
F:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+80+ao<<2))) = x
	goto k
w:
	w = *(*int32)(unsafe.Add(a, uint32(G+t)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	goto k
C:
	au = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if au == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if av == 0 {
		goto o
	}
	U = c + 4
	if U != 2 {
		c = U
		d = d + 16
		goto B
	}
	goto b
	goto b
}
func Fn2042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	C = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 11846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27538
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+124398, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	aa = m.G1
	Fn1992(m, aa+11673, 20, aa+2914)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 11846
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27538
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+124398, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + x
	goto a
b:
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn2043(m, l3, C, b+64, b+80, l2, g, ah+11846)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn2043(m, l3, C, b+64, b+80, l2, g, ac+11846)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	L = d + 4
	if L != 3 {
		c = c + 16
		d = L
		goto w
	}
	goto b
	goto b
}
func Fn2051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, A, ag, i, B, r, C, s, D, ah, ai, t, E, u, F int32
	var j, aj, ak, al, am, an, G, v, w, H, ao, I, J, x, f, g int32
	var ap, aq, ar, as, K, d, L, N, at, au, c, O, P, av, aw, ax int32
	var Q, R, S, y, z, k, T, U, V, e, l, W, X, Y, Z, h int32
	var n, ay, az, aA, o, aa, ab, p, ac, ad, ae, q int32
	var aB int64
	_, _ = al, aA
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aB = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto j
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto k
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 13975
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27538
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, j+124398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ae = m.G1
	Fn1992(m, ae+13840, 80, ae+2914)
	a = m.M
	q = 0
h:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 13975
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+124398, b+32)
	a = m.M
	goto b
s:
	h = f + 2
	goto a
t:
	h = f + 3
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
u:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483647), N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if c == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G14
	if av != aw {
		goto m
	}
	ax = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if ax == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q <= 1073741823 {
		goto v
	}
	e = c
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		q = e
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		q = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = e
	goto h
n:
	G = (2 - l2) & 3
	if G == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	H = G
x:
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if ao == 0 {
		h = v
		goto a
	}
	I = v + 1
	J = H + -1
	if J != 0 {
		v = I
		w = w + 4
		H = J
		goto x
	}
	x = I
w:
	if uint32(l2+1) < 3 {
		goto d
	}
	f = x
	g = b + 72 + x<<2
y:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap == 0 {
		h = f
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aq != 0 {
		goto z
	}
	h = f + 1
	goto a
p:
	am = m.G1
	an = Fn2043(m, l3, B, b+56, b+72, l2, i, am+13975)
	a = m.M
	if an < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto d
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ah = m.G1
	ai = Fn2043(m, l3, B, b+56, b+72, l2, i, ah+13975)
	a = m.M
	if ai < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto k
z:
	ar = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ar == 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if as == 0 {
		goto t
	}
	K = f + 4
	if K != 2 {
		f = K
		g = g + 16
		goto y
	}
	goto d
e:
	V = m.G1
	Fn1992(m, V+13840, 82, V+2914)
	a = m.M
	e = 0
	goto f
E:
	if 1073741823 < y {
		goto e
	}
	U = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
o:
	if 1073741823 < z {
		e = k
		goto f
	}
	T = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		e = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
	goto f
m:
	S = m.Env.PySequence_List(m, c)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if S == 0 {
		goto E
	}
	z = y
	k = S
	goto o
v:
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	z = R
	k = c
	goto o
}
func Fn2536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	C = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 59451
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27538
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+124398, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	aa = m.G1
	Fn2443(m, aa+59421, 96, aa+3187)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 59451
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27538
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+124398, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + x
	goto a
b:
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn2528(m, l3, C, b+64, b+80, l2, g, ah+59451)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn2528(m, l3, C, b+64, b+80, l2, g, ac+59451)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	L = d + 4
	if L != 3 {
		c = c + 16
		d = L
		goto w
	}
	goto b
	goto b
}
func Fn2560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, l, z, r, A, s, B, ae, af, t, C, u, D int32
	var n, ag, ah, ai, aj, ak, E, v, w, F, al, G, H, x, f, g int32
	var am, an, ao, ap, I, aq, J, d, h, ar, K, as, at, c, L, N int32
	var O, P, au, av, aw, ax, i, Q, R, S, e, T, U, V, W, j int32
	var o, ay, az, aA, p, X, Y, q, Z, aa, ab, k int32
	var aB int64
	_, _ = ai, aA
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	aB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 102027
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ab = m.G1
	Fn2443(m, ab+101797, 271, ab+3187)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 102027
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+124398, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[25])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto t
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = as
u:
	if c == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+52))
	O = *(*int32)(unsafe.Add(a, uint32(L)+56))
	if O == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto k
	}
	au = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = au
l:
	if i == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		e = i
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if d == 0 {
		k = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		k = e
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
n:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto v
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
w:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if al == 0 {
		j = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto w
	}
	x = G
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = x
	g = b + 72 + x<<2
x:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == 0 {
		j = f
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if an != 0 {
		goto y
	}
	j = f + 1
	goto a
o:
	aj = m.G1
	ak = Fn2528(m, l3, z, b+56, b+72, l2, l, aj+102027)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ae = m.G1
	af = Fn2528(m, l3, z, b+56, b+72, l2, l, ae+102027)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	ao = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ao == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ap == 0 {
		goto s
	}
	I = f + 4
	if I != 2 {
		f = I
		g = g + 16
		goto x
	}
	goto e
t:
	at = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = at
	goto u
j:
	Fn2420(m, c)
	a = m.M
	S = m.G1
	Fn2443(m, S+101797, 272, S+3187)
	a = m.M
	e = 0
	goto g
k:
	if N == 0 {
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if av != 0 {
		aw = Fn2451(m, c, d)
		a = m.M
		i = aw
		goto l
	}
D:
	ax = Fn2452(m, c, d)
	a = m.M
	i = ax
	goto l
}
func Fn2583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, K, s, L, N, O, j, P, Q, R, t, S, T, U, V, u int32
	var W, g, k, X, v, l, w, x, y, z, h, A, n, o, p, Y int32
	var Z, q, B, aa, r, ab, ac, ad, C, ae, af, ag, ah, ai, aj, D int32
	var ak, al, am, E, an, F, ao, ap, aq, ar, as, G, at, au, av, aw int32
	var ax, ay, az, aA, i, H, I, aB, aC, c, J, b int32
	var aD, aE, d, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = m.G10
	if f != K {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = m.G10
	if s != L {
		goto j
	}
	aD = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	N = m.G18
	if base.F64_lt(aE, aD) == 0 {
		goto a
	}
	b = N
b:
	return b
e:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	return c
d:
	aC = m.G17
	c = aC
	goto e
g:
	aB = m.G18
	if I < 0 {
		c = aB
		goto e
	}
	goto d
f:
	if i == 0 {
		goto d
	}
	if g&2 != 0 {
		goto k
	}
	H = i
l:
	I = H
	goto g
a:
	aA = m.G17
	return aA
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = ay - az
	goto f
c:
	ax = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	b = ax
	goto b
i:
	V = m.G26
	if f != V {
		goto n
	}
	if l0 == l1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G26
	if u != W {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != k {
		goto p
	}
	h = int32(uint32(g) >> 3)
q:
	if h == 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	q = Y - Z
	if uint32(p) < 2 {
		i = q
		goto f
	}
	B = -4
	if q == 0 {
		n = n + B
		o = o + B
		p = p + -1
		goto r
	}
	i = q
	goto f
j:
	O = m.G26
	if s != O {
		goto c
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(j) {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = m.G18
	if base.F64_lt(d, base.F64_convert_i32_s(P*(1-j&3))) == 0 {
		goto a
	}
	b = Q
	goto b
s:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto t
	}
	R = m.G18
	if base.F64_lt(d, float64(0)) == 0 {
		goto a
	}
	b = R
	goto b
t:
	t = j & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto u
	}
	if 1 < uint32(t) {
		goto a
	}
	S = m.G18
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		b = S
		goto b
	}
v:
	U = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	return U
u:
	T = m.G18
	if t == 0 {
		b = T
		goto b
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto v
n:
	ah = m.G27
	if f != ah {
		goto w
	}
	if l0 == l1 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = m.G27
	if ai != aj {
		goto c
	}
	D = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if D != -1 {
		goto h
	}
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto h
	}
	return 0
o:
	aa = m.G10
	if u != aa {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = m.G18
	if base.F64_gt(e, base.F64_convert_i32_s(ab*(1-r&3))) != 0 {
		b = ac
		goto b
	}
	goto a
p:
	X = m.G18
	v = 3
	l = g & v
	w = k & v
	if uint32(w) < uint32(l) {
		c = X
		goto e
	}
	if uint32(l) < uint32(w) {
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
	ad = m.G18
	if base.F64_gt(e, float64(0)) == 0 {
		goto a
	}
	b = ad
	goto b
y:
	C = r & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto z
	}
	ae = m.G18
	if 1 < uint32(C) {
		b = ae
		goto b
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	ag = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	return ag
z:
	if C == 0 {
		goto a
	}
	af = m.G18
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		b = af
		goto b
	}
	goto A
w:
	an = m.G31
	if f != an {
		goto B
	}
	if l0 == l1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = m.G31
	if F != ao {
		goto C
	}
	ap = Fn2585(m, l0, l1)
	a = m.M
	return ap
h:
	al = m.G17
	am = m.G18
	if D < 0 {
		goto D
	}
	E = al
E:
	return E
D:
	E = am
	goto E
B:
	as = m.G32
	if f != as {
		goto c
	}
	if l0 == l1 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = m.G32
	if G != at {
		goto F
	}
	au = Fn2587(m, l0, l1)
	a = m.M
	return au
C:
	aq = m.G32
	if F != aq {
		goto c
	}
	ar = Fn2586(m, l0, l1)
	a = m.M
	return ar
F:
	av = m.G31
	if G != av {
		goto c
	}
	aw = Fn2588(m, l0, l1)
	a = m.M
	return aw
k:
	H = 0 - i
	goto l
}
func Fn2609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	C = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 59451
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27538
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+124398, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	aa = m.G1
	Fn2443(m, aa+59365, 544, aa+3187)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 59451
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27538
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+124398, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + x
	goto a
b:
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn2528(m, l3, C, b+64, b+80, l2, g, ah+59451)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn2528(m, l3, C, b+64, b+80, l2, g, ac+59451)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	L = d + 4
	if L != 3 {
		c = c + 16
		d = L
		goto w
	}
	goto b
	goto b
}
func Fn3379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ah, b, E, k, F, r, G, s, H, t, I, u, ai, aj, v int32
	var J, w, K, x, L, l, ak, al, am, y, an, ao, N, O, z, A int32
	var ap, B, C, c, d, aq, ar, as, at, P, f, g, h, au, Q, R int32
	var S, T, e, U, V, W, X, Y, Z, i, n, av, aw, ax, o, aa int32
	var ab, p, ac, ad, q, ae, af, ag, j int32
	var ay, az int64
	_, _ = am, ax
	D = 0
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	if l3 == D {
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
		goto l
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 50546
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+124398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn3188(m, ag+50537, 189, ag+2677)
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
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 50546
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+124398, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
t:
	i = l2 + A
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	au = m.Env.PyObject_SetItem(m, f, g, h)
	a = m.M
	if -1 < au {
		goto u
	}
	Q = m.G1
	Fn3188(m, Q+50537, 191, Q+2677)
	a = m.M
	e = 0
m:
	if f == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if g == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if h == 0 {
		j = e
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		j = e
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = e
	goto d
n:
	N = 3
	O = l2 & N
	if O == N {
		C = l2
		goto v
	}
	z = b + 80 + l2<<2
	A = 0
w:
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if ap == 0 {
		goto t
	}
	B = A + 1
	if O^B != 3 {
		z = z + 4
		A = B
		goto w
	}
	C = l2 + B
v:
	if uint32(l2) < 3 {
		goto e
	}
	c = b + 80 + C<<2
	d = C
x:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq == 0 {
		i = d
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ar != 0 {
		goto y
	}
	i = d + 1
	goto a
o:
	y = 0
	an = m.G1
	ao = Fn3302(m, l3, F, b+64, y, b+80, l2, k, an+50546, y)
	a = m.M
	if ao < y {
		goto b
	}
	goto n
j:
	if l2 != 3 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto e
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = 0
	ai = m.G1
	aj = Fn3302(m, l3, F, b+64, u, b+80, l2, k, ai+50546, u)
	a = m.M
	if aj < u {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto n
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
y:
	as = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if at == 0 {
		goto s
	}
	P = d + 4
	if P != 3 {
		c = c + 16
		d = P
		goto x
	}
	goto e
u:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		e = R
		goto m
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	e = T
	goto m
}
func Fn3598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, ak, b, x, y, g, al, s, t, z, A, B, am, C, an, e int32
	var D, E, F, G, H, I, J, K, L, N, l, O, n, ao, ap, aq int32
	var c, ar, P, as, Q, at, au, f, o, u, h, R, d, S, T, av int32
	var U, aw, ax, v, V, ay, az, aA, aB, w, W, X, Y, Z, aa, ab int32
	var i, j, ac, p, ad, ae, af, ag, q, aC, aD, aE, ah, ai, aj, k int32
	var aF int64
	_, _ = aq, aE
	r = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	x = 1
	if x < l2 {
		goto m
	}
	y = x
n:
	g = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if g == 0 {
		k = r
		goto c
	}
	al = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto e
	}
	if l2 == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
o:
	A = 1
	if l2 < A {
		goto q
	}
	B = A
r:
	am = m.G1
	C = 0
	an = Fn3571(m, l3, l1+l2<<2, b+64, 0, b+76, B, s, am+53116, C)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an < C {
		goto s
	}
	if 0 < l2 {
		c = e
		goto d
	}
	D = (1 - l2) & 7
	if D == 0 {
		I = l2
		goto t
	}
	E = l2
	F = D
u:
	if e == 0 {
		goto f
	}
	G = E + 1
	H = F + -1
	if H != 0 {
		E = G
		F = H
		goto u
	}
	I = G
t:
	if uint32(l2+6) < 7 {
		c = e
		goto d
	}
	J = I + -1
v:
	if e == 0 {
		goto f
	}
	K = J + 8
	if K != 0 {
		J = K
		goto v
	}
	c = e
d:
	ar = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[29])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if Q == 0 {
		goto w
	}
	at = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	f = at
x:
	o = 0
	if f == o {
		i = o
		j = o
		goto b
	}
	u = 0
	h = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if h == u {
		i = u
		j = u
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
y:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	d = m.Env.PyNumber_Add(m, h, g)
	a = m.M
	if d != 0 {
		goto z
	}
	i = 0
	j = h
b:
	Fn3426(m, f)
	a = m.M
	Fn3426(m, j)
	a = m.M
	Fn3426(m, i)
	a = m.M
	ac = m.G1
	Fn3445(m, ac+53062, 173, ac+4445)
	a = m.M
	p = o
A:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		k = p
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		k = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = p
c:
	m.G0 = b + 80
	return k
m:
	y = l2
	goto n
a:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	aj = m.G1
	Fn3445(m, aj+53062, 167, aj+4445)
	a = m.M
	k = r
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 53116
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 124857
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+124398, b+32)
	a = m.M
	goto a
e:
	if l2 < 1 {
		goto B
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O + 1
	c = l
	goto d
q:
	B = l2
	goto r
s:
	if e == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 53116
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 124857
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+124398, b)
	a = m.M
	goto a
w:
	au = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	f = au
	goto x
z:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(av)+64))
	if U == 0 {
		goto C
	}
	aw = m.G1
	ax = m.Env.Py_EnterRecursiveCall(m, aw+12755)
	a = m.M
	if ax == 0 {
		goto D
	}
	i = d
	j = 0
	goto b
j:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	p = X
	goto A
C:
	w = 0
	W = m.Env.PyObject_Call(m, f, d, w)
	a = m.M
	if W == w {
		i = d
		j = w
		goto b
	}
	X = W
	goto j
D:
	v = 0
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, f, d, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if V != 0 {
		X = V
		goto j
	}
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay != 0 {
		i = d
		j = v
		goto b
	}
	az = m.G1
	aA = m.G20
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.Env.PyErr_SetString(m, aB, az+51292)
	a = m.M
	i = d
	j = v
	goto b
}
func Fn3739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ag, b, ah, r, s, z, t, ai, aj, e, k, ak, al, am, l int32
	var A, u, B, an, v, ao, h, C, n, ap, aq, ar, D, E, F, as int32
	var at, au, G, c, av, H, aw, I, ax, ay, d, o, J, az, aA, w int32
	var x, K, L, N, O, i, f, P, Q, R, p, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, g, q, ad, ae, af, j int32
	var aB int64
	_, _ = am, ar
	y = 0
	ag = m.G0
	b = ag - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ah = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 39393
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 124857
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+124398, b)
	a = m.M
a:
	af = m.G1
	Fn3445(m, af+39380, 1250, af+4445)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		j = g
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		j = g
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = g
	goto c
b:
	ac = m.G1
	Fn3445(m, ac+39380, 1254, ac+4445)
	a = m.M
	g = 0
	goto d
e:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[32])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if I == 0 {
		goto p
	}
	ax = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	d = ax
q:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto r
	}
	if 1073741823 < o {
		goto j
	}
	J = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = m.G12
	if az == aA {
		goto s
	}
	i = d
	f = 0
	P = b + 60
	Q = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	R = 0
	p = Fn3456(m, i, P, Q, R)
	a = m.M
	if f == R {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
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
	if p == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		g = Y
		goto d
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	g = aa
	goto d
u:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto v
	}
	as = m.G22
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_GivenExceptionMatches(m, F, at)
	a = m.M
	if au == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	G = Fn3464(m, v)
	a = m.M
	if G == 0 {
		goto b
	}
	c = G
	goto e
w:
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
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[30])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[31])))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, an, v, ao)
	a = m.M
	if h == 0 {
		goto u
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
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	u = l
	goto g
i:
	t = 0
	ai = m.G1
	aj = Fn3571(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ai+39393, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj < t {
		goto w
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 39393
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 124857
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+124398, b+32)
	a = m.M
	goto a
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
p:
	ay = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	d = ay
	goto q
r:
	if 1073741823 < o {
		goto b
	}
	ab = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
z:
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
A:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	i = w
	f = x
	P = b + 56
	Q = 2
	goto t
}
func Fn4203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, w, ae, j, x, p, y, q, z, af, ag, r, A, s, B int32
	var k, ah, ai, aj, ak, al, C, t, u, D, am, E, F, v, d, e int32
	var an, ao, ap, aq, G, ar, H, f, c, as, I, at, au, J, K, av int32
	var L, aw, N, ax, ay, az, aA, O, P, Q, R, S, T, g, U, V int32
	var W, X, h, l, aB, aC, aD, n, Y, Z, o, aa, ab, ac, i int32
	var aE int64
	_, _ = aj, aD
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aE = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+124398, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	ac = m.G1
	Fn4106(m, ac+90873, 202, ac+3479)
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
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27538
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, l+124398, b+32)
	a = m.M
	goto b
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
e:
	ar = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[35])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(as)+76))
	if I == 0 {
		goto q
	}
	at = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, c, H, f)
	a = m.M
	J = at
r:
	K = 0
	if K <= J {
		goto s
	}
	S = 203
t:
	T = m.G1
	Fn4106(m, T+90873, S, T+3479)
	a = m.M
	g = K
i:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 0 {
		i = g
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		i = g
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto u
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
v:
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if am == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto v
	}
	v = E
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = v
	e = b + 72 + v<<2
w:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto x
	}
	h = d + 1
	goto a
l:
	ak = m.G1
	al = Fn4198(m, l3, x, b+56, b+72, l2, j, ak+93776)
	a = m.M
	if al < 0 {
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
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	af = m.G1
	ag = Fn4198(m, l3, x, b+56, b+72, l2, j, af+93776)
	a = m.M
	if ag < 0 {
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
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
x:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto w
	}
	goto e
q:
	au = m.Env.PyObject_SetAttr(m, c, H, f)
	a = m.M
	J = au
	goto r
s:
	av = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[36])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aw)+76))
	if N == 0 {
		goto C
	}
	ax = m.G5
	ay = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, c, L, ax)
	a = m.M
	O = ay
D:
	if 0 <= O {
		goto E
	}
	S = 204
	goto t
C:
	az = m.G5
	aA = m.Env.PyObject_SetAttr(m, c, L, az)
	a = m.M
	O = aA
	goto D
E:
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		g = P
		goto i
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	g = R
	goto i
}
func Fn4404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, Z, b, aa, s, t, x, ab, ac, g, l, ad, ae, af, n, y int32
	var j, ag, z, ah, A, ai, o, aj, ak, al, B, C, am, c, an, ao int32
	var D, ap, E, aq, ar, as, at, d, e, au, av, F, p, G, aw, ax int32
	var ay, az, q, H, I, J, K, L, N, O, u, v, P, h, i, Q int32
	var R, S, T, U, V, f, r, W, X, Y, k int32
	var aA int64
	_, _ = af, al
	w = 0
	Z = m.G0
	b = Z - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	aa = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	if l3 == w {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 69195
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 124857
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+124398, b)
	a = m.M
a:
	Y = m.G1
	Fn4106(m, Y+69177, 1803, Y+3479)
	a = m.M
	k = 0
b:
	m.G0 = b + 64
	return k
i:
	if c == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = m.G14
	if an != ao {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D <= ap>>1 {
		goto s
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+E<<2)))
	d = ar
j:
	if d != 0 {
		goto t
	}
	O = 1805
u:
	u = 0
	v = O
k:
	P = m.G1
	Fn4106(m, P+69177, v, P+3479)
	a = m.M
	h = u
	i = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if h == 0 {
		f = i
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		f = i
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		f = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = i
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		k = f
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		k = f
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		k = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = f
	goto b
v:
	am = m.Env.PyObject_GetAttr(m, j, z)
	a = m.M
	c = am
	goto i
w:
	if g == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
f:
	ag = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[38])))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if A == 0 {
		goto v
	}
	ai = m.T0[A].(func(*base.Module, int32, int32) int32)(m, j, z)
	a = m.M
	c = ai
	goto i
g:
	if l2 != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	j = n
	goto f
h:
	ab = m.G1
	ac = Fn4198(m, l3, l1+l2<<2, b+56, b+52, l2, s, ab+69195)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac < 0 {
		goto w
	}
	if l2 != 0 {
		j = g
		goto f
	}
	if g != 0 {
		j = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 69195
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 124857
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, l+124398, b+32)
	a = m.M
	goto a
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
q:
	N = m.G1
	Fn4106(m, N+69177, 1804, N+3479)
	a = m.M
	f = 0
	goto c
r:
	at = Fn4319(m, c)
	a = m.M
	d = at
	goto j
s:
	as = Fn4318(m, c)
	a = m.M
	d = as
	goto j
t:
	e = Fn4116(m, c, -1, 1)
	a = m.M
	if e == 0 {
		O = 1806
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = m.G14
	if au != av {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if F <= p {
		goto n
	}
	if p <= F>>1 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p + 1
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(aw+p<<2))) = d
d:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		h = e
		i = J
		goto l
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	h = e
	i = L
	goto l
z:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	q = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483646), int32(0))
	a = m.M
	if q != 0 {
		goto B
	}
	u = e
	v = 1807
	goto k
n:
	ax = m.Env.PyList_Append(m, e, d)
	a = m.M
	if 0 <= ax {
		goto d
	}
	u = e
	v = 1807
	goto k
B:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	if I != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
}
func Fn5286(m *base.Module) int32 {
	a := m.M
	var H, b, r, c, n, I, J, K, L, N, s, g, O, P, Q, R int32
	var S, t, h, T, U, V, W, X, Y, u, f, Z, aa, ab, ac, ad int32
	var ae, af, v, i, ag, ah, ai, aj, ak, al, w, j, am, an, ao, ap int32
	var aq, ar, x, k, as, at, au, av, aw, ax, y, l, ay, az, aA, aB int32
	var aC, aD, z, d, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, A, e, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, B, C int32
	var D, p, E, q, F, G, o int32
	var a2 int64
	H = m.G0
	b = H - 96
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	n = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42])))
	L = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43])))
	N = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	s = Fn5298(m, b+44, b+48, K, L, N, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45]))) = s
	if s == 0 {
		goto a
	}
	g = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	a2 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = a2
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	t = Fn5298(m, b+40, b+48, Q, R, S, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50]))) = t
	if t == 0 {
		goto a
	}
	h = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	u = Fn5298(m, b+36, b+48, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	v = Fn5298(m, b+32, b+48, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59]))) = v
	if v == 0 {
		goto a
	}
	i = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	w = Fn5298(m, b+28, b+48, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66])))
	x = Fn5298(m, b+24, b+48, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[67]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[70])))
	y = Fn5298(m, b+20, b+48, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71]))) = y
	if y == 0 {
		goto a
	}
	l = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[75])))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[76])))
	z = Fn5298(m, b+16, b+48, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77]))) = z
	if z == 0 {
		goto a
	}
	d = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	A = Fn5298(m, b+12, b+48, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89]))) = A
	if A == 0 {
		goto a
	}
	e = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	B = Fn5298(m, b+8, b+48, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95]))) = B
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
	m.G0 = b + 96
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
func Fn5530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, d, b, au, av, aw, ax, ay, i, E, az, aA, aB, F, aC, aD int32
	var G, H, n, aE, I, J, u, aF, aG, v, c, j, g, aH, aI, K int32
	var aJ, w, L, x, N, O, y, z, P, Q, aK, aL, aM, R, S, T int32
	var U, V, A, W, o, X, Y, aN, e, Z, aO, aP, aQ, aa, aR, aS int32
	var aT, ab, aU, aV, ac, f, ad, ae, af, ag, p, ah, ai, aj, ak, aW int32
	var B, aX, aY, aZ, a0, al, q, am, an, k, l, r, s, ao, ap, h int32
	var aq, ar, C, a1, as, t, D int32
	_, _ = aB, aQ
	at = m.G0
	d = at - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch au {
	case 0:
		goto q
	case 1:
		goto r
	default:
		D = 0
	}
j:
	m.G0 = d + 32
	return D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5402(m, l0)
	a = m.M
	D = t
	goto j
a:
	C = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a1 == C {
		t = C
		goto b
	}
	as = m.G1
	Fn5533(m)
	a = m.M
	Fn5391(m, as+35791, 266, as+2478)
	a = m.M
	t = C
	goto b
c:
	if h == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		h = s
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		h = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = s
	goto c
d:
	if k == 0 {
		h = l
		goto c
	}
	r = k
	s = l
	goto k
f:
	g = v
s:
	if j != 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = m.G14
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH != aI {
		goto u
	}
	if K <= g {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(aJ+g<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if L < 1073741824 {
		O = L
		y = w
		goto l
	}
	z = w
m:
	A = g + 1
	W = z
v:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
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
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if e != 0 {
		goto w
	}
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z + 85838
	aO = m.G11
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, Z+62460, d+16)
	a = m.M
x:
	k = c
	l = 0
	goto d
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	if l2 == u {
		k = J
		l = u
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = aG
	c = J
	j = aF
	goto f
q:
	av = m.G5
	if l2 == av {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aw = m.G1
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.Env.PyErr_SetString(m, ay, aw+36494)
	a = m.M
	goto a
y:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = E + 117058
		az = m.G41
		aA = *(*int32)(unsafe.Add(a, uint32(az)))
		aB = m.Env.PyErr_Format(m, aA, E+9011, d)
		a = m.M
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aC = m.G14
	if F == aC {
		goto z
	}
	aD = m.G13
	if F != aD {
		goto A
	}
z:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		H = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = G + 1
	H = 0
B:
	v = 0
	c = i
	j = H
	goto f
A:
	n = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if n == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	if I != 0 {
		v = -1
		c = n
		j = I
		goto f
	}
	r = n
	s = 0
	goto k
C:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = B
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aY
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[96])))
	al = Fn5388(m, a0, d+28, -2147483647)
	a = m.M
	if al == B {
		k = c
		l = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	D = al
	goto j
w:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
D:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aS = m.Env.PyObject_GetOptionalAttr(m, e, aR, d+24)
	a = m.M
	if aS != 0 {
		goto E
	}
	aT = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ab {
		goto F
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = ab + 1
F:
	aV = m.G5
	f = aV
G:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
H:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = f
	if p == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	aW = m.G5
	if f == aW {
		g = A
		goto s
	}
	goto C
e:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto p
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		t = T
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	t = V
	goto b
t:
	P = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if P != 0 {
		A = g
		W = P
		goto v
	}
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto e
	}
	aK = m.G25
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = Fn5413(m, Q, aL)
	a = m.M
	if aM == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
	z = y
	goto m
u:
	if K <= g {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+16+g<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		z = x
		goto m
	}
	O = N
	y = x
	goto l
E:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ac == 0 {
		k = c
		l = e
		goto d
	}
	f = ac
	goto G
}
func Fn5889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, B, aj, l, C, s, D, t, E, ak, al, u, F, v, G int32
	var n, am, an, ao, ap, aq, H, w, x, I, ar, J, K, y, e, f int32
	var as, at, au, av, L, aw, N, i, g, ax, O, ay, az, c, P, aA int32
	var aB, Q, z, R, S, aC, aD, o, T, A, U, V, W, h, X, Y int32
	var d, Z, aa, ab, ac, j, p, aE, aF, aG, q, ad, ae, r, af, ag int32
	var ah, k int32
	var aH int64
	_, _ = ao, aG
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aH = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	if l3 == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto i
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto j
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 64237
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, n+124398, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	ah = m.G1
	Fn5680(m, ah+64201, 214, ah+3791)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 64237
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 27538
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+124398, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	aw = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[99])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if O == 0 {
		goto t
	}
	ay = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, N)
	a = m.M
	c = ay
u:
	if c == 0 {
		goto v
	}
	P = 0
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[100])))
	Q = m.Env.PySequence_Contains(m, c, aB)
	a = m.M
	if Q < P {
		goto k
	}
	if Q != 1 {
		goto w
	}
	z = m.G18
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if R < 1073741824 {
		A = z
		U = R
		goto l
	}
	h = z
g:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		d = h
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		d = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = h
h:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if i == 0 {
		k = d
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		k = d
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = d
	goto d
n:
	H = (2 - l2) & 3
	if H == 0 {
		y = l2
		goto x
	}
	w = l2
	x = b + 72 + l2<<2
	I = H
y:
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if ar == 0 {
		j = w
		goto a
	}
	J = w + 1
	K = I + -1
	if K != 0 {
		w = J
		x = x + 4
		I = K
		goto y
	}
	y = J
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
z:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if as == 0 {
		j = e
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if at != 0 {
		goto A
	}
	j = e + 1
	goto a
o:
	ap = m.G1
	aq = Fn5882(m, l3, C, b+56, b+72, l2, l, ap+64237)
	a = m.M
	if aq < 0 {
		goto b
	}
	goto n
i:
	if l2 != 2 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	ak = m.G1
	al = Fn5882(m, l3, C, b+56, b+72, l2, l, ak+64237)
	a = m.M
	if al < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
A:
	au = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if au == 0 {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if av == 0 {
		goto s
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto z
	}
	goto e
t:
	az = m.Env.PyObject_GetAttr(m, g, N)
	a = m.M
	c = az
	goto u
k:
	W = m.G1
	Fn5680(m, W+64201, 228, W+3791)
	a = m.M
	h = P
	goto g
v:
	V = m.G1
	Fn5680(m, V+64201, 227, V+3791)
	a = m.M
	d = 0
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
	h = A
	goto g
w:
	S = m.Env.PySequence_Contains(m, c, i)
	a = m.M
	if S < 0 {
		goto k
	}
	aC = m.G17
	aD = m.G18
	if S == 1 {
		goto F
	}
	o = aC
G:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= T {
		h = o
		goto g
	}
	A = o
	U = T
	goto l
F:
	o = aD
	goto G
}
func Fn6007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, k, z, q, A, r, B, ae, af, s, C, t, D int32
	var l, ag, ah, ai, aj, ak, E, u, v, F, al, G, H, w, d, e int32
	var am, an, ao, ap, I, aq, J, g, f, ar, K, as, at, c, L, au int32
	var av, N, O, x, P, Q, R, S, h, T, U, V, W, i, n, aw int32
	var ax, ay, o, X, Y, p, Z, aa, ab, j int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 80179
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+124398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn5680(m, ab+80128, 820, ab+3791)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 80179
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124398, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[103])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto q
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	c = as
r:
	if c == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	x = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		Q = x
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
u:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if N != 0 {
		h = N
		goto v
	}
s:
	S = m.G1
	Fn5680(m, S+80128, 821, S+3791)
	a = m.M
	h = 0
v:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		j = h
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		j = h
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 72 + l2<<2
	F = E
x:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if al == 0 {
		i = u
		goto a
	}
	G = u + 1
	H = F + -1
	if H != 0 {
		u = G
		v = v + 4
		F = H
		goto x
	}
	w = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		i = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	aj = m.G1
	ak = Fn5882(m, l3, z, b+56, b+72, l2, k, aj+80179)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ae = m.G1
	af = Fn5882(m, l3, z, b+56, b+72, l2, k, ae+80179)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto p
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
q:
	at = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	c = at
	goto r
}
func Fn6021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	C = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 22380
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27538
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+124398, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	aa = m.G1
	Fn5680(m, aa+22329, 1109, aa+3791)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 22380
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27538
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+124398, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + x
	goto a
b:
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn5882(m, l3, C, b+64, b+80, l2, g, ah+22380)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn5882(m, l3, C, b+64, b+80, l2, g, ac+22380)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	L = d + 4
	if L != 3 {
		c = c + 16
		d = L
		goto w
	}
	goto b
	goto b
}
func Fn6024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, d, b, aE, aF, aG, aH, aI, f, J, aJ, aK, aL, p, aM, aN int32
	var K, L, q, aO, N, r, O, P, Q, aP, g, x, e, aQ, R, aR int32
	var y, S, z, T, U, A, B, V, h, C, W, X, aS, aT, aU, i int32
	var Y, Z, aa, ab, ac, ad, l, ae, af, s, ag, ah, t, aV, aW, ai int32
	var aX, D, aY, n, aj, ak, aZ, a0, a1, al, c, a2, a3, E, F, am int32
	var an, ao, ap, aq, o, ar, j, a4, as, at, au, av, aw, ax, a5, G int32
	var u, ay, az, k, v, aA, aB, H, a6, aC, w, I int32
	_ = aL
	aD = m.G0
	d = aD - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aE {
	case 0:
		goto t
	case 1:
		goto u
	default:
		I = 0
	}
j:
	m.G0 = d + 16
	return I
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5693(m, l0)
	a = m.M
	I = w
	goto j
a:
	H = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a6 == H {
		w = H
		goto c
	}
	aC = m.G1
	Fn6027(m)
	a = m.M
	Fn5680(m, aC+35791, 1123, aC+3791)
	a = m.M
	w = H
	goto c
k:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
b:
	if k == 0 {
		goto a
	}
	v = k
	goto k
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	if s == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+87)))
	if aW&16 == 0 {
		goto v
	}
	ai = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[107])))
	D = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[108])))
	aY = *(*int32)(unsafe.Add(a, uint32(D)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aX, D, aY)
	a = m.M
	if n == 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		c = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
	c = n
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G12
	if a2 == a3 {
		goto x
	}
	aq = d + 12
	o = c
	ar = -2147483647
	j = 0
y:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a4
	as = Fn5667(m, o, aq, ar)
	a = m.M
	if j == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if as != 0 {
		G = as
		goto g
	}
	k = l
	goto b
d:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		w = aa
		goto c
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	w = ac
	goto c
p:
	W = m.T0[C].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if W != 0 {
		ad = V
		l = h
		ae = W
		af = C
		goto l
	}
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		i = h
		goto d
	}
	aS = m.G25
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = Fn5704(m, X, aT)
	a = m.M
	if aU == 0 {
		k = h
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
h:
	aQ = m.G14
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x != aQ {
		goto z
	}
	if R <= g {
		i = e
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aR+g<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if S < 1073741824 {
		U = S
		A = y
		goto q
	}
	B = y
r:
	ad = g + 1
	l = e
	ae = B
	af = 0
	goto l
u:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	if l2 == O {
		k = r
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Q != 0 {
		V = P
		h = r
		C = Q
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = P
	x = aP
	e = r
	goto h
t:
	aF = m.G5
	if l2 == aF {
		goto A
	}
	if l2 == 0 {
		goto a
	}
	aG = m.G1
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	m.Env.PyErr_SetString(m, aI, aG+36494)
	a = m.M
	goto a
A:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		J = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = J + 117058
		aJ = m.G41
		aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
		aL = m.Env.PyErr_Format(m, aK, J+9011, d)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = m.G14
	if p == aM {
		goto B
	}
	aN = m.G13
	if p != aN {
		goto C
	}
B:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		g = K
		x = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = L + 1
	g = K
	x = p
	e = f
	goto h
C:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aO)+112))
	if N == 0 {
		v = q
		goto k
	}
	V = -1
	h = q
	C = N
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
	B = A
	goto r
z:
	if R <= g {
		i = e
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		B = z
		goto r
	}
	U = T
	A = z
	goto q
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	I = G
	goto j
v:
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		G = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ax + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = a5
	goto g
w:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto D
	}
	aZ = m.G22
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, ak, a0)
	a = m.M
	if a1 == 0 {
		k = l
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	al = Fn5683(m, D)
	a = m.M
	if al == 0 {
		k = l
		goto b
	}
	c = al
	goto m
x:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = am + 1
E:
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < an {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = an + 1
F:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aq = d + 8
	o = E
	ar = 2
	j = F
	goto y
}
func Fn6026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aE, c, b, aF, aG, aH, aI, aJ, e, L, aK, aL, aM, q, aN, aO int32
	var N, O, r, aP, P, s, z, Q, R, aQ, f, A, d, aR, S, aS int32
	var B, T, C, U, V, D, E, W, k, F, X, Y, aT, aU, aV, l int32
	var Z, aa, ab, ac, ad, ae, g, af, ag, t, ah, ai, aj, aW, G, aX int32
	var n, ak, al, aY, aZ, a0, am, h, a1, an, ao, ap, a2, i, aq, a3 int32
	var a4, a5, u, ar, a6, a7, a8, as, at, au, av, H, aw, a9, I, v int32
	var ax, ay, o, p, w, x, az, aA, j, aB, aC, J, ba, aD, y, K int32
	_, _ = aM, a5
	aE = m.G0
	c = aE - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aF {
	case 0:
		goto u
	case 1:
		goto v
	default:
		K = 0
	}
k:
	m.G0 = c + 32
	return K
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5693(m, l0)
	a = m.M
	K = y
	goto k
a:
	J = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ba == J {
		y = J
		goto b
	}
	aD = m.G1
	Fn6027(m)
	a = m.M
	Fn5680(m, aD+35791, 1124, aD+3791)
	a = m.M
	y = J
	goto b
c:
	if j == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
l:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		j = x
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		j = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = x
	goto c
d:
	if o == 0 {
		j = p
		goto c
	}
	w = o
	x = p
	goto l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = I
	goto k
w:
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aw {
		I = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aw + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = a9
	goto g
x:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ar + 1
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a6
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	as = 0
	at = m.Env.PyObject_VectorcallMethod(m, a8, c+24, int32(-2147483646), as)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if at == 0 {
		o = g
		p = as
		goto d
	}
	I = at
	goto g
e:
	o = u
	p = 0
	goto d
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	if t == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	aj = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[107])))
	G = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[108])))
	aX = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aW, G, aX)
	a = m.M
	if n == 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		h = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
	h = n
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = m.Env.PyObject_IsInstance(m, a1, h)
	a = m.M
	if an == -1 {
		o = g
		p = h
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if an == 0 {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if i != 0 {
		goto x
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq + 56813
	a3 = m.G11
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, aq+62460, c+16)
	a = m.M
	u = g
	goto e
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		y = ab
		goto b
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	y = ad
	goto b
r:
	X = m.T0[F].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if X != 0 {
		ae = W
		g = k
		af = X
		ag = F
		goto n
	}
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		l = k
		goto f
	}
	aT = m.G25
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = Fn5704(m, Y, aU)
	a = m.M
	if aV == 0 {
		u = k
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	l = k
	goto f
j:
	aR = m.G14
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A != aR {
		goto A
	}
	if S <= f {
		l = d
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(aS+f<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if T < 1073741824 {
		V = T
		D = B
		goto s
	}
	E = B
t:
	ae = f + 1
	g = d
	af = E
	ag = 0
	goto n
v:
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if l2 == z {
		o = s
		p = z
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if R != 0 {
		W = Q
		k = s
		F = R
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = Q
	A = aQ
	d = s
	goto j
u:
	aG = m.G5
	if l2 == aG {
		goto B
	}
	if l2 == 0 {
		goto a
	}
	aH = m.G1
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+36494)
	a = m.M
	goto a
B:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		L = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = L + 117058
		aK = m.G41
		aL = *(*int32)(unsafe.Add(a, uint32(aK)))
		aM = m.Env.PyErr_Format(m, aL, L+9011, c)
		a = m.M
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = m.G14
	if q == aN {
		goto C
	}
	aO = m.G13
	if q != aO {
		goto D
	}
C:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		f = N
		A = q
		d = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	f = N
	A = q
	d = e
	goto j
D:
	r = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if r == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aP)+112))
	if P != 0 {
		W = -1
		k = r
		F = P
		goto r
	}
	w = r
	x = 0
	goto l
s:
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
	E = D
	goto t
A:
	if S <= f {
		l = d
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+f<<2+16)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		E = C
		goto t
	}
	V = U
	D = C
	goto s
z:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto E
	}
	aY = m.G22
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, al, aZ)
	a = m.M
	if a0 == 0 {
		u = g
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	am = Fn5683(m, G)
	a = m.M
	if am == 0 {
		u = g
		goto e
	}
	h = am
	goto o
}
func Fn6120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, ae, b, af, o, p, w, ag, ah, f, j, ai, aj, ak, k, x int32
	var c, y, al, q, am, h, z, l, an, ao, ap, A, B, C, aq, ar int32
	var as, D, d, E, at, r, au, i, F, G, av, aw, ax, H, e, ay int32
	var az, I, J, K, L, N, O, P, Q, R, S, T, aA, aB, U, V int32
	var W, X, Y, Z, aa, ab, s, t, aC, u, n, ac, ad, g int32
	var aD int64
	_, _ = ak, ap
	v = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	af = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == v {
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 23985
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 124857
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+124398, b)
	a = m.M
a:
	ad = m.G1
	Fn5680(m, ad+23949, 2712, ad+3791)
	a = m.M
	g = 0
b:
	m.G0 = b + 64
	return g
j:
	if 1073741823 < u {
		g = n
		goto b
	}
	ac = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = n
	goto b
f:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	u = aC
	n = t
	goto j
c:
	ab = m.G1
	Fn5680(m, ab+23949, 2715, ab+3791)
	a = m.M
	s = 0
	if c == s {
		g = s
		goto b
	}
	t = s
	goto f
g:
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[107])))
	r = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[112])))
	au = *(*int32)(unsafe.Add(a, uint32(r)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, at, r, au)
	a = m.M
	if i == 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		e = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
	e = i
k:
	ay = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	if ay != 0 {
		goto t
	}
	az = m.Env.PyObject_IsInstance(m, c, e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if az != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N <= 1073741823 {
		goto u
	}
	g = c
	goto b
v:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto w
	}
	aq = m.G22
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_GivenExceptionMatches(m, C, ar)
	a = m.M
	if as == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	D = Fn5683(m, q)
	a = m.M
	if D == 0 {
		goto c
	}
	d = D
	goto g
x:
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
e:
	y = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[107])))
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[111])))
	am = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, al, q, am)
	a = m.M
	if h == 0 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		d = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
	d = h
	goto g
h:
	if l2 != 1 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		c = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
	c = k
	goto e
i:
	ag = m.G1
	ah = Fn5882(m, l3, l1+l2<<2, b+56, b+52, l2, o, ag+23985)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah < 0 {
		goto x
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 23985
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 124857
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, j+124398, b+32)
	a = m.M
	goto a
q:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto i
n:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
s:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto z
	}
	av = m.G22
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, G, aw)
	a = m.M
	if ax == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	H = Fn5683(m, r)
	a = m.M
	if H == 0 {
		goto n
	}
	e = H
	goto k
u:
	Y = N + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	u = Y
	n = c
	goto j
d:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
A:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	U = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483647), T)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if U != 0 {
		t = U
		goto f
	}
	X = m.G1
	Fn5680(m, X+23949, 2716, X+3791)
	a = m.M
	t = 0
	goto f
t:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto p
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
}
func Fn6127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, w, ae, i, x, t, y, af, ag, u, ah, ai, aj, ak, j int32
	var al, am, an, ao, ap, aq, k, ar, as, at, l, z, au, av, aw, ax int32
	var ay, n, A, B, o, C, D, E, F, p, v, G, az, H, I, e int32
	var aA, aB, J, K, L, N, c, O, P, aC, f, aD, aE, aF, aG, aH int32
	var q, Q, R, g, S, T, U, V, W, X, d, r, Y, Z, s, aa int32
	var ab, h int32
	var aI, ac int64
	_, _, _, _, _ = ak, an, at, ay, aA
	ad = m.G0
	b = ad - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	w = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	aI = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 81606
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 124857
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, j+124398, b+16)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	if D != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	E = m.G1
	Fn5680(m, E+81557, 2874, E+3791)
	a = m.M
	h = 0
c:
	m.G0 = b + 112
	return h
o:
	F = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[117])))
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[118])))
	if G < 1 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if az != 16 {
		goto i
	}
	H = m.G1
	I = G + -1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[118]))) = I
	e = *(*int32)(unsafe.Add(a, uint32(H+995412+I<<2)+uint32(_consts[119])))
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(e))) = ac
	aA = m.Env.PyObject_Init(m, e, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
r:
	aC = m.G2
	f = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	q = Fn6025(m, aD, aC+3026, aE, c, aF, aG, aH)
	a = m.M
	if q == 0 {
		g = c
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		d = q
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R == 0 {
		W = c
		X = q
		goto j
	}
	d = q
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		h = d
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		h = d
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	if ab != 0 {
		h = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = d
	goto c
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	if B != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l != 0 {
		goto o
	}
	z = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b)+92))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + 81606
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, z+109593, b+48)
	a = m.M
	goto a
l:
	ao = m.G1
	ap = Fn5882(m, l3, x, b+88, b+104, l2, i, ao+81606)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 81606
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 124857
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, k+124398, b+64)
	a = m.M
	goto a
h:
	if l2 != 1 {
		goto n
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 81606
	ah = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, u+109593, b)
	a = m.M
	goto a
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	af = m.G1
	ag = Fn5882(m, l3, x, b+88, b+104, l2, i, af+81606)
	a = m.M
	if ag < 0 {
		goto a
	}
	goto k
j:
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	d = X
	goto d
f:
	S = m.G1
	Fn5680(m, S+81557, 2874, S+3791)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		d = 0
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	V = 0
	if U != 0 {
		d = V
		goto d
	}
	W = g
	X = V
	goto j
i:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+152))
	J = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if J != 0 {
		c = J
		goto p
	}
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		g = K
		goto f
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	g = N
	goto f
}
func Fn6129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, k, z, q, A, r, B, ae, af, s, C, t, D int32
	var l, ag, ah, ai, aj, ak, E, u, v, F, al, G, H, w, d, e int32
	var am, an, ao, ap, I, aq, J, g, f, ar, K, as, at, c, L, au int32
	var av, N, O, x, P, Q, R, S, h, T, U, V, W, i, n, aw int32
	var ax, ay, o, X, Y, p, Z, aa, ab, j int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 57195
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+124398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn5680(m, ab+57146, 2901, ab+3791)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 57195
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124398, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[125])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto q
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	c = as
r:
	if c == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	x = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		Q = x
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
u:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if N != 0 {
		h = N
		goto v
	}
s:
	S = m.G1
	Fn5680(m, S+57146, 2903, S+3791)
	a = m.M
	h = 0
v:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		j = h
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		j = h
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 72 + l2<<2
	F = E
x:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if al == 0 {
		i = u
		goto a
	}
	G = u + 1
	H = F + -1
	if H != 0 {
		u = G
		v = v + 4
		F = H
		goto x
	}
	w = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		i = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	aj = m.G1
	ak = Fn5882(m, l3, z, b+56, b+72, l2, k, aj+57195)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ae = m.G1
	af = Fn5882(m, l3, z, b+56, b+72, l2, k, ae+57195)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto p
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
q:
	at = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	c = at
	goto r
}
func Fn6636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, q, A, ad, B, C, c, ae, af, ag, ah, ai int32
	var l, D, E, aj, F, ak, i, r, G, s, H, I, J, K, j, t int32
	var L, u, v, w, al, am, x, N, an, y, O, ao, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, n, V, W, aI, aJ, e, aK, aL, aM, aN int32
	var aO, o, X, Y, k, Z, p, b int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G10
	if h != aa {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G10
	if z != ab {
		goto k
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_lt(aP, aQ) == 0 {
		goto b
	}
	return 1
a:
	return b
d:
	return int32(uint32(p) >> 31)
e:
	if k == 0 {
		b = t
		goto a
	}
	if i&2 != 0 {
		goto l
	}
	Z = k
m:
	p = Z
	goto d
b:
	return 0
f:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if e != 0 {
		goto n
	}
	return -1
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aI - aJ
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if d != 0 {
		goto p
	}
	return -1
j:
	aj = m.G26
	if h != aj {
		goto q
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = m.G26
	if F != ak {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != r {
		goto s
	}
	j = int32(uint32(i) >> 3)
t:
	t = 0
	if j == t {
		b = t
		goto a
	}
	if j == 1 {
		goto o
	}
	L = j<<2 + 8
	u = l0 + L
	v = l1 + L
	w = j
u:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	x = al - am
	if uint32(w) < 2 {
		k = x
		goto e
	}
	N = -4
	if x == 0 {
		u = u + N
		v = v + N
		w = w + -1
		goto u
	}
	k = x
	goto e
k:
	ac = m.G26
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(q) {
		goto v
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_lt(f, base.F64_convert_i32_s(ad*(A-q&3))) == 0 {
		goto b
	}
	b = A
	goto a
v:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto w
	}
	if base.F64_lt(f, float64(0)) == 0 {
		goto b
	}
	return 1
w:
	B = q & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto x
	}
	C = 1
	if uint32(C) < uint32(B) {
		goto b
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		b = C
		goto a
	}
y:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if c != 0 {
		goto z
	}
	return -1
x:
	if B == 0 {
		return 1
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto y
z:
	ae = m.G18
	if c == ae {
		goto g
	}
	af = m.G17
	if c == af {
		goto g
	}
	ag = m.G5
	if c != ag {
		goto A
	}
g:
	ah = m.G18
	l = base.B2i32(c == ah)
B:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = l
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return l
A:
	ai = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ai
	goto B
q:
	ap = m.G27
	if h != ap {
		goto C
	}
	if l0 == l1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G27
	if aq != ar {
		goto c
	}
	R = -1
	S = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if S != R {
		goto D
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		b = R
		goto a
	}
D:
	return int32(uint32(S) >> 31)
r:
	an = m.G10
	if F != an {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto E
	}
	O = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_gt(g, base.F64_convert_i32_s(ao*(O-y&3))) != 0 {
		b = O
		goto a
	}
	goto b
s:
	G = 3
	s = i & G
	H = r & G
	if !(uint32(s) <= uint32(H)) {
		p = -1
		goto d
	}
	if !(uint32(H) <= uint32(s)) {
		p = 1
		goto d
	}
	I = 3
	J = int32(uint32(i) >> (uint(I) % 32))
	K = (J - int32(uint32(r)>>(uint(I)%32))) * (1 - s)
	if K != 0 {
		p = K
		goto d
	}
	j = J
	goto t
E:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto F
	}
	if base.F64_gt(g, float64(0)) == 0 {
		goto b
	}
	return 1
F:
	P = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto G
	}
	Q = 1
	if uint32(Q) < uint32(P) {
		b = Q
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
G:
	if P == 0 {
		goto b
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
C:
	at = m.G31
	if h != at {
		goto H
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G31
	if T != au {
		goto I
	}
	av = Fn6646(m, l0, l1)
	a = m.M
	return av
H:
	ay = m.G32
	if h != ay {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G32
	if U != az {
		goto J
	}
	aA = Fn6648(m, l0, l1)
	a = m.M
	return aA
I:
	aw = m.G32
	if T != aw {
		goto c
	}
	ax = Fn6647(m, l0, l1)
	a = m.M
	return ax
J:
	aB = m.G31
	if U != aB {
		goto c
	}
	aC = Fn6649(m, l0, l1)
	a = m.M
	return aC
p:
	aD = m.G18
	if d == aD {
		goto h
	}
	aE = m.G17
	if d == aE {
		goto h
	}
	aF = m.G5
	if d != aF {
		goto K
	}
h:
	aG = m.G18
	n = base.B2i32(d == aG)
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		b = n
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = n
	goto a
K:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	n = aH
	goto L
n:
	aK = m.G18
	if e == aK {
		goto i
	}
	aL = m.G17
	if e == aL {
		goto i
	}
	aM = m.G5
	if e != aM {
		goto M
	}
i:
	aN = m.G18
	o = base.B2i32(e == aN)
N:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		b = o
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return o
M:
	aO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	o = aO
	goto N
l:
	Z = 0 - k
	goto m
}
func Fn6822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, l, z, r, A, s, B, ae, af, t, C, u, D int32
	var n, ag, ah, ai, aj, ak, E, v, w, F, al, G, H, x, f, g int32
	var am, an, ao, ap, I, aq, J, d, h, ar, K, as, at, c, L, N int32
	var O, P, au, av, aw, ax, i, Q, R, S, e, T, U, V, W, j int32
	var o, ay, az, aA, p, X, Y, q, Z, aa, ab, k int32
	var aB int64
	_, _ = ai, aA
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	aB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 102027
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ab = m.G1
	Fn6727(m, ab+101845, 103, ab+2011)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 102027
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+124398, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[129])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto t
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = as
u:
	if c == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+52))
	O = *(*int32)(unsafe.Add(a, uint32(L)+56))
	if O == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto k
	}
	au = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = au
l:
	if i == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		e = i
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if d == 0 {
		k = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		k = e
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
n:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto v
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
w:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if al == 0 {
		j = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto w
	}
	x = G
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = x
	g = b + 72 + x<<2
x:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == 0 {
		j = f
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if an != 0 {
		goto y
	}
	j = f + 1
	goto a
o:
	aj = m.G1
	ak = Fn6809(m, l3, z, b+56, b+72, l2, l, aj+102027)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ae = m.G1
	af = Fn6809(m, l3, z, b+56, b+72, l2, l, ae+102027)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	ao = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ao == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ap == 0 {
		goto s
	}
	I = f + 4
	if I != 2 {
		f = I
		g = g + 16
		goto x
	}
	goto e
t:
	at = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = at
	goto u
j:
	Fn6709(m, c)
	a = m.M
	S = m.G1
	Fn6727(m, S+101845, 104, S+2011)
	a = m.M
	e = 0
	goto g
k:
	if N == 0 {
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if av != 0 {
		aw = Fn6730(m, c, d)
		a = m.M
		i = aw
		goto l
	}
D:
	ax = Fn6731(m, c, d)
	a = m.M
	i = ax
	goto l
}
func Fn6828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, w, x, y, an, ao, ap, z, A, aq, ar, l, B, as, h int32
	var C, at, au, av, v, D, E, e, F, f, G, H, n, I, aw, J int32
	var K, i, ax, o, ay, az, aA, L, aB, N, O, P, Q, d, R, S int32
	var j, p, q, r, s, aC, c, aD, T, t, U, V, W, X, Y, Z int32
	var k, aa, ab, ac, ad, ae, af, g, ag, ah, ai, aj, u int32
	var ak, al int64
	_, _, _ = av, ax, aA
	am = m.G0
	b = am - 48
	m.G0 = b
	if l3 == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if an&4 == x {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(y)+52))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	z = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l3, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	h = z
c:
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 53934
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, C+124813, b+32)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a:
	L = m.G1
	Fn6727(m, L+53722, 290, L+2011)
	a = m.M
	u = 0
d:
	m.G0 = b + 48
	return u
b:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		u = g
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		u = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	u = g
	goto d
h:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	g = ae
	goto b
e:
	aa = m.G1
	Fn6727(m, aa+53722, 290, aa+2011)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		g = 0
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	ad = 0
	if ac != 0 {
		g = ad
		goto b
	}
	ae = ad
	af = k
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
q:
	j = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132])))
	q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133])))
	r = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134])))
	s = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135])))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	c = m.Env.X_PyObject_GC_New(m, aC)
	a = m.M
	if c == 0 {
		k = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aD = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD + 3653
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
r:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(t)
	al = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	if q == t {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = U + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	if r == 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	if p == 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = W + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p
	if s == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < X {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = X + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		g = c
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z == 0 {
		ae = c
		af = d
		goto h
	}
	g = c
	goto b
n:
	aB = *(*int32)(unsafe.Add(a, uint32(n)+152))
	N = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if N != 0 {
		d = N
		goto i
	}
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		k = O
		goto e
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	k = Q
	goto e
f:
	if l2 != 2 {
		goto s
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
t:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
u:
	H = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[130])))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[131])))
	if I < 1 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aw != 16 {
		goto n
	}
	J = m.G1
	K = I + -1
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[131]))) = K
	i = *(*int32)(unsafe.Add(a, uint32(J+1008948+K<<2)+724))
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(i))) = ak
	ax = m.Env.PyObject_Init(m, i, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	d = i
	goto i
o:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	aq = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if aq == A {
		goto a
	}
	ar = m.Env.PyDict_Next(m, l3, b+40, b+44, int32(0))
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ar != 1 {
		h = l
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		h = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 1
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = as
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 53934
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27538
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+124398, b)
	a = m.M
	goto a
}
func Fn7440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ad, b, D, g, E, q, F, r, G, s, H, t, ae, af, u int32
	var I, v, J, w, K, h, ag, ah, ai, x, aj, ak, L, N, y, z int32
	var al, A, B, c, d, am, an, ao, ap, O, aq, P, ar, i, Q, R int32
	var j, S, T, as, k, U, at, V, au, av, e, l, aw, ax, ay, n int32
	var W, X, o, Y, Z, p, aa, ab, ac, f int32
	var az, aA int64
	_, _ = ai, ay
	C = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == C {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	E = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 94352
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, h+124398, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ac = m.G1
	Fn7328(m, ac+94134, 416, ac+2057)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 94352
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27538
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+124398, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + z
	goto a
b:
	aq = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < P {
		goto t
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = P + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	as = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = as
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	at = m.G5
	if 1073741823 < U {
		f = at
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	au = m.G5
	if V != 0 {
		f = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	av = m.G5
	f = av
	goto e
m:
	L = 3
	N = l2 & L
	if N == L {
		B = l2
		goto u
	}
	y = b + 80 + l2<<2
	z = 0
v:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al == 0 {
		goto s
	}
	A = z + 1
	if N^A != 3 {
		y = y + 4
		z = A
		goto v
	}
	B = l2 + A
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + B<<2
	d = B
w:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == 0 {
		e = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	x = 0
	aj = m.G1
	ak = Fn7379(m, l3, E, b+64, x, b+80, l2, g, aj+94352, x)
	a = m.M
	if ak < x {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	t = 0
	ae = m.G1
	af = Fn7379(m, l3, E, b+64, t, b+80, l2, g, ae+94352, t)
	a = m.M
	if af < t {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ap == 0 {
		goto r
	}
	O = d + 4
	if O != 3 {
		c = c + 16
		d = O
		goto w
	}
	goto b
	goto b
}
func Fn7441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ad, b, D, g, E, q, F, r, G, s, H, t, ae, af, u int32
	var I, v, J, w, K, h, ag, ah, ai, x, aj, ak, L, N, y, z int32
	var al, A, B, c, d, am, an, ao, ap, O, aq, P, ar, i, Q, R int32
	var j, S, T, as, k, U, at, V, au, av, e, l, aw, ax, ay, n int32
	var W, X, o, Y, Z, p, aa, ab, ac, f int32
	var az, aA int64
	_, _ = ai, ay
	C = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == C {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	E = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 94352
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, h+124398, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ac = m.G1
	Fn7328(m, ac+94134, 418, ac+2057)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 94352
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27538
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+124398, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + z
	goto a
b:
	aq = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < P {
		goto t
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = P + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	as = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = as
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	at = m.G5
	if 1073741823 < U {
		f = at
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	au = m.G5
	if V != 0 {
		f = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	av = m.G5
	f = av
	goto e
m:
	L = 3
	N = l2 & L
	if N == L {
		B = l2
		goto u
	}
	y = b + 80 + l2<<2
	z = 0
v:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al == 0 {
		goto s
	}
	A = z + 1
	if N^A != 3 {
		y = y + 4
		z = A
		goto v
	}
	B = l2 + A
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + B<<2
	d = B
w:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == 0 {
		e = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	x = 0
	aj = m.G1
	ak = Fn7379(m, l3, E, b+64, x, b+80, l2, g, aj+94352, x)
	a = m.M
	if ak < x {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	t = 0
	ae = m.G1
	af = Fn7379(m, l3, E, b+64, t, b+80, l2, g, ae+94352, t)
	a = m.M
	if af < t {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ap == 0 {
		goto r
	}
	O = d + 4
	if O != 3 {
		c = c + 16
		d = O
		goto w
	}
	goto b
	goto b
}
func Fn8028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, l, z, r, A, s, B, ae, af, t, C, u, D int32
	var n, ag, ah, ai, aj, ak, E, v, w, F, al, G, H, x, f, g int32
	var am, an, ao, ap, I, aq, J, d, h, ar, K, as, at, c, L, N int32
	var O, P, au, av, aw, ax, i, Q, R, S, e, T, U, V, W, j int32
	var o, ay, az, aA, p, X, Y, q, Z, aa, ab, k int32
	var aB int64
	_, _ = ai, aA
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	aB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 102027
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ab = m.G1
	Fn7895(m, ab+101972, 47, ab+2740)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 102027
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+124398, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[141])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto t
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = as
u:
	if c == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+52))
	O = *(*int32)(unsafe.Add(a, uint32(L)+56))
	if O == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto k
	}
	au = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = au
l:
	if i == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		e = i
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if d == 0 {
		k = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		k = e
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
n:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto v
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
w:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if al == 0 {
		j = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto w
	}
	x = G
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = x
	g = b + 72 + x<<2
x:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == 0 {
		j = f
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if an != 0 {
		goto y
	}
	j = f + 1
	goto a
o:
	aj = m.G1
	ak = Fn8023(m, l3, z, b+56, b+72, l2, l, aj+102027)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ae = m.G1
	af = Fn8023(m, l3, z, b+56, b+72, l2, l, ae+102027)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	ao = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ao == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ap == 0 {
		goto s
	}
	I = f + 4
	if I != 2 {
		f = I
		g = g + 16
		goto x
	}
	goto e
t:
	at = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = at
	goto u
j:
	Fn7861(m, c)
	a = m.M
	S = m.G1
	Fn7895(m, S+101972, 48, S+2740)
	a = m.M
	e = 0
	goto g
k:
	if N == 0 {
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if av != 0 {
		aw = Fn7898(m, c, d)
		a = m.M
		i = aw
		goto l
	}
D:
	ax = Fn7899(m, c, d)
	a = m.M
	i = ax
	goto l
}
func Fn8890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, k, z, q, A, r, B, ae, af, s, C, t, D int32
	var l, ag, ah, ai, aj, ak, E, u, v, F, al, G, H, w, d, e int32
	var am, an, ao, ap, I, aq, J, f, g, ar, K, as, at, c, L, au int32
	var av, N, O, x, P, Q, R, S, h, T, U, V, W, i, n, aw int32
	var ax, ay, o, X, Y, p, Z, aa, ab, j int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 57064
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+124398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn8736(m, ab+57021, 194, ab+3760)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 57064
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124398, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[144])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto q
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, g, J)
	a = m.M
	c = as
r:
	if c == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	N = m.Env.PyObject_VectorcallMethod(m, av, b+64, int32(-2147483645), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	x = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		Q = x
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
u:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if N != 0 {
		h = N
		goto v
	}
s:
	S = m.G1
	Fn8736(m, S+57021, 195, S+3760)
	a = m.M
	h = 0
v:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if f == 0 {
		j = h
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		j = h
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 56 + l2<<2
	F = E
x:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if al == 0 {
		i = u
		goto a
	}
	G = u + 1
	H = F + -1
	if H != 0 {
		u = G
		v = v + 4
		F = H
		goto x
	}
	w = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 56 + w<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		i = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	aj = m.G1
	ak = Fn8873(m, l3, z, b+64, b+56, l2, k, aj+57064)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	ae = m.G1
	af = Fn8873(m, l3, z, b+64, b+56, l2, k, ae+57064)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto i
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto p
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
q:
	at = m.Env.PyObject_GetAttr(m, g, J)
	a = m.M
	c = at
	goto r
}
func Fn8891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, k, z, q, A, r, B, ae, af, s, C, t, D int32
	var l, ag, ah, ai, aj, ak, E, u, v, F, al, G, H, w, d, e int32
	var am, an, ao, ap, I, aq, J, f, g, ar, K, as, at, c, L, au int32
	var av, N, O, x, P, Q, R, S, h, T, U, V, W, i, n, aw int32
	var ax, ay, o, X, Y, p, Z, aa, ab, j int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 57122
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+124398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn8736(m, ab+57079, 197, ab+3760)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 57122
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124398, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[146])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto q
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, g, J)
	a = m.M
	c = as
r:
	if c == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	N = m.Env.PyObject_VectorcallMethod(m, av, b+64, int32(-2147483645), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	x = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		Q = x
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
u:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if N != 0 {
		h = N
		goto v
	}
s:
	S = m.G1
	Fn8736(m, S+57079, 198, S+3760)
	a = m.M
	h = 0
v:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if f == 0 {
		j = h
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		j = h
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 56 + l2<<2
	F = E
x:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if al == 0 {
		i = u
		goto a
	}
	G = u + 1
	H = F + -1
	if H != 0 {
		u = G
		v = v + 4
		F = H
		goto x
	}
	w = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 56 + w<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		i = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	aj = m.G1
	ak = Fn8873(m, l3, z, b+64, b+56, l2, k, aj+57122)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	ae = m.G1
	af = Fn8873(m, l3, z, b+64, b+56, l2, k, ae+57122)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto i
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto p
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
q:
	at = m.Env.PyObject_GetAttr(m, g, J)
	a = m.M
	c = at
	goto r
}
func Fn9073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, q, A, ad, B, C, c, ae, af, ag, ah, ai int32
	var l, D, E, aj, F, ak, i, r, G, s, H, I, J, K, j, t int32
	var L, u, v, w, al, am, x, N, an, y, O, ao, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, n, V, W, aI, aJ, e, aK, aL, aM, aN int32
	var aO, o, X, Y, k, Z, p, b int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G10
	if h != aa {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G10
	if z != ab {
		goto k
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_lt(aP, aQ) == 0 {
		goto b
	}
	return 1
a:
	return b
d:
	return int32(uint32(p) >> 31)
e:
	if k == 0 {
		b = t
		goto a
	}
	if i&2 != 0 {
		goto l
	}
	Z = k
m:
	p = Z
	goto d
b:
	return 0
f:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if e != 0 {
		goto n
	}
	return -1
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aI - aJ
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if d != 0 {
		goto p
	}
	return -1
j:
	aj = m.G26
	if h != aj {
		goto q
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = m.G26
	if F != ak {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != r {
		goto s
	}
	j = int32(uint32(i) >> 3)
t:
	t = 0
	if j == t {
		b = t
		goto a
	}
	if j == 1 {
		goto o
	}
	L = j<<2 + 8
	u = l0 + L
	v = l1 + L
	w = j
u:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	x = al - am
	if uint32(w) < 2 {
		k = x
		goto e
	}
	N = -4
	if x == 0 {
		u = u + N
		v = v + N
		w = w + -1
		goto u
	}
	k = x
	goto e
k:
	ac = m.G26
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(q) {
		goto v
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_lt(f, base.F64_convert_i32_s(ad*(A-q&3))) == 0 {
		goto b
	}
	b = A
	goto a
v:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto w
	}
	if base.F64_lt(f, float64(0)) == 0 {
		goto b
	}
	return 1
w:
	B = q & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto x
	}
	C = 1
	if uint32(C) < uint32(B) {
		goto b
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		b = C
		goto a
	}
y:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if c != 0 {
		goto z
	}
	return -1
x:
	if B == 0 {
		return 1
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto y
z:
	ae = m.G18
	if c == ae {
		goto g
	}
	af = m.G17
	if c == af {
		goto g
	}
	ag = m.G5
	if c != ag {
		goto A
	}
g:
	ah = m.G18
	l = base.B2i32(c == ah)
B:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = l
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return l
A:
	ai = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ai
	goto B
q:
	ap = m.G27
	if h != ap {
		goto C
	}
	if l0 == l1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G27
	if aq != ar {
		goto c
	}
	R = -1
	S = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if S != R {
		goto D
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		b = R
		goto a
	}
D:
	return int32(uint32(S) >> 31)
r:
	an = m.G10
	if F != an {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto E
	}
	O = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_gt(g, base.F64_convert_i32_s(ao*(O-y&3))) != 0 {
		b = O
		goto a
	}
	goto b
s:
	G = 3
	s = i & G
	H = r & G
	if !(uint32(s) <= uint32(H)) {
		p = -1
		goto d
	}
	if !(uint32(H) <= uint32(s)) {
		p = 1
		goto d
	}
	I = 3
	J = int32(uint32(i) >> (uint(I) % 32))
	K = (J - int32(uint32(r)>>(uint(I)%32))) * (1 - s)
	if K != 0 {
		p = K
		goto d
	}
	j = J
	goto t
E:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto F
	}
	if base.F64_gt(g, float64(0)) == 0 {
		goto b
	}
	return 1
F:
	P = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto G
	}
	Q = 1
	if uint32(Q) < uint32(P) {
		b = Q
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
G:
	if P == 0 {
		goto b
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
C:
	at = m.G31
	if h != at {
		goto H
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G31
	if T != au {
		goto I
	}
	av = Fn9074(m, l0, l1)
	a = m.M
	return av
H:
	ay = m.G32
	if h != ay {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G32
	if U != az {
		goto J
	}
	aA = Fn9076(m, l0, l1)
	a = m.M
	return aA
I:
	aw = m.G32
	if T != aw {
		goto c
	}
	ax = Fn9075(m, l0, l1)
	a = m.M
	return ax
J:
	aB = m.G31
	if U != aB {
		goto c
	}
	aC = Fn9077(m, l0, l1)
	a = m.M
	return aC
p:
	aD = m.G18
	if d == aD {
		goto h
	}
	aE = m.G17
	if d == aE {
		goto h
	}
	aF = m.G5
	if d != aF {
		goto K
	}
h:
	aG = m.G18
	n = base.B2i32(d == aG)
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		b = n
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = n
	goto a
K:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	n = aH
	goto L
n:
	aK = m.G18
	if e == aK {
		goto i
	}
	aL = m.G17
	if e == aL {
		goto i
	}
	aM = m.G5
	if e != aM {
		goto M
	}
i:
	aN = m.G18
	o = base.B2i32(e == aN)
N:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		b = o
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return o
M:
	aO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	o = aO
	goto N
l:
	Z = 0 - k
	goto m
}
func Fn9214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, j, y, q, z, r, A, af, ag, s, B, t, C int32
	var k, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, c, I, ar, J, as, K, at, au, f, av, aw int32
	var L, N, O, P, Q, R, S, T, g, U, V, l, W, X, h, n int32
	var ax, ay, az, o, Y, Z, p, aa, ab, ac, i int32
	var aA int64
	_, _ = aj, az
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aA = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 86201
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+124398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ac = m.G1
	Fn9125(m, ac+86128, 269, ac+2093)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 86201
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, n+124398, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	ar = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[149])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if K == 0 {
		goto t
	}
	at = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	f = at
u:
	if f == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, aw, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if L == 0 {
		goto f
	}
	g = L
w:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		i = g
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		i = g
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = g
	goto d
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto x
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
y:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if am == 0 {
		h = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto y
	}
	w = F
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
z:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto A
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn9182(m, l3, y, b+56, b+72, l2, j, ak+86201)
	a = m.M
	if al < 0 {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn9182(m, l3, y, b+56, b+72, l2, j, af+86201)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
A:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto r
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto z
	}
	goto e
t:
	au = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	f = au
	goto u
f:
	T = m.G1
	Fn9125(m, T+86128, 270, T+2093)
	a = m.M
	g = 0
	goto w
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn9259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, j, y, q, z, r, A, af, ag, s, B, t, C int32
	var k, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, c, I, ar, J, as, K, at, au, f, av, aw int32
	var L, N, O, P, Q, R, S, T, g, U, V, l, W, X, h, n int32
	var ax, ay, az, o, Y, Z, p, aa, ab, ac, i int32
	var aA int64
	_, _ = aj, az
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aA = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 86201
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+124398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ac = m.G1
	Fn9125(m, ac+86079, 471, ac+2093)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 86201
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, n+124398, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	ar = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[149])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if K == 0 {
		goto t
	}
	at = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	f = at
u:
	if f == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, aw, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if L == 0 {
		goto f
	}
	g = L
w:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		i = g
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		i = g
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = g
	goto d
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto x
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
y:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if am == 0 {
		h = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto y
	}
	w = F
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
z:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto A
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn9182(m, l3, y, b+56, b+72, l2, j, ak+86201)
	a = m.M
	if al < 0 {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn9182(m, l3, y, b+56, b+72, l2, j, af+86201)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
A:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto r
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto z
	}
	goto e
t:
	au = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	f = au
	goto u
f:
	T = m.G1
	Fn9125(m, T+86079, 472, T+2093)
	a = m.M
	g = 0
	goto w
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn9263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, b, c, I, i, j, o, J, K, L, N, p, O, P, Q, R int32
	var q, S, T, U, V, r, W, X, Y, Z, s, aa, ab, ac, ad, t int32
	var ae, af, ag, ah, u, ai, aj, ak, al, v, am, an, ao, ap, aq, k int32
	var ar, as, at, au, e, av, aw, ax, ay, w, az, l, f, x, y, aA int32
	var z, g, aB, aC, aD, A, B, aE, aF, aG, aH, aI, n, h, C, D int32
	var E, F, G int32
	var d, aJ, aK, aL, aM, aN int64
	_, _, _, _ = au, ax, aD, aI
	H = m.G0
	b = H - 192
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	c = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	if l3 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + 69712
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e + 124857
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, e+124398, b+16)
	a = m.M
a:
	n = 0
i:
	h = *(*int32)(unsafe.Add(a, uint32(b+144+n)))
	if h == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	E = n + 4
	if E != 40 {
		n = E
		goto i
	}
	F = m.G1
	Fn9125(m, F+69643, 485, F+2093)
	a = m.M
	G = 0
j:
	m.G0 = b + 192
	return G
f:
	B = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B + 69712
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, B+109593, b+80)
	a = m.M
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g + 69712
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g + 124857
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, g+124398, b+48)
	a = m.M
	goto a
l:
	ay = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741824 <= w {
		goto m
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = w + 1
m:
	l = 0
n:
	f = *(*int32)(unsafe.Add(a, uint32(b+144+l)))
	if f == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	aA = m.G5
	z = l + 4
	if z != 40 {
		l = z
		goto n
	}
	G = aA
	goto j
d:
	if l2 != 1 {
		goto h
	}
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 69712
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+109593, b)
	a = m.M
	goto a
e:
	J = m.G1
	K = Fn9182(m, l3, l1+l2<<2, b+96, b+144, l2, i, J+69712)
	a = m.M
	if K < 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if L != 0 {
		goto o
	}
	N = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < p {
		goto p
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = p + 1
p:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = P
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if Q != 0 {
		goto q
	}
	R = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < q {
		goto r
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = q + 1
r:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = T
q:
	U = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if U != 0 {
		goto s
	}
	V = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto t
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = r + 1
t:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = X
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if Y != 0 {
		goto u
	}
	Z = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < s {
		goto v
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = s + 1
v:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ab
u:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ac != 0 {
		goto w
	}
	ad = m.G5
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < t {
		goto x
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = t + 1
x:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = af
w:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ag != 0 {
		goto y
	}
	ah = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < u {
		goto z
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = u + 1
z:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aj
y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ak != 0 {
		goto A
	}
	al = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < v {
		goto B
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = v + 1
B:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = an
A:
	if l2 != 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ao == 0 {
		goto k
	}
C:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ap != 0 {
		goto D
	}
	A = b + 96 | 4
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	goto e
D:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aq != 0 {
		goto l
	}
	A = b + 96 | 8
	goto f
}
func Fn9264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, b, c, I, i, j, o, J, K, L, N, p, O, P, Q, R int32
	var q, S, T, U, V, r, W, X, Y, Z, s, aa, ab, ac, ad, t int32
	var ae, af, ag, ah, u, ai, aj, ak, al, v, am, an, ao, ap, aq, k int32
	var ar, as, at, au, e, av, aw, ax, ay, w, az, l, f, x, y, aA int32
	var z, g, aB, aC, aD, A, B, aE, aF, aG, aH, aI, n, h, C, D int32
	var E, F, G int32
	var d, aJ, aK, aL, aM, aN int64
	_, _, _, _ = au, ax, aD, aI
	H = m.G0
	b = H - 192
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	c = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	if l3 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + 69712
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e + 124857
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, e+124398, b+16)
	a = m.M
a:
	n = 0
i:
	h = *(*int32)(unsafe.Add(a, uint32(b+144+n)))
	if h == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	E = n + 4
	if E != 40 {
		n = E
		goto i
	}
	F = m.G1
	Fn9125(m, F+69643, 500, F+2093)
	a = m.M
	G = 0
j:
	m.G0 = b + 192
	return G
f:
	B = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B + 69712
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, B+109593, b+80)
	a = m.M
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g + 69712
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g + 124857
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, g+124398, b+48)
	a = m.M
	goto a
l:
	ay = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741824 <= w {
		goto m
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = w + 1
m:
	l = 0
n:
	f = *(*int32)(unsafe.Add(a, uint32(b+144+l)))
	if f == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	aA = m.G5
	z = l + 4
	if z != 40 {
		l = z
		goto n
	}
	G = aA
	goto j
d:
	if l2 != 1 {
		goto h
	}
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 69712
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+109593, b)
	a = m.M
	goto a
e:
	J = m.G1
	K = Fn9182(m, l3, l1+l2<<2, b+96, b+144, l2, i, J+69712)
	a = m.M
	if K < 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if L != 0 {
		goto o
	}
	N = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < p {
		goto p
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = p + 1
p:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = P
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if Q != 0 {
		goto q
	}
	R = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < q {
		goto r
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = q + 1
r:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = T
q:
	U = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if U != 0 {
		goto s
	}
	V = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto t
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = r + 1
t:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = X
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if Y != 0 {
		goto u
	}
	Z = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < s {
		goto v
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = s + 1
v:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ab
u:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ac != 0 {
		goto w
	}
	ad = m.G5
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < t {
		goto x
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = t + 1
x:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = af
w:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ag != 0 {
		goto y
	}
	ah = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < u {
		goto z
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = u + 1
z:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aj
y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ak != 0 {
		goto A
	}
	al = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < v {
		goto B
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = v + 1
B:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = an
A:
	if l2 != 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ao == 0 {
		goto k
	}
C:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ap != 0 {
		goto D
	}
	A = b + 96 | 4
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	goto e
D:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aq != 0 {
		goto l
	}
	A = b + 96 | 8
	goto f
}
func Fn9807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ah, b, ai, t, u, D, v, E, w, F, aj, ak, al, k, am int32
	var an, ao, l, G, H, x, I, y, J, z, K, c, L, f, ap, aq int32
	var n, ar, as, at, o, N, O, p, P, Q, R, g, h, S, T, A int32
	var B, U, V, d, e, q, r, i, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, s, af, ag, j int32
	var au int64
	_, _ = ao, at
	C = 0
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ai = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	if l3 == C {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto j
	}
	switch l2 + -2 {
	case 0:
		goto k
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 60696
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+124398, b)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	if O != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	R = m.G1
	Fn9626(m, R+60624, 1992, R+2429)
	a = m.M
	j = 0
b:
	m.G0 = b + 80
	return j
c:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	i = Fn9612(m, e, q, r)
	a = m.M
	if d == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if i != 0 {
		goto p
	}
	aa = m.G1
	Fn9626(m, aa+60624, 1995, aa+2429)
	a = m.M
p:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if f == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if s == 0 {
		j = i
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		j = i
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		j = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = i
	goto b
q:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
r:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = T + 1
s:
	A = 2
	B = b + 72
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		d = h
		e = g
		q = B
		r = A
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		d = h
		e = g
		q = B
		r = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = h
	e = g
	q = B
	r = A
	goto c
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
t:
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = m.G12
	if ap == aq {
		goto q
	}
	d = 0
	e = c
	q = b + 76
	r = -2147483647
	goto c
j:
	if l2 != 3 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	goto i
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aj = m.G1
	ak = Fn9730(m, l3, l1+l2<<2, b+72, b+64, l2+-2, t, aj+60696)
	a = m.M
	if ak < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 60696
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27538
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, k+124398, b+32)
	a = m.M
	goto d
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	goto k
}
func Fn9868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, k, z, q, A, r, B, ae, af, s, C, t, D int32
	var l, ag, ah, ai, aj, ak, E, u, v, F, al, G, H, w, d, e int32
	var am, an, ao, ap, I, aq, J, g, f, ar, K, as, at, c, L, au int32
	var av, N, O, x, P, Q, R, S, h, T, U, V, W, i, n, aw int32
	var ax, ay, o, X, Y, p, Z, aa, ab, j int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 66912
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+124398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn9626(m, ab+66771, 2614, ab+2429)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 66912
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124398, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[167])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto q
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	c = as
r:
	if c == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	x = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		Q = x
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
u:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if N != 0 {
		h = N
		goto v
	}
s:
	S = m.G1
	Fn9626(m, S+66771, 2623, S+2429)
	a = m.M
	h = 0
v:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		j = h
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		j = h
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 72 + l2<<2
	F = E
x:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if al == 0 {
		i = u
		goto a
	}
	G = u + 1
	H = F + -1
	if H != 0 {
		u = G
		v = v + 4
		F = H
		goto x
	}
	w = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		i = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	aj = m.G1
	ak = Fn9730(m, l3, z, b+56, b+72, l2, k, aj+66912)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ae = m.G1
	af = Fn9730(m, l3, z, b+56, b+72, l2, k, ae+66912)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto p
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
q:
	at = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	c = at
	goto r
}
func Fn10386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, l, z, r, A, s, B, ae, af, t, C, u, D int32
	var n, ag, ah, ai, aj, ak, E, v, w, F, al, G, H, x, f, g int32
	var am, an, ao, ap, I, aq, J, d, h, ar, K, as, at, c, L, N int32
	var O, P, au, av, aw, ax, i, Q, R, S, e, T, U, V, W, j int32
	var o, ay, az, aA, p, X, Y, q, Z, aa, ab, k int32
	var aB int64
	_, _ = ai, aA
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	aB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 102027
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ab = m.G1
	Fn10248(m, ab+102004, 41, ab+2765)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 102027
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+124398, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[171])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto t
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = as
u:
	if c == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+52))
	O = *(*int32)(unsafe.Add(a, uint32(L)+56))
	if O == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto k
	}
	au = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = au
l:
	if i == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		e = i
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if d == 0 {
		k = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		k = e
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
n:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto v
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
w:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if al == 0 {
		j = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto w
	}
	x = G
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = x
	g = b + 72 + x<<2
x:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == 0 {
		j = f
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if an != 0 {
		goto y
	}
	j = f + 1
	goto a
o:
	aj = m.G1
	ak = Fn10381(m, l3, z, b+56, b+72, l2, l, aj+102027)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ae = m.G1
	af = Fn10381(m, l3, z, b+56, b+72, l2, l, ae+102027)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	ao = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ao == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ap == 0 {
		goto s
	}
	I = f + 4
	if I != 2 {
		f = I
		g = g + 16
		goto x
	}
	goto e
t:
	at = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = at
	goto u
j:
	Fn10214(m, c)
	a = m.M
	S = m.G1
	Fn10248(m, S+102004, 42, S+2765)
	a = m.M
	e = 0
	goto g
k:
	if N == 0 {
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if av != 0 {
		aw = Fn10252(m, c, d)
		a = m.M
		i = aw
		goto l
	}
D:
	ax = Fn10253(m, c, d)
	a = m.M
	i = ax
	goto l
}
func Fn10515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ad, b, D, g, E, q, F, r, G, s, H, t, ae, af, u int32
	var I, v, J, w, K, h, ag, ah, ai, x, aj, ak, L, N, y, z int32
	var al, A, B, c, d, am, an, ao, ap, O, aq, P, ar, i, Q, R int32
	var j, S, T, as, k, U, at, V, au, av, e, l, aw, ax, ay, n int32
	var W, X, o, Y, Z, p, aa, ab, ac, f int32
	var az, aA int64
	_, _ = ai, ay
	C = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == C {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	E = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 103879
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, h+124398, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ac = m.G1
	Fn10467(m, ac+103352, 24, ac+3285)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 103879
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27538
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+124398, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + z
	goto a
b:
	aq = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < P {
		goto t
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = P + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	as = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = as
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	at = m.G5
	if 1073741823 < U {
		f = at
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	au = m.G5
	if V != 0 {
		f = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	av = m.G5
	f = av
	goto e
m:
	L = 3
	N = l2 & L
	if N == L {
		B = l2
		goto u
	}
	y = b + 80 + l2<<2
	z = 0
v:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al == 0 {
		goto s
	}
	A = z + 1
	if N^A != 3 {
		y = y + 4
		z = A
		goto v
	}
	B = l2 + A
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + B<<2
	d = B
w:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == 0 {
		e = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	x = 0
	aj = m.G1
	ak = Fn10509(m, l3, E, b+64, x, b+80, l2, g, aj+103879, x)
	a = m.M
	if ak < x {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	t = 0
	ae = m.G1
	af = Fn10509(m, l3, E, b+64, t, b+80, l2, g, ae+103879, t)
	a = m.M
	if af < t {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ap == 0 {
		goto r
	}
	O = d + 4
	if O != 3 {
		c = c + 16
		d = O
		goto w
	}
	goto b
	goto b
}
func Fn10702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, A, ag, k, B, r, C, s, D, t, ah, ai, u, E, v int32
	var F, l, aj, ak, al, w, am, an, G, x, y, H, ao, I, J, z int32
	var c, d, ap, aq, ar, as, K, at, g, h, e, L, N, au, av, n int32
	var O, P, Q, R, S, T, U, V, f, W, X, Y, Z, i, o, aw int32
	var ax, ay, p, aa, ab, q, ac, ad, ae, j int32
	var az int64
	_, _ = al, ay
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	A = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	az = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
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
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ae = m.G1
	Fn10566(m, ae+87542, 255, ae+2275)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+124398, b+32)
	a = m.M
	goto b
q:
	i = c + 2
	goto a
r:
	i = c + 3
	goto a
e:
	at = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[176])))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = L + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	N = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	n = m.Env.PyObject_VectorcallMethod(m, av, b+64, int32(-2147483644), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if n == 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		f = S
		goto l
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	f = U
l:
	if h == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if g == 0 {
		j = f
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		j = f
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		j = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = f
	goto d
m:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto u
	}
	x = l2
	y = b + 56 + l2<<2
	H = G
v:
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if ao == 0 {
		i = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto v
	}
	z = I
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = z
	d = b + 56 + z<<2
w:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap == 0 {
		i = c
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aq != 0 {
		goto x
	}
	i = c + 1
	goto a
n:
	w = 0
	am = m.G1
	an = Fn10684(m, l3, B, b+64, w, b+56, l2, k, am+93776, w)
	a = m.M
	if an < w {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	ah = m.G1
	ai = Fn10684(m, l3, B, b+64, t, b+56, l2, k, ah+93776, t)
	a = m.M
	if ai < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
x:
	ar = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ar == 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if as == 0 {
		goto r
	}
	K = c + 4
	if K != 2 {
		c = K
		d = d + 16
		goto w
	}
	goto e
t:
	V = m.G1
	Fn10566(m, V+87542, 256, V+2275)
	a = m.M
	f = 0
	goto l
}
func Fn10823(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, q, A, ad, B, C, ae, D, af, i, r, E int32
	var s, F, G, H, I, j, t, J, u, v, w, ag, ah, x, K, ai int32
	var y, L, aj, N, O, c, ak, al, am, an, ao, l, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, n, V, W, aI, aJ, k, X, o, e, aK int32
	var aL, aM, aN, aO, p, Y, Z, b int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G10
	if h != aa {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G10
	if z != ab {
		goto k
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_gt(aP, aQ) == 0 {
		goto b
	}
	return 1
a:
	return b
f:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if e != 0 {
		goto l
	}
	return -1
d:
	return base.B2i32(0 < o)
e:
	if k == 0 {
		b = t
		goto a
	}
	if i&2 != 0 {
		goto m
	}
	X = k
n:
	o = X
	goto d
b:
	return 0
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aI - aJ
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if d != 0 {
		goto p
	}
	return -1
j:
	ae = m.G26
	if h != ae {
		goto q
	}
	if l0 == l1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = m.G26
	if D != af {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != r {
		goto s
	}
	j = int32(uint32(i) >> 3)
t:
	t = 0
	if j == t {
		b = t
		goto a
	}
	if j == 1 {
		goto o
	}
	J = j<<2 + 8
	u = l0 + J
	v = l1 + J
	w = j
u:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	x = ag - ah
	if uint32(w) < 2 {
		k = x
		goto e
	}
	K = -4
	if x == 0 {
		u = u + K
		v = v + K
		w = w + -1
		goto u
	}
	k = x
	goto e
k:
	ac = m.G26
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(q) {
		goto v
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_gt(f, base.F64_convert_i32_s(ad*(A-q&3))) == 0 {
		goto b
	}
	b = A
	goto a
v:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto w
	}
	if base.F64_gt(f, float64(0)) == 0 {
		goto b
	}
	return 1
w:
	B = q & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto x
	}
	C = 1
	if uint32(C) < uint32(B) {
		b = C
		goto a
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
x:
	if B == 0 {
		goto b
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
q:
	ap = m.G27
	if h != ap {
		goto y
	}
	if l0 == l1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G27
	if aq != ar {
		goto c
	}
	R = -1
	S = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if S != R {
		goto z
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		b = R
		goto a
	}
z:
	return base.B2i32(0 < S)
r:
	ai = m.G10
	if D != ai {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto A
	}
	L = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_lt(g, base.F64_convert_i32_s(aj*(L-y&3))) != 0 {
		b = L
		goto a
	}
	goto b
s:
	E = 3
	s = i & E
	F = r & E
	if !(uint32(s) <= uint32(F)) {
		o = -1
		goto d
	}
	if !(uint32(F) <= uint32(s)) {
		o = 1
		goto d
	}
	G = 3
	H = int32(uint32(i) >> (uint(G) % 32))
	I = (H - int32(uint32(r)>>(uint(G)%32))) * (1 - s)
	if I != 0 {
		o = I
		goto d
	}
	j = H
	goto t
A:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto B
	}
	if base.F64_lt(g, float64(0)) == 0 {
		goto b
	}
	return 1
B:
	N = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto C
	}
	O = 1
	if uint32(O) < uint32(N) {
		goto b
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		b = O
		goto a
	}
D:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if c != 0 {
		goto E
	}
	return -1
C:
	if N == 0 {
		return 1
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto D
E:
	ak = m.G18
	if c == ak {
		goto g
	}
	al = m.G17
	if c == al {
		goto g
	}
	am = m.G5
	if c != am {
		goto F
	}
g:
	an = m.G18
	l = base.B2i32(c == an)
G:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		b = l
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return l
F:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ao
	goto G
y:
	at = m.G31
	if h != at {
		goto H
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G31
	if T != au {
		goto I
	}
	av = Fn10830(m, l0, l1)
	a = m.M
	return av
H:
	ay = m.G32
	if h != ay {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G32
	if U != az {
		goto J
	}
	aA = Fn10832(m, l0, l1)
	a = m.M
	return aA
I:
	aw = m.G32
	if T != aw {
		goto c
	}
	ax = Fn10831(m, l0, l1)
	a = m.M
	return ax
J:
	aB = m.G31
	if U != aB {
		goto c
	}
	aC = Fn10833(m, l0, l1)
	a = m.M
	return aC
p:
	aD = m.G18
	if d == aD {
		goto h
	}
	aE = m.G17
	if d == aE {
		goto h
	}
	aF = m.G5
	if d != aF {
		goto K
	}
h:
	aG = m.G18
	n = base.B2i32(d == aG)
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		b = n
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = n
	goto a
K:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	n = aH
	goto L
m:
	X = 0 - k
	goto n
l:
	aK = m.G18
	if e == aK {
		goto i
	}
	aL = m.G17
	if e == aL {
		goto i
	}
	aM = m.G5
	if e != aM {
		goto M
	}
i:
	aN = m.G18
	p = base.B2i32(e == aN)
N:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		b = p
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return p
M:
	aO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	p = aO
	goto N
}
func Fn11315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aj, b, ak, w, x, E, al, am, e, n, an, ao, ap, o, F int32
	var c, aq, G, ar, H, as, p, at, au, av, I, J, aw, d, ax, K int32
	var ay, L, az, aA, q, N, O, P, f, aB, y, Q, aC, aD, R, S int32
	var r, aE, aF, z, T, U, i, aG, A, V, aH, aI, W, B, j, h int32
	var k, X, Y, s, t, Z, aa, g, ab, ac, ad, C, ae, af, u, v int32
	var ag, ah, ai, l int32
	var aJ int64
	_, _ = ap, av
	D = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	ak = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	if l3 == D {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 96454
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 124857
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+124398, b)
	a = m.M
a:
	ai = m.G1
	Fn11198(m, ai+96103, 78, ai+1772)
	a = m.M
	l = 0
b:
	m.G0 = b + 64
	return l
i:
	if d == 0 {
		goto c
	}
	ax = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[181])))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if L == 0 {
		goto o
	}
	az = m.T0[L].(func(*base.Module, int32, int32) int32)(m, d, K)
	a = m.M
	q = az
p:
	if q != 0 {
		goto q
	}
	N = 0
	j = N
	h = d
	k = N
d:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if j == 0 {
		g = k
		goto e
	}
	s = j
	t = k
r:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Z {
		g = t
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	if aa != 0 {
		g = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = t
e:
	if g == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	ad = m.G1
	Fn11198(m, ad+96103, 79, ad+1772)
	a = m.M
	C = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae == C {
		l = C
		goto b
	}
	u = C
	v = ae
s:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		l = u
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ah
	if ah != 0 {
		l = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	l = u
	goto b
t:
	aw = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	d = aw
	goto i
u:
	if e == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
f:
	aq = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[180])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if H == 0 {
		goto t
	}
	as = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	d = as
	goto i
g:
	if l2 != 1 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto f
h:
	al = m.G1
	am = Fn11299(m, l3, l1+l2<<2, b+56, b+52, l2, w, al+96454)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < 0 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 96454
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 124857
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+124398, b+32)
	a = m.M
	goto a
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto h
x:
	af = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(af))) = f
	u = B
	v = c
	goto s
o:
	aA = m.Env.PyObject_GetAttr(m, d, K)
	a = m.M
	q = aA
	goto p
q:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f == 0 {
		s = q
		t = 0
		goto r
	}
	aB = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[180])))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		R = y
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[180])))
	R = aD
y:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
z:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	z = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483647), r)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if z == 0 {
		j = 0
		h = f
		k = r
		goto d
	}
	i = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if i == 0 {
		j = z
		h = f
		k = r
		goto d
	}
	aG = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[182])))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		W = A
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[182])))
	W = aI
A:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = W
	B = m.Env.PyList_New(m, int32(2))
	a = m.M
	if B != 0 {
		goto x
	}
	j = 0
	h = f
	k = i
	goto d
}
func Fn11316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, af, b, ag, u, v, C, ah, ai, e, o, aj, ak, al, p, D int32
	var d, E, q, F, am, G, H, j, an, r, ao, ap, aq, I, J, ar int32
	var K, L, N, O, P, f, Q, as, k, at, au, av, aw, ax, c, R int32
	var S, ay, az, w, aA, aB, aC, l, T, x, U, V, aD, aE, aF, g int32
	var W, X, aG, aH, s, Y, Z, t, y, z, aa, A, ab, h, i, ac int32
	var ad, n int32
	var aI, ae int64
	_, _, _, _ = al, an, aq, aE
	B = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	ag = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == B {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 17715
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 124857
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, r+124398, b)
	a = m.M
a:
	P = m.G1
	Fn11198(m, P+17688, 82, P+1772)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
c:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		n = i
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		n = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto b
e:
	Fn11178(m, y)
	a = m.M
	Fn11178(m, z)
	a = m.M
	aa = m.G1
	Fn11198(m, aa+17688, 83, aa+1772)
	a = m.M
	A = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == A {
		n = A
		goto b
	}
	h = ab
	i = A
	goto c
d:
	y = 0
	z = t
	goto e
p:
	aD = m.G5
	aE = Fn11217(m, c, aD, b+64)
	a = m.M
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aF)
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g != 0 {
		goto q
	}
	y = c
	z = 0
	goto e
f:
	T = m.G1
	Fn11198(m, T+32980, 83, T+1772)
	a = m.M
	x = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		t = x
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		t = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = x
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
r:
	as = m.G2
	k = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186])))
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[187])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[188])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190])))
	c = Fn11318(m, at, as+6136, au, f, av, aw, ax)
	a = m.M
	if c == 0 {
		l = f
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(az)
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	if ay == w {
		goto p
	}
	aA = m.G1
	aB = m.G9
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+54673)
	a = m.M
	y = c
	z = w
	goto e
l:
	ar = *(*int32)(unsafe.Add(a, uint32(q)+152))
	K = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if K != 0 {
		f = K
		goto j
	}
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		l = L
		goto f
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	l = O
	goto f
s:
	if e == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	E = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[184])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[185])))
	if F < 1 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if am != 16 {
		goto l
	}
	G = m.G1
	H = F + -1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[185]))) = H
	j = *(*int32)(unsafe.Add(a, uint32(G+1055988+H<<2)+964))
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(j))) = ae
	an = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	f = j
	goto j
h:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < D {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	d = p
	goto g
i:
	ah = m.G1
	ai = Fn11299(m, l3, l1+l2<<2, b+64, b+76, l2, u, ah+17715)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto s
	}
	if l2 != 0 {
		d = e
		goto g
	}
	if e != 0 {
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 17715
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 124857
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+124398, b+32)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
q:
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
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[191])))
	s = m.Env.PyUnicode_Join(m, aH, g)
	a = m.M
	if s == 0 {
		t = g
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		h = d
		i = s
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		h = d
		i = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = d
	i = s
	goto c
}
