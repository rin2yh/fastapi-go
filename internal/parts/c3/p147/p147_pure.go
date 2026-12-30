//go:build !arm64 && !amd64

package p147

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p146"
	"unsafe"
)

func Fn739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, d, U, V, W, t, X, Y, Z, u, aa, k, ab, f, v, w int32
	var ac, ad, ae, x, y, z, A, b, af, ag, l, n, B, C, D, E int32
	var e, g, F, G, o, h, H, I, J, K, L, N, ah, O, p, ai int32
	var P, aj, ak, q, i, Q, R, c, r, al, S, j, s int32
	T = m.G0
	d = T - 16
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch U {
	case 0:
		goto k
	case 1:
		goto l
	default:
		s = 0
	}
f:
	m.G0 = d + 16
	return s
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn556(m, l0)
	a = m.M
	s = j
	goto f
a:
	r = 0
	al = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if al == r {
		j = r
		goto b
	}
	S = m.G1
	Fn699(m)
	a = m.M
	Fn543(m, S+84134, c, S+1637)
	a = m.M
	j = r
	goto b
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = m.G21
	if af == ag {
		goto m
	}
	e = 0
	g = b
	F = d + 12
	G = -2147483648
n:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	h = Fn539(m, g, F, G, o)
	a = m.M
	if e == o {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if h != 0 {
		goto o
	}
	c = 617
	goto a
l:
	if l2 != 0 {
		goto p
	}
	c = 619
	goto a
k:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = m.G5
	if l2 == W {
		goto q
	}
	t = 615
	if l2 == 0 {
		c = t
		goto a
	}
	X = m.G1
	Y = m.G12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.Env.PyErr_SetString(m, Z, X+27013)
	a = m.M
	c = t
	goto a
q:
	u = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
	k = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[1])))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aa, k, ab)
	a = m.M
	if f == 0 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		b = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
	b = f
	goto c
r:
	w = m.Env.PyErr_Occurred(m)
	a = m.M
	if w == 0 {
		goto h
	}
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_GivenExceptionMatches(m, w, ad)
	a = m.M
	if ae != 0 {
		goto s
	}
	c = 617
	goto a
h:
	x = Fn546(m, k)
	a = m.M
	if x != 0 {
		b = x
		goto c
	}
	c = 617
	goto a
s:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
p:
	y = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
		j = y
		goto b
	}
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(A))) = z + 1
	j = A
	goto b
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
t:
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = C + 1
u:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto i
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	e = n
	g = l
	F = d + 8
	G = 1
	goto n
o:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	ah = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	p = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	if P == 0 {
		goto v
	}
	aj = m.T0[P].(func(*base.Module, int32, int32) int32)(m, p, O)
	a = m.M
	q = aj
w:
	if q != 0 {
		goto x
	}
	c = 619
	goto a
v:
	ak = m.Env.PyObject_GetAttr(m, p, O)
	a = m.M
	q = ak
	goto w
x:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	s = q
	goto f
}
func Fn901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G22
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+46668)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn904(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn887(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn905(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[3])))
	if aG != aH {
		goto x
	}
	W = Fn901(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G18
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G18
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn892(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[4])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn878(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn886(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn888(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn888(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn1259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, am, an, ao, ap, aq, c, B, ar, d, as, at, au, av, C int32
	var aw, D, p, E, q, r, F, G, s, H, ax, g, I, t, u, J int32
	var ay, K, v, f, az, aA, aB, k, w, L, x, N, aC, O, y, P int32
	var aD, Q, h, z, aE, A, aF, R, S, T, l, U, V, aG, aH, aI int32
	var W, aJ, aK, aL, i, X, Y, aM, Z, aa, ab, n, ac, ad, j, ae int32
	var af, aN, ag, ah, ai, o, aj, ak, e int32
	_ = aL
	al = m.G0
	b = al - 32
	m.G0 = b
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	if am == 0 {
		goto o
	}
	ao = m.G1
	ap = m.G22
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+46668)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	ar = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	if l1 == d {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if au&64 == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if -1 < C {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aw&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aF = Fn1262(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aF {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aj = Fn1246(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj != 1 {
		goto w
	}
	e = ak
	goto a
e:
	Fn1263(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[5])))
	if aH != aI {
		goto x
	}
	W = Fn1259(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aN)
	e = j
	goto a
f:
	aE = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aE
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	ax = m.G18
	g = base.B2i32(d == ax)
	goto b
z:
	u = d + 16
	J = t
D:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ay {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aB&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aD = m.G18
	if f == aD {
		h = k
		goto d
	}
	goto c
L:
	Fn1251(m, l0)
	a = m.M
	goto e
x:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[6])))
	aL = m.Env.PyObject_GetOptionalAttr(m, c, aK, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	ab = 0
	n = Fn1211(m, i, b|4, aa+base.B2i32(l3 != ab)|-2147483648, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		j = n
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	ag = 0
	ah = Fn1245(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah == 1 {
		e = ai
		goto a
	}
	Fn1247(m, ah, ai, 0)
	a = m.M
	e = ag
	goto a
w:
	Fn1247(m, aj, ak, 0)
	a = m.M
	e = o
	goto a
}
func Fn1753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, J, b, K, o, p, s, L, N, c, k, O, P, Q, l, t int32
	var g, u, R, q, S, h, v, n, T, U, V, w, x, y, W, X int32
	var Y, z, A, d, B, C, D, Z, aa, i, E, F, G, ab, e, f int32
	var H, I, j int32
	var ac int64
	_, _ = Q, V
	r = 0
	J = m.G0
	b = J - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	K = m.G1
	ac = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	if l3 == r {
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
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 56675
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104833
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, n+104287, b)
	a = m.M
a:
	A = m.G1
	Fn1622(m, A+56656, 357, A+2331)
	a = m.M
	j = 0
b:
	m.G0 = b + 80
	return j
c:
	if f == 0 {
		j = e
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		j = e
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		j = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = e
	goto b
h:
	Fn1608(m, F)
	a = m.M
	G = m.G1
	Fn1622(m, G+56656, 358, G+2331)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = 0
	f = ab
	goto c
d:
	B = m.Env.PySequence_Contains(m, d, g)
	a = m.M
	if B < 0 {
		F = d
		goto h
	}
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
	Z = m.G10
	aa = m.G9
	if B == 1 {
		goto l
	}
	i = Z
m:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		e = i
		f = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
	e = i
	f = g
	goto c
n:
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == 0 {
		goto o
	}
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_GivenExceptionMatches(m, y, X)
	a = m.M
	if Y == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
o:
	z = Fn1634(m, q)
	a = m.M
	if z != 0 {
		d = z
		goto d
	}
p:
	F = 0
	goto h
q:
	if c == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
e:
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	q = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	S = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, R, q, S)
	a = m.M
	if h == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	d = h
	goto d
f:
	if l2 != 1 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < t {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = t + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	L = m.G1
	N = Fn1721(m, l3, l1+l2<<2, b+64, b+76, l2, o, L+56675)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N < 0 {
		goto q
	}
	if l2 != 0 {
		g = c
		goto e
	}
	if c != 0 {
		g = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 56675
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104833
	O = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, k+104287, b+32)
	a = m.M
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < s {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = s + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto g
l:
	i = aa
	goto m
}
func Fn1755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, J, b, K, o, p, s, L, N, c, k, O, P, Q, l, t int32
	var g, u, R, q, S, h, v, n, T, U, V, w, x, y, W, X int32
	var Y, z, A, d, B, C, D, Z, aa, i, E, F, G, ab, e, f int32
	var H, I, j int32
	var ac int64
	_, _ = Q, V
	r = 0
	J = m.G0
	b = J - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	K = m.G1
	ac = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	if l3 == r {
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
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 56675
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104833
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, n+104287, b)
	a = m.M
a:
	A = m.G1
	Fn1622(m, A+56656, 375, A+2331)
	a = m.M
	j = 0
b:
	m.G0 = b + 80
	return j
c:
	if f == 0 {
		j = e
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		j = e
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		j = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = e
	goto b
h:
	Fn1608(m, F)
	a = m.M
	G = m.G1
	Fn1622(m, G+56656, 376, G+2331)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = 0
	f = ab
	goto c
d:
	B = m.Env.PySequence_Contains(m, d, g)
	a = m.M
	if B < 0 {
		F = d
		goto h
	}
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
	Z = m.G10
	aa = m.G9
	if B == 1 {
		goto l
	}
	i = Z
m:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		e = i
		f = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
	e = i
	f = g
	goto c
n:
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == 0 {
		goto o
	}
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_GivenExceptionMatches(m, y, X)
	a = m.M
	if Y == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
o:
	z = Fn1634(m, q)
	a = m.M
	if z != 0 {
		d = z
		goto d
	}
p:
	F = 0
	goto h
q:
	if c == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
e:
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	q = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	S = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, R, q, S)
	a = m.M
	if h == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	d = h
	goto d
f:
	if l2 != 1 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < t {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = t + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	L = m.G1
	N = Fn1721(m, l3, l1+l2<<2, b+64, b+76, l2, o, L+56675)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N < 0 {
		goto q
	}
	if l2 != 0 {
		g = c
		goto e
	}
	if c != 0 {
		g = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 56675
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104833
	O = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, k+104287, b+32)
	a = m.M
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < s {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = s + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto g
l:
	i = aa
	goto m
}
func Fn1849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, am, an, ao, ap, aq, c, B, ar, d, as, at, au, av, C int32
	var aw, D, p, E, q, r, F, G, s, H, ax, g, I, t, u, J int32
	var ay, K, v, f, az, aA, aB, k, w, L, x, N, aC, O, y, P int32
	var aD, Q, h, z, aE, A, aF, R, S, T, l, U, V, aG, aH, aI int32
	var W, aJ, aK, aL, i, X, Y, aM, Z, aa, ab, n, ac, ad, j, ae int32
	var af, aN, ag, ah, ai, o, aj, ak, e int32
	_ = aL
	al = m.G0
	b = al - 32
	m.G0 = b
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	if am == 0 {
		goto o
	}
	ao = m.G1
	ap = m.G22
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+46668)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	ar = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	if l1 == d {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if au&64 == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if -1 < C {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aw&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aF = Fn1852(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aF {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aj = Fn1835(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj != 1 {
		goto w
	}
	e = ak
	goto a
e:
	Fn1853(m, l1, l2, l3, 0)
	a = m.M
	goto v
u:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[10])))
	if aH != aI {
		goto x
	}
	W = Fn1849(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aN)
	e = j
	goto a
f:
	aE = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aE
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	ax = m.G18
	g = base.B2i32(d == ax)
	goto b
z:
	u = d + 16
	J = t
D:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ay {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aB&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aD = m.G18
	if f == aD {
		h = k
		goto d
	}
	goto c
L:
	Fn1840(m, l0)
	a = m.M
	goto e
x:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[11])))
	aL = m.Env.PyObject_GetOptionalAttr(m, c, aK, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	ab = 0
	n = Fn1810(m, i, b|4, aa+base.B2i32(l3 != ab)|-2147483648, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		j = n
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	ag = 0
	ah = Fn1834(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah == 1 {
		e = ai
		goto a
	}
	Fn1836(m, ah, ai, 0)
	a = m.M
	e = ag
	goto a
w:
	Fn1836(m, aj, ak, 0)
	a = m.M
	e = o
	goto a
}
func Fn2471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G22
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+46668)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn2474(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn2456(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn2475(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[12])))
	if aG != aH {
		goto x
	}
	W = Fn2471(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G18
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G18
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn2461(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[13])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn2465(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn2455(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn2457(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn2457(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn2693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, am, an, ao, ap, aq, c, B, ar, d, as, at, au, av, C int32
	var aw, D, p, E, q, r, F, G, s, H, ax, g, I, t, u, J int32
	var ay, K, v, f, az, aA, aB, k, w, L, x, N, aC, O, y, P int32
	var aD, Q, h, z, aE, A, aF, R, S, T, l, U, V, aG, aH, aI int32
	var W, aJ, aK, aL, i, X, Y, aM, Z, aa, ab, n, ac, ad, j, ae int32
	var af, aN, ag, ah, ai, o, aj, ak, e int32
	_ = aL
	al = m.G0
	b = al - 32
	m.G0 = b
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	if am == 0 {
		goto o
	}
	ao = m.G1
	ap = m.G22
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+46668)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	ar = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	if l1 == d {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if au&64 == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if -1 < C {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aw&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aF = Fn2696(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aF {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aj = Fn2681(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj != 1 {
		goto w
	}
	e = ak
	goto a
e:
	Fn2697(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[14])))
	if aH != aI {
		goto x
	}
	W = Fn2693(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aN)
	e = j
	goto a
f:
	aE = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aE
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	ax = m.G18
	g = base.B2i32(d == ax)
	goto b
z:
	u = d + 16
	J = t
D:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ay {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aB&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aD = m.G18
	if f == aD {
		h = k
		goto d
	}
	goto c
L:
	Fn2686(m, l0)
	a = m.M
	goto e
x:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[15])))
	aL = m.Env.PyObject_GetOptionalAttr(m, c, aK, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	ab = 0
	n = Fn2650(m, i, b|4, aa+base.B2i32(l3 != ab)|-2147483648, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		j = n
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	ag = 0
	ah = Fn2680(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah == 1 {
		e = ai
		goto a
	}
	Fn2682(m, ah, ai, 0)
	a = m.M
	e = ag
	goto a
w:
	Fn2682(m, aj, ak, 0)
	a = m.M
	e = o
	goto a
}
func Fn3073(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, f, p, q, r, e, g, s, t, h, c, u, v, w, x int32
	var d, i, j, k, l, n int32
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b == 0 {
		goto a
	}
	o = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f {
		goto d
	}
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(p))) = f + 1
d:
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(r)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g {
		h = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	h = t
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto b
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16])))
	w = m.G5
	x = m.Env.PyDict_SetItem(m, c, v, w)
	a = m.M
	if x < 0 {
		goto b
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	return d
a:
	n = m.G1
	Fn3081(m, n+80610, 419, n+843)
	a = m.M
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	if c == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn3114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, am, an, ao, ap, aq, c, B, ar, d, as, at, au, av, C int32
	var aw, D, p, E, q, r, F, G, s, H, ax, g, I, t, u, J int32
	var ay, K, v, f, az, aA, aB, k, w, L, x, N, aC, O, y, P int32
	var aD, Q, h, z, aE, A, aF, R, S, T, l, U, V, aG, aH, aI int32
	var W, aJ, aK, aL, i, X, Y, aM, Z, aa, ab, n, ac, ad, j, ae int32
	var af, aN, ag, ah, ai, o, aj, ak, e int32
	_ = aL
	al = m.G0
	b = al - 32
	m.G0 = b
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	if am == 0 {
		goto o
	}
	ao = m.G1
	ap = m.G22
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+46668)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	ar = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	if l1 == d {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if au&64 == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if -1 < C {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aw&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aF = Fn3117(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aF {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aj = Fn3101(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj != 1 {
		goto w
	}
	e = ak
	goto a
e:
	Fn3118(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[17])))
	if aH != aI {
		goto x
	}
	W = Fn3114(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aN)
	e = j
	goto a
f:
	aE = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aE
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	ax = m.G18
	g = base.B2i32(d == ax)
	goto b
z:
	u = d + 16
	J = t
D:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ay {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aB&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aD = m.G18
	if f == aD {
		h = k
		goto d
	}
	goto c
L:
	Fn3106(m, l0)
	a = m.M
	goto e
x:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[18])))
	aL = m.Env.PyObject_GetOptionalAttr(m, c, aK, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	ab = 0
	n = Fn3071(m, i, b|4, aa+base.B2i32(l3 != ab)|-2147483648, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		j = n
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	ag = 0
	ah = Fn3100(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah == 1 {
		e = ai
		goto a
	}
	Fn3102(m, ah, ai, 0)
	a = m.M
	e = ag
	goto a
w:
	Fn3102(m, aj, ak, 0)
	a = m.M
	e = o
	goto a
}
func Fn3455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, G, b, H, k, l, q, I, J, d, f, K, L, N, g, r int32
	var c, n, s, o, O, P, e, t, Q, R, u, v, w, x, y, h int32
	var S, T, U, z, A, B, C, i, D, E, F, j int32
	var V int64
	_, _ = N, U
	p = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	H = m.G1
	V = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	if l3 == p {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 9277
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104833
	S = m.G12
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+104287, b)
	a = m.M
a:
	F = m.G1
	Fn3370(m, F+9265, 225, F+2398)
	a = m.M
	j = 0
d:
	m.G0 = b + 64
	return j
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		j = i
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		j = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
	goto d
b:
	C = m.G1
	Fn3370(m, C+9265, 231, C+2398)
	a = m.M
	i = 0
	goto g
l:
	if 1073741823 < o {
		goto b
	}
	B = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
m:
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
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		o = n
		goto n
	}
	s = n + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	o = s
n:
	O = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[20])))
	if e == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
o:
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[21])))
	u = m.Env.PyObject_VectorcallMethod(m, R, b+56, int32(-2147483647), e)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto h
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto i
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if u == 0 {
		goto b
	}
	i = u
	goto g
e:
	if l2 != 1 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	c = g
	goto c
f:
	I = m.G1
	J = Fn3425(m, l3, l1+l2<<2, b+56, b+52, l2, k, I+9277)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < 0 {
		goto m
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 9277
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104833
	K = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+104287, b+32)
	a = m.M
	goto a
j:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn3460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, k, l, p, I, J, e, f, K, L, N, g, q int32
	var d, O, r, P, s, Q, h, R, S, T, t, u, U, c, v, w int32
	var V, W, x, y, n, z, A, B, C, i, D, E, F, j int32
	var X int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	H = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 9921
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104833
	R = m.G12
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+104287, b)
	a = m.M
a:
	F = m.G1
	Fn3370(m, F+9909, 274, F+2398)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
k:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, W, b+56, int32(-2147483647), w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		A = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	A = z
l:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if x != 0 {
		i = x
		goto m
	}
j:
	C = m.G1
	Fn3370(m, C+9909, 275, C+2398)
	a = m.M
	i = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	U = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = U
	goto g
o:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[22])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto n
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = Q
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	d = g
	goto b
f:
	I = m.G1
	J = Fn3425(m, l3, l1+l2<<2, b+56, b+52, l2, k, I+9921)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < 0 {
		goto o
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 9921
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104833
	K = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+104287, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn3478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, G, b, H, k, l, q, I, J, d, f, K, L, N, g, r int32
	var c, n, s, o, O, P, e, t, Q, R, u, v, w, x, y, h int32
	var S, T, U, z, A, B, C, i, D, E, F, j int32
	var V int64
	_, _ = N, U
	p = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	H = m.G1
	V = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	if l3 == p {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 9277
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104833
	S = m.G12
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+104287, b)
	a = m.M
a:
	F = m.G1
	Fn3370(m, F+9233, 365, F+2398)
	a = m.M
	j = 0
d:
	m.G0 = b + 64
	return j
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		j = i
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		j = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
	goto d
b:
	C = m.G1
	Fn3370(m, C+9233, 371, C+2398)
	a = m.M
	i = 0
	goto g
l:
	if 1073741823 < o {
		goto b
	}
	B = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
m:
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
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		o = n
		goto n
	}
	s = n + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	o = s
n:
	O = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[20])))
	if e == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
o:
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[21])))
	u = m.Env.PyObject_VectorcallMethod(m, R, b+56, int32(-2147483647), e)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto h
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto i
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if u == 0 {
		goto b
	}
	i = u
	goto g
e:
	if l2 != 1 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	c = g
	goto c
f:
	I = m.G1
	J = Fn3425(m, l3, l1+l2<<2, b+56, b+52, l2, k, I+9277)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < 0 {
		goto m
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 9277
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104833
	K = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+104287, b+32)
	a = m.M
	goto a
j:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn3651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G22
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+46668)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn3654(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn3638(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn3655(m, l1, l2, l3, 0)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[24])))
	if aG != aH {
		goto x
	}
	W = Fn3651(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G18
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G18
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn3643(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[25])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn3608(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn3637(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn3639(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn3639(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn3720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, c, f, C, d, D, E, F, g, G, h, i, H, I, J, K int32
	var j, k, L, l, n, N, o, O, p, P, q, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, r, ad, s, t, u, ae, v, w int32
	var af, ag, x, ah, y, z, ai, aj, ak, al, b int32
	var am, an, A, e, ao float64
	_ = Z
	B = m.G0
	c = B - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = m.G29
	if f != C {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = m.G29
	if d != D {
		goto h
	}
	am = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	E = m.Env.PyFloat_FromDouble(m, base.F64_add(am, an))
	a = m.M
	b = E
a:
	m.G0 = c + 16
	return b
g:
	aa = m.G28
	if f != aa {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = m.G28
	if ab != ac {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = ad * (1 - r&3)
	if s != 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t <= 1073741823 {
		goto l
	}
	b = l1
	goto a
h:
	F = m.G28
	if d != F {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(g) {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = G * (1 - g&3)
	if h != 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 1073741823 {
		goto p
	}
	b = l0
	goto a
m:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if J&1 == 0 {
		goto d
	}
	K = m.G29
	j = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if j == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto d
	}
	L = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = L
	goto a
e:
	ao = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	I = m.Env.PyFloat_FromDouble(m, base.F64_add(e, ao))
	a = m.M
	b = I
	goto a
o:
	e = base.F64_convert_i32_s(h)
	goto e
n:
	A = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(A, float64(-1)) != 0 {
		e = A
		goto e
	}
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		e = float64(-1)
		goto e
	}
	b = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto b
	}
	N = m.G37
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if N != o {
		b = o
		goto a
	}
	O = m.G37
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < p {
		goto b
	}
	P = m.G37
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = q
	if q != 0 {
		goto b
	}
	Q = m.G37
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 43
	if l2 == 0 {
		goto q
	}
	R = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(R)
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+104678, c)
	a = m.M
	b = 0
	goto a
i:
	if l2 == 0 {
		goto r
	}
	ak = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = ak
	goto a
c:
	aj = Fn3726(m, l0, l1, l2)
	a = m.M
	b = aj
	goto a
f:
	ah = m.G28
	y = *(*int32)(unsafe.Add(a, uint32(ah)+48))
	if y == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto c
	}
	ai = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ai
	goto a
j:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ag&1 == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x <= 1073741823 {
		goto s
	}
	b = l0
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(u) {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = ae * (1 - u&3)
	if v != 0 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w <= 1073741823 {
		goto u
	}
	b = l0
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	b = l1
	goto a
t:
	af = m.Env.PyLong_FromSsize_t(m, v+s)
	a = m.M
	b = af
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	b = l0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	b = l0
	goto a
r:
	al = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = al
	goto a
}
func Fn3733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, i, b, ae, af, r, ag, ah, ai, e, A, aj, ak, al, j, am int32
	var an, B, C, k, l, D, E, F, ao, f, s, c, ap, G, aq, t int32
	var H, u, I, J, v, w, ar, K, L, g, x, N, O, as, at, au int32
	var h, P, Q, R, S, T, U, y, V, W, n, X, Y, av, aw, ax int32
	var Z, o, aa, ab, d, p, ay, ac, q, z int32
	_ = al
	ad = m.G0
	i = ad - 16
	m.G0 = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ae {
	case 0:
		goto m
	case 1:
		goto n
	default:
		z = 0
	}
g:
	m.G0 = i + 16
	return z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3633(m, l0)
	a = m.M
	z = q
	goto g
a:
	Fn3595(m, d)
	a = m.M
	p = 0
	Fn3595(m, p)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ay == p {
		q = p
		goto b
	}
	ac = m.G1
	Fn3736(m)
	a = m.M
	Fn3622(m, ac+26603, 193, ac+2194)
	a = m.M
	q = p
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	if n == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[26])))
	Z = m.Env.PyNumber_Remainder(m, aw, ax)
	a = m.M
	if Z == 0 {
		d = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	z = Z
	goto g
c:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		q = R
		goto b
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	q = T
	goto b
j:
	N = m.T0[x].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if N != 0 {
		U = L
		y = g
		V = x
		W = N
		goto h
	}
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		h = g
		goto c
	}
	as = m.G23
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = Fn3644(m, O, at)
	a = m.M
	if au == 0 {
		d = g
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	h = g
	goto c
o:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+112))
	if K == 0 {
		d = k
		goto a
	}
	L = -1
	g = k
	x = K
	goto j
f:
	ap = m.G32
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != ap {
		goto p
	}
	if G <= f {
		h = c
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(aq+f<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if H < 1073741824 {
		J = H
		v = t
		goto k
	}
	w = t
l:
	U = f + 1
	y = c
	V = 0
	W = w
	goto h
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	if l2 == D {
		d = l
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F != 0 {
		L = E
		g = l
		x = F
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = E
	s = ao
	c = l
	goto f
m:
	af = m.G5
	if l2 == af {
		goto q
	}
	r = 0
	if l2 == r {
		d = r
		goto a
	}
	ag = m.G1
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+27013)
	a = m.M
	d = r
	goto a
q:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(i))) = A + 97487
		aj = m.G38
		ak = *(*int32)(unsafe.Add(a, uint32(aj)))
		al = m.Env.PyErr_Format(m, ak, A+7505, i)
		a = m.M
		d = 0
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = m.G32
	if j == am {
		goto r
	}
	an = m.G31
	if j != an {
		goto s
	}
r:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		f = B
		s = j
		c = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
	f = B
	s = j
	c = e
	goto f
s:
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k != 0 {
		goto o
	}
	d = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
	w = v
	goto l
p:
	if G <= f {
		h = c
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+f<<2+16)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		w = u
		goto l
	}
	J = I
	v = u
	goto k
}
func Fn4160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, k, l, p, I, J, e, f, K, L, N, g, q int32
	var d, O, r, P, s, Q, h, R, S, T, t, u, U, c, v, w int32
	var V, W, x, y, n, z, A, B, C, i, D, E, F, j int32
	var X int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	H = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 36203
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104833
	R = m.G12
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+104287, b)
	a = m.M
a:
	F = m.G1
	Fn4053(m, F+36087, 432, F+1180)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
k:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, W, b+56, int32(-2147483647), w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		A = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	A = z
l:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if x != 0 {
		i = x
		goto m
	}
j:
	C = m.G1
	Fn4053(m, C+36087, 433, C+1180)
	a = m.M
	i = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	U = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = U
	goto g
o:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[28])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto n
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = Q
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	d = g
	goto b
f:
	I = m.G1
	J = Fn4093(m, l3, l1+l2<<2, b+56, b+52, l2, k, I+36203)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < 0 {
		goto o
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 36203
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104833
	K = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+104287, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn4163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, k, l, p, I, J, e, f, K, L, N, g, q int32
	var d, O, r, P, s, Q, h, R, S, T, t, u, U, c, v, w int32
	var V, W, x, y, n, z, A, B, C, i, D, E, F, j int32
	var X int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	H = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 36203
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104833
	R = m.G12
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+104287, b)
	a = m.M
a:
	F = m.G1
	Fn4053(m, F+36054, 478, F+1180)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
k:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, W, b+56, int32(-2147483647), w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		A = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	A = z
l:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if x != 0 {
		i = x
		goto m
	}
j:
	C = m.G1
	Fn4053(m, C+36054, 479, C+1180)
	a = m.M
	i = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	U = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = U
	goto g
o:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[28])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto n
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = Q
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	d = g
	goto b
f:
	I = m.G1
	J = Fn4093(m, l3, l1+l2<<2, b+56, b+52, l2, k, I+36203)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < 0 {
		goto o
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 36203
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104833
	K = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+104287, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn4166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, k, l, p, I, J, e, f, K, L, N, g, q int32
	var d, O, r, P, s, Q, h, R, S, T, t, u, U, c, v, w int32
	var V, W, x, y, n, z, A, B, C, i, D, E, F, j int32
	var X int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	H = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 36203
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104833
	R = m.G12
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+104287, b)
	a = m.M
a:
	F = m.G1
	Fn4053(m, F+36118, 496, F+1180)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
k:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, W, b+56, int32(-2147483647), w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		A = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	A = z
l:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if x != 0 {
		i = x
		goto m
	}
j:
	C = m.G1
	Fn4053(m, C+36118, 497, C+1180)
	a = m.M
	i = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	U = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = U
	goto g
o:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[28])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto n
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = Q
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	d = g
	goto b
