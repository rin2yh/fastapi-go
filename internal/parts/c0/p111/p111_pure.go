//go:build !arm64 && !amd64

package p111

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p110"
	"unsafe"
)

func Fn690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, I, aw, o, J, y, K, z, L, A, ax, ay, B, N, C int32
	var O, p, az, aA, aB, D, aC, aD, P, E, F, Q, aE, R, S, G int32
	var h, i, aF, aG, aH, aI, T, aJ, U, V, c, aK, W, aL, aM, d int32
	var aN, aO, aP, aQ, X, Y, Z, aa, q, aR, aS, ab, ac, ad, aT, aU int32
	var j, ae, af, r, ag, ah, s, t, ai, aj, k, ak, H, al, e, f int32
	var am, an, g, u, ao, ap, l, v, aV, aW, aX, w, aq, ar, x, as int32
	var at, au, n int32
	var aY int64
	_, _ = aB, aX
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	aY = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto k
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 63688
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30434
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, p+123345, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	au = m.G1
	Fn388(m, au+63669, 1850, au+2422)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 63688
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30434
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, v+123345, b+32)
	a = m.M
	goto c
u:
	l = h + 2
	goto a
v:
	l = h + 3
	goto a
f:
	aJ = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[2])))
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if W == 0 {
		goto w
	}
	aL = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	d = aL
x:
	if d != 0 {
		goto y
	}
	k = 1852
b:
	ak = m.G1
	Fn388(m, ak+63669, k, ak+2422)
	a = m.M
	H = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == H {
		g = H
		goto i
	}
	e = al
	f = H
g:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		g = f
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		g = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = f
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		n = g
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		n = g
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = g
	goto e
l:
	P = (2 - l2) & 3
	if P == 0 {
		G = l2
		goto z
	}
	E = l2
	F = b + 72 + l2<<2
	Q = P
A:
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	if aE == 0 {
		l = E
		goto a
	}
	R = E + 1
	S = Q + -1
	if S != 0 {
		E = R
		F = F + 4
		Q = S
		goto A
	}
	G = R
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = G
	i = b + 72 + G<<2
B:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if aF == 0 {
		l = h
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aG != 0 {
		goto C
	}
	l = h + 1
	goto a
r:
	D = 0
	aC = m.G1
	aD = Fn524(m, l3, J, b+56, D, b+72, l2, o, aC+63688, D)
	a = m.M
	if aD < D {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = 0
	ax = m.G1
	ay = Fn524(m, l3, J, b+56, A, b+72, l2, o, ax+63688, A)
	a = m.M
	if ay < A {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto k
C:
	aH = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aH == 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aI == 0 {
		goto v
	}
	T = h + 4
	if T != 2 {
		h = T
		i = i + 16
		goto B
	}
	goto f
w:
	aM = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	d = aM
	goto x
y:
	aN = m.G31
	if d == aN {
		goto m
	}
	aO = m.G30
	if d == aO {
		goto m
	}
	aP = m.G5
	if d != aP {
		goto H
	}
m:
	aQ = m.G31
	Y = base.B2i32(d == aQ)
I:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y == 0 {
		goto J
	}
	if 1073741823 < q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, aS, b+56, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if ab != 0 {
		e = c
		f = ab
		goto g
	}
	k = 1853
	goto b
p:
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		k = s
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		k = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = s
	goto b
H:
	X = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= X {
		Y = X
		goto I
	}
	s = 1852
	t = d
	goto p
J:
	if 1073741823 < q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if j == 0 {
		k = 1855
		goto b
	}
	r = m.Env.PyNumber_Negative(m, j)
	a = m.M
	if r == 0 {
		s = 1855
		t = j
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		e = c
		f = r
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		e = c
		f = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = c
	f = r
	goto g
}
func Fn691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, I, aw, o, J, y, K, z, L, A, ax, ay, B, N, C int32
	var O, p, az, aA, aB, D, aC, aD, P, E, F, Q, aE, R, S, G int32
	var h, i, aF, aG, aH, aI, T, aJ, U, V, c, aK, W, aL, aM, d int32
	var aN, aO, aP, aQ, X, Y, Z, aa, q, aR, aS, ab, ac, ad, aT, aU int32
	var j, ae, af, r, ag, ah, s, t, ai, aj, k, ak, H, al, e, f int32
	var am, an, g, u, ao, ap, l, v, aV, aW, aX, w, aq, ar, x, as int32
	var at, au, n int32
	var aY int64
	_, _ = aB, aX
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	aY = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto k
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 34990
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30434
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, p+123345, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	au = m.G1
	Fn388(m, au+34971, 1857, au+2422)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 34990
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30434
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, v+123345, b+32)
	a = m.M
	goto c
u:
	l = h + 2
	goto a
v:
	l = h + 3
	goto a
f:
	aJ = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[2])))
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if W == 0 {
		goto w
	}
	aL = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	d = aL
x:
	if d != 0 {
		goto y
	}
	k = 1859
b:
	ak = m.G1
	Fn388(m, ak+34971, k, ak+2422)
	a = m.M
	H = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == H {
		g = H
		goto i
	}
	e = al
	f = H
g:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		g = f
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		g = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = f
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		n = g
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		n = g
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = g
	goto e
l:
	P = (2 - l2) & 3
	if P == 0 {
		G = l2
		goto z
	}
	E = l2
	F = b + 72 + l2<<2
	Q = P
A:
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	if aE == 0 {
		l = E
		goto a
	}
	R = E + 1
	S = Q + -1
	if S != 0 {
		E = R
		F = F + 4
		Q = S
		goto A
	}
	G = R
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = G
	i = b + 72 + G<<2
B:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if aF == 0 {
		l = h
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aG != 0 {
		goto C
	}
	l = h + 1
	goto a
r:
	D = 0
	aC = m.G1
	aD = Fn524(m, l3, J, b+56, D, b+72, l2, o, aC+34990, D)
	a = m.M
	if aD < D {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = 0
	ax = m.G1
	ay = Fn524(m, l3, J, b+56, A, b+72, l2, o, ax+34990, A)
	a = m.M
	if ay < A {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto k
C:
	aH = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aH == 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aI == 0 {
		goto v
	}
	T = h + 4
	if T != 2 {
		h = T
		i = i + 16
		goto B
	}
	goto f
w:
	aM = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	d = aM
	goto x
y:
	aN = m.G31
	if d == aN {
		goto m
	}
	aO = m.G30
	if d == aO {
		goto m
	}
	aP = m.G5
	if d != aP {
		goto H
	}
m:
	aQ = m.G31
	Y = base.B2i32(d == aQ)
I:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y != 0 {
		goto J
	}
	if 1073741823 < q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, aS, b+56, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if ab != 0 {
		e = c
		f = ab
		goto g
	}
	k = 1860
	goto b
p:
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		k = s
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		k = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = s
	goto b
H:
	X = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= X {
		Y = X
		goto I
	}
	s = 1859
	t = d
	goto p
J:
	if 1073741823 < q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if j == 0 {
		k = 1862
		goto b
	}
	r = m.Env.PyNumber_Negative(m, j)
	a = m.M
	if r == 0 {
		s = 1862
		t = j
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		e = c
		f = r
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		e = c
		f = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = c
	f = r
	goto g
}
func Fn779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, L, aA, l, N, t, O, u, P, v, aB, aC, w, Q, x int32
	var R, n, aD, aE, aF, y, aG, aH, S, z, A, T, aI, U, V, B int32
	var e, f, aJ, aK, aL, aM, W, X, c, aN, C, aO, h, Y, aP, Z int32
	var aa, aQ, aR, aS, D, aT, i, E, ab, ac, ad, ae, af, ag, F, G int32
	var H, ah, I, aU, aV, ai, g, aW, aX, aj, ak, al, am, an, ao, ap int32
	var aq, J, aY, o, K, ar, d, p, as, at, j, q, aZ, a0, a1, r int32
	var au, av, s, aw, ax, ay, k int32
	var a2 int64
	_, _ = aF, a1
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	L = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	a2 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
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
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto k
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 93839
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+123345, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	ay = m.G1
	Fn388(m, ay+93820, 3818, ay+2422)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 93839
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30434
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, q+123345, b+32)
	a = m.M
	goto b
x:
	j = e + 2
	goto a
y:
	j = e + 3
	goto a
e:
	X = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aN = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6])))
	C = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[7])))
	aO = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aN, C, aO)
	a = m.M
	if h == 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if Y < 1073741824 {
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aP == h {
		goto i
	}
	G = c + 4
l:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		I = H
		goto B
	}
	ah = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	I = ah
B:
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	aV = m.G17
	if aU != aV {
		goto C
	}
	if 1073741823 < I {
		g = c
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
	g = c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, aX, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if aj == 0 {
		goto f
	}
	J = aj
p:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	o = J
	K = aY
D:
	if 1073741823 < K {
		d = o
		goto g
	}
	ar = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		d = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = o
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		k = d
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		k = d
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = d
	goto d
q:
	S = (2 - l2) & 3
	if S == 0 {
		B = l2
		goto E
	}
	z = l2
	A = b + 72 + l2<<2
	T = S
F:
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if aI == 0 {
		j = z
		goto a
	}
	U = z + 1
	V = T + -1
	if V != 0 {
		z = U
		A = A + 4
		T = V
		goto F
	}
	B = U
E:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aJ == 0 {
		j = e
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aK != 0 {
		goto H
	}
	j = e + 1
	goto a
u:
	y = 0
	aG = m.G1
	aH = Fn524(m, l3, N, b+56, y, b+72, l2, l, aG+93839, y)
	a = m.M
	if aH < y {
		goto b
	}
	goto q
j:
	if l2 != 2 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = 0
	aB = m.G1
	aC = Fn524(m, l3, N, b+56, v, b+72, l2, l, aB+93839, v)
	a = m.M
	if aC < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
v:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto k
H:
	aL = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aL == 0 {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aM == 0 {
		goto y
	}
	W = e + 4
	if W != 2 {
		e = W
		f = f + 16
		goto G
	}
	goto e
r:
	ag = m.G1
	Fn388(m, ag+93820, 3819, ag+2422)
	a = m.M
	F = 0
	if c == F {
		d = F
		goto g
	}
	J = F
	goto p
i:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae <= 1073741823 {
		goto M
	}
	d = c
	goto g
s:
	ab = c + 4
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 1073741823 < E {
		goto t
	}
	ad = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	if ac == i {
		goto i
	}
	G = ab
	goto l
z:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto N
	}
	aQ = m.G11
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, aa, aR)
	a = m.M
	if aS == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	D = Fn410(m, C)
	a = m.M
	if D == 0 {
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	i = D
	E = aT
	goto s
A:
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	i = h
	E = Z
	goto s
t:
	if ac != i {
		G = ab
		goto l
	}
	goto i
M:
	af = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	o = c
	K = af
	goto D
f:
	aq = m.G1
	Fn388(m, aq+93820, 3821, aq+2422)
	a = m.M
	J = 0
	goto p
O:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
C:
	ai = m.Env.PyObject_Str(m, c)
	a = m.M
	if ai == 0 {
		goto O
	}
	g = ai
	goto m
}
func Fn1590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aD, b, aE, z, A, L, B, aF, aG, j, r, aH, aI, aJ, s int32
	var N, c, O, k, aK, C, l, aL, P, D, t, aM, aN, aO, Q, R int32
	var S, E, T, aP, o, e, f, U, aQ, aR, V, aS, aT, aU, n, W int32
	var aV, aW, aX, X, u, Y, Z, aa, ab, ac, ad, F, ae, aY, af, aZ int32
	var a0, d, a1, a2, ag, ah, ai, aj, G, ak, al, H, am, an, I, ao int32
	var ap, v, w, aq, ar, p, g, x, as, at, y, au, av, aw, ax, ay int32
	var J, az, h, i, aA, aB, aC, q int32
	var a3 int64
	_, _ = aJ, aO
	K = 0
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	aE = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	if l3 == K {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 84140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 123923
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+123345, b)
	a = m.M
a:
	aC = m.G1
	Fn1370(m, aC+84126, 931, aC+2819)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
m:
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G9
	aR = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[10])))
	if U == aQ {
		goto u
	}
	aS = m.G28
	if U != aS {
		goto v
	}
u:
	aT = Fn1369(m, c, V)
	a = m.M
	n = aT
w:
	if n != 0 {
		goto x
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	aV = m.G54
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = Fn1506(m, k, aW)
	a = m.M
	if aX != 0 {
		goto y
	}
	Fn1507(m, k, e, o, f)
	a = m.M
	p = 938
	g = W
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	if g == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	ay = m.G1
	Fn1370(m, ay+84126, p, ay+2819)
	a = m.M
	J = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == J {
		q = J
		goto c
	}
	h = az
	i = J
b:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		q = i
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		q = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = i
	goto c
z:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
A:
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
B:
	aP = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	o = l
	e = E
	f = aP
	goto m
C:
	if j == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
h:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(k)+92))
	C = aK
D:
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	if l == 0 {
		goto E
	}
	aL = m.G5
	if l != aL {
		goto z
	}
E:
	P = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if P != 0 {
		C = P
		goto D
	}
	D = 0
	o = D
	e = D
	f = D
	goto m
k:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	c = s
	goto h
l:
	B = 0
	aF = m.G1
	aG = Fn1495(m, l3, l1+l2<<2, b+56, B, b+68, l2, z, aF+84140, B)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aG < B {
		goto C
	}
	if l2 != 0 {
		c = j
		goto h
	}
	if j != 0 {
		c = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 84140
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 123923
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+123345, b+32)
	a = m.M
	goto a
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto l
v:
	aU = m.Env.PyObject_GetItem(m, c, V)
	a = m.M
	n = aU
	goto w
y:
	F = m.G1
	Fn1370(m, F+84126, 938, F+2819)
	a = m.M
	Fn1513(m, k, b+56, b+76, b+72)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[11])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if af == 0 {
		goto H
	}
	aZ = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	d = aZ
I:
	if d == 0 {
		goto n
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[12])))
	ag = 0
	ah = Fn1404(m, d, a2, ag)
	a = m.M
	if ah == ag {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	Fn1507(m, k, e, o, f)
	a = m.M
	h = c
	i = ah
	goto b
x:
	X = *(*int32)(unsafe.Add(a, uint32(k)+92))
	u = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = o
	if u == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	if e == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if f == 0 {
		h = c
		i = n
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		h = c
		i = n
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		h = c
		i = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = c
	i = n
	goto b
H:
	a0 = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	d = a0
	goto I
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1507(m, k, e, o, f)
	a = m.M
	w = 940
	if v == 0 {
		p = w
		g = d
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		p = w
		g = d
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		p = w
		g = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = w
	g = d
	goto d
}
func Fn1762(m *base.Module, l0 int32) {
	a := m.M
	var aD, aE, aF, aG, aH, aI, aJ, b, C, D, c, E, F, d, G, H int32
	var e, I, J, f, K, L, g, N, O, h, P, Q, i, R, S, j int32
	var T, U, k, V, W, l, X, Y, n, Z, aa, o, ab, ac, p, ad int32
	var ae, q, af, ag, r, ah, ai, s, aj, ak, t, al, am, u, an, ao int32
	var v, ap, aq, w, ar, as, x, at, au, y, av, aw, z, ax, ay, A int32
	var az, aA, aK, aB, B, aL, aC, aM int32
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+196))
	if aE == 0 {
		goto a
	}
	aF = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aF != 0 {
		goto a
	}
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	if aI != aG+834 {
		goto a
	}
	aJ = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aJ != 0 {
		goto A
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	aK = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[13])))
	if 7 < B {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if aL != 108 {
		goto B
	}
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[13]))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(aC+913364+B<<2+1176))) = l0
	return
A:
	return
B:
	aM = *(*int32)(unsafe.Add(a, uint32(aB)+160))
	m.T0[aM].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto A
}
func Fn2892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, aH, b, D, aI, aJ, E, aK, aL, aM, F, aN, y, aO, n, G int32
	var H, aP, aQ, aR, I, J, f, aS, K, aT, L, aU, aV, c, N, O int32
	var P, aW, Q, z, aX, R, aY, aZ, g, a0, S, a1, T, a2, a3, e int32
	var U, V, a4, W, A, a5, X, a6, a7, h, a8, a9, v, i, Y, Z int32
	var aa, ab, ba, ac, B, bb, ad, j, ae, o, p, af, ag, q, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, w, av, aw, ax int32
	var ay, l, r, s, az, aA, t, u, aB, aC, k, x, aD, aE, d, bc int32
	var aF, bd, aG int32
	C = 0
	aH = m.G0
	b = aH - 16
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto u
	case 1:
		goto v
	default:
		aG = C
	}