f:
	I = m.G1
	J = Fn4093(m, l3, l1+l2<<2, b+56, b+52, l2, k, I+36203)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < 0 {
		goto o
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 36203
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104833
	K = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+104287, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn4232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G22
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+46668)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn4235(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn4220(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn4236(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[30])))
	if aG != aH {
		goto x
	}
	W = Fn4232(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G18
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G18
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn4225(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[31])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn4192(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn4219(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn4221(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn4221(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn4396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, am, an, ao, ap, aq, c, B, ar, d, as, at, au, av, C int32
	var aw, D, p, E, q, r, F, G, s, H, ax, g, I, t, u, J int32
	var ay, K, v, f, az, aA, aB, k, w, L, x, N, aC, O, y, P int32
	var aD, Q, h, z, aE, A, aF, R, S, T, l, U, V, aG, aH, aI int32
	var W, aJ, aK, aL, i, X, Y, aM, Z, aa, ab, n, ac, ad, j, ae int32
	var af, aN, ag, ah, ai, o, aj, ak, e int32
	_ = aL
	al = m.G0
	b = al - 32
	m.G0 = b
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	if am == 0 {
		goto o
	}
	ao = m.G1
	ap = m.G22
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+46668)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	ar = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	if l1 == d {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if au&64 == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if -1 < C {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aw&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aF = Fn4399(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aF {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aj = Fn4384(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj != 1 {
		goto w
	}
	e = ak
	goto a
e:
	Fn4400(m, l1, l2, l3, 0)
	a = m.M
	goto v
u:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[32])))
	if aH != aI {
		goto x
	}
	W = Fn4396(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aN)
	e = j
	goto a
f:
	aE = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aE
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	ax = m.G18
	g = base.B2i32(d == ax)
	goto b
z:
	u = d + 16
	J = t
D:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ay {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aB&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aD = m.G18
	if f == aD {
		h = k
		goto d
	}
	goto c
L:
	Fn4389(m, l0)
	a = m.M
	goto e
x:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[33])))
	aL = m.Env.PyObject_GetOptionalAttr(m, c, aK, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	ab = 0
	n = Fn4371(m, i, b|4, aa+base.B2i32(l3 != ab)|-2147483648, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		j = n
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	ag = 0
	ah = Fn4383(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah == 1 {
		e = ai
		goto a
	}
	Fn4385(m, ah, ai, 0)
	a = m.M
	e = ag
	goto a
w:
	Fn4385(m, aj, ak, 0)
	a = m.M
	e = o
	goto a
}
func Fn4539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, b, r, s, t, S, o, g, T, U, c, V, h, W, u, v int32
	var w, p, d, X, Y, x, y, Z, z, aa, e, ab, A, ac, B, q int32
	var C, i, ad, ae, af, D, E, j, F, G, H, I, J, f, k, ag int32
	var K, L, l, N, O, P, ah, Q, ai, aj, n int32
	var ak int64
	_ = af
	R = m.G0
	b = R - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	ak = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	if l2 == 0 {
		goto e
	}
	o = m.Env.PyDict_Size(m, l2)
	a = m.M
	if o <= -1 {
		goto a
	}
	if o == 0 {
		goto e
	}
	g = 0
	T = m.G1
	U = Fn4490(m, l2, g, b+24, b+40, g, o, T+35037, g)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if U < g {
		goto k
	}
	V = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(V)))
	if c != 0 {
		p = c
		d = h
		goto l
	}
	if 1073741823 < h {
		v = h
		goto m
	}
	W = m.G5
	u = h + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = u
	v = u
m:
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	p = w
	d = v
l:
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if X != 0 {
		f = p
		k = d
		goto f
	}
	if 1073741823 < d {
		y = d
		goto n
	}
	Y = m.G5
	x = d + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = x
	y = x
n:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	f = p
	k = y
f:
	if 1073741823 < k {
		goto o
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = k + 1
o:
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
b:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = m.G5
	if 1073741824 <= P {
		n = ah
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	ai = m.G5
	if Q != 0 {
		n = ai
		goto c
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	aj = m.G5
	n = aj
c:
	m.G0 = b + 48
	return n
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= H {
		goto h
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	if I != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
h:
	J = m.G1
	Fn4346(m, J+35021, 423, J+2225)
	a = m.M
	n = 0
	goto c
k:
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
	if s < 0 {
		goto p
	}
	z = 1073741824
	aa = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	if e < z {
		goto q
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	q = e
i:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	f = C
	k = q
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 35037
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 21920
	ad = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, i+104287, b)
	a = m.M
	goto a
q:
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(A))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	if e == 1073741823 {
		q = z
		goto i
	}
	ac = m.G5
	B = e + 2
	*(*int32)(unsafe.Add(a, uint32(ac))) = B
	q = B
	goto i
}
func Fn4596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, K, b, L, n, o, r, N, s, O, c, j, P, Q, R, k int32
	var t, g, u, S, p, T, h, v, l, U, V, W, w, x, y, X int32
	var Y, Z, z, A, d, aa, B, C, D, E, F, G, H, ab, e, f int32
	var I, J, i int32
	var ac int64
	_, _ = R, W
	q = 0
	K = m.G0
	b = K - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	L = m.G1
	ac = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	if l3 == q {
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
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 11563
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104833
	U = m.G12
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, l+104287, b)
	a = m.M
a:
	A = m.G1
	Fn4346(m, A+11556, 1192, A+2225)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
c:
	if f == 0 {
		i = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		i = e
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		i = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = e
	goto b
h:
	Fn4328(m, G)
	a = m.M
	H = m.G1
	Fn4346(m, H+11556, 1193, H+2225)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = 0
	f = ab
	goto c
d:
	aa = m.Env.PyObject_DelItem(m, d, g)
	a = m.M
	if aa < 0 {
		G = d
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	D = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		e = D
		f = g
		goto c
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = E + 1
	e = F
	f = g
	goto c
l:
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == 0 {
		goto m
	}
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_GivenExceptionMatches(m, y, Y)
	a = m.M
	if Z == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
m:
	z = Fn4370(m, p)
	a = m.M
	if z != 0 {
		d = z
		goto d
	}
n:
	G = 0
	goto h
o:
	if c == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
e:
	u = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[37])))
	p = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[38])))
	T = *(*int32)(unsafe.Add(a, uint32(p)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, S, p, T)
	a = m.M
	if h == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	d = h
	goto d
f:
	if l2 != 1 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < t {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	g = k
	goto e
g:
	N = m.G1
	s = 0
	O = Fn4490(m, l3, l1+l2<<2, b+64, b+76, l2, n, N+11563, s)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O < s {
		goto o
	}
	if l2 != 0 {
		g = c
		goto e
	}
	if c != 0 {
		g = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 11563
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	P = m.G12
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+104287, b+32)
	a = m.M
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < r {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = r + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto g
}
func Fn4606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, K, b, L, n, o, r, N, s, O, c, j, P, Q, R, k int32
	var t, g, u, S, p, T, h, v, l, U, V, W, w, x, y, X int32
	var Y, Z, z, A, d, aa, B, C, D, E, F, G, H, ab, e, f int32
	var I, J, i int32
	var ac int64
	_, _ = R, W
	q = 0
	K = m.G0
	b = K - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	L = m.G1
	ac = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	if l3 == q {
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
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 11474
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104833
	U = m.G12
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, l+104287, b)
	a = m.M
a:
	A = m.G1
	Fn4346(m, A+11467, 1313, A+2225)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
c:
	if f == 0 {
		i = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		i = e
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		i = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = e
	goto b
h:
	Fn4328(m, G)
	a = m.M
	H = m.G1
	Fn4346(m, H+11467, 1315, H+2225)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = 0
	f = ab
	goto c
d:
	aa = m.Env.PyObject_DelItem(m, d, g)
	a = m.M
	if aa < 0 {
		G = d
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	D = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		e = D
		f = g
		goto c
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = E + 1
	e = F
	f = g
	goto c
l:
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == 0 {
		goto m
	}
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_GivenExceptionMatches(m, y, Y)
	a = m.M
	if Z == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
m:
	z = Fn4370(m, p)
	a = m.M
	if z != 0 {
		d = z
		goto d
	}
n:
	G = 0
	goto h
o:
	if c == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
e:
	u = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[37])))
	p = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[39])))
	T = *(*int32)(unsafe.Add(a, uint32(p)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, S, p, T)
	a = m.M
	if h == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	d = h
	goto d
f:
	if l2 != 1 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < t {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	g = k
	goto e
g:
	N = m.G1
	s = 0
	O = Fn4490(m, l3, l1+l2<<2, b+64, b+76, l2, n, N+11474, s)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O < s {
		goto o
	}
	if l2 != 0 {
		g = c
		goto e
	}
	if c != 0 {
		g = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 11474
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	P = m.G12
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+104287, b+32)
	a = m.M
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < r {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = r + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto g
}
func Fn5637(m *base.Module, l0 int32) {
	a := m.M
	var I, e, J, f, c, n, g, o, h, p, d, b, K, L, N, q int32
	var O, r, i, s, t, P, Q, j, u, v, w, x, y, z, R, S int32
	var T, U, V, W, X, Y, k, A, B, Z, aa, l, C, D, E, F int32
	var G, H int32
	_, _ = Q, aa
	I = m.G0
	e = I - 16
	m.G0 = e
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if J < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = 0
	if c != 0 {
		goto n
	}
	n = 0
	d = n
	b = n
e:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[40])))
	if L != N {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto k
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if O != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	r = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	i = Fn5617(m, q, e+12, -2147483647, r)
	a = m.M
	if i != 0 {
		goto p
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
f:
	if c == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if P == b {
		goto l
	}
	Q = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
l:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if d == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if b == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z == 0 {
		goto m
	}
a:
	m.G0 = e + 16
	return
n:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
q:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h == 0 {
		d = g
		b = 0
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p {
		d = g
		b = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
	d = g
	b = h
	goto e
m:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
b:
	l = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if l == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if d == 0 {
		goto j
	}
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
	if b == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto a
	}
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	Y = Fn5638(m, l0, e+8)
	a = m.M
	if Y != -1 {
		goto r
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
d:
	if c == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Z == b {
		goto b
	}
	aa = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
	goto b
o:
	if c != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if S != 0 {
		goto c
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	U = m.G1
	V = m.G26
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_WarnFormat(m, W, int32(1), U+66883, e)
	a = m.M
	if -1 < X {
		goto s
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
s:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	goto b
k:
	if c != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if R == 0 {
		goto b
	}
	goto c
p:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
r:
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
}
func Fn6087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, H, b, I, k, l, q, n, J, K, e, f, L, N, O, g int32
	var r, d, P, s, Q, t, R, h, S, T, U, u, v, V, c, w int32
	var x, W, X, y, z, o, A, B, C, D, i, E, F, G, j int32
	var Y int64
	_, _ = O, U
	p = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	I = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	if l3 == p {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 12075
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104833
	S = m.G12
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+104287, b)
	a = m.M
a:
	G = m.G1
	Fn5898(m, G+11993, 311, G+1745)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
k:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, X, b+56, int32(-2147483647), x)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	o = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		B = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto d
	}
	B = A
l:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if y != 0 {
		i = y
		goto m
	}
j:
	D = m.G1
	Fn5898(m, D+11993, 312, D+1745)
	a = m.M
	i = 0
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		j = i
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	V = m.Env.PyObject_GetAttr(m, d, s)
	a = m.M
	c = V
	goto g
o:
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
b:
	P = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[42])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if t == 0 {
		goto n
	}
	R = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, s)
	a = m.M
	c = R
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	d = g
	goto b
f:
	n = 0
	J = m.G1
	K = Fn6017(m, l3, l1+l2<<2, b+56, n, b+52, l2, k, J+12075, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K < n {
		goto o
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 12075
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104833
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+104287, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn6088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, H, b, I, k, l, q, n, J, K, e, f, L, N, O, g int32
	var r, d, P, s, Q, t, R, h, S, T, U, u, v, V, c, w int32
	var x, W, X, y, z, o, A, B, C, D, i, E, F, G, j int32
	var Y int64
	_, _ = O, U
	p = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	I = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	if l3 == p {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 18896
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104833
	S = m.G12
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+104287, b)
	a = m.M
a:
	G = m.G1
	Fn5898(m, G+18812, 314, G+1745)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
k:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, X, b+56, int32(-2147483647), x)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	o = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		B = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto d
	}
	B = A
l:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if y != 0 {
		i = y
		goto m
	}
j:
	D = m.G1
	Fn5898(m, D+18812, 315, D+1745)
	a = m.M
	i = 0
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		j = i
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	V = m.Env.PyObject_GetAttr(m, d, s)
	a = m.M
	c = V
	goto g
o:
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
b:
	P = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[42])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if t == 0 {
		goto n
	}
	R = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, s)
	a = m.M
	c = R
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	d = g
	goto b
f:
	n = 0
	J = m.G1
	K = Fn6017(m, l3, l1+l2<<2, b+56, n, b+52, l2, k, J+18896, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K < n {
		goto o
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 18896
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104833
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+104287, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn6089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, H, b, I, k, l, q, n, J, K, e, f, L, N, O, g int32
	var r, d, P, s, Q, t, R, h, S, T, U, u, v, V, c, w int32
	var x, W, X, y, z, o, A, B, C, D, i, E, F, G, j int32
	var Y int64
	_, _ = O, U
	p = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	I = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	if l3 == p {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 16426
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104833
	S = m.G12
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+104287, b)
	a = m.M
a:
	G = m.G1
	Fn5898(m, G+16343, 317, G+1745)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
k:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, X, b+56, int32(-2147483647), x)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	o = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		B = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto d
	}
	B = A
l:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if y != 0 {
		i = y
		goto m
	}
j:
	D = m.G1
	Fn5898(m, D+16343, 318, D+1745)
	a = m.M
	i = 0
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		j = i
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	V = m.Env.PyObject_GetAttr(m, d, s)
	a = m.M
	c = V
	goto g
o:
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
b:
	P = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[42])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if t == 0 {
		goto n
	}
	R = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, s)
	a = m.M
	c = R
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	d = g
	goto b