w:
	m.G0 = b + 16
	return aG
h:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = bd
	goto w
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == 0 {
		goto b
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+78612, d, aF+2299)
	a = m.M
	goto b
c:
	aS = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[16])))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if L == 0 {
		goto x
	}
	aU = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = aU
y:
	if c != 0 {
		goto z
	}
	N = 0
	l = f
	r = N
	s = N
d:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if r == 0 {
		k = s
		goto e
	}
	t = r
	u = s
j:
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		k = u
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		k = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = u
e:
	x = 128
	if k == 0 {
		d = x
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		d = x
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		d = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = x
	goto a
v:
	if l2 != 0 {
		goto A
	}
	d = 128
	goto a
u:
	aJ = m.G5
	if l2 == aJ {
		goto B
	}
	E = 127
	if l2 == 0 {
		d = E
		goto a
	}
	aK = m.G1
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+78268)
	a = m.M
	d = E
	goto a
B:
	F = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aN, y, aO)
	a = m.M
	if n == 0 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		f = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
	f = n
	goto c
C:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto k
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, H, aQ)
	a = m.M
	if aR != 0 {
		goto D
	}
	d = 128
	goto a
k:
	I = Fn2376(m, y)
	a = m.M
	if I != 0 {
		f = I
		goto c
	}
	d = 128
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
A:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
x:
	aV = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = aV
	goto y
z:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aW = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[17])))
	z = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if R == 0 {
		goto F
	}
	aY = m.T0[R].(func(*base.Module, int32, int32) int32)(m, z, Q)
	a = m.M
	g = aY
G:
	if g != 0 {
		goto H
	}
	t = c
	u = 0
	goto j
F:
	aZ = m.Env.PyObject_GetAttr(m, z, Q)
	a = m.M
	g = aZ
	goto G
H:
	a0 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[18])))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if T == 0 {
		goto I
	}
	a2 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, g, S)
	a = m.M
	e = a2
J:
	if e != 0 {
		goto K
	}
	l = g
	r = c
	s = 0
	goto d
I:
	a3 = m.Env.PyObject_GetAttr(m, g, S)
	a = m.M
	e = a3
	goto J
K:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	a4 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[19])))
	A = *(*int32)(unsafe.Add(a, uint32(D)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if X == 0 {
		goto L
	}
	a6 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, A, W)
	a = m.M
	h = a6
M:
	if h == 0 {
		t = c
		u = e
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G43
	if a8 != a9 {
		goto N
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
O:
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
P:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	ba = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[20])))
	if ac == 0 {
		goto Q
	}
	j = ac
	ae = b
	o = v
	p = i
	af = 2
R:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
S:
	q = m.Env.PyObject_Vectorcall(m, o, ae, af, j)
	a = m.M
	if p == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	ar = 128
	if q == 0 {
		d = ar
		goto a
	}
	as = Fn2879(m, l0, q, b+12)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if as == 1 {
		goto T
	}
	if as != 0 {
		d = ar
		goto a
	}
	goto b
L:
	a7 = m.Env.PyObject_GetAttr(m, A, W)
	a = m.M
	h = a7
	goto M
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	l = h
	r = v
	s = e
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	bb = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[20])))
	if ad == B {
		l = h
		r = c
		s = e
		goto d
	}
	j = ad
	ae = b + 4
	o = c
	p = B
	af = -2147483647
	goto R
T:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn2894(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, aH, b, D, aI, aJ, E, aK, aL, aM, F, aN, y, aO, n, G int32
	var H, aP, aQ, aR, I, J, f, aS, K, aT, L, aU, aV, c, N, O int32
	var P, aW, Q, z, aX, R, aY, aZ, g, a0, S, a1, T, a2, a3, e int32
	var U, V, a4, W, A, a5, X, a6, a7, h, a8, a9, v, i, Y, Z int32
	var aa, ab, ba, ac, B, bb, ad, j, ae, o, p, af, ag, q, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, w, av, aw, ax int32
	var ay, l, r, s, az, aA, t, u, aB, aC, k, x, aD, aE, d, bc int32
	var aF, bd, aG int32
	C = 0
	aH = m.G0
	b = aH - 16
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto u
	case 1:
		goto v
	default:
		aG = C
	}
w:
	m.G0 = b + 16
	return aG
h:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = bd
	goto w
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == 0 {
		goto b
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+28806, d, aF+2299)
	a = m.M
	goto b
c:
	aS = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[16])))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if L == 0 {
		goto x
	}
	aU = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = aU
y:
	if c != 0 {
		goto z
	}
	N = 0
	l = f
	r = N
	s = N
d:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if r == 0 {
		k = s
		goto e
	}
	t = r
	u = s
j:
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		k = u
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		k = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = u
e:
	x = 131
	if k == 0 {
		d = x
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		d = x
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		d = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = x
	goto a
v:
	if l2 != 0 {
		goto A
	}
	d = 131
	goto a
u:
	aJ = m.G5
	if l2 == aJ {
		goto B
	}
	E = 130
	if l2 == 0 {
		d = E
		goto a
	}
	aK = m.G1
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+78268)
	a = m.M
	d = E
	goto a
B:
	F = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aN, y, aO)
	a = m.M
	if n == 0 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		f = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
	f = n
	goto c
C:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto k
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, H, aQ)
	a = m.M
	if aR != 0 {
		goto D
	}
	d = 131
	goto a
k:
	I = Fn2376(m, y)
	a = m.M
	if I != 0 {
		f = I
		goto c
	}
	d = 131
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
A:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
x:
	aV = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = aV
	goto y
z:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aW = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[17])))
	z = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if R == 0 {
		goto F
	}
	aY = m.T0[R].(func(*base.Module, int32, int32) int32)(m, z, Q)
	a = m.M
	g = aY
G:
	if g != 0 {
		goto H
	}
	t = c
	u = 0
	goto j
F:
	aZ = m.Env.PyObject_GetAttr(m, z, Q)
	a = m.M
	g = aZ
	goto G
H:
	a0 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[21])))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if T == 0 {
		goto I
	}
	a2 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, g, S)
	a = m.M
	e = a2
J:
	if e != 0 {
		goto K
	}
	l = g
	r = c
	s = 0
	goto d
I:
	a3 = m.Env.PyObject_GetAttr(m, g, S)
	a = m.M
	e = a3
	goto J
K:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	a4 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[19])))
	A = *(*int32)(unsafe.Add(a, uint32(D)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if X == 0 {
		goto L
	}
	a6 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, A, W)
	a = m.M
	h = a6
M:
	if h == 0 {
		t = c
		u = e
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G43
	if a8 != a9 {
		goto N
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
O:
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
P:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	ba = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[20])))
	if ac == 0 {
		goto Q
	}
	j = ac
	ae = b
	o = v
	p = i
	af = 2
R:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
S:
	q = m.Env.PyObject_Vectorcall(m, o, ae, af, j)
	a = m.M
	if p == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	ar = 131
	if q == 0 {
		d = ar
		goto a
	}
	as = Fn2879(m, l0, q, b+12)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if as == 1 {
		goto T
	}
	if as != 0 {
		d = ar
		goto a
	}
	goto b
L:
	a7 = m.Env.PyObject_GetAttr(m, A, W)
	a = m.M
	h = a7
	goto M
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	l = h
	r = v
	s = e
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	bb = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[20])))
	if ad == B {
		l = h
		r = c
		s = e
		goto d
	}
	j = ad
	ae = b + 4
	o = c
	p = B
	af = -2147483647
	goto R
T:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn2913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aF, b, J, K, z, A, L, B, N, C, O, aG, aH, P, k int32
	var Q, l, aI, D, aJ, n, R, E, F, S, G, T, o, U, g, aK int32
	var V, W, aL, aM, aN, e, X, p, H, I, Y, aO, Z, aa, f, aP int32
	var aQ, ab, ac, ad, ae, c, af, ag, ah, aR, h, aS, aT, aU, aV, aW int32
	var q, ai, aj, i, ak, al, am, an, ao, ap, d, r, aq, ar, s, as int32
	var at, t, au, av, aw, u, aX, aY, aZ, v, ax, ay, w, az, aA, x int32
	var aB, aC, aD, j int32
	var a0, a1, aE int64
	_, _, _, _ = aK, aN, aP, aZ
	y = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	J = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == y {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 58930
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30434
	aK = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = g + 6331
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, g+123345, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aD = m.G1
	Fn2373(m, aD+58900, 164, aD+2299)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 58930
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30434
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, u+123345, b+32)
	a = m.M
	goto e
a:
	X = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[24])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[25])))
	if Y < 1 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aO != 20 {
		goto p
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[25]))) = aa
	f = *(*int32)(unsafe.Add(a, uint32(Z+917812+aa<<2)+3964))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(f))) = aE
	aP = m.Env.PyObject_Init(m, f, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ah + 1
B:
	aR = m.G2
	h = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	q = Fn2885(m, aS, aR+1381, aT, c, aU, aV, aW)
	a = m.M
	if q == 0 {
		i = c
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		d = q
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj == 0 {
		ao = c
		ap = q
		goto q
	}
	d = q
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		j = d
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		j = d
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto c
k:
	switch l2 + -2 {
	case 0:
		E = y
		goto r
	case 1:
		goto C
	default:
		goto t
	}
l:
	aG = m.G1
	aH = Fn2868(m, l3, l1+l2<<2, b+64, b+80, l2, z, aG+58930)
	a = m.M
	if aH < 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P != 0 {
		l = P
		goto D
	}
	k = *(*int32)(unsafe.Add(a, uint32(K)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	l = k
D:
	if 1 < uint32(l2) {
		e = l
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aI == 0 {
		aw = l2
		goto o
	}
	D = l2 + 1
	if D == 2 {
		e = l
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+80+D<<2)))
	if aJ == 0 {
		aw = D
		goto o
	}
	e = l
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto l
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto m
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto n
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	if E != 0 {
		e = E
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(K)+8))
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	e = o
	goto a
C:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	E = n
	goto r
u:
	V = g + 7301
	goto v
w:
	W = 2
	goto x
q:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	d = ap
	goto d
h:
	ak = m.G1
	Fn2373(m, ak+58900, 164, ak+2299)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		d = 0
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	an = 0
	if am != 0 {
		d = an
		goto d
	}
	ao = i
	ap = an
	goto q
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ab = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto y
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		i = ac
		goto h
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	i = ae
	goto h
}
func Fn2914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, aH, b, y, aI, aJ, G, aK, aL, aM, H, aN, A, aO, s, I int32
	var J, aP, aQ, aR, K, L, h, aS, N, aT, O, aU, aV, c, t, P int32
	var Q, R, aW, S, B, aX, T, aY, aZ, i, a0, U, a1, V, a2, a3 int32
	var d, W, X, a4, Y, C, a5, Z, a6, a7, f, a8, a9, D, E, aa int32
	var ab, ac, ad, j, ae, g, af, ba, bb, bc, l, ag, u, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, z, av, aw, ax, ay int32
	var n, k, o, p, az, aA, v, w, x, aB, aC, q, r, aD, aE, e int32
	var bd, aF, be, aG int32
	F = 0
	aH = m.G0
	b = aH - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aG = F
	}
v:
	m.G0 = b + 32
	return aG
h:
	be = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = be
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bd == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+58930, e, aF+2299)
	a = m.M
	goto c
d:
	aS = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[16])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if O == 0 {
		goto w
	}
	aU = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aU
x:
	t = 165
	if c != 0 {
		goto y
	}
	P = 0
	n = P
	k = h
	o = t
	p = P
b:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if n == 0 {
		q = o
		r = p
		goto e
	}
	v = n
	w = o
	x = p
j:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		q = w
		r = x
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		q = w
		r = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	r = x
e:
	if r == 0 {
		e = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		e = q
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
	goto a
u:
	if l2 != 0 {
		goto z
	}
	e = 165
	goto a
t:
	aJ = m.G5
	if l2 == aJ {
		goto A
	}
	G = 164
	if l2 == 0 {
		e = G
		goto a
	}
	aK = m.G1
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+78268)
	a = m.M
	e = G
	goto a
A:
	H = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
	A = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15])))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aN, A, aO)
	a = m.M
	if s == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		h = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	h = s
	goto d
B:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto k
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, J, aQ)
	a = m.M
	if aR != 0 {
		goto C
	}
	e = 165
	goto a
k:
	K = Fn2376(m, A)
	a = m.M
	if K != 0 {
		h = K
		goto d
	}
	e = 165
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
z:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
w:
	aV = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	c = aV
	goto x
y:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[17])))
	B = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto E
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, B, S)
	a = m.M
	i = aY
F:
	if i != 0 {
		goto G
	}
	v = c
	w = 166
	x = 0
	goto j
E:
	aZ = m.Env.PyObject_GetAttr(m, B, S)
	a = m.M
	i = aZ
	goto F
G:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[28])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if V == 0 {
		goto H
	}
	a2 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	d = a2
I:
	if d != 0 {
		goto J
	}
	n = c
	k = i
	o = 166
	p = 0
	goto b
H:
	a3 = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	d = a3
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[19])))
	C = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto K
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, C, Y)
	a = m.M
	f = a6
L:
	if f != 0 {
		goto M
	}
	v = c
	w = 166
	x = d
	goto j
K:
	a7 = m.Env.PyObject_GetAttr(m, C, Y)
	a = m.M
	f = a7
	goto L
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G43
	if a8 == a9 {
		goto N
	}
	j = c
	ae = b | 4
	g = 0
	af = -2147483645
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	ba = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bb
	bc = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[20])))
	if l == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
Q:
	u = m.Env.PyObject_Vectorcall(m, j, ae, af, l)
	a = m.M
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ar = 165
	if u == 0 {
		e = ar
		goto a
	}
	as = Fn2879(m, l0, u, b+28)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if as == 1 {
		goto R
	}
	if as != 0 {
		e = ar
		goto a
	}
	goto c
N:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
T:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	j = D
	ae = b
	g = E
	af = 4
	goto O
P:
	if g == 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = t
	p = d
	goto b
R:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn2916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, aH, b, D, aI, aJ, E, aK, aL, aM, F, aN, y, aO, n, G int32
	var H, aP, aQ, aR, I, J, f, aS, K, aT, L, aU, aV, c, N, O int32
	var P, aW, Q, z, aX, R, aY, aZ, g, a0, S, a1, T, a2, a3, e int32
	var U, V, a4, W, A, a5, X, a6, a7, h, a8, a9, v, i, Y, Z int32
	var aa, ab, ba, ac, B, bb, ad, j, ae, o, p, af, ag, q, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, w, av, aw, ax int32
	var ay, l, r, s, az, aA, t, u, aB, aC, k, x, aD, aE, d, bc int32
	var aF, bd, aG int32
	C = 0
	aH = m.G0
	b = aH - 16
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto u
	case 1:
		goto v
	default:
		aG = C
	}
w:
	m.G0 = b + 16
	return aG
h:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = bd
	goto w
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == 0 {
		goto b
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+54629, d, aF+2299)
	a = m.M
	goto b
c:
	aS = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[16])))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if L == 0 {
		goto x
	}
	aU = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = aU
y:
	if c != 0 {
		goto z
	}
	N = 0
	l = f
	r = N
	s = N
d:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if r == 0 {
		k = s
		goto e
	}
	t = r
	u = s
j:
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		k = u
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		k = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = u
e:
	x = 170
	if k == 0 {
		d = x
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		d = x
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		d = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = x
	goto a
v:
	if l2 != 0 {
		goto A
	}
	d = 170
	goto a
u:
	aJ = m.G5
	if l2 == aJ {
		goto B
	}
	E = 169
	if l2 == 0 {
		d = E
		goto a
	}
	aK = m.G1
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+78268)
	a = m.M
	d = E
	goto a
B:
	F = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aN, y, aO)
	a = m.M
	if n == 0 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		f = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
	f = n
	goto c
C:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto k
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, H, aQ)
	a = m.M
	if aR != 0 {
		goto D
	}
	d = 170
	goto a
k:
	I = Fn2376(m, y)
	a = m.M
	if I != 0 {
		f = I
		goto c
	}
	d = 170
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
A:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
x:
	aV = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = aV
	goto y
z:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aW = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[17])))
	z = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if R == 0 {
		goto F
	}
	aY = m.T0[R].(func(*base.Module, int32, int32) int32)(m, z, Q)
	a = m.M
	g = aY
G:
	if g != 0 {
		goto H
	}
	t = c
	u = 0
	goto j
F:
	aZ = m.Env.PyObject_GetAttr(m, z, Q)
	a = m.M
	g = aZ
	goto G
H:
	a0 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[31])))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if T == 0 {
		goto I
	}
	a2 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, g, S)
	a = m.M
	e = a2
J:
	if e != 0 {
		goto K
	}
	l = g
	r = c
	s = 0
	goto d
I:
	a3 = m.Env.PyObject_GetAttr(m, g, S)
	a = m.M
	e = a3
	goto J
K:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	a4 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[19])))
	A = *(*int32)(unsafe.Add(a, uint32(D)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if X == 0 {
		goto L
	}
	a6 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, A, W)
	a = m.M
	h = a6
M:
	if h == 0 {
		t = c
		u = e
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G43
	if a8 != a9 {
		goto N
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
O:
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
P:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	ba = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[20])))
	if ac == 0 {
		goto Q
	}
	j = ac
	ae = b
	o = v
	p = i
	af = 2
R:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
S:
	q = m.Env.PyObject_Vectorcall(m, o, ae, af, j)
	a = m.M
	if p == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	ar = 170
	if q == 0 {
		d = ar
		goto a
	}
	as = Fn2879(m, l0, q, b+12)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if as == 1 {
		goto T
	}
	if as != 0 {
		d = ar
		goto a
	}
	goto b
L:
	a7 = m.Env.PyObject_GetAttr(m, A, W)
	a = m.M
	h = a7
	goto M
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	l = h
	r = v
	s = e
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	bb = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[20])))
	if ad == B {
		l = h
		r = c
		s = e
		goto d
	}
	j = ad
	ae = b + 4
	o = c
	p = B
	af = -2147483647
	goto R
T:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn2918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, aH, b, D, aI, aJ, E, aK, aL, aM, F, aN, y, aO, n, G int32
	var H, aP, aQ, aR, I, J, f, aS, K, aT, L, aU, aV, c, N, O int32
	var P, aW, Q, z, aX, R, aY, aZ, g, a0, S, a1, T, a2, a3, e int32
	var U, V, a4, W, A, a5, X, a6, a7, h, a8, a9, v, i, Y, Z int32
	var aa, ab, ba, ac, B, bb, ad, j, ae, o, p, af, ag, q, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, w, av, aw, ax int32
	var ay, l, r, s, az, aA, t, u, aB, aC, k, x, aD, aE, d, bc int32
	var aF, bd, aG int32
	C = 0
	aH = m.G0
	b = aH - 16
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto u
	case 1:
		goto v
	default:
		aG = C
	}
w:
	m.G0 = b + 16
	return aG
h:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = bd
	goto w
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == 0 {
		goto b
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+60849, d, aF+2299)
	a = m.M
	goto b
c:
	aS = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[16])))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if L == 0 {
		goto x
	}
	aU = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = aU
y:
	if c != 0 {
		goto z
	}
	N = 0
	l = f
	r = N
	s = N
d:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if r == 0 {
		k = s
		goto e
	}
	t = r
	u = s
j:
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		k = u
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		k = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = u
e:
	x = 173
	if k == 0 {
		d = x
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		d = x
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		d = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = x
	goto a
v:
	if l2 != 0 {
		goto A
	}
	d = 173
	goto a
u:
	aJ = m.G5
	if l2 == aJ {
		goto B
	}
	E = 172
	if l2 == 0 {
		d = E
		goto a
	}
	aK = m.G1
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+78268)
	a = m.M
	d = E
	goto a
B:
	F = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aN, y, aO)
	a = m.M
	if n == 0 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		f = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
	f = n
	goto c
C:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto k
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, H, aQ)
	a = m.M
	if aR != 0 {
		goto D
	}
	d = 173
	goto a
k:
	I = Fn2376(m, y)
	a = m.M
	if I != 0 {
		f = I
		goto c
	}
	d = 173
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
A:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
x:
	aV = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = aV
	goto y
z:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aW = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[17])))
	z = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if R == 0 {
		goto F
	}
	aY = m.T0[R].(func(*base.Module, int32, int32) int32)(m, z, Q)
	a = m.M
	g = aY
G:
	if g != 0 {
		goto H
	}
	t = c
	u = 0
	goto j
F:
	aZ = m.Env.PyObject_GetAttr(m, z, Q)
	a = m.M
	g = aZ
	goto G
H:
	a0 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[32])))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if T == 0 {
		goto I
	}
	a2 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, g, S)
	a = m.M
	e = a2
J:
	if e != 0 {
		goto K
	}
	l = g
	r = c
	s = 0
	goto d
I:
	a3 = m.Env.PyObject_GetAttr(m, g, S)
	a = m.M
	e = a3
	goto J
K:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	a4 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[19])))
	A = *(*int32)(unsafe.Add(a, uint32(D)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if X == 0 {
		goto L
	}
	a6 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, A, W)
	a = m.M
	h = a6
M:
	if h == 0 {
		t = c
		u = e
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G43
	if a8 != a9 {
		goto N
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
O:
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
P:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	ba = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[20])))
	if ac == 0 {
		goto Q
	}
	j = ac
	ae = b
	o = v
	p = i
	af = 2
R:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
S:
	q = m.Env.PyObject_Vectorcall(m, o, ae, af, j)
	a = m.M
	if p == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	ar = 173
	if q == 0 {
		d = ar
		goto a
	}
	as = Fn2879(m, l0, q, b+12)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if as == 1 {
		goto T
	}
	if as != 0 {
		d = ar
		goto a
	}
	goto b
L:
	a7 = m.Env.PyObject_GetAttr(m, A, W)
	a = m.M
	h = a7
	goto M
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	l = h
	r = v
	s = e
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	bb = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[20])))
	if ad == B {
		l = h
		r = c
		s = e
		goto d
	}
	j = ad
	ae = b + 4
	o = c
	p = B
	af = -2147483647
	goto R
T:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn2949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a2, c, b, a3, a4, a5, a6, a7, f, X, a8, a9, ba, u, bb, bc int32
	var Y, Z, v, bd, aa, E, w, F, ab, ac, be, g, G, e, bf, ad int32
	var bg, H, ae, I, af, ag, J, K, ah, o, L, ai, aj, bh, bi, bj int32
	var p, ak, al, am, an, ao, ap, q, aq, ar, x, as, at, bk, N, au int32
	var bl, bm, bn, O, av, bo, aw, bp, P, d, bq, ax, ay, br, bs, h int32
	var bt, bu, Q, R, az, aA, aB, aC, aD, r, i, aE, bv, bw, j, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, y, aP, aQ, s, t, aR, S int32
	var T, U, V, z, A, B, C, aS, aT, k, l, n, aU, aV, aW, aX int32
	var aY, aZ, bx, a0, a1, D, W int32
	_, _ = ba, bn
	a2 = m.G0
	c = a2 - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a3 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		W = 0
	}
l:
	m.G0 = c + 32
	return W
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	W = D
	goto l
a:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bx != 0 {
		goto z
	}
	D = 0
	goto c
d:
	if l == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	if k == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if n == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
m:
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		k = A
		l = B
		n = C
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		k = A
		l = B
		n = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = A
	l = B
	n = C
	goto d
n:
	if S == 0 {
		k = T
		l = U
		n = V
		goto d
	}
	z = S
	A = T
	B = U
	C = V
	goto m
b:
	aR = 0
	S = s
	T = t
	U = aR
	V = aR
	goto n
o:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	if x == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if N != 0 {
		goto A
	}
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = au + 66589
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, au+76954, c+16)
	a = m.M
	s = q
	t = 0
	goto b
e:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		D = am
		goto c
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	D = ao
	goto c
q:
	ai = m.T0[L].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ai != 0 {
		ap = ah
		q = o
		aq = ai
		ar = L
		goto o
	}
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		p = o
		goto e
	}
	bh = m.G22
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = Fn2409(m, aj, bi)
	a = m.M
	if bj != 0 {
		goto B
	}
	s = o
	t = 0
	goto b
i:
	bf = m.G20
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if G != bf {
		goto C
	}
	if ad <= g {
		p = e
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, uint32(bg+g<<2)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if ae < 1073741824 {
		ag = ae
		J = H
		goto r
	}
	K = H
s:
	ap = g + 1
	q = e
	aq = K
	ar = 0
	goto o
y:
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	if l2 == F {
		s = w
		t = F
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ac != 0 {
		ah = ab
		o = w
		L = ac
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g = ab
	G = be
	e = w
	goto i
x:
	a4 = m.G5
	if l2 == a4 {
		goto D
	}
	if l2 == 0 {
		goto a
	}
	a5 = m.G1
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	m.Env.PyErr_SetString(m, a7, a5+34336)
	a = m.M
	goto a
D:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		X = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = X + 116176
		a8 = m.G27
		a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
		ba = m.Env.PyErr_Format(m, a9, X+11168, c)
		a = m.M
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bb = m.G20
	if u == bb {
		goto E
	}
	bc = m.G21
	if u != bc {
		goto F
	}
E:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		g = Y
		G = u
		e = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
	g = Y
	G = u
	e = f
	goto i
F:
	v = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if v == 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	if aa != 0 {
		ah = -1
		o = v
		L = aa
		goto q
	}
	E = 0
	z = v
	A = E
	B = E
	C = E
	goto m
r:
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
	K = J
	goto s
C:
	if ad <= g {
		p = e
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		K = I
		goto s
	}
	ag = af
	J = I
	goto r
B:
	m.Env.PyErr_Clear(m)
	a = m.M
	p = o
	goto e
A:
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		P = N
		d = O
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	P = aw
	d = bp
G:
	bq = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[19])))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if ay == 0 {
		goto H
	}
	br = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, P, ax)
	a = m.M
	h = br
I:
	if h == 0 {
		s = q
		t = d
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = m.G43
	if bt == bu {
		goto J
	}
	aD = c + 24
	r = d
	i = 0
	aE = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	bv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bv
	bw = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[20])))
	if j == 0 {
		S = q
		T = r
		U = i
		V = h
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aF + 1
L:
	aG = m.Env.PyObject_Vectorcall(m, r, aD, aE, j)
	a = m.M
	if i == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if aG != 0 {
		goto M
	}
	s = q
	t = 0
	goto b
H:
	bs = m.Env.PyObject_GetAttr(m, P, ax)
	a = m.M
	h = bs
	goto I
J:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < az {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = az + 1
N:
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aA + 1
O:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aD = c + 20
	r = Q
	i = R
	aE = 2
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	W = aG
	goto l
z:
	a0 = 0
	Fn2880(m, a0)
	a = m.M
	a1 = m.G1
	Fn2373(m, a1+33520, 446, a1+2299)
	a = m.M
	D = a0
	goto c
}
func Fn2950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ax, b, ay, x, y, C, az, aA, j, s, aB, aC, aD, t, D int32
	var e, z, E, aE, c, aF, F, G, aG, u, aH, aI, aJ, H, I, aK int32
	var f, J, aL, K, aM, L, aN, aO, d, N, O, aP, P, aQ, Q, aR int32
	var aS, g, aT, aU, v, k, R, S, T, U, aV, V, A, aW, W, l int32
	var o, p, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, n, h, i, an, ao, ap, aq, ar, as, at, q, w, au, av int32
	var aw, r int32
	var aX int64
	_, _ = aD, aJ
	B = 0
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	ay = m.G1
	aX = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	if l3 == B {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 11041
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 123923
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, u+123345, b)
	a = m.M
a:
	aw = m.G1
	Fn2373(m, aw+11016, 448, aw+2299)
	a = m.M
	r = 0
b:
	m.G0 = b + 80
	return r
j:
	if f != 0 {
		goto u
	}
	J = 0
	n = c
	h = J
	i = J
c:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if h == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	if i == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	at = m.G1
	Fn2373(m, at+11016, 450, at+2299)
	a = m.M
	q = 0
v:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = q
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		r = q
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		r = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = q
	goto b
w:
	aK = m.Env.PyObject_GetAttr(m, e, F)
	a = m.M
	f = aK
	goto j
x:
	if j == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < E {
		c = z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = E + 1
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aE
y:
	aF = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[34])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if G == 0 {
		goto w
	}
	aG = m.T0[G].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	f = aG
	goto j
h:
	if l2 != 1 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	e = t
	goto f
i:
	az = m.G1
	aA = Fn2868(m, l3, l1+l2<<2, b+64, b+60, l2, x, az+11041)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA < 0 {
		goto x
	}
	if l2 != 0 {
		e = j
		goto f
	}
	if j != 0 {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 11041
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 123923
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+123345, b+32)
	a = m.M
	goto a
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto i
u:
	aL = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[35])))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if L == 0 {
		goto B
	}
	aN = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	d = aN
C:
	if d != 0 {
		goto D
	}
	n = c
	h = f
	i = 0
	goto c
B:
	aO = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	d = aO
	goto C
D:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aP = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[19])))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if Q == 0 {
		goto E
	}
	aR = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, e, P)
	a = m.M
	g = aR
F:
	if g != 0 {
		goto G
	}
	n = c
	h = 0
	i = d
	goto c
E:
	aS = m.Env.PyObject_GetAttr(m, e, P)
	a = m.M
	g = aS
	goto F
G:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G43
	if aT != aU {
		goto H
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = R + 1
I:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = S + 1
J:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aV = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[20])))
	if V == 0 {
		goto K
	}
	l = V
	o = v
	p = k
	X = b + 64
	Y = 2
L:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Z + 1
M:
	aa = m.Env.PyObject_Vectorcall(m, o, X, Y, l)
	a = m.M
	if p == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if aa == 0 {
		goto d
	}
	q = aa
	goto v
K:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	n = v
	h = g
	i = d
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	aW = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[20])))
	if W == A {
		n = c
		h = g
		i = d
		goto c
	}
	l = W
	o = c
	p = A
	X = b + 68
	Y = -2147483647
	goto L
}
func Fn2982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, aH, b, F, aI, aJ, G, aK, aL, aM, H, aN, z, aO, s, I int32
	var J, aP, aQ, aR, K, L, h, aS, N, aT, O, aU, aV, c, t, P int32
	var Q, R, aW, S, A, aX, T, aY, aZ, i, a0, U, a1, V, a2, a3 int32
	var d, W, X, a4, Y, B, a5, Z, a6, a7, f, a8, a9, C, D, aa int32
	var ab, ac, ad, j, ae, g, af, ba, bb, l, ag, u, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, y, av, aw, ax, ay, n int32
	var k, o, p, az, aA, v, w, x, aB, aC, q, r, aD, aE, e, bc int32
	var aF, bd, aG int32
	E = 0
	aH = m.G0
	b = aH - 32
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aG = E
	}
v:
	m.G0 = b + 32
	return aG
h:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = bd
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+20623, e, aF+2299)
	a = m.M
	goto c
d:
	aS = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[16])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if O == 0 {
		goto w
	}
	aU = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aU
x:
	t = 592
	if c != 0 {
		goto y
	}
	P = 0
	n = P
	k = h
	o = t
	p = P
b:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if n == 0 {
		q = o
		r = p
		goto e
	}
	v = n
	w = o
	x = p
j:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		q = w
		r = x
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		q = w
		r = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	r = x
e:
	if r == 0 {
		e = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		e = q
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
	goto a
u:
	if l2 != 0 {
		goto z
	}
	e = 592
	goto a
t:
	aJ = m.G5
	if l2 == aJ {
		goto A
	}
	G = 591
	if l2 == 0 {
		e = G
		goto a
	}
	aK = m.G1
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+78268)
	a = m.M
	e = G
	goto a
A:
	H = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15])))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aN, z, aO)
	a = m.M
	if s == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		h = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	h = s
	goto d
B:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto k
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, J, aQ)
	a = m.M
	if aR != 0 {
		goto C
	}
	e = 592
	goto a
k:
	K = Fn2376(m, z)
	a = m.M
	if K != 0 {
		h = K
		goto d
	}
	e = 592
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
z:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
w:
	aV = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	c = aV
	goto x
y:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[34])))
	A = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto E
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, A, S)
	a = m.M
	i = aY
F:
	if i != 0 {
		goto G
	}
	v = c
	w = 593
	x = 0
	goto j
E:
	aZ = m.Env.PyObject_GetAttr(m, A, S)
	a = m.M
	i = aZ
	goto F
G:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[36])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if V == 0 {
		goto H
	}
	a2 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	d = a2
I:
	if d != 0 {
		goto J
	}
	n = c
	k = i
	o = 593
	p = 0
	goto b
H:
	a3 = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	d = a3
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[19])))
	B = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto K
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, Y)
	a = m.M
	f = a6
L:
	if f != 0 {
		goto M
	}
	v = c
	w = 593
	x = d
	goto j
K:
	a7 = m.Env.PyObject_GetAttr(m, B, Y)
	a = m.M
	f = a7
	goto L
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G43
	if a8 == a9 {
		goto N
	}
	j = c
	ae = b | 4
	g = 0
	af = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	ba = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	bb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[37])))
	if l == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