f:
	n = 0
	J = m.G1
	K = Fn6017(m, l3, l1+l2<<2, b+56, n, b+52, l2, k, J+16426, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K < n {
		goto o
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 16426
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104833
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+104287, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn6881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, G, b, H, k, l, q, I, J, d, f, K, L, N, g, r int32
	var c, O, P, Q, s, R, t, S, h, T, U, V, u, v, W, e int32
	var w, x, y, X, Y, Z, z, aa, A, ab, B, ac, ad, n, o, C int32
	var i, D, E, F, j int32
	var ae int64
	_, _ = N, V
	p = 0
	G = m.G0
	b = G - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	H = m.G1
	ae = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	if l3 == p {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 57180
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104833
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, h+104287, b)
	a = m.M
a:
	F = m.G1
	Fn6759(m, F+57055, 56, F+880)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
	goto c
d:
	C = m.G1
	Fn6759(m, C+57055, o, C+880)
	a = m.M
	i = 0
	goto g
h:
	aa = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[48])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if B == 0 {
		goto m
	}
	ac = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	n = ac
n:
	if n != 0 {
		i = n
		goto g
	}
	o = 59
	goto d
i:
	w = 58
	if e == 0 {
		o = w
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto j
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	X = m.G5
	if e != X {
		goto h
	}
	Y = m.G40
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	z = 0
	Fn6792(m, Z, z, z)
	a = m.M
	o = w
	goto d
o:
	W = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	e = W
	goto i
p:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[47])))
	if P == 0 {
		goto h
	}
	Q = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[48])))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if t == 0 {
		goto o
	}
	S = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	e = S
	goto i
e:
	if l2 != 1 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	c = g
	goto b
f:
	I = m.G1
	J = Fn6866(m, l3, l1+l2<<2, b+64, b+76, l2, k, I+57180)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J < 0 {
		goto p
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 57180
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104833
	K = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+104287, b+32)
	a = m.M
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto f
m:
	ad = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	n = ad
	goto n
}
func Fn6882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, G, b, H, k, l, q, I, J, d, f, K, L, N, g, r int32
	var c, O, P, Q, s, R, t, S, h, T, U, V, u, v, W, e int32
	var w, x, y, X, Y, Z, z, aa, A, ab, B, ac, ad, n, o, C int32
	var i, D, E, F, j int32
	var ae int64
	_, _ = N, V
	p = 0
	G = m.G0
	b = G - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	H = m.G1
	ae = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	if l3 == p {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 49381
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104833
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, h+104287, b)
	a = m.M
a:
	F = m.G1
	Fn6759(m, F+49323, 61, F+880)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
	goto c
d:
	C = m.G1
	Fn6759(m, C+49323, o, C+880)
	a = m.M
	i = 0
	goto g
h:
	aa = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[49])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if B == 0 {
		goto m
	}
	ac = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	n = ac
n:
	if n != 0 {
		i = n
		goto g
	}
	o = 64
	goto d
i:
	w = 63
	if e == 0 {
		o = w
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto j
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	X = m.G5
	if e != X {
		goto h
	}
	Y = m.G40
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	z = 0
	Fn6792(m, Z, z, z)
	a = m.M
	o = w
	goto d
o:
	W = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	e = W
	goto i
p:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[47])))
	if P == 0 {
		goto h
	}
	Q = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[49])))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if t == 0 {
		goto o
	}
	S = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	e = S
	goto i
e:
	if l2 != 1 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	c = g
	goto b
f:
	I = m.G1
	J = Fn6866(m, l3, l1+l2<<2, b+64, b+76, l2, k, I+49381)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J < 0 {
		goto p
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 49381
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104833
	K = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+104287, b+32)
	a = m.M
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto f
m:
	ad = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	n = ad
	goto n
}
func Fn6883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, G, b, H, k, l, q, I, J, d, f, K, L, N, g, r int32
	var c, O, P, Q, s, R, t, S, h, T, U, V, u, v, W, e int32
	var w, x, y, X, Y, Z, z, aa, A, ab, B, ac, ad, n, o, C int32
	var i, D, E, F, j int32
	var ae int64
	_, _ = N, V
	p = 0
	G = m.G0
	b = G - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	H = m.G1
	ae = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	if l3 == p {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 65224
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104833
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, h+104287, b)
	a = m.M
a:
	F = m.G1
	Fn6759(m, F+65120, 66, F+880)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
	goto c
d:
	C = m.G1
	Fn6759(m, C+65120, o, C+880)
	a = m.M
	i = 0
	goto g
h:
	aa = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[50])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if B == 0 {
		goto m
	}
	ac = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	n = ac
n:
	if n != 0 {
		i = n
		goto g
	}
	o = 69
	goto d
i:
	w = 68
	if e == 0 {
		o = w
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto j
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	X = m.G5
	if e != X {
		goto h
	}
	Y = m.G40
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	z = 0
	Fn6792(m, Z, z, z)
	a = m.M
	o = w
	goto d
o:
	W = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	e = W
	goto i
p:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[47])))
	if P == 0 {
		goto h
	}
	Q = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[50])))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if t == 0 {
		goto o
	}
	S = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	e = S
	goto i
e:
	if l2 != 1 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	c = g
	goto b
f:
	I = m.G1
	J = Fn6866(m, l3, l1+l2<<2, b+64, b+76, l2, k, I+65224)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J < 0 {
		goto p
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 65224
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104833
	K = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+104287, b+32)
	a = m.M
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto f
m:
	ad = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	n = ad
	goto n
}
func Fn7352(m *base.Module) int32 {
	a := m.M
	var G, b, d, H, I, J, i, j, K, k, f, L, N, l, e, O int32
	var P, Q, n, o, R, p, q, S, r, g, T, U, s, h, V, W int32
	var t, X, u, Y, v, w, Z, x, aa, y, ab, z, A, ac, B, C int32
	var ad, D, c, ae, af, ag, ah, E, F int32
	var ai, aj, ak, al, am int64
	G = m.G0
	b = G - 64
	m.G0 = b
	d = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	i = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54]))) = i
	if i == 0 {
		goto a
	}
	j = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	k = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56]))) = k
	if k == 0 {
		goto a
	}
	f = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	l = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59]))) = l
	if l == 0 {
		goto a
	}
	e = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	n = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	r = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[66]))) = r
	if r == 0 {
		goto a
	}
	g = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68]))) = s
	if s == 0 {
		goto a
	}
	h = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	t = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71]))) = t
	if t == 0 {
		goto a
	}
	X = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	u = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	v = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[73]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	x = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[74]))) = x
	if x == 0 {
		goto a
	}
	aa = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	y = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[76]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	B = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[77]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[79]))) = D
	if D == 0 {
		goto a
	}
	c = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	ai = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = am
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	E = m.Env.PyTuple_FromArray(m, b, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89]))) = E
	if E != 0 {
		F = 0
		goto b
	}
a:
	F = -1
b:
	m.G0 = b + 64
	return F
}
func Fn7524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, P, b, f, Q, R, o, S, T, U, V, p, q, j, W, r int32
	var X, Y, s, c, t, Z, h, aa, u, ab, v, ac, ad, e, ae, af int32
	var g, w, x, y, z, A, B, C, D, k, E, F, i, G, H, l int32
	var I, J, d, ag, K, L, N, ah, ai, O int32
	var aj int64
	n = 0
	P = m.G0
	b = P - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch Q {
	case 0:
		goto i
	case 1:
		goto j
	default:
		O = n
	}
k:
	m.G0 = b + 32
	return O
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = ai
	goto k
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7387(m, l0)
	a = m.M
	goto e
c:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		goto b
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = N + 1
	goto b
a:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ag == 0 {
		goto b
	}
	K = m.G1
	Fn7519(m)
	a = m.M
	Fn7376(m, K+93909, d, K+1905)
	a = m.M
	goto b
l:
	l = 104
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		d = l
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		d = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = l
	goto a
j:
	if l2 != 0 {
		goto c
	}
	d = 104
	goto a
i:
	R = m.G5
	if l2 == R {
		goto m
	}
	o = 102
	if l2 == 0 {
		d = o
		goto a
	}
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+57674)
	a = m.M
	d = o
	goto a
m:
	V = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[90])))
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r = *(*int32)(unsafe.Add(a, uint32(W)+76))
	if r == 0 {
		goto n
	}
	X = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, j, p, q)
	a = m.M
	s = X
o:
	if 0 <= s {
		goto p
	}
	d = 103
	goto a
n:
	Y = m.Env.PyObject_SetAttr(m, j, p, q)
	a = m.M
	s = Y
	goto o
p:
	c = *(*int32)(unsafe.Add(a, uint32(f)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		h = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h = Z
q:
	aa = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[91])))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if v == 0 {
		goto r
	}
	ac = m.T0[v].(func(*base.Module, int32, int32) int32)(m, h, u)
	a = m.M
	e = ac
s:
	if e == 0 {
		goto l
	}
	aj = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(aj, int64(32))
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	g = m.Env.PyObject_VectorcallMethod(m, af, b, int32(-2147483644), int32(0))
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	A = 104
	if g == 0 {
		d = A
		goto a
	}
	B = Fn7518(m, l0, g, b+28)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if B == 1 {
		goto t
	}
	if B != 0 {
		d = A
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
r:
	ad = m.Env.PyObject_GetAttr(m, h, u)
	a = m.M
	e = ad
	goto s
t:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
}
func Fn7847(m *base.Module, l0 int32) {
	a := m.M
	var I, e, J, f, c, n, g, o, h, p, d, b, K, L, N, q int32
	var O, r, i, s, t, P, Q, j, u, v, w, x, y, z, R, S int32
	var T, U, V, W, X, Y, k, A, B, Z, aa, l, C, D, E, F int32
	var G, H int32
	_, _ = Q, aa
	I = m.G0
	e = I - 16
	m.G0 = e
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if J < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = 0
	if c != 0 {
		goto n
	}
	n = 0
	d = n
	b = n
e:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[93])))
	if L != N {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto k
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if O != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	r = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	i = Fn7827(m, q, e+12, -2147483647, r)
	a = m.M
	if i != 0 {
		goto p
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
f:
	if c == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if P == b {
		goto l
	}
	Q = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
l:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if d == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if b == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z == 0 {
		goto m
	}
a:
	m.G0 = e + 16
	return
n:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
q:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h == 0 {
		d = g
		b = 0
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p {
		d = g
		b = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
	d = g
	b = h
	goto e
m:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
b:
	l = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if l == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if d == 0 {
		goto j
	}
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
	if b == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto a
	}
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	Y = Fn7848(m, l0, e+8)
	a = m.M
	if Y != -1 {
		goto r
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
d:
	if c == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Z == b {
		goto b
	}
	aa = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
	goto b
o:
	if c != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if S != 0 {
		goto c
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	U = m.G1
	V = m.G26
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_WarnFormat(m, W, int32(1), U+66883, e)
	a = m.M
	if -1 < X {
		goto s
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
s:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	goto b
k:
	if c != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if R == 0 {
		goto b
	}
	goto c
p:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
r:
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
}
func Fn8121(m *base.Module, l0 int32) {
	a := m.M
	var J, e, K, f, c, o, g, p, h, q, d, b, L, n, r, s int32
	var N, i, t, u, O, P, j, v, w, x, y, z, A, Q, R, S int32
	var T, U, V, W, X, Y, k, B, C, Z, aa, l, D, E, F, G int32
	var H, I int32
	_, _ = P, aa
	J = m.G0
	e = J - 16
	m.G0 = e
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if K < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = 0
	if c != 0 {
		goto n
	}
	o = 0
	d = o
	b = o
d:
	L = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[94])))
	if n != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if s == 0 {
		goto e
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if N != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	i = Fn8096(m, s, e+12, -2147483647)
	a = m.M
	if i != 0 {
		goto o
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
f:
	if c == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if O == b {
		goto k
	}
	P = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
k:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if d == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if b == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A == 0 {
		goto l
	}
a:
	m.G0 = e + 16
	return
n:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
p:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h == 0 {
		d = g
		b = 0
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		d = g
		b = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	d = g
	b = h
	goto d
l:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
e:
	if c != 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if Q != 0 {
		goto m
	}
	R = m.G1
	if n == r {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[95])))
	if n == S {
		goto b
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	U = m.G1
	V = m.G26
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_WarnFormat(m, W, int32(1), U+66883, e)
	a = m.M
	if -1 < X {
		goto q
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
q:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if l == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto i
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if b == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto a
	}
	goto l
o:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	Y = Fn8122(m, l0, e+8)
	a = m.M
	if Y != -1 {
		goto r
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
c:
	if c == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Z == b {
		goto b
	}
	aa = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
	goto b
r:
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
}
func Fn9626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[96])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[96]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[97])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn9627(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn9692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G22
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+46668)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn9695(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn9680(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn9696(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[98])))
	if aG != aH {
		goto x
	}
	W = Fn9692(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G18
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G18
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn9685(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[99])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn9646(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn9679(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn9681(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn9681(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn9813(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, d, p, V, k, W, g, q, r, X, Y, Z, s, c, aa, t int32
	var ab, u, ac, ad, b, j, v, w, ae, l, af, h, x, y, ag, ah int32
	var ai, z, e, aj, ak, n, o, A, B, C, D, i, f, E, F, G int32
	var H, I, J, K, L, N, O, P, Q, R, S, T int32
	U = m.G0
	d = U - 16
	m.G0 = d
	p = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[100])))
	k = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[101])))
	W = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, V, k, W)
	a = m.M
	if g == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	c = g
c:
	aa = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[102])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if u == 0 {
		goto l
	}
	ac = m.T0[u].(func(*base.Module, int32, int32) int32)(m, c, t)
	a = m.M
	b = ac
m:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto n
	}
	if 1073741823 < j {
		goto d
	}
	v = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	w = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[100])))
	l = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[103])))
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ae, l, af)
	a = m.M
	if h == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		e = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
	e = h
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = m.G21
	if aj == ak {
		goto p
	}
	i = b
	f = 0
	E = d + 12
	F = -2147483647
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	G = Fn9646(m, i, E, F)
	a = m.M
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if G == 0 {
		goto a
	}
	T = G
r:
	m.G0 = d + 16
	return T
a:
	S = m.G1
	Fn9652(m, S+3620, 344, S+2501)
	a = m.M
	T = 0
	goto r
k:
	r = m.Env.PyErr_Occurred(m)
	a = m.M
	if r == 0 {
		goto s
	}
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_GivenExceptionMatches(m, r, Y)
	a = m.M
	if Z == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	s = Fn9665(m, k)
	a = m.M
	if s == 0 {
		goto a
	}
	c = s
	goto c
l:
	ad = m.Env.PyObject_GetAttr(m, c, t)
	a = m.M
	b = ad
	goto m
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto a
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto a
	}
	R = b
	goto h
n:
	if 1073741823 < j {
		goto a
	}
	O = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O == 0 {
		R = c
		goto h
	}
	goto a
o:
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == 0 {
		goto t
	}
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_GivenExceptionMatches(m, y, ah)
	a = m.M
	if ai == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	z = Fn9665(m, l)
	a = m.M
	if z == 0 {
		goto i
	}
	e = z
	goto e
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
u:
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
v:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto j
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	i = n
	f = o
	E = d + 8
	F = 2
	goto q
}
func Fn9814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, d, p, V, k, W, g, q, r, X, Y, Z, s, c, aa, t int32
	var ab, u, ac, ad, b, j, v, w, ae, l, af, h, x, y, ag, ah int32
	var ai, z, e, aj, ak, n, o, A, B, C, D, i, f, E, F, G int32
	var H, I, J, K, L, N, O, P, Q, R, S, T int32
	U = m.G0
	d = U - 16
	m.G0 = d
	p = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[100])))
	k = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[101])))
	W = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, V, k, W)
	a = m.M
	if g == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	c = g
c:
	aa = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[104])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if u == 0 {
		goto l
	}
	ac = m.T0[u].(func(*base.Module, int32, int32) int32)(m, c, t)
	a = m.M
	b = ac
m:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto n
	}
	if 1073741823 < j {
		goto d
	}
	v = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	w = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[100])))
	l = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[103])))
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ae, l, af)
	a = m.M
	if h == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		e = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
	e = h
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = m.G21
	if aj == ak {
		goto p
	}
	i = b
	f = 0
	E = d + 12
	F = -2147483647
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	G = Fn9646(m, i, E, F)
	a = m.M
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if G == 0 {
		goto a
	}
	T = G
r:
	m.G0 = d + 16
	return T
a:
	S = m.G1
	Fn9652(m, S+68841, 348, S+2501)
	a = m.M
	T = 0
	goto r
k:
	r = m.Env.PyErr_Occurred(m)
	a = m.M
	if r == 0 {
		goto s
	}
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_GivenExceptionMatches(m, r, Y)
	a = m.M
	if Z == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	s = Fn9665(m, k)
	a = m.M
	if s == 0 {
		goto a
	}
	c = s
	goto c
l:
	ad = m.Env.PyObject_GetAttr(m, c, t)
	a = m.M
	b = ad
	goto m
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto a
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto a
	}
	R = b
	goto h
n:
	if 1073741823 < j {
		goto a
	}
	O = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O == 0 {
		R = c
		goto h
	}
	goto a
o:
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == 0 {
		goto t
	}
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_GivenExceptionMatches(m, y, ah)
	a = m.M
	if ai == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	z = Fn9665(m, l)
	a = m.M
	if z == 0 {
		goto i
	}
	e = z
	goto e
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
u:
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
v:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto j
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	i = n
	f = o
	E = d + 8
	F = 2
	goto q
}
func Fn9902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[105])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[105]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[106])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn9903(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn9947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G22
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+46668)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn9950(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn9934(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn9951(m, l1, l2, l3, 0)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[107])))
	if aG != aH {
		goto x
	}
	W = Fn9947(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G18
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G18
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn9939(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[108])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn9916(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn9933(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn9935(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn9935(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn10035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, c, e, F, G, f, H, g, h, I, J, K, L, i, j, N int32
	var O, k, P, l, Q, n, R, S, o, T, U, V, p, W, q, r int32
	var s, X, t, u, Y, Z, v, aa, w, x, ab, ac, y, z, ad, A int32
	var ae, B, af, C, ag, ah, ai, aj, ak, al, am, an, ao, ap, b int32
	var D, d, aq float64
	_ = ao
	E = m.G0
	c = E - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G29
	if e != F {
		goto g
	}
	G = m.G5
	if l1 == G {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = H * (1 - f&3)
	if g != 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto k
	}
	b = l0
a:
	m.G0 = c + 16
	return b
g:
	U = m.G28
	if e != U {
		goto l
	}
	V = m.G5
	if l1 == V {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = W * (1 - p&3)
	if q != 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r <= 1073741823 {
		goto o
	}
	b = l1
	goto a
h:
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	i = *(*int32)(unsafe.Add(a, uint32(L)+48))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto b
	}
	N = m.G37
	O = m.G5
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, O)
	a = m.M
	if N != k {
		b = k
		goto a
	}
	P = m.G37
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < l {
		goto b
	}
	Q = m.G37
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = n
	if n != 0 {
		goto b
	}
	R = m.G37
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
b:
	S = m.G1
	o = 0
	T = m.G5
	Fn10022(m, l0, T, S+104201, o)
	a = m.M
	b = o
	goto a
e:
	aq = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	J = m.Env.PyFloat_FromDouble(m, base.F64_add(d, aq))
	a = m.M
	b = J
	goto a
j:
	d = base.F64_convert_i32_s(g)
	goto e
i:
	D = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(D, float64(-1)) != 0 {
		d = D
		goto e
	}
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		d = float64(-1)
		goto e
	}
	b = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	b = l0
	goto a
l:
	ap = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = ap
	goto a
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ac)+48))
	if y == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto c
	}
	ad = m.G37
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ad != A {
		b = A
		goto a
	}
	ae = m.G37
	B = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < B {
		goto c
	}
	af = m.G37
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = C
	if C != 0 {
		goto c
	}
	ag = m.G37
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 43
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+104678, c)
	a = m.M
	b = 0
	goto a
f:
	aa = m.G28
	w = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if w == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		goto d
	}
	ab = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ab
	goto a
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Z&1 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v <= 1073741823 {
		goto p
	}
	b = l0
	goto a
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(s) {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = X * (1 - s&3)
	if t != 0 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto r
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
	b = l1
	goto a
q:
	Y = m.Env.PyLong_FromSsize_t(m, t+q)
	a = m.M
	b = Y
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	b = l0
	goto a
}
func Fn10063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[109])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[109]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[110])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn10064(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn10212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, H, b, I, k, l, q, n, J, K, e, f, L, N, O, g int32
	var r, d, P, s, Q, t, R, h, S, T, U, u, v, V, c, w int32
	var x, W, X, y, z, o, A, B, C, D, i, E, F, G, j int32
	var Y int64
	_, _ = O, U
	p = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	I = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	if l3 == p {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 67610
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104833
	S = m.G12
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+104287, b)
	a = m.M
a:
	G = m.G1
	Fn10080(m, G+67593, 239, G+2360)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
k:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, X, b+56, int32(-2147483647), x)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	o = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		B = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto d
	}
	B = A
l:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if y != 0 {
		i = y
		goto m
	}
j:
	D = m.G1
	Fn10080(m, D+67593, 241, D+2360)
	a = m.M
	i = 0
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		j = i
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	V = m.Env.PyObject_GetAttr(m, d, s)
	a = m.M
	c = V
	goto g