Q:
	u = m.Env.PyObject_Vectorcall(m, j, ae, af, l)
	a = m.M
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ar = 592
	if u == 0 {
		e = ar
		goto a
	}
	as = Fn2879(m, l0, u, b+28)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if as == 1 {
		goto R
	}
	if as != 0 {
		e = ar
		goto a
	}
	goto c
N:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
T:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	j = C
	ae = b
	g = D
	af = 2
	goto O
P:
	if g == 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = t
	p = d
	goto b
R:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn2991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, aH, b, F, aI, aJ, G, aK, aL, aM, H, aN, z, aO, s, I int32
	var J, aP, aQ, aR, K, L, h, aS, N, aT, O, aU, aV, c, t, P int32
	var Q, R, aW, S, A, aX, T, aY, aZ, i, a0, U, a1, V, a2, a3 int32
	var d, W, X, a4, Y, B, a5, Z, a6, a7, f, a8, a9, C, D, aa int32
	var ab, ac, ad, j, ae, g, af, ba, bb, l, ag, u, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, y, av, aw, ax, ay, n int32
	var k, o, p, az, aA, v, w, x, aB, aC, q, r, aD, aE, e, bc int32
	var aF, bd, aG int32
	E = 0
	aH = m.G0
	b = aH - 32
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aG = E
	}
v:
	m.G0 = b + 32
	return aG
h:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = bd
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+42428, e, aF+2299)
	a = m.M
	goto c
d:
	aS = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[16])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if O == 0 {
		goto w
	}
	aU = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aU
x:
	t = 650
	if c != 0 {
		goto y
	}
	P = 0
	n = P
	k = h
	o = t
	p = P
b:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if n == 0 {
		q = o
		r = p
		goto e
	}
	v = n
	w = o
	x = p
j:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		q = w
		r = x
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		q = w
		r = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	r = x
e:
	if r == 0 {
		e = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		e = q
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
	goto a
u:
	if l2 != 0 {
		goto z
	}
	e = 650
	goto a
t:
	aJ = m.G5
	if l2 == aJ {
		goto A
	}
	G = 649
	if l2 == 0 {
		e = G
		goto a
	}
	aK = m.G1
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+78268)
	a = m.M
	e = G
	goto a
A:
	H = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15])))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aN, z, aO)
	a = m.M
	if s == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		h = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	h = s
	goto d
B:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto k
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, J, aQ)
	a = m.M
	if aR != 0 {
		goto C
	}
	e = 650
	goto a
k:
	K = Fn2376(m, z)
	a = m.M
	if K != 0 {
		h = K
		goto d
	}
	e = 650
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
z:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
w:
	aV = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	c = aV
	goto x
y:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[34])))
	A = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto E
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, A, S)
	a = m.M
	i = aY
F:
	if i != 0 {
		goto G
	}
	v = c
	w = 651
	x = 0
	goto j
E:
	aZ = m.Env.PyObject_GetAttr(m, A, S)
	a = m.M
	i = aZ
	goto F
G:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[38])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if V == 0 {
		goto H
	}
	a2 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	d = a2
I:
	if d != 0 {
		goto J
	}
	n = c
	k = i
	o = 651
	p = 0
	goto b
H:
	a3 = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	d = a3
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[19])))
	B = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto K
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, Y)
	a = m.M
	f = a6
L:
	if f != 0 {
		goto M
	}
	v = c
	w = 651
	x = d
	goto j
K:
	a7 = m.Env.PyObject_GetAttr(m, B, Y)
	a = m.M
	f = a7
	goto L
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G43
	if a8 == a9 {
		goto N
	}
	j = c
	ae = b | 4
	g = 0
	af = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	ba = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	bb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[37])))
	if l == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
Q:
	u = m.Env.PyObject_Vectorcall(m, j, ae, af, l)
	a = m.M
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ar = 650
	if u == 0 {
		e = ar
		goto a
	}
	as = Fn2879(m, l0, u, b+28)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if as == 1 {
		goto R
	}
	if as != 0 {
		e = ar
		goto a
	}
	goto c
N:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
T:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	j = C
	ae = b
	g = D
	af = 2
	goto O
P:
	if g == 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = t
	p = d
	goto b
R:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn2998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, aH, b, F, aI, aJ, G, aK, aL, aM, H, aN, z, aO, s, I int32
	var J, aP, aQ, aR, K, L, h, aS, N, aT, O, aU, aV, c, t, P int32
	var Q, R, aW, S, A, aX, T, aY, aZ, i, a0, U, a1, V, a2, a3 int32
	var d, W, X, a4, Y, B, a5, Z, a6, a7, f, a8, a9, C, D, aa int32
	var ab, ac, ad, j, ae, g, af, ba, bb, l, ag, u, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, y, av, aw, ax, ay, n int32
	var k, o, p, az, aA, v, w, x, aB, aC, q, r, aD, aE, e, bc int32
	var aF, bd, aG int32
	E = 0
	aH = m.G0
	b = aH - 32
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aG = E
	}
v:
	m.G0 = b + 32
	return aG
h:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = bd
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+84022, e, aF+2299)
	a = m.M
	goto c
d:
	aS = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[16])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if O == 0 {
		goto w
	}
	aU = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aU
x:
	t = 671
	if c != 0 {
		goto y
	}
	P = 0
	n = P
	k = h
	o = t
	p = P
b:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if n == 0 {
		q = o
		r = p
		goto e
	}
	v = n
	w = o
	x = p
j:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		q = w
		r = x
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		q = w
		r = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	r = x
e:
	if r == 0 {
		e = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		e = q
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
	goto a
u:
	if l2 != 0 {
		goto z
	}
	e = 671
	goto a
t:
	aJ = m.G5
	if l2 == aJ {
		goto A
	}
	G = 670
	if l2 == 0 {
		e = G
		goto a
	}
	aK = m.G1
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+78268)
	a = m.M
	e = G
	goto a
A:
	H = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15])))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aN, z, aO)
	a = m.M
	if s == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		h = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	h = s
	goto d
B:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto k
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, J, aQ)
	a = m.M
	if aR != 0 {
		goto C
	}
	e = 671
	goto a
k:
	K = Fn2376(m, z)
	a = m.M
	if K != 0 {
		h = K
		goto d
	}
	e = 671
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
z:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
w:
	aV = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	c = aV
	goto x
y:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[34])))
	A = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto E
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, A, S)
	a = m.M
	i = aY
F:
	if i != 0 {
		goto G
	}
	v = c
	w = 672
	x = 0
	goto j
E:
	aZ = m.Env.PyObject_GetAttr(m, A, S)
	a = m.M
	i = aZ
	goto F
G:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[39])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if V == 0 {
		goto H
	}
	a2 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	d = a2
I:
	if d != 0 {
		goto J
	}
	n = c
	k = i
	o = 672
	p = 0
	goto b
H:
	a3 = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	d = a3
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[19])))
	B = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto K
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, Y)
	a = m.M
	f = a6
L:
	if f != 0 {
		goto M
	}
	v = c
	w = 672
	x = d
	goto j
K:
	a7 = m.Env.PyObject_GetAttr(m, B, Y)
	a = m.M
	f = a7
	goto L
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G43
	if a8 == a9 {
		goto N
	}
	j = c
	ae = b | 4
	g = 0
	af = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	ba = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	bb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[37])))
	if l == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
Q:
	u = m.Env.PyObject_Vectorcall(m, j, ae, af, l)
	a = m.M
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ar = 671
	if u == 0 {
		e = ar
		goto a
	}
	as = Fn2879(m, l0, u, b+28)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if as == 1 {
		goto R
	}
	if as != 0 {
		e = ar
		goto a
	}
	goto c
N:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
T:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	j = C
	ae = b
	g = D
	af = 2
	goto O
P:
	if g == 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = t
	p = d
	goto b
R:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn3024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, aI, b, w, aJ, aK, E, aL, aM, aN, F, aO, x, aP, q, G int32
	var H, aQ, aR, aS, I, h, aT, J, aU, K, aV, aW, c, L, N, O int32
	var aX, P, y, aY, Q, aZ, a0, i, a1, R, a2, S, a3, a4, d, T int32
	var U, a5, V, z, a6, W, a7, a8, f, a9, ba, A, B, X, Y, Z int32
	var aa, j, ab, g, ac, bb, bc, l, ad, r, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, C, as, at, au, av, bd, u, aw int32
	var ax, ay, az, n, k, o, aA, aB, s, t, aC, aD, p, v, aE, aF int32
	var e, be, aG, bf, aH int32
	D = 0
	aI = m.G0
	b = aI - 32
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aJ {
	case 0:
		goto u
	case 1:
		goto v
	default:
		aH = D
	}
w:
	m.G0 = b + 32
	return aH
j:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aH = bf
	goto w
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto j
a:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if be == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aG = m.G1
	Fn2373(m, aG+84626, e, aG+2299)
	a = m.M
	goto c
d:
	v = 759
	if p == 0 {
		e = v
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		e = v
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = v
	goto a
f:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		p = t
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		p = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	p = t
	goto d
b:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if n == 0 {
		p = o
		goto d
	}
	s = n
	t = o
	goto f
x:
	if g == 0 {
		n = j
		k = f
		o = d
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		n = j
		k = f
		o = d
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		n = j
		k = f
		o = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = d
	goto b
y:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
e:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		goto c
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = av + 1
	goto c
h:
	aT = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[16])))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if K == 0 {
		goto z
	}
	aV = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = aV
A:
	if c != 0 {
		goto B
	}
	L = 0
	n = L
	k = h
	o = L
	goto b
v:
	if l2 != 0 {
		goto e
	}
	e = 759
	goto a
u:
	aK = m.G5
	if l2 == aK {
		goto C
	}
	E = 758
	if l2 == 0 {
		e = E
		goto a
	}
	aL = m.G1
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+78268)
	a = m.M
	e = E
	goto a
C:
	F = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	x = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	aP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aO, x, aP)
	a = m.M
	if q == 0 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		h = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
	h = q
	goto h
D:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto l
	}
	aQ = m.G11
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, H, aR)
	a = m.M
	if aS != 0 {
		goto E
	}
	e = 759
	goto a
l:
	I = Fn2376(m, x)
	a = m.M
	if I != 0 {
		h = I
		goto h
	}
	e = 759
	goto a
E:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
z:
	aW = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = aW
	goto A
B:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	aX = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[34])))
	y = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if Q == 0 {
		goto F
	}
	aZ = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, y, P)
	a = m.M
	i = aZ
G:
	if i != 0 {
		goto H
	}
	s = c
	t = 0
	goto f
F:
	a0 = m.Env.PyObject_GetAttr(m, y, P)
	a = m.M
	i = a0
	goto G
H:
	a1 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[40])))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if S == 0 {
		goto I
	}
	a3 = m.T0[S].(func(*base.Module, int32, int32) int32)(m, i, R)
	a = m.M
	d = a3
J:
	if d != 0 {
		goto K
	}
	n = c
	k = i
	o = 0
	goto b
I:
	a4 = m.Env.PyObject_GetAttr(m, i, R)
	a = m.M
	d = a4
	goto J
K:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	a5 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[19])))
	z = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if W == 0 {
		goto L
	}
	a7 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, z, V)
	a = m.M
	f = a7
M:
	if f == 0 {
		s = c
		t = d
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G43
	if a9 == ba {
		goto N
	}
	j = c
	ab = b | 4
	g = 0
	ac = -2147483646
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	bb = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	bc = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[20])))
	if l == 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
P:
	r = m.Env.PyObject_Vectorcall(m, j, ab, ac, l)
	a = m.M
	if g == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	ao = 759
	if r == 0 {
		e = ao
		goto a
	}
	ap = Fn2879(m, l0, r, b+28)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if ap == 1 {
		goto y
	}
	if ap != 0 {
		e = ao
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto e
L:
	a8 = m.Env.PyObject_GetAttr(m, z, V)
	a = m.M
	f = a8
	goto M
N:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
R:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto t
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	j = A
	ab = b
	g = B
	ac = 3
	goto O
}
func Fn3040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, aH, b, D, aI, aJ, E, aK, aL, aM, F, aN, y, aO, n, G int32
	var H, aP, aQ, aR, I, J, f, aS, K, aT, L, aU, aV, c, N, O int32
	var P, aW, Q, z, aX, R, aY, aZ, g, a0, S, a1, T, a2, a3, e int32
	var U, V, a4, W, A, a5, X, a6, a7, h, a8, a9, v, i, Y, Z int32
	var aa, ab, ba, ac, B, bb, ad, j, ae, o, p, af, ag, q, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, w, av, aw, ax int32
	var ay, l, r, s, az, aA, t, u, aB, aC, k, x, aD, aE, d, bc int32
	var aF, bd, aG int32
	C = 0
	aH = m.G0
	b = aH - 16
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto u
	case 1:
		goto v
	default:
		aG = C
	}
w:
	m.G0 = b + 16
	return aG
h:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = bd
	goto w
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == 0 {
		goto b
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+26852, d, aF+2299)
	a = m.M
	goto b
c:
	aS = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[16])))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if L == 0 {
		goto x
	}
	aU = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = aU
y:
	if c != 0 {
		goto z
	}
	N = 0
	l = f
	r = N
	s = N
d:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if r == 0 {
		k = s
		goto e
	}
	t = r
	u = s
j:
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		k = u
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		k = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = u
e:
	x = 829
	if k == 0 {
		d = x
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		d = x
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		d = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = x
	goto a
v:
	if l2 != 0 {
		goto A
	}
	d = 829
	goto a
u:
	aJ = m.G5
	if l2 == aJ {
		goto B
	}
	E = 828
	if l2 == 0 {
		d = E
		goto a
	}
	aK = m.G1
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+78268)
	a = m.M
	d = E
	goto a
B:
	F = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aN, y, aO)
	a = m.M
	if n == 0 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		f = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
	f = n
	goto c
C:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto k
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, H, aQ)
	a = m.M
	if aR != 0 {
		goto D
	}
	d = 829
	goto a
k:
	I = Fn2376(m, y)
	a = m.M
	if I != 0 {
		f = I
		goto c
	}
	d = 829
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
A:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
x:
	aV = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = aV
	goto y
z:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aW = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[34])))
	z = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if R == 0 {
		goto F
	}
	aY = m.T0[R].(func(*base.Module, int32, int32) int32)(m, z, Q)
	a = m.M
	g = aY
G:
	if g != 0 {
		goto H
	}
	t = c
	u = 0
	goto j
F:
	aZ = m.Env.PyObject_GetAttr(m, z, Q)
	a = m.M
	g = aZ
	goto G
H:
	a0 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[41])))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if T == 0 {
		goto I
	}
	a2 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, g, S)
	a = m.M
	e = a2
J:
	if e != 0 {
		goto K
	}
	l = g
	r = c
	s = 0
	goto d
I:
	a3 = m.Env.PyObject_GetAttr(m, g, S)
	a = m.M
	e = a3
	goto J
K:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	a4 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[19])))
	A = *(*int32)(unsafe.Add(a, uint32(D)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if X == 0 {
		goto L
	}
	a6 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, A, W)
	a = m.M
	h = a6
M:
	if h == 0 {
		t = c
		u = e
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G43
	if a8 != a9 {
		goto N
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
O:
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
P:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	ba = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[20])))
	if ac == 0 {
		goto Q
	}
	j = ac
	ae = b
	o = v
	p = i
	af = 2
R:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
S:
	q = m.Env.PyObject_Vectorcall(m, o, ae, af, j)
	a = m.M
	if p == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	ar = 829
	if q == 0 {
		d = ar
		goto a
	}
	as = Fn2879(m, l0, q, b+12)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if as == 1 {
		goto T
	}
	if as != 0 {
		d = ar
		goto a
	}
	goto b
L:
	a7 = m.Env.PyObject_GetAttr(m, A, W)
	a = m.M
	h = a7
	goto M
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	l = h
	r = v
	s = e
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	bb = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[20])))
	if ad == B {
		l = h
		r = c
		s = e
		goto d
	}
	j = ad
	ae = b + 4
	o = c
	p = B
	af = -2147483647
	goto R
T:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn3042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, aH, b, s, aI, aJ, G, aK, aL, aM, H, aN, A, aO, t, I int32
	var J, aP, aQ, aR, K, L, h, aS, N, aT, O, aU, aV, c, u, P int32
	var Q, R, aW, S, B, aX, T, aY, aZ, i, a0, U, a1, V, a2, a3 int32
	var d, W, X, a4, Y, C, a5, Z, a6, a7, f, a8, a9, D, E, aa int32
	var ab, ac, ad, j, g, ae, af, ba, bb, bc, bd, l, ag, v, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, z, av, aw, ax int32
	var ay, n, k, o, p, az, aA, w, x, y, aB, aC, q, r, aD, aE int32
	var e, be, aF, bf, aG int32
	F = 0
	aH = m.G0
	b = aH - 32
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aG = F
	}
v:
	m.G0 = b + 32
	return aG
h:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = bf
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if be == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+5670, e, aF+2299)
	a = m.M
	goto c
d:
	aS = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[16])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if O == 0 {
		goto w
	}
	aU = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aU
x:
	u = 839
	if c != 0 {
		goto y
	}
	P = 0
	n = P
	k = h
	o = u
	p = P
b:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if n == 0 {
		q = o
		r = p
		goto e
	}
	w = n
	x = o
	y = p
j:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		q = x
		r = y
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		q = x
		r = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = x
	r = y
e:
	if r == 0 {
		e = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		e = q
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
	goto a
u:
	if l2 != 0 {
		goto z
	}
	e = 839
	goto a
t:
	aJ = m.G5
	if l2 == aJ {
		goto A
	}
	G = 833
	if l2 == 0 {
		e = G
		goto a
	}
	aK = m.G1
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+78268)
	a = m.M
	e = G
	goto a
A:
	H = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
	A = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15])))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, aN, A, aO)
	a = m.M
	if t == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		h = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
	h = t
	goto d
B:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto k
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, J, aQ)
	a = m.M
	if aR != 0 {
		goto C
	}
	e = 839
	goto a
k:
	K = Fn2376(m, A)
	a = m.M
	if K != 0 {
		h = K
		goto d
	}
	e = 839
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
z:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
w:
	aV = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	c = aV
	goto x
y:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[34])))
	B = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto E
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, B, S)
	a = m.M
	i = aY
F:
	if i != 0 {
		goto G
	}
	w = c
	x = 840
	y = 0
	goto j
E:
	aZ = m.Env.PyObject_GetAttr(m, B, S)
	a = m.M
	i = aZ
	goto F
G:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[42])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if V == 0 {
		goto H
	}
	a2 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	d = a2
I:
	if d != 0 {
		goto J
	}
	n = c
	k = i
	o = 840
	p = 0
	goto b
H:
	a3 = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	d = a3
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[19])))
	C = *(*int32)(unsafe.Add(a, uint32(s)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto K
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, C, Y)
	a = m.M
	f = a6
L:
	if f != 0 {
		goto M
	}
	w = c
	x = 844
	y = d
	goto j
K:
	a7 = m.Env.PyObject_GetAttr(m, C, Y)
	a = m.M
	f = a7
	goto L
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G43
	if a8 == a9 {
		goto N
	}
	j = c
	g = 0
	ae = b | 4
	af = -2147483644
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	ba = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	bd = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[20])))
	if l == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
Q:
	v = m.Env.PyObject_Vectorcall(m, j, ae, af, l)
	a = m.M
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ar = 839
	if v == 0 {
		e = ar
		goto a
	}
	as = Fn2879(m, l0, v, b+28)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	if as == 1 {
		goto R
	}
	if as != 0 {
		e = ar
		goto a
	}
	goto c
N:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
T:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	j = D
	g = E
	ae = b
	af = 5
	goto O
P:
	if g == 0 {
		n = j
		k = f
		o = u
		p = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		n = j
		k = f
		o = u
		p = d
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		n = j
		k = f
		o = u
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = u
	p = d
	goto b
R:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn3044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, aH, b, y, aI, aJ, G, aK, aL, aM, H, aN, A, aO, s, I int32
	var J, aP, aQ, aR, K, L, h, aS, N, aT, O, aU, aV, c, t, P int32
	var Q, R, aW, S, B, aX, T, aY, aZ, i, a0, U, a1, V, a2, a3 int32
	var d, W, X, a4, Y, C, a5, Z, a6, a7, f, a8, a9, D, E, aa int32
	var ab, ac, ad, j, g, ae, af, ba, bb, bc, l, ag, u, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, z, av, aw, ax, ay int32
	var n, k, o, p, az, aA, v, w, x, aB, aC, q, r, aD, aE, e int32
	var bd, aF, be, aG int32
	F = 0
	aH = m.G0
	b = aH - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aG = F
	}
v:
	m.G0 = b + 32
	return aG
h:
	be = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = be
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bd == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+5670, e, aF+2299)
	a = m.M
	goto c
d:
	aS = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[16])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if O == 0 {
		goto w
	}
	aU = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aU
x:
	t = 852
	if c != 0 {
		goto y
	}
	P = 0
	n = P
	k = h
	o = t
	p = P
b:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if n == 0 {
		q = o
		r = p
		goto e
	}
	v = n
	w = o
	x = p
j:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		q = w
		r = x
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		q = w
		r = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	r = x
e:
	if r == 0 {
		e = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		e = q
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
	goto a
u:
	if l2 != 0 {
		goto z
	}
	e = 852
	goto a
t:
	aJ = m.G5
	if l2 == aJ {
		goto A
	}
	G = 849
	if l2 == 0 {
		e = G
		goto a
	}
	aK = m.G1
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+78268)
	a = m.M
	e = G
	goto a
A:
	H = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
	A = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15])))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aN, A, aO)
	a = m.M
	if s == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		h = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	h = s
	goto d
B:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto k
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, J, aQ)
	a = m.M
	if aR != 0 {
		goto C
	}
	e = 852
	goto a
k:
	K = Fn2376(m, A)
	a = m.M
	if K != 0 {
		h = K
		goto d
	}
	e = 852
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
z:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
w:
	aV = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	c = aV
	goto x
y:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[34])))
	B = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto E
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, B, S)
	a = m.M
	i = aY
F:
	if i != 0 {
		goto G
	}
	v = c
	w = 853
	x = 0
	goto j
E:
	aZ = m.Env.PyObject_GetAttr(m, B, S)
	a = m.M
	i = aZ
	goto F
G:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[42])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if V == 0 {
		goto H
	}
	a2 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	d = a2
I:
	if d != 0 {
		goto J
	}
	n = c
	k = i
	o = 853
	p = 0
	goto b
H:
	a3 = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	d = a3
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[19])))
	C = *(*int32)(unsafe.Add(a, uint32(y)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto K
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, C, Y)
	a = m.M
	f = a6
L:
	if f != 0 {
		goto M
	}
	v = c
	w = 853
	x = d
	goto j
K:
	a7 = m.Env.PyObject_GetAttr(m, C, Y)
	a = m.M
	f = a7
	goto L
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G43
	if a8 == a9 {
		goto N
	}
	j = c
	g = 0
	ae = b | 4
	af = -2147483645
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	ba = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	bc = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[20])))
	if l == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
Q:
	u = m.Env.PyObject_Vectorcall(m, j, ae, af, l)
	a = m.M
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ar = 852
	if u == 0 {
		e = ar
		goto a
	}
	as = Fn2879(m, l0, u, b+28)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if as == 1 {
		goto R
	}
	if as != 0 {
		e = ar
		goto a
	}
	goto c
N:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
T:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	j = D
	g = E
	ae = b
	af = 4
	goto O
P:
	if g == 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = t
	p = d
	goto b
R:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn3064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aE, b, H, x, y, I, z, J, A, K, aF, aG, L, aH, N int32
	var aI, O, k, aJ, B, aK, l, P, C, D, Q, E, R, aL, S, aM int32
	var T, g, aN, U, V, aO, aP, aQ, e, W, n, F, G, X, aR, Y int32
	var Z, f, aS, aT, aa, ab, ac, ad, c, ae, af, ag, aU, h, aV, aW int32
	var aX, aY, aZ, o, ah, ai, i, aj, ak, al, am, an, ao, d, p, ap int32
	var aq, q, ar, as, r, at, au, av, s, a0, a1, a2, t, aw, ax, u int32
	var ay, az, v, aA, aB, aC, j int32
	var a3, a4, aD int64
	_, _, _, _ = aN, aQ, aS, a2
	w = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	H = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == w {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto e
	}
	if x == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 46781
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30434
	aN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	U = g + 6331
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if l2 < 2 {
		goto w
	}
	V = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, g+123345, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aC = m.G1
	Fn2373(m, aC+46756, 952, aC+2299)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 46781
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, s+123345, b+32)
	a = m.M
	goto e
a:
	W = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[45])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[46])))
	if X < 1 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aR != 20 {
		goto p
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[46]))) = Z
	f = *(*int32)(unsafe.Add(a, uint32(Y+917812+Z<<2)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(f))) = aD
	aS = m.Env.PyObject_Init(m, f, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = af + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
B:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	o = Fn2885(m, aV, aU+1433, aW, c, aX, aY, aZ)
	a = m.M
	if o == 0 {
		i = c
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		d = o
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai == 0 {
		an = c
		ao = o
		goto q
	}
	d = o
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		j = d
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		j = d
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
k:
	switch l2 + -2 {
	case 0:
		C = w
		goto r
	case 1:
		goto C
	default:
		goto t
	}
l:
	aF = m.G1
	aG = Fn2868(m, l3, l1+l2<<2, b+64, b+80, l2, x, aF+46781)
	a = m.M
	if aG < 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L != 0 {
		k = L
		goto D
	}
	aH = m.G30
	N = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < N {
		goto E
	}
	aI = m.G30
	*(*int32)(unsafe.Add(a, uint32(aI))) = N + 1
E:
	O = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	k = O
D:
	if 1 < uint32(l2) {
		e = k
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aJ == 0 {
		av = l2
		goto o
	}
	B = l2 + 1
	if B == 2 {
		e = k
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+80+B<<2)))
	if aK == 0 {
		av = B
		goto o
	}
	e = k
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
r:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	if C != 0 {
		e = C
		goto a
	}
	aL = m.G30
	S = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < S {
		goto K
	}
	aM = m.G30
	*(*int32)(unsafe.Add(a, uint32(aM))) = S + 1
K:
	T = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	e = T
	goto a
C:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	C = l
	goto r
u:
	U = g + 7301
	goto v
w:
	V = 2
	goto x
q:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	d = ao
	goto d
h:
	aj = m.G1
	Fn2373(m, aj+46756, 952, aj+2299)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		d = 0
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	am = 0
	if al != 0 {
		d = am
		goto d
	}
	an = i
	ao = am
	goto q
p:
	aT = *(*int32)(unsafe.Add(a, uint32(n)+152))
	aa = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if aa != 0 {
		c = aa
		goto y
	}
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		i = ab
		goto h
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	i = ad
	goto h
}
func Fn3227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, B, av, k, C, t, D, u, E, aw, ax, v, F, w, G int32
	var l, ay, az, aA, aB, aC, H, x, y, I, aD, J, K, z, e, f int32
	var aE, aF, aG, aH, L, c, N, g, O, aI, aJ, n, P, Q, R, S int32
	var aK, T, aL, U, aM, aN, V, aO, W, aP, X, aQ, aR, d, Y, Z int32
	var aa, aS, aT, o, ab, A, ac, ad, ae, af, ag, ah, ai, aj, p, ak int32
	var h, al, am, an, ao, i, q, aU, aV, aW, r, ap, aq, s, ar, as int32
	var at, j int32
	var aX int64
	_, _ = aA, aW
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aX = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 49686
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+123345, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	at = m.G1
	Fn3107(m, at+49616, 116, at+1930)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 49686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30434
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, q+123345, b+32)
	a = m.M
	goto b
t:
	i = e + 2
	goto a
u:
	i = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
v:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aJ, b+56, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if n != 0 {
		goto w
	}
	p = 123
g:
	ak = m.G1
	Fn3107(m, ak+49616, p, ak+1930)
	a = m.M
	h = 0
l:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto m
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		j = h
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		j = h
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
n:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
y:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if aD == 0 {
		i = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto y
	}
	z = J
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = z
	f = b + 72 + z<<2
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		i = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto A
	}
	i = e + 1
	goto a
q:
	aB = m.G1
	aC = Fn3208(m, l3, C, b+56, b+72, l2, k, aB+49686)
	a = m.M
	if aC < 0 {
		goto b
	}
	goto n
i:
	if l2 != 2 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	aw = m.G1
	ax = Fn3208(m, l3, C, b+56, b+72, l2, k, aw+49686)
	a = m.M
	if ax < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
A:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto u
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto z
	}
	goto e
w:
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto o
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	aK = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[54])))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aL)+76))
	if U == 0 {
		goto F
	}
	aM = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, g)
	a = m.M
	V = aM
G:
	if 0 <= V {
		goto H
	}
	p = 124
	goto g
F:
	aN = m.Env.PyObject_SetAttr(m, c, T, g)
	a = m.M
	V = aN
	goto G
H:
	aO = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[55])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if X == 0 {
		goto I
	}
	aQ = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	d = aQ
J:
	Y = 125
	if d == 0 {
		p = Y
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
K:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	o = m.Env.PyObject_VectorcallMethod(m, aT, b+56, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto h
	}
	A = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		ad = A
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac
L:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if o == 0 {
		p = Y
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		h = ah
		goto l
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	h = aj
	goto l
I:
	aR = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	d = aR
	goto J
}
func Fn3229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, B, av, k, C, t, D, u, E, aw, ax, v, F, w, G int32
	var l, ay, az, aA, aB, aC, H, x, y, I, aD, J, K, z, e, f int32
	var aE, aF, aG, aH, L, c, N, g, O, aI, aJ, n, P, Q, R, S int32
	var aK, T, aL, U, aM, aN, V, aO, W, aP, X, aQ, aR, d, Y, Z int32
	var aa, aS, aT, o, ab, A, ac, ad, ae, af, ag, ah, ai, aj, p, ak int32
	var h, al, am, an, ao, i, q, aU, aV, aW, r, ap, aq, s, ar, as int32
	var at, j int32
	var aX int64
	_, _ = aA, aW
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aX = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 69516
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+123345, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	at = m.G1
	Fn3107(m, at+69488, 149, at+1930)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 69516
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30434
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, q+123345, b+32)
	a = m.M
	goto b
t:
	i = e + 2
	goto a
u:
	i = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
v:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aJ, b+56, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if n != 0 {
		goto w
	}
	p = 157
g:
	ak = m.G1
	Fn3107(m, ak+69488, p, ak+1930)
	a = m.M
	h = 0
l:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto m
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		j = h
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		j = h
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
n:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
y:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if aD == 0 {
		i = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto y
	}
	z = J
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = z
	f = b + 72 + z<<2
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		i = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto A
	}
	i = e + 1
	goto a
q:
	aB = m.G1
	aC = Fn3208(m, l3, C, b+56, b+72, l2, k, aB+69516)
	a = m.M
	if aC < 0 {
		goto b
	}
	goto n
i:
	if l2 != 2 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	aw = m.G1
	ax = Fn3208(m, l3, C, b+56, b+72, l2, k, aw+69516)
	a = m.M
	if ax < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
A:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto u
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto z
	}
	goto e
w:
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto o
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	aK = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[59])))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aL)+76))
	if U == 0 {
		goto F
	}
	aM = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, g)
	a = m.M
	V = aM
G:
	if 0 <= V {
		goto H
	}
	p = 158
	goto g
F:
	aN = m.Env.PyObject_SetAttr(m, c, T, g)
	a = m.M
	V = aN
	goto G
H:
	aO = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[55])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if X == 0 {
		goto I
	}
	aQ = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	d = aQ
J:
	Y = 159
	if d == 0 {
		p = Y
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
K:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	o = m.Env.PyObject_VectorcallMethod(m, aT, b+56, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto h
	}
	A = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		ad = A
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac
L:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if o == 0 {
		p = Y
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		h = ah
		goto l
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	h = aj
	goto l
I:
	aR = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	d = aR
	goto J
}
func Fn3332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aG, b, aH, l, y, J, aI, aJ, z, K, A, B, C, D, L int32
	var E, N, F, aK, O, P, Q, G, R, H, S, T, aL, i, U, V int32
	var W, X, Y, Z, aa, ab, n, ac, h, ad, o, ae, aM, af, ag, f int32
	var aN, p, aO, aP, aQ, aR, ah, ai, aj, ak, d, al, q, r, g, s int32
	var aS, c, aT, am, t, an, ao, j, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, e, u, az, aA, v, aU, aV, aW, aB, aX, aY, aZ, w, aC int32
	var aD, aE, k int32
	var a0, x, aF int64
	_, _, _, _ = aN, aQ, aW, aZ
	I = 0
	aG = m.G0
	b = aG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	aH = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	if l3 == I {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 3371
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 123923
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, p+123345, b)
	a = m.M
c:
	aE = m.G1
	Fn3247(m, aE+3348, 7, aE+1990)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB + 3371
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, aB+123879, b+64)
	a = m.M
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 3371
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 123923
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, v+123345, b+32)
	a = m.M
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		k = e
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		k = e
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = e
	goto d
k:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	e = ay
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	if r == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = at + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	if s == 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		e = c
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		e = c
		goto b
	}
	ax = d
	ay = c
	goto k
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto f
g:
	ap = m.G1
	Fn3247(m, ap+3348, 7, ap+1990)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		e = 0
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	as = 0
	if ar != 0 {
		e = as
		goto b
	}
	ax = j
	ay = as
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = al + 1
t:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[61])))
	g = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[62])))
	s = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[63])))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[64])))
	c = m.Env.X_PyObject_GC_New(m, aS)
	a = m.M
	if c == 0 {
		j = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aT = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT + 1955
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am + 1
u:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(t)
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	if g == t {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
	goto f
o:
	aR = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ah = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ah != 0 {
		d = ah
		goto n
	}
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		j = ai
		goto g
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	j = ak
	goto g
w:
	if Q != -1 {
		goto r
	}
	goto a
e:
	ad = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[65])))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[66])))
	if ae < 1 {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aM != 32 {
		goto o
	}
	af = m.G1
	ag = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[66]))) = ag
	f = *(*int32)(unsafe.Add(a, uint32(af+925412+ag<<2)+292))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(f))) = x
	aN = m.Env.PyObject_Init(m, f, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	d = f
	goto n
h:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ac + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	h = n
	goto e
i:
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+87)))
	if aJ&4 == 0 {
		goto y
	}
	z = l2 << 2
	K = l1 + z
	A = b + 80 + z
	B = 0
z:
	C = B << 2
	D = *(*int32)(unsafe.Add(a, uint32(l3+16+C)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if L == 0 {
		goto A
	}
	E = A + 4
	N = L
	F = b + 88 + z
B:
	aK = *(*int32)(unsafe.Add(a, uint32(N)))
	if aK == D {
		goto C
	}
	O = 4
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if P != 0 {
		E = E + O
		N = P
		F = F + O
		goto B
	}
A:
	Q = Fn3333(m, D, b+80, A, b+92)
	a = m.M
	if Q != 1 {
		goto w
	}
	G = *(*int32)(unsafe.Add(a, uint32(K+C)))
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
E:
	T = B + 1
	if T != l {
		B = T
		goto z
	}
F:
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if 0 < l2 {
		h = i
		goto e
	}
	U = (1 - l2) & 7
	if U == 0 {
		Z = l2
		goto G
	}
	V = l2
	W = U
H:
	if i == 0 {
		goto j
	}
	X = V + 1
	Y = W + -1
	if Y != 0 {
		V = X
		W = Y
		goto H
	}
	Z = X
G:
	if uint32(l2+6) < 7 {
		h = i
		goto e
	}
	aa = Z + -1
I:
	if i == 0 {
		goto j
	}
	ab = aa + 8
	if ab != 0 {
		aa = ab
		goto I
	}
	h = i
	goto e
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto i
y:
	aL = Fn3334(m, l3, b+80, b+88, l2, l)
	a = m.M
	if aL < 0 {
		goto a
	}
	goto F
C:
	H = *(*int32)(unsafe.Add(a, uint32(K+C)))
	S = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(F))) = H
	goto E
}
func Fn3671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, aC, b, p, aD, aE, D, aF, aG, aH, E, aI, s, aJ, j, F int32
	var G, aK, aL, aM, H, I, d, aN, J, aO, K, aP, aQ, f, q, L int32
	var aR, aS, t, u, N, O, P, Q, k, h, R, S, aT, T, U, V int32
	var W, X, v, Y, Z, aa, aU, w, aV, l, ab, ac, aW, aX, aY, ad int32
	var x, ae, g, aZ, a0, y, z, af, ag, ah, ai, aj, n, ak, i, al int32
	var e, am, an, ao, ap, A, aq, a1, a2, o, ar, B, as, at, au, av int32
	var aw, ax, r, ay, az, c, a3, aA, a4, aB int32
	var a5 int64
	C = 0
	aC = m.G0
	b = aC - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aD {
	case 0:
		goto s
	case 1:
		goto t
	default:
		aB = C
	}
u:
	m.G0 = b + 16
	return aB
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = a4
	goto u
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3450(m, l0)
	a = m.M
	goto i
a:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a3 == 0 {
		goto b
	}
	aA = m.G1
	Fn3644(m)
	a = m.M
	Fn3437(m, aA+4390, c, aA+1025)
	a = m.M
	goto b
c:
	aN = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[69])))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if K == 0 {
		goto v
	}
	aP = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, J)
	a = m.M
	f = aP
w:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto x
	}
	if 1073741823 < q {
		goto j
	}
	L = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = m.G43
	if aR == aS {
		goto y
	}
	k = f
	h = 0
	R = -2147483647
	S = b + 4
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	aT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	T = Fn3427(m, k, S, R)
	a = m.M
	if h == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if T != 0 {
		goto A
	}
	c = 307
	goto a
t:
	if l2 != 0 {
		goto B
	}
	c = 308
	goto a
s:
	aE = m.G5
	if l2 == aE {
		goto C
	}
	D = 290
	if l2 == 0 {
		c = D
		goto a
	}
	aF = m.G1
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+78268)
	a = m.M
	c = D
	goto a
C:
	E = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[67])))
	s = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[68])))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aI, s, aJ)
	a = m.M
	if j == 0 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		d = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = F + 1
	d = j
	goto c
D:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto l
	}
	aK = m.G11
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_GivenExceptionMatches(m, G, aL)
	a = m.M
	if aM != 0 {
		goto E
	}
	c = 307
	goto a
l:
	H = Fn3440(m, s)
	a = m.M
	if H != 0 {
		d = H
		goto c
	}
	c = 307
	goto a
E:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
B:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
v:
	aQ = m.Env.PyObject_GetAttr(m, d, J)
	a = m.M
	f = aQ
	goto w
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = m.G43
	if aZ == a0 {
		goto G
	}
	aj = b + 4
	n = g
	ak = -2147483648
	i = 0
H:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	e = Fn3427(m, n, aj, ak)
	a = m.M
	if i == al {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	A = 308
	if e == 0 {
		c = A
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
I:
	a5 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(a5, int64(32))
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	o = m.Env.PyObject_VectorcallMethod(m, a2, b, int32(-2147483645), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto g
	}
	B = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		at = B
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto g
	}
	at = as
J:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if o == 0 {
		c = A
		goto a
	}
	av = Fn3655(m, l0, o, b+12)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if av == 1 {
		goto K
	}
	if av != 0 {
		c = A
		goto a
	}
	goto b
x:
	x = 307
	if 1073741823 < q {
		c = x
		goto a
	}
	ae = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = x
	goto a
y:
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
L:
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = O + 1
M:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto o
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	k = t
	h = u
	R = 2
	S = b
	goto z
A:
	v = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = T
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	aa = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[67])))
	w = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[70])))
	aV = *(*int32)(unsafe.Add(a, uint32(w)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aU, w, aV)
	a = m.M
	if l == 0 {
		goto N
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		g = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab + 1
	g = l
	goto e
N:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto q
	}
	aW = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, ac, aX)
	a = m.M
	if aY != 0 {
		goto O
	}
	c = 308
	goto a
q:
	ad = Fn3440(m, w)
	a = m.M
	if ad != 0 {
		g = ad
		goto e
	}
	c = 308
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
G:
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
P:
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aj = b
	n = y
	ak = 1
	i = z
	goto H
K:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
}
func Fn5925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aE, b, H, x, y, I, z, J, A, K, aF, aG, L, aH, N int32
	var aI, O, k, aJ, B, aK, l, P, C, D, Q, E, R, aL, S, aM int32
	var T, g, aN, U, V, aO, aP, aQ, e, W, n, F, G, X, aR, Y int32
	var Z, f, aS, aT, aa, ab, ac, ad, c, ae, af, ag, aU, h, aV, aW int32
	var aX, aY, aZ, o, ah, ai, i, aj, ak, al, am, an, ao, d, p, ap int32
	var aq, q, ar, as, r, at, au, av, s, a0, a1, a2, t, aw, ax, u int32
	var ay, az, v, aA, aB, aC, j int32
	var a3, a4, aD int64
	_, _, _, _ = aN, aQ, aS, a2
	w = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	H = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == w {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto e
	}
	if x == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 67846
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30434
	aN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	U = g + 6331
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if l2 < 2 {
		goto w
	}
	V = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, g+123345, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aC = m.G1
	Fn5753(m, aC+67818, 199, aC+1449)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 67846
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, s+123345, b+32)
	a = m.M
	goto e
a:
	W = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[74])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[75])))
	if X < 1 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aR != 20 {
		goto p
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[75]))) = Z
	f = *(*int32)(unsafe.Add(a, uint32(Y+941956+Z<<2)+1068))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(f))) = aD
	aS = m.Env.PyObject_Init(m, f, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = af + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
B:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	o = Fn5905(m, aV, aU+3646, aW, c, aX, aY, aZ)
	a = m.M
	if o == 0 {
		i = c
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		d = o
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai == 0 {
		an = c
		ao = o
		goto q
	}
	d = o
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		j = d
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		j = d
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
k:
	switch l2 + -2 {
	case 0:
		C = w
		goto r
	case 1:
		goto C
	default:
		goto t
	}
l:
	aF = m.G1
	aG = Fn5898(m, l3, l1+l2<<2, b+64, b+80, l2, x, aF+67846)
	a = m.M
	if aG < 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L != 0 {
		k = L
		goto D
	}
	aH = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < N {
		goto E
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = N + 1
E:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	k = O
D:
	if 1 < uint32(l2) {
		e = k
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aJ == 0 {
		av = l2
		goto o
	}
	B = l2 + 1
	if B == 2 {
		e = k
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+80+B<<2)))
	if aK == 0 {
		av = B
		goto o
	}
	e = k
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
r:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	if C != 0 {
		e = C
		goto a
	}
	aL = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < S {
		goto K
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = S + 1
K:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	e = T
	goto a
C:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	C = l
	goto r
u:
	U = g + 7301
	goto v
w:
	V = 2
	goto x
q:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	d = ao
	goto d
h:
	aj = m.G1
	Fn5753(m, aj+67818, 199, aj+1449)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		d = 0
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	am = 0
	if al != 0 {
		d = am
		goto d
	}
	an = i
	ao = am
	goto q
p:
	aT = *(*int32)(unsafe.Add(a, uint32(n)+152))
	aa = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if aa != 0 {
		c = aa
		goto y
	}
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		i = ab
		goto h
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	i = ad
	goto h
}
func Fn6545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aM, b, L, F, G, N, H, O, aN, aO, g, aP, l, P, n int32
	var Q, aQ, R, aR, S, o, T, aS, U, aT, p, V, I, h, W, aU int32
	var q, X, Y, aV, Z, aW, aa, J, K, aX, ab, aY, i, aZ, ac, ad int32
	var a0, a1, a2, ae, af, r, ag, ah, s, ai, aj, ak, t, u, al, v int32
	var w, x, am, y, an, a3, ao, ap, c, a4, a5, aq, ar, as, at, d int32
	var au, av, aw, a6, z, a7, a8, ax, a9, A, ay, az, j, aA, aB, aC int32
	var aD, aE, aF, e, B, aG, aH, C, aI, aJ, D, aK, aL, k int32
	var ba, bb, f int64
	_, _, _ = aZ, a2, a4
	E = 0
	aM = m.G0
	b = aM - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	L = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	if l3 == E {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F <= -1 {
		goto a
	}
	if F == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 56485
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30434
	aZ = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto u
	}
	ac = i + 6331
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	if l2 < 0 {
		goto w
	}
	ad = 2
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, i+123345, b)
	a = m.M
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ak = m.G1
	Fn6319(m, ak+56467, 606, ak+2770)
	a = m.M
	k = 0
b:
	m.G0 = b + 64
	return k
m:
	am = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[84])))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[85])))
	if an < 1 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if a3 != 60 {
		goto n
	}
	ao = m.G1
	ap = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[85]))) = ap
	c = *(*int32)(unsafe.Add(a, uint32(ao+945252+ap<<2)+2148))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	a4 = m.Env.PyObject_Init(m, c, y)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
y:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = au + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = av + 1
A:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aw + 1
B:
	a6 = m.G2
	z = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[86])))
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[87])))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[88])))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[89])))
	A = Fn6493(m, a7, a6+3998, a8, d, ax, ax, a9)
	a = m.M
	if A == 0 {
		j = d
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		e = A
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az == 0 {
		aE = d
		aF = A
		goto o
	}
	e = A
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if B == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		k = e
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aK {
		k = e
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aL
	if aL != 0 {
		k = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	k = e
	goto b
d:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	v = al
	w = t
	x = u
	goto m
C:
	if g == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
j:
	switch l2 {
	case 0:
		goto D
	case 1:
		I = E
		goto p
	case 2:
		goto E
	default:
		goto t
	}
k:
	aN = m.G1
	aO = Fn6475(m, l3, l1+l2<<2, b+32, b+48, l2, F, aN+56485)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aO < 0 {
		goto C
	}
	if g != 0 {
		n = g
		goto F
	}
	aP = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[83])))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	n = l
F:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q != 0 {
		o = Q
		goto H
	}
	aQ = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < R {
		goto I
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = R + 1
I:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	o = S
H:
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if T != 0 {
		v = T
		w = n
		x = o
		goto m
	}
	aS = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < U {
		t = n
		u = o
		goto d
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = U + 1
	t = n
	u = o
	goto d
l:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	goto k
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto l
q:
	aX = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ab {
		t = J
		u = K
		goto d
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = ab + 1
	t = J
	u = K
	goto d
r:
	aV = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < Z {
		goto L
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = Z + 1
L:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	J = Y
	K = aa
	goto q
D:
	aU = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[83])))
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	Y = q
	goto r
p:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	if I == 0 {
		Y = h
		goto r
	}
	J = h
	K = I
	goto q
E:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	I = p
	goto p
u:
	ac = i + 7301
	goto v
w:
	ad = 0
	goto x
o:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	e = aF
	goto c
g:
	aA = m.G1
	Fn6319(m, aA+56467, 606, aA+2770)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		e = 0
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = 0
	if aC != 0 {
		e = aD
		goto c
	}
	aE = j
	aF = aD
	goto o
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+152))
	aq = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	if aq != 0 {
		d = aq
		goto y
	}
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		j = ar
		goto g
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	j = at
	goto g
}
func Fn7109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aI, b, I, J, z, A, K, B, L, aJ, aK, N, l, O, C int32
	var P, aL, Q, aM, R, D, aN, n, aO, aP, aQ, o, S, T, p, U int32
	var E, F, V, q, W, X, aR, Y, aS, Z, h, i, aa, r, G, ab int32
	var aT, ac, ad, c, aU, g, aV, ae, af, ag, aW, aX, aY, s, ah, ai int32
	var t, aj, ak, al, aZ, am, an, ao, ap, d, aq, ar, as, a0, H, a1 int32
	var at, a2, u, au, av, j, aw, ax, ay, az, aA, aB, e, v, aC, aD int32
	var w, aE, aF, x, aG, aH, k int32
	var a3, a4, f int64
	_, _, _, _ = aQ, aU, aV, aY
	y = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == y {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 71390
	aV = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto t
	}
	ae = g + 6331
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l2 < 1 {
		goto v
	}
	af = 2
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	if l2 < 1 {
		goto x
	}
	ag = g + 30434
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, g+123345, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	al = m.G1
	Fn6832(m, al+71374, 150, al+1506)
	a = m.M
	k = 0
c:
	m.G0 = b + 96
	return k
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		k = e
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		k = e
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = e
	goto c
n:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	e = aB
	goto a
i:
	aw = m.G1
	Fn6832(m, aw+71374, 150, aw+1506)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		e = 0
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	az = 0
	if ay != 0 {
		e = az
		goto a
	}
	aA = j
	aB = az
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	aq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aq {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aq + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = as + 1
B:
	a0 = m.G2
	H = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[94])))
	at = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[96])))
	u = Fn7111(m, a0+4328, a1, d, at, at, a2)
	a = m.M
	if u == 0 {
		j = d
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		e = u
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av == 0 {
		aA = d
		aB = u
		goto n
	}
	e = u
	goto a
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+152))
	am = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if am != 0 {
		d = am
		goto o
	}
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		j = an
		goto i
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	j = ap
	goto i