o:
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
b:
	P = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[112])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if t == 0 {
		goto n
	}
	R = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, s)
	a = m.M
	c = R
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	d = g
	goto b
f:
	n = 0
	J = m.G1
	K = Fn10172(m, l3, l1+l2<<2, b+56, n, b+52, l2, k, J+67610, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K < n {
		goto o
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 67610
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104833
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+104287, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn10226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, H, b, I, k, l, q, n, J, K, e, f, L, N, O, g int32
	var r, d, P, s, Q, t, R, h, S, T, U, u, v, V, c, w int32
	var x, W, X, y, z, o, A, B, C, D, i, E, F, G, j int32
	var Y int64
	_, _ = O, U
	p = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	I = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	if l3 == p {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 88729
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104833
	S = m.G12
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+104287, b)
	a = m.M
a:
	G = m.G1
	Fn10080(m, G+88618, 307, G+2360)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
k:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, X, b+56, int32(-2147483647), x)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	o = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		B = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto d
	}
	B = A
l:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if y != 0 {
		i = y
		goto m
	}
j:
	D = m.G1
	Fn10080(m, D+88618, 308, D+2360)
	a = m.M
	i = 0
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		j = i
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	V = m.Env.PyObject_GetAttr(m, d, s)
	a = m.M
	c = V
	goto g
o:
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
b:
	P = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[114])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if t == 0 {
		goto n
	}
	R = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, s)
	a = m.M
	c = R
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	d = g
	goto b
f:
	n = 0
	J = m.G1
	K = Fn10172(m, l3, l1+l2<<2, b+56, n, b+52, l2, k, J+88729, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K < n {
		goto o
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 88729
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104833
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+104287, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn10349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[116])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[116]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[117])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn10350(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn10424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[118])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[118]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[119])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn10425(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn10593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[120])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[120]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[121])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn10594(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn10599(m *base.Module) int32 {
	a := m.M
	var z, b, n, e, c, A, B, C, D, E, F, G, H, I, J, K int32
	var L, o, d, N, O, P, Q, R, S, T, U, V, W, X, Y, p int32
	var f, Z, aa, ab, ac, ad, q, g, ae, af, ag, ah, ai, r, h, aj int32
	var ak, al, am, an, s, i, ao, ap, aq, ar, as, t, u, v, k, w int32
	var l, x, y, j int32
	var at, au int64
	z = m.G0
	b = z - 80
	m.G0 = b
	n = -1
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		j = n
		goto b
	}
	c = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	at = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	o = Fn10614(m, b+28, b+32, J, K, L, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135]))) = o
	if o == 0 {
		goto a
	}
	d = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	au = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	p = Fn10614(m, b+24, b+32, W, X, Y, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139]))) = p
	if p == 0 {
		goto a
	}
	f = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	q = Fn10614(m, b+20, b+32, ab, ac, ad, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144]))) = q
	if q == 0 {
		goto a
	}
	g = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	r = Fn10614(m, b+16, b+32, ag, ah, ai, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151])))
	s = Fn10614(m, b+12, b+32, al, am, an, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152]))) = s
	if s == 0 {
		goto a
	}
	i = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	t = Fn10614(m, b+8, b+32, aq, ar, as, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154]))) = t
	if t == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		j = 0
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	k = 0
	if v == k {
		y = k
		goto c
	}
	j = k
b:
	m.G0 = b + 80
	return j
c:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = y
	goto b
a:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		j = n
		goto b
	}
	l = -1
	x = w + l
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		j = l
		goto b
	}
	y = l
	goto c
}
func Fn10672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[155])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[155]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[156])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn10673(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn10740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G22
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+46668)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn10743(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn10727(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn10744(m, l1, l2, l3, 0)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[157])))
	if aG != aH {
		goto x
	}
	W = Fn10740(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G18
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G18
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn10732(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[158])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn10701(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn10726(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn10728(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn10728(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn10991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[159])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[159]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[160])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn10992(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn11050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G22
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+46668)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn11053(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn11038(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn11054(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[161])))
	if aG != aH {
		goto x
	}
	W = Fn11050(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G18
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G18
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn11043(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[162])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn11007(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn11037(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn11039(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn11039(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn11193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, k, l, p, I, J, e, f, K, L, N, g, q int32
	var d, O, r, P, s, Q, h, R, S, T, t, u, U, c, v, w int32
	var V, W, x, y, n, z, A, B, C, i, D, E, F, j int32
	var X int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	H = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 19474
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104833
	R = m.G12
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+104287, b)
	a = m.M
a:
	F = m.G1
	Fn11017(m, F+19464, 335, F+2551)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
k:
	w = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, W, b+56, int32(-2147483646), int32(0))
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		A = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	A = z
l:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if x != 0 {
		i = x
		goto m
	}
j:
	C = m.G1
	Fn11017(m, C+19464, 337, C+2551)
	a = m.M
	i = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	U = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = U
	goto g
o:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[164])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto n
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = Q
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	d = g
	goto b
f:
	I = m.G1
	J = Fn11118(m, l3, l1+l2<<2, b+56, b+52, l2, k, I+19474)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < 0 {
		goto o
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 19474
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104833
	K = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+104287, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn11223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, G, b, H, l, n, q, I, J, d, h, K, L, N, i, r int32
	var c, s, O, P, e, o, t, j, Q, R, S, u, v, w, x, T int32
	var U, V, W, X, Y, Z, aa, y, z, ab, f, A, g, B, C, D int32
	var k int32
	var ac, ad, ae, E, F int64
	var af float64
	_, _ = N, S
	p = 0
	G = m.G0
	b = G - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	H = m.G1
	ac = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	if l3 == p {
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
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 96779
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104833
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, j+104287, b)
	a = m.M
a:
	D = m.G1
	Fn11017(m, D+96756, 580, D+2551)
	a = m.M
	k = 0
e:
	m.G0 = b + 80
	return k
c:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = g
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = g
	goto e
b:
	if f != 0 {
		g = f
		goto c
	}
	A = m.G1
	Fn11017(m, A+96756, 580, A+2551)
	a = m.M
	g = 0
	goto c
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != 0 {
		goto k
	}
	z = y
l:
	ab = m.Env.PyLong_FromLong(m, z+1)
	a = m.M
	f = ab
	goto b
m:
	Y = m.G29
	if s != Y {
		goto n
	}
	af = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Z = m.Env.PyFloat_FromDouble(m, base.F64_add(af, float64(1)))
	a = m.M
	f = Z
	goto b
o:
	w = o & 2
	x = int32(uint32(o) >> 3)
	if x == 1 {
		goto j
	}
	if x != 2 {
		goto p
	}
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	E = ad<<30 | ae
	if w != 0 {
		goto q
	}
	F = E
r:
	T = m.Env.PyLong_FromLongLong(m, F+1)
	a = m.M
	f = T
	goto b
s:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = m.G28
	P = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[168])))
	if s != O {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o&1 == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	g = e
	goto c
f:
	if l2 != 1 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto d
g:
	I = m.G1
	J = Fn11118(m, l3, l1+l2<<2, b+64, b+76, l2, l, I+96779)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J < 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 96779
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	K = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+104287, b+32)
	a = m.M
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto g
p:
	U = m.G28
	V = *(*int32)(unsafe.Add(a, uint32(U)+48))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	f = X
	goto b
q:
	F = 0 - E
	goto r
n:
	aa = m.Env.PyNumber_Add(m, c, e)
	a = m.M
	f = aa
	goto b
k:
	z = 0 - y
	goto l
}
func Fn11225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, G, b, H, l, n, q, I, J, d, h, K, L, N, i, r int32
	var c, s, O, P, e, o, t, j, Q, R, S, u, v, w, x, T int32
	var U, V, W, X, Y, Z, aa, y, z, ab, f, A, g, B, C, D int32
	var k int32
	var ac, ad, ae, E, F int64
	var af float64
	_, _ = N, S
	p = 0
	G = m.G0
	b = G - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	H = m.G1
	ac = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	if l3 == p {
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
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 96605
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104833
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, j+104287, b)
	a = m.M
a:
	D = m.G1
	Fn11017(m, D+96588, 588, D+2551)
	a = m.M
	k = 0
e:
	m.G0 = b + 80
	return k
c:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = g
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = g
	goto e
b:
	if f != 0 {
		g = f
		goto c
	}
	A = m.G1
	Fn11017(m, A+96588, 588, A+2551)
	a = m.M
	g = 0
	goto c
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != 0 {
		goto k
	}
	z = y
l:
	ab = m.Env.PyLong_FromLong(m, z+1)
	a = m.M
	f = ab
	goto b
m:
	Y = m.G29
	if s != Y {
		goto n
	}
	af = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Z = m.Env.PyFloat_FromDouble(m, base.F64_add(af, float64(1)))
	a = m.M
	f = Z
	goto b
o:
	w = o & 2
	x = int32(uint32(o) >> 3)
	if x == 1 {
		goto j
	}
	if x != 2 {
		goto p
	}
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	E = ad<<30 | ae
	if w != 0 {
		goto q
	}
	F = E
r:
	T = m.Env.PyLong_FromLongLong(m, F+1)
	a = m.M
	f = T
	goto b
s:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = m.G28
	P = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[168])))
	if s != O {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o&1 == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	g = e
	goto c
f:
	if l2 != 1 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto d
g:
	I = m.G1
	J = Fn11118(m, l3, l1+l2<<2, b+64, b+76, l2, l, I+96605)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J < 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 96605
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	K = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+104287, b+32)
	a = m.M
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto g
p:
	U = m.G28
	V = *(*int32)(unsafe.Add(a, uint32(U)+48))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	f = X
	goto b
q:
	F = 0 - E
	goto r
n:
	aa = m.Env.PyNumber_Add(m, c, e)
	a = m.M
	f = aa
	goto b
k:
	z = 0 - y
	goto l
}
func Fn11228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, G, b, H, l, n, q, I, J, d, h, K, L, N, i, r int32
	var c, s, O, P, e, o, t, j, Q, R, S, u, v, w, x, T int32
	var U, V, W, X, Y, Z, aa, y, z, ab, f, A, g, B, C, D int32
	var k int32
	var ac, ad, ae, E, F int64
	var af float64
	_, _ = N, S
	p = 0
	G = m.G0
	b = G - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	H = m.G1
	ac = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	if l3 == p {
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
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 96498
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104833
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, j+104287, b)
	a = m.M
a:
	D = m.G1
	Fn11017(m, D+96480, 609, D+2551)
	a = m.M
	k = 0
e:
	m.G0 = b + 80
	return k
c:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = g
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = g
	goto e
b:
	if f != 0 {
		g = f
		goto c
	}
	A = m.G1
	Fn11017(m, A+96480, 609, A+2551)
	a = m.M
	g = 0
	goto c
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != 0 {
		goto k
	}
	z = y