j:
	aa = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[92])))
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[93])))
	if ab < 1 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aT != 56 {
		goto p
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[93]))) = ad
	c = *(*int32)(unsafe.Add(a, uint32(ac+948980+ad<<2)+1704))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	aU = m.Env.PyObject_Init(m, c, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto o
k:
	switch l2 + -1 {
	case 0:
		E = y
		goto q
	case 1:
		goto C
	default:
		goto s
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
l:
	aJ = m.G1
	aK = Fn7084(m, l3, l1+l2<<2, b+64, b+80, l2, z, aJ+71390)
	a = m.M
	if aK < 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N != 0 {
		C = N
		goto D
	}
	l = *(*int32)(unsafe.Add(a, uint32(J)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	C = l
D:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P != 0 {
		D = P
		goto F
	}
	aL = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < Q {
		goto G
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = Q + 1
G:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	D = R
F:
	if l2 != 0 {
		h = D
		i = C
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aN != 0 {
		h = D
		i = C
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 71390
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 123923
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, n+123345, b+32)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	goto l
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto m
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if E != 0 {
		X = E
		goto K
	}
	q = *(*int32)(unsafe.Add(a, uint32(J)+8))
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	X = q
K:
	aR = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < Y {
		goto M
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = Y + 1
M:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	h = Z
	i = X
	goto j
C:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	E = p
	goto q
t:
	ae = g + 7301
	goto u
v:
	af = 1
	goto w
x:
	ag = g + 123923
	goto y
}
func Fn7190(m *base.Module) int32 {
	a := m.M
	var V, b, w, c, x, r, W, X, Y, Z, y, z, s, aa, ab, ac int32
	var ad, A, B, t, ae, af, ag, ah, C, i, ai, aj, ak, al, am, an int32
	var D, e, ao, ap, aq, ar, as, at, au, E, n, av, aw, ax, ay, az int32
	var F, f, aA, aB, aC, aD, aE, aF, G, g, aG, aH, aI, aJ, aK, aL int32
	var aM, H, h, aN, aO, aP, aQ, aR, aS, aT, I, j, aU, aV, aW, aX int32
	var aY, aZ, J, o, a0, a1, a2, a3, a4, K, k, a5, a6, a7, a8, a9 int32
	var ba, L, d, bb, bc, bd, be, bf, bg, bh, bi, N, l, bj, bk, bl int32
	var bm, bn, bo, O, p, bp, bq, br, bs, bt, P, Q, R, u, S, v int32
	var T, U, q int32
	var bu int64
	V = m.G0
	b = V - 80
	m.G0 = b
	w = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		q = w
		goto b
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	r = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	X = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[98])))
	Y = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[99])))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[100])))
	y = Fn7209(m, b+60, b+64, X, Y, Z, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[101]))) = y
	if y == x {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	s = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[98])))
	ac = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[103])))
	ad = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[104])))
	A = Fn7209(m, b+56, b+64, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[105]))) = A
	if A == z {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	t = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[98])))
	ag = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[107])))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[108])))
	C = Fn7209(m, b+52, b+64, af, ag, ah, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[109]))) = C
	if C == B {
		goto a
	}
	i = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	D = Fn7209(m, b+48, b+64, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115]))) = D
	if D == 0 {
		goto a
	}
	e = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	E = Fn7209(m, b+44, b+64, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122]))) = E
	if E == 0 {
		goto a
	}
	n = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	F = Fn7209(m, b+40, b+64, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126]))) = F
	if F == 0 {
		goto a
	}
	f = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	bu = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bu
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	G = Fn7209(m, b+36, b+64, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132]))) = G
	if G == 0 {
		goto a
	}
	g = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	H = Fn7209(m, b+32, b+64, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137]))) = H
	if H == 0 {
		goto a
	}
	h = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	I = Fn7209(m, b+28, b+64, aR, aS, aT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143]))) = I
	if I == 0 {
		goto a
	}
	j = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	J = Fn7209(m, b+24, b+64, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147]))) = J
	if J == 0 {
		goto a
	}
	o = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[98])))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	K = Fn7209(m, b+20, b+64, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150]))) = K
	if K == 0 {
		goto a
	}
	k = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[145])))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	L = Fn7209(m, b+16, b+64, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153]))) = L
	if L == 0 {
		goto a
	}
	d = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	N = Fn7209(m, b+12, b+64, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159]))) = N
	if N == 0 {
		goto a
	}
	l = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98])))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[161])))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	O = Fn7209(m, b+8, b+64, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163]))) = O
	if O == 0 {
		goto a
	}
	p = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98])))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[165])))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[166])))
	P = Fn7209(m, b+4, b+64, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[167]))) = P
	if P == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		q = 0
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	u = 0
	if R == u {
		U = u
		goto c
	}
	q = u
b:
	m.G0 = b + 80
	return q
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = U
	goto b
a:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		q = w
		goto b
	}
	v = -1
	T = S + v
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		q = v
		goto b
	}
	U = v
	goto c
}
func Fn7695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, u, aA, i, G, v, H, w, I, x, J, y, K, aB, aC int32
	var z, L, A, N, B, O, C, P, j, aD, aE, aF, aG, aH, Q, R int32
	var D, S, E, aI, T, U, F, d, e, aJ, aK, aL, aM, V, W, c int32
	var X, Y, aN, aO, k, Z, aa, ab, ac, ad, ae, af, ag, f, ah, ai int32
	var l, aj, ak, n, al, am, o, an, ao, g, p, aP, aQ, aR, q, ap int32
	var aq, r, ar, as, s, at, au, t, av, aw, ax, h int32
	var ay, aS, aT int64
	_, _ = aF, aR
	az = m.G0
	b = az - 112
	m.G0 = b
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	u = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	aS = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto k
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 98671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30434
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, j+123345, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	ax = m.G1
	Fn7555(m, ax+98461, 197, ax+729)
	a = m.M
	h = 0
d:
	m.G0 = b + 112
	return h
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 98671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, p+123345, b+32)
	a = m.M
	goto b
w:
	g = e + 2
	goto a
x:
	g = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
y:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aO, b+64, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if k == 0 {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		f = ad
		goto q
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	f = af
q:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o == 0 {
		h = f
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		h = f
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		h = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = f
	goto d
s:
	Q = 0
	R = (Q - l2) & 3
	if R == Q {
		F = l2
		goto A
	}
	D = b + 96 + l2<<2
	S = R
	E = l2
B:
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if aI == 0 {
		g = E
		goto a
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		D = D + 4
		S = U
		E = T
		goto B
	}
	F = T
A:
	if uint32(l2+-1) < 3 {
		goto e
	}
	d = b + 96 + F<<2
	e = F
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aJ == 0 {
		g = e
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aK != 0 {
		goto D
	}
	g = e + 1
	goto a
t:
	aG = m.G1
	aH = Fn7665(m, l3, G, b+64, b+96, l2, i, aG+98671)
	a = m.M
	if aH < 0 {
		goto b
	}
	goto s
k:
	if l2 != 4 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	aB = m.G1
	aC = Fn7665(m, l3, G, b+64, b+96, l2, i, aB+98671)
	a = m.M
	if aC < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto s
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	goto l
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	goto n
D:
	aL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aL == 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aM == 0 {
		goto x
	}
	V = 4
	W = e + V
	if W != V {
		d = d + 16
		e = W
		goto C
	}
	goto e
z:
	ag = m.G1
	Fn7555(m, ag+98461, 203, ag+729)
	a = m.M
	f = 0
	goto q
}
func Fn7708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, u, aA, i, G, v, H, w, I, x, J, y, K, aB, aC int32
	var z, L, A, N, B, O, C, P, j, aD, aE, aF, aG, aH, Q, R int32
	var D, S, E, aI, T, U, F, d, e, aJ, aK, aL, aM, V, W, c int32
	var X, Y, aN, aO, k, Z, aa, ab, ac, ad, ae, af, ag, f, ah, ai int32
	var l, aj, ak, n, al, am, o, an, ao, g, p, aP, aQ, aR, q, ap int32
	var aq, r, ar, as, s, at, au, t, av, aw, ax, h int32
	var ay, aS, aT int64
	_, _ = aF, aR
	az = m.G0
	b = az - 112
	m.G0 = b
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	u = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	aS = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto k
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 98671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30434
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, j+123345, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	ax = m.G1
	Fn7555(m, ax+98517, 350, ax+729)
	a = m.M
	h = 0
d:
	m.G0 = b + 112
	return h
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 98671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, p+123345, b+32)
	a = m.M
	goto b
w:
	g = e + 2
	goto a
x:
	g = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
y:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aO, b+64, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if k == 0 {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		f = ad
		goto q
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	f = af
q:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o == 0 {
		h = f
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		h = f
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		h = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = f
	goto d
s:
	Q = 0
	R = (Q - l2) & 3
	if R == Q {
		F = l2
		goto A
	}
	D = b + 96 + l2<<2
	S = R
	E = l2
B:
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if aI == 0 {
		g = E
		goto a
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		D = D + 4
		S = U
		E = T
		goto B
	}
	F = T
A:
	if uint32(l2+-1) < 3 {
		goto e
	}
	d = b + 96 + F<<2
	e = F
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aJ == 0 {
		g = e
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aK != 0 {
		goto D
	}
	g = e + 1
	goto a
t:
	aG = m.G1
	aH = Fn7665(m, l3, G, b+64, b+96, l2, i, aG+98671)
	a = m.M
	if aH < 0 {
		goto b
	}
	goto s
k:
	if l2 != 4 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	aB = m.G1
	aC = Fn7665(m, l3, G, b+64, b+96, l2, i, aB+98671)
	a = m.M
	if aC < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto s
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	goto l
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	goto n
D:
	aL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aL == 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aM == 0 {
		goto x
	}
	V = 4
	W = e + V
	if W != V {
		d = d + 16
		e = W
		goto C
	}
	goto e
z:
	ag = m.G1
	Fn7555(m, ag+98517, 356, ag+729)
	a = m.M
	f = 0
	goto q
}
func Fn8166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aE, b, I, x, y, J, z, K, A, L, aF, aG, N, aH, O int32
	var aI, P, k, aJ, B, aK, l, Q, C, D, R, E, S, aL, T, aM int32
	var U, g, aN, V, W, aO, aP, aQ, e, X, n, F, G, Y, aR, Z int32
	var aa, f, aS, aT, ab, ac, ad, ae, c, af, ag, ah, aU, h, aV, aW int32
	var aX, aY, aZ, o, ai, aj, i, ak, al, am, an, ao, ap, d, p, aq int32
	var ar, q, as, at, r, au, av, aw, s, a0, a1, a2, t, ax, ay, u int32
	var az, aA, v, aB, aC, aD, j int32
	var a3, a4, H int64
	_, _, _, _ = aN, aQ, aS, a2
	w = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == w {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto e
	}
	if x == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 67846
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30434
	aN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = g + 6331
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, g+123345, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aD = m.G1
	Fn7957(m, aD+67782, 373, aD+1478)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 67846
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, s+123345, b+32)
	a = m.M
	goto e
a:
	X = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[174])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[175])))
	if Y < 1 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aR != 24 {
		goto p
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[175]))) = aa
	f = *(*int32)(unsafe.Add(a, uint32(Z+956708+aa<<2)+1772))
	H = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(f))) = H
	aS = m.Env.PyObject_Init(m, f, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = af + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ah + 1
B:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	o = Fn8128(m, aV, aU+5021, aW, c, aX, aY, aZ)
	a = m.M
	if o == 0 {
		i = c
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		d = o
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj == 0 {
		ao = c
		ap = o
		goto q
	}
	d = o
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		j = d
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		j = d
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
k:
	switch l2 + -2 {
	case 0:
		C = w
		goto r
	case 1:
		goto C
	default:
		goto t
	}
l:
	aF = m.G1
	aG = Fn8126(m, l3, l1+l2<<2, b+64, b+80, l2, x, aF+67846)
	a = m.M
	if aG < 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		k = N
		goto D
	}
	aH = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < O {
		goto E
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = O + 1
E:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	k = P
D:
	if 1 < uint32(l2) {
		e = k
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aJ == 0 {
		aw = l2
		goto o
	}
	B = l2 + 1
	if B == 2 {
		e = k
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+80+B<<2)))
	if aK == 0 {
		aw = B
		goto o
	}
	e = k
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
r:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	if C != 0 {
		e = C
		goto a
	}
	aL = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < T {
		goto K
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = T + 1
K:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	e = U
	goto a
C:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	C = l
	goto r
u:
	V = g + 7301
	goto v
w:
	W = 2
	goto x
q:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	d = ap
	goto d
h:
	ak = m.G1
	Fn7957(m, ak+67782, 373, ak+1478)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		d = 0
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	an = 0
	if am != 0 {
		d = an
		goto d
	}
	ao = i
	ap = an
	goto q
p:
	aT = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ab = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto y
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		i = ac
		goto h
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	i = ae
	goto h
}
func Fn9462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, H, az, n, I, x, J, y, K, z, aA, aB, A, L, B int32
	var N, o, aC, aD, aE, C, aF, aG, O, D, E, P, aH, Q, R, F int32
	var f, g, aI, aJ, aK, aL, S, aM, T, j, e, aN, U, aO, aP, d int32
	var V, W, aQ, aR, aS, aT, X, Y, Z, aa, aU, ab, aV, ac, aW, aX int32
	var c, G, aY, aZ, ad, p, ae, a0, a1, a2, a3, af, q, ag, ah, ai int32
	var aj, ak, al, am, an, r, s, ao, a4, h, i, ap, aq, t, ar, as int32
	var k, u, a5, a6, a7, v, at, au, w, av, aw, ax, l int32
	var a8 int64
	_, _ = aE, a7
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	a8 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	if l3 == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto k
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto l
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 60394
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30434
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+123345, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	ax = m.G1
	Fn8947(m, ax+60360, 1975, ax+967)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 60394
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30434
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, u+123345, b+32)
	a = m.M
	goto c
v:
	k = f + 2
	goto a
w:
	k = f + 3
	goto a
f:
	aM = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[183])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if U == 0 {
		goto x
	}
	aO = m.T0[U].(func(*base.Module, int32, int32) int32)(m, e, T)
	a = m.M
	d = aO
y:
	V = 1977
	W = 0
	if d == W {
		an = V
		goto m
	}
	aQ = m.G31
	if d == aQ {
		goto n
	}
	aR = m.G30
	if d == aR {
		goto n
	}
	aS = m.G5
	if d != aS {
		goto z
	}
n:
	aT = m.G31
	Y = base.B2i32(d == aT)
A:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if Y != 0 {
		goto i
	}
	aU = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[184])))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if ac == 0 {
		goto B
	}
	aW = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, j, ab)
	a = m.M
	c = aW
C:
	G = 1978
	if c == 0 {
		an = G
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = m.G20
	if aY != aZ {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad <= p {
		goto p
	}
	if p <= ad>>1 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a0+p<<2))) = e
b:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		h = ak
		i = j
		goto q
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	h = am
	i = j
q:
	if i == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		l = h
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		l = h
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = h
	goto e
r:
	O = (2 - l2) & 3
	if O == 0 {
		F = l2
		goto F
	}
	D = l2
	E = b + 72 + l2<<2
	P = O
G:
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if aH == 0 {
		k = D
		goto a
	}
	Q = D + 1
	R = P + -1
	if R != 0 {
		D = Q
		E = E + 4
		P = R
		goto G
	}
	F = Q
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = F
	g = b + 72 + F<<2
H:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if aI == 0 {
		k = f
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aJ != 0 {
		goto I
	}
	k = f + 1
	goto a
s:
	C = 0
	aF = m.G1
	aG = Fn9245(m, l3, I, b+56, C, b+72, l2, n, aF+60394, C)
	a = m.M
	if aG < C {
		goto c
	}
	goto r
k:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aA = m.G1
	aB = Fn9245(m, l3, I, b+56, z, b+72, l2, n, aA+60394, z)
	a = m.M
	if aB < z {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto l
I:
	aK = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aK == 0 {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aL == 0 {
		goto w
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto H
	}
	goto f
x:
	aP = m.Env.PyObject_GetAttr(m, e, T)
	a = m.M
	d = aP
	goto y
g:
	Fn8899(m, r)
	a = m.M
	ao = m.G1
	Fn8947(m, ao+60360, s, ao+967)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = W
	i = a4
	goto q
m:
	r = 0
	s = an
	goto g
z:
	X = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if X < 0 {
		r = d
		s = V
		goto g
	}
	Y = X
	goto A
B:
	aX = m.Env.PyObject_GetAttr(m, j, ab)
	a = m.M
	c = aX
	goto C
D:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	af = 0
	q = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483646), af)
	a = m.M
	if q == af {
		r = c
		s = G
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
p:
	a1 = m.Env.PyList_Append(m, c, e)
	a = m.M
	if a1 < 0 {
		r = c
		s = G
		goto g
	}
	goto b
	goto b
}
func Fn10732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, u, aA, i, G, v, H, w, I, x, J, y, K, aB, aC int32
	var z, L, A, N, B, O, C, P, j, aD, aE, aF, aG, aH, Q, R int32
	var D, S, E, aI, T, U, F, d, e, aJ, aK, aL, aM, V, W, c int32
	var X, Y, aN, aO, k, Z, aa, ab, ac, ad, ae, af, ag, f, ah, ai int32
	var l, aj, ak, n, al, am, o, an, ao, g, p, aP, aQ, aR, q, ap int32
	var aq, r, ar, as, s, at, au, t, av, aw, ax, h int32
	var ay, aS, aT int64
	_, _ = aF, aR
	az = m.G0
	b = az - 112
	m.G0 = b
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	u = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	aS = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto k
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 98671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30434
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, j+123345, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	ax = m.G1
	Fn10638(m, ax+98069, 63, ax+1175)
	a = m.M
	h = 0
d:
	m.G0 = b + 112
	return h
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 98671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, p+123345, b+32)
	a = m.M
	goto b
w:
	g = e + 2
	goto a
x:
	g = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
y:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aO, b+64, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if k == 0 {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		f = ad
		goto q
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	f = af
q:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o == 0 {
		h = f
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		h = f
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		h = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = f
	goto d
s:
	Q = 0
	R = (Q - l2) & 3
	if R == Q {
		F = l2
		goto A
	}
	D = b + 96 + l2<<2
	S = R
	E = l2
B:
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if aI == 0 {
		g = E
		goto a
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		D = D + 4
		S = U
		E = T
		goto B
	}
	F = T
A:
	if uint32(l2+-1) < 3 {
		goto e
	}
	d = b + 96 + F<<2
	e = F
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aJ == 0 {
		g = e
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aK != 0 {
		goto D
	}
	g = e + 1
	goto a
t:
	aG = m.G1
	aH = Fn10726(m, l3, G, b+64, b+96, l2, i, aG+98671)
	a = m.M
	if aH < 0 {
		goto b
	}
	goto s
k:
	if l2 != 4 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	aB = m.G1
	aC = Fn10726(m, l3, G, b+64, b+96, l2, i, aB+98671)
	a = m.M
	if aC < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto s
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	goto l
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	goto n
D:
	aL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aL == 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aM == 0 {
		goto x
	}
	V = 4
	W = e + V
	if W != V {
		d = d + 16
		e = W
		goto C
	}
	goto e
z:
	ag = m.G1
	Fn10638(m, ag+98069, 64, ag+1175)
	a = m.M
	f = 0
	goto q
}
func Fn11032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, B, au, k, C, t, D, u, E, av, aw, v, F, w, G int32
	var l, ax, ay, az, aA, aB, H, x, y, I, aC, J, K, z, e, f int32
	var aD, aE, aF, aG, L, c, d, N, O, P, aH, aI, g, Q, R, aJ int32
	var aK, n, S, T, U, V, W, X, Y, Z, aL, aM, o, aa, ab, ac int32
	var ad, ae, af, ag, A, ah, ai, h, aj, i, ak, al, am, an, j, p int32
	var aN, aO, aP, q, ao, ap, r, aq, ar, as, s int32
	var aQ int64
	_, _ = az, aP
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aQ = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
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
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto i
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 61812
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+123345, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	as = m.G1
	Fn10781(m, as+61766, 763, as+933)
	a = m.M
	s = 0
g:
	m.G0 = b + 80
	return s
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 61812
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30434
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, p+123345, b+32)
	a = m.M
	goto b
v:
	j = e + 2
	goto a
w:
	j = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
x:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
y:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, aI, b+56, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if g == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	n = m.Env.PyObject_VectorcallMethod(m, aK, b+56, int32(-2147483646), int32(0))
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if n != 0 {
		goto A
	}
	h = 764
e:
	aj = m.G1
	Fn10781(m, aj+61766, h, aj+933)
	a = m.M
	i = 0
m:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		s = i
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		s = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = i
	goto g
o:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto B
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
C:
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if aC == 0 {
		j = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto C
	}
	z = J
B:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = z
	f = b + 72 + z<<2
D:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD == 0 {
		j = e
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aE != 0 {
		goto E
	}
	j = e + 1
	goto a
s:
	aA = m.G1
	aB = Fn10947(m, l3, C, b+56, b+72, l2, k, aA+61812)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto d
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	av = m.G1
	aw = Fn10947(m, l3, C, b+56, b+72, l2, k, av+61812)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
t:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto i
E:
	aF = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aF == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aG == 0 {
		goto w
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto D
	}
	goto d
z:
	A = 764
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		h = A
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		h = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = A
	goto e
A:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
J:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	o = m.Env.PyObject_VectorcallMethod(m, aM, b+56, int32(-2147483647), Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if o == 0 {
		h = 765
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		i = ae
		goto m
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	i = ag
	goto m
}
func Fn11894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aA, b, H, u, v, I, w, aB, aC, J, aD, K, aE, L, x int32
	var N, aF, O, aG, P, y, aH, j, aI, aJ, aK, k, Q, R, z, S int32
	var aL, l, aM, T, aN, A, B, C, U, aO, aP, D, aQ, f, V, n int32
	var aR, aS, aT, o, W, X, p, Y, Z, aa, ab, aU, aV, aW, ac, c int32
	var aX, ad, aY, ae, aZ, a0, d, q, af, a1, a2, E, F, ag, ah, ai int32
	var aj, g, e, ak, al, am, an, ao, ap, aq, ar, as, at, h, r, au int32
	var av, s, aw, ax, t, ay, az, i int32
	var a3, a4 int64
	_, _ = aK, aT
	G = 0
	aA = m.G0
	b = aA - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	H = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	if l3 == G {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 59443
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 123923
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, n+123345, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if o == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	aa = m.G1
	Fn11698(m, aa+59424, 181, aa+1714)
	a = m.M
	i = 0
c:
	m.G0 = b + 96
	return i
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		i = h
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		i = h
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = h
	goto c
a:
	at = m.G1
	Fn11698(m, at+59424, 190, at+1714)
	a = m.M
	h = 0
	goto n
i:
	aX = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[199])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if ae == 0 {
		goto u
	}
	aZ = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, ad)
	a = m.M
	d = aZ
v:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto w
	}
	if 1073741823 < q {
		goto o
	}
	af = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G43
	if a1 == a2 {
		goto x
	}
	g = d
	e = 0
	ak = b + 80 | 4
	al = -2147483645
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	am = 0
	an = Fn11686(m, g, ak, al, am)
	a = m.M
	if e == am {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if an == 0 {
		goto a
	}
	h = an
	goto n
z:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto A
	}
	aU = m.G11
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ab, aV)
	a = m.M
	if aW == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	ac = Fn11701(m, D)
	a = m.M
	if ac == 0 {
		goto a
	}
	c = ac
	goto i
k:
	U = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[197])))
	D = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[198])))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aP, D, aQ)
	a = m.M
	if f == 0 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		c = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
	c = f
	goto i
l:
	if l2 != 1 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	aL = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(aL)))
	if l < 1073741824 {
		goto C
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
q:
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = A
	C = A
	goto k
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if k == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
m:
	w = 0
	aB = m.G1
	aC = Fn11866(m, l3, l1+l2<<2, b+80, w, b+64, l2, u, aB+59443, w)
	a = m.M
	if aC < w {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J != 0 {
		x = J
		goto D
	}
	aD = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < K {
		goto E
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = K + 1
E:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	x = L
D:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N != 0 {
		y = N
		goto F
	}
	aF = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < O {
		goto G
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = O + 1
G:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	y = P
F:
	if l2 != 0 {
		B = y
		C = x
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aH != 0 {
		B = y
		C = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 59443
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 123923
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, j+123345, b+32)
	a = m.M
	goto d
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	goto m
C:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	if l == 1073741823 {
		goto q
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = l + 2
	goto q
u:
	a0 = m.Env.PyObject_GetAttr(m, c, ad)
	a = m.M
	d = a0
	goto v
w:
	if 1073741823 < q {
		goto a
	}
	as = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
x:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ag {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ag + 1
I:
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ah {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ah + 1
J:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	g = E
	e = F
	ak = b + 80
	al = 4
	goto y
}
func Fn12607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, u, aB, i, I, v, J, w, K, x, L, y, N, z, aC int32
	var aD, A, O, B, P, C, Q, D, R, j, aE, aF, aG, E, aH, aI int32
	var S, T, F, U, G, aJ, V, W, H, d, e, aK, aL, aM, aN, X int32
	var Y, f, c, Z, aO, aP, k, aa, ab, ac, ad, ae, af, ag, ah, g int32
	var l, ai, aj, n, ak, al, am, an, ao, ap, h, o, aQ, aR, aS, p int32
	var aq, ar, q, as, at, r, au, av, s, aw, ax, ay, t int32
	var az, aT, aU int64
	_, _ = aG, aS
	aA = m.G0
	b = aA - 112
	m.G0 = b
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	u = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aT = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	if l3 == 0 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto l
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 59968
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30434
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, j+123345, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ay = m.G1
	Fn12445(m, ay+59925, 220, ay+903)
	a = m.M
	t = 0
h:
	m.G0 = b + 112
	return t
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 59968
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30434
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, o+123345, b+32)
	a = m.M
	goto b
w:
	h = e + 2
	goto a
x:
	h = e + 3
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aP, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	if k == 0 {
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		g = ae
		goto r
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	g = ag
r:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if f == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		t = g
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		t = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = g
	goto h
s:
	S = 0
	T = (S - l2) & 3
	if T == S {
		H = l2
		goto A
	}
	F = b + 96 + l2<<2
	U = T
	G = l2
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if aJ == 0 {
		h = G
		goto a
	}
	V = G + 1
	W = U + -1
	if W != 0 {
		F = F + 4
		U = W
		G = V
		goto B
	}
	H = V
A:
	if uint32(l2+-1) < 3 {
		goto d
	}
	d = b + 96 + H<<2
	e = H
C:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if aK == 0 {
		h = e
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aL != 0 {
		goto D
	}
	h = e + 1
	goto a
t:
	E = 0
	aH = m.G1
	aI = Fn12564(m, l3, I, b+64, E, b+96, l2, i, aH+59968, E)
	a = m.M
	if aI < E {
		goto b
	}
	goto s
l:
	if l2 != 4 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto d
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = 0
	aC = m.G1
	aD = Fn12564(m, l3, I, b+64, z, b+96, l2, i, aC+59968, z)
	a = m.M
	if aD < z {
		goto b
	}
	if 3 < uint32(l2) {
		goto d
	}
	goto s
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	goto m
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	goto n
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	goto o
D:
	aM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aM == 0 {
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aN == 0 {
		goto x
	}
	X = 4
	Y = e + X
	if Y != X {
		d = d + 16
		e = Y
		goto C
	}
	goto d
z:
	ah = m.G1
	Fn12445(m, ah+59925, 221, ah+903)
	a = m.M
	g = 0
	goto r
}
func Fn12636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ao, b, ap, w, x, D, y, aq, ar, h, p, as, at, au, q int32
	var E, e, F, G, z, av, aw, d, H, I, r, ax, ay, az, aA, s int32
	var aB, aC, aD, J, K, t, L, N, O, P, i, Q, aE, aF, aG, R int32
	var A, aH, aI, c, S, T, aJ, U, V, aK, aL, aM, aN, aO, W, X int32
	var Y, B, j, Z, aP, aQ, aR, aa, aS, aT, u, ab, ac, ad, ae, k int32
	var af, ag, ah, f, g, ai, l, n, aj, ak, v, al, am, an, o int32
	var aU int64
	var aV float64
	_, _, _, _ = au, aD, aG, aR
	C = 0
	ao = m.G0
	b = ao - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	ap = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	if l3 == C {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 93119
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 123923
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+123345, b+32)
	a = m.M
b:
	an = m.G1
	Fn12445(m, an+93044, 456, an+903)
	a = m.M
	o = 0
d:
	m.G0 = b + 96
	return o
e:
	if l == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		o = n
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		o = n
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = n
	goto d
a:
	ai = m.G1
	Fn12445(m, ai+93044, g, ai+903)
	a = m.M
	l = f
	n = 0
	goto e
c:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag <= 1073741823 {
		goto t
	}
	l = k
	n = af
	goto e
k:
	j = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if j != 0 {
		goto u
	}
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z + 66589
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, Z+76954, b+16)
	a = m.M
v:
	f = c
	g = 460
	goto a
g:
	if B == 0 {
		k = c
		goto c
	}
	goto k
w:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		f = t
		g = r
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		f = t
		g = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = t
	g = r
	goto a
l:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if N != 0 {
		goto x
	}
	k = 0
	goto c
y:
	t = 0
	L = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if L < t {
		goto w
	}
	N = L
	goto l
z:
	if h == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
A:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	d = m.Env.PyObject_VectorcallMethod(m, aw, b+88, int32(-2147483647), z)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto n
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	r = 457
	if d == 0 {
		f = z
		g = r
		goto a
	}
	ax = m.G31
	if d == ax {
		goto o
	}
	ay = m.G30
	if d == ay {
		goto o
	}
	az = m.G5
	if d != az {
		goto y
	}
o:
	aA = m.G31
	N = base.B2i32(d == aA)
	goto l
i:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	e = q
	goto h
j:
	y = 0
	aq = m.G1
	ar = Fn12564(m, l3, l1+l2<<2, b+88, y, b+84, l2, w, aq+93119, y)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ar < y {
		goto z
	}
	if l2 != 0 {
		e = h
		goto h
	}
	if h != 0 {
		e = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p + 93119
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p + 123923
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+123345, b+64)
	a = m.M
	goto b
r:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto j
x:
	i = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if i == 0 {
		Q = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = Q + 59054
		aE = m.G15
		aF = *(*int32)(unsafe.Add(a, uint32(aE)))
		aG = m.Env.PyErr_Format(m, aF, Q+76954, b)
		a = m.M
		f = 0
		g = 458
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
D:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	c = m.Env.PyObject_VectorcallMethod(m, aI, b+88, int32(-2147483647), A)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto p
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if c == 0 {
		f = A
		g = 458
		goto a
	}
	aJ = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[207])))
	if c == U {
		k = c
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = m.G36
	if V != aK {
		goto E
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aL&-6 != 10 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = base.B2i32(aM != 1)
	goto g
E:
	aN = m.G35
	if V == aN {
		aV = *(*float64)(unsafe.Add(a, uint32(c)+8))
		B = base.F64_ne(aV, float64(-1))
		goto g
	}
	aO = m.Env.PyObject_RichCompare(m, c, U, int32(3))
	a = m.M
	W = Fn12562(m, aO)
	a = m.M
	if 0 <= W {
		B = W
		goto g
	}
	f = c
	g = 459
	goto a
F:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		k = c
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	if ae != 0 {
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = c
	goto c
u:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	u = m.Env.PyObject_VectorcallMethod(m, aT, b+88, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if u != 0 {
		goto F
	}
	goto v
t:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	l = k
	n = ah
	goto e
}
func Fn13279(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, R, l, n, c, o, p, S, q, r, d, s, t, T int32
	var u, v, e, w, x, U, y, z, f, A, B, V, C, D, g, E int32
	var F, W, G, H, h, I, J, X, K, L, i, N, O, Y, P, Q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k {
	} else {
		R = m.G5
		*(*int32)(unsafe.Add(a, uint32(R))) = k + 1
	}
	if b == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
	} else {
		S = m.G5
		*(*int32)(unsafe.Add(a, uint32(S))) = p + 1
	}
	if c == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < t {
	} else {
		T = m.G5
		*(*int32)(unsafe.Add(a, uint32(T))) = t + 1
	}
	if d == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
	} else {
		U = m.G5
		*(*int32)(unsafe.Add(a, uint32(U))) = x + 1
	}
	if e == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B {
	} else {
		V = m.G5
		*(*int32)(unsafe.Add(a, uint32(V))) = B + 1
	}
	if f == 0 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = E
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
	} else {
		W = m.G5
		*(*int32)(unsafe.Add(a, uint32(W))) = F + 1
	}
	if g == 0 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
	} else {
		X = m.G5
		*(*int32)(unsafe.Add(a, uint32(X))) = J + 1
	}
	if h == 0 {
	} else {
		K = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = N
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
	} else {
		Y = m.G5
		*(*int32)(unsafe.Add(a, uint32(Y))) = O + 1
	}
	if i == 0 {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < P {
		} else {
			Q = P + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = Q
			if Q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	return 0
}