l:
	ab = m.Env.PyLong_FromLong(m, z+1)
	a = m.M
	f = ab
	goto b
m:
	Y = m.G29
	if s != Y {
		goto n
	}
	af = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Z = m.Env.PyFloat_FromDouble(m, base.F64_add(af, float64(1)))
	a = m.M
	f = Z
	goto b
o:
	w = o & 2
	x = int32(uint32(o) >> 3)
	if x == 1 {
		goto j
	}
	if x != 2 {
		goto p
	}
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	E = ad<<30 | ae
	if w != 0 {
		goto q
	}
	F = E
r:
	T = m.Env.PyLong_FromLongLong(m, F+1)
	a = m.M
	f = T
	goto b
s:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = m.G28
	P = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[168])))
	if s != O {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o&1 == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	g = e
	goto c
f:
	if l2 != 1 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto d
g:
	I = m.G1
	J = Fn11118(m, l3, l1+l2<<2, b+64, b+76, l2, l, I+96498)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J < 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 96498
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	K = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+104287, b+32)
	a = m.M
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto g
p:
	U = m.G28
	V = *(*int32)(unsafe.Add(a, uint32(U)+48))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	f = X
	goto b
q:
	F = 0 - E
	goto r
n:
	aa = m.Env.PyNumber_Add(m, c, e)
	a = m.M
	f = aa
	goto b
k:
	z = 0 - y
	goto l
}
func Fn11229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, G, b, H, l, n, q, I, J, d, h, K, L, N, i, r int32
	var c, s, O, P, e, o, t, j, Q, R, S, u, v, w, x, T int32
	var U, V, W, X, Y, Z, aa, y, z, ab, f, A, g, B, C, D int32
	var k int32
	var ac, ad, ae, E, F int64
	var af float64
	_, _ = N, S
	p = 0
	G = m.G0
	b = G - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	H = m.G1
	ac = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	if l3 == p {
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
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 96435
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104833
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, j+104287, b)
	a = m.M
a:
	D = m.G1
	Fn11017(m, D+96417, 615, D+2551)
	a = m.M
	k = 0
e:
	m.G0 = b + 80
	return k
c:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = g
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = g
	goto e
b:
	if f != 0 {
		g = f
		goto c
	}
	A = m.G1
	Fn11017(m, A+96417, 615, A+2551)
	a = m.M
	g = 0
	goto c
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != 0 {
		goto k
	}
	z = y
l:
	ab = m.Env.PyLong_FromLong(m, z+2)
	a = m.M
	f = ab
	goto b
m:
	Y = m.G29
	if s != Y {
		goto n
	}
	af = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Z = m.Env.PyFloat_FromDouble(m, base.F64_add(af, float64(2)))
	a = m.M
	f = Z
	goto b
o:
	w = o & 2
	x = int32(uint32(o) >> 3)
	if x == 1 {
		goto j
	}
	if x != 2 {
		goto p
	}
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	E = ad<<30 | ae
	if w != 0 {
		goto q
	}
	F = E
r:
	T = m.Env.PyLong_FromLongLong(m, F+2)
	a = m.M
	f = T
	goto b
s:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = m.G28
	P = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[169])))
	if s != O {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o&1 == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	g = e
	goto c
f:
	if l2 != 1 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto d
g:
	I = m.G1
	J = Fn11118(m, l3, l1+l2<<2, b+64, b+76, l2, l, I+96435)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J < 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 96435
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	K = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+104287, b+32)
	a = m.M
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto g
p:
	U = m.G28
	V = *(*int32)(unsafe.Add(a, uint32(U)+48))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	f = X
	goto b
q:
	F = 0 - E
	goto r
n:
	aa = m.Env.PyNumber_Add(m, c, e)
	a = m.M
	f = aa
	goto b
k:
	z = 0 - y
	goto l
}
func Fn11238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, c, e, F, G, f, H, g, h, I, J, K, L, i, j, N int32
	var O, k, P, l, Q, n, R, S, o, T, U, V, p, W, q, r int32
	var s, X, t, u, Y, Z, v, aa, w, x, ab, ac, y, z, ad, A int32
	var ae, B, af, C, ag, ah, ai, aj, ak, al, am, an, ao, ap, b int32
	var D, d, aq float64
	_ = ao
	E = m.G0
	c = E - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G29
	if e != F {
		goto g
	}
	G = m.G5
	if l1 == G {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = H * (1 - f&3)
	if g != 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto k
	}
	b = l0
a:
	m.G0 = c + 16
	return b
g:
	U = m.G28
	if e != U {
		goto l
	}
	V = m.G5
	if l1 == V {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = W * (1 - p&3)
	if q != 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r <= 1073741823 {
		goto o
	}
	b = l1
	goto a
h:
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	i = *(*int32)(unsafe.Add(a, uint32(L)+48))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto b
	}
	N = m.G37
	O = m.G5
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, O)
	a = m.M
	if N != k {
		b = k
		goto a
	}
	P = m.G37
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < l {
		goto b
	}
	Q = m.G37
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = n
	if n != 0 {
		goto b
	}
	R = m.G37
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
b:
	S = m.G1
	o = 0
	T = m.G5
	Fn11152(m, l0, T, S+104201, o)
	a = m.M
	b = o
	goto a
e:
	aq = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	J = m.Env.PyFloat_FromDouble(m, base.F64_add(d, aq))
	a = m.M
	b = J
	goto a
j:
	d = base.F64_convert_i32_s(g)
	goto e
i:
	D = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(D, float64(-1)) != 0 {
		d = D
		goto e
	}
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		d = float64(-1)
		goto e
	}
	b = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	b = l0
	goto a
l:
	ap = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = ap
	goto a
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ac)+48))
	if y == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto c
	}
	ad = m.G37
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ad != A {
		b = A
		goto a
	}
	ae = m.G37
	B = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < B {
		goto c
	}
	af = m.G37
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = C
	if C != 0 {
		goto c
	}
	ag = m.G37
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 43
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+104678, c)
	a = m.M
	b = 0
	goto a
f:
	aa = m.G28
	w = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if w == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		goto d
	}
	ab = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ab
	goto a
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Z&1 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v <= 1073741823 {
		goto p
	}
	b = l0
	goto a
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(s) {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = X * (1 - s&3)
	if t != 0 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto r
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
	b = l1
	goto a
q:
	Y = m.Env.PyLong_FromSsize_t(m, t+q)
	a = m.M
	b = Y
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	b = l0
	goto a
}
func Fn11259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[170])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[170]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[171])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn11260(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn11333(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[172])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[172]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[173])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn11334(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn11603(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[174])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[174]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[175])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn11604(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn11672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G22
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+46668)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn11675(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn11660(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn11676(m, l1, l2, l3, 0)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[176])))
	if aG != aH {
		goto x
	}
	W = Fn11672(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G18
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G18
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn11665(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[177])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn11635(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn11659(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn11661(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn11661(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn11947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, c, e, E, F, f, G, g, h, H, I, J, K, i, j, L int32
	var N, k, O, l, P, n, Q, R, S, T, U, o, V, p, q, r int32
	var W, s, t, X, Y, u, Z, v, w, aa, ab, x, y, ac, z, ad int32
	var A, ae, B, af, ag, ah, ai, aj, ak, al, am, an, ao, b int32
	var C, d, ap float64
	_ = an
	D = m.G0
	c = D - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = m.G29
	if e != E {
		goto g
	}
	F = m.G5
	if l1 == F {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = G * (1 - f&3)
	if g != 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto k
	}
	b = l0
a:
	m.G0 = c + 16
	return b
g:
	T = m.G28
	if e != T {
		goto l
	}
	U = m.G5
	if l1 == U {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(o) {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = V * (1 - o&3)
	if p != 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q <= 1073741823 {
		goto o
	}
	b = l1
	goto a
h:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	i = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto b
	}
	L = m.G37
	N = m.G5
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, N)
	a = m.M
	if L != k {
		b = k
		goto a
	}
	O = m.G37
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < l {
		goto b
	}
	P = m.G37
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	if n != 0 {
		goto b
	}
	Q = m.G37
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
b:
	R = m.G1
	S = m.G5
	Fn11830(m, l0, S, R+104201, 1)
	a = m.M
	b = 0
	goto a
e:
	ap = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	I = m.Env.PyFloat_FromDouble(m, base.F64_add(d, ap))
	a = m.M
	b = I
	goto a
j:
	d = base.F64_convert_i32_s(g)
	goto e
i:
	C = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(C, float64(-1)) != 0 {
		d = C
		goto e
	}
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		d = float64(-1)
		goto e
	}
	b = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	b = l0
	goto a
l:
	ao = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = ao
	goto a
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	if x == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto c
	}
	ac = m.G37
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ac != z {
		b = z
		goto a
	}
	ad = m.G37
	A = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < A {
		goto c
	}
	ae = m.G37
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = B
	if B != 0 {
		goto c
	}
	af = m.G37
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 15659
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	al = m.G12
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, ak+104678, c)
	a = m.M
	b = 0
	goto a
f:
	Z = m.G28
	v = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	if v == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto d
	}
	aa = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = aa
	goto a
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Y&1 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto p
	}
	b = l0
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(r) {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = W * (1 - r&3)
	if s != 0 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t <= 1073741823 {
		goto r
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
	b = l1
	goto a
q:
	X = m.Env.PyLong_FromSsize_t(m, s+p)
	a = m.M
	b = X
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	b = l0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
}
func Fn12010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[178])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[178]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[179])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn12011(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn12061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G22
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+46668)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn12064(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn12048(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn12065(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[180])))
	if aG != aH {
		goto x
	}
	W = Fn12061(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G18
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G18
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn12053(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[181])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn12026(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn12047(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn12049(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn12049(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn12184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[182])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[182]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[183])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn12185(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn12250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[184])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[184]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[185])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn12251(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn12296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G22
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+46668)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn12299(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn12282(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn12300(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[186])))
	if aG != aH {
		goto x
	}
	W = Fn12296(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G18
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G18
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn12287(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[187])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn12291(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn12281(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn12283(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn12283(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn12372(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[188])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[188]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[189])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn12373(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn12438(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[190])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[190]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[191])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn12439(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn12487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G22
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+46668)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn12490(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn12473(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn12491(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[192])))
	if aG != aH {
		goto x
	}
	W = Fn12487(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G18
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G18
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn12478(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[193])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn12464(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn12472(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn12474(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn12474(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn12582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[194])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[194]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[195])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn12583(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn12632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G22
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+46668)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn12635(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn12619(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn12636(m, l1, l2, l3)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[196])))
	if aG != aH {
		goto x
	}
	W = Fn12632(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G18
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G18
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn12624(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[197])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn12610(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn12618(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn12620(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn12620(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
