//go:build !arm64 && !amd64

package p109

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p108"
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 63266
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30144
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, p+122397, b)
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
	Fn388(m, au+63247, 1850, au+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 63266
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30144
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, v+122397, b+32)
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
	Fn388(m, ak+63247, k, ak+2351)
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
	aD = Fn524(m, l3, J, b+56, D, b+72, l2, o, aC+63266, D)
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
	ay = Fn524(m, l3, J, b+56, A, b+72, l2, o, ax+63266, A)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 34657
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30144
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, p+122397, b)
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
	Fn388(m, au+34638, 1857, au+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 34657
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30144
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, v+122397, b+32)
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
	Fn388(m, ak+34638, k, ak+2351)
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
	aD = Fn524(m, l3, J, b+56, D, b+72, l2, o, aC+34657, D)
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
	ay = Fn524(m, l3, J, b+56, A, b+72, l2, o, ax+34657, A)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 93272
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30144
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+122397, b)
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
	Fn388(m, ay+93253, 3818, ay+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 93272
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30144
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, q+122397, b+32)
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
	aH = Fn524(m, l3, N, b+56, y, b+72, l2, l, aG+93272, y)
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
	aC = Fn524(m, l3, N, b+56, v, b+72, l2, l, aB+93272, v)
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
	Fn388(m, ag+93253, 3819, ag+2351)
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
	Fn388(m, aq+93253, 3821, aq+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 83608
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122975
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+122397, b)
	a = m.M
a:
	aC = m.G1
	Fn1370(m, aC+83594, 931, aC+2711)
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
	Fn1370(m, ay+83594, p, ay+2711)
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
	aG = Fn1495(m, l3, l1+l2<<2, b+56, B, b+68, l2, z, aF+83608, B)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 83608
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 122975
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+122397, b+32)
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
	Fn1370(m, F+83594, 938, F+2711)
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
func Fn1828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, I, n, o, g, p, J, q, r, b, K, L, s, t, u int32
	var v, c, w, N, h, O, P, x, Q, i, y, z, f, A, B, C int32
	var D, E, F, d, G, H, j int32
	var e int64
	_ = K
	if l2 == 0 {
		goto d
	}
	k = 0
	l = m.Env.PyDict_Size(m, l2)
	a = m.M
	if l < k {
		j = k
		goto a
	}
	if l == 0 {
		goto d
	}
	I = m.G1
	Fn1813(m, I+40344, l2)
	a = m.M
	return 0
a:
	return j
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < n {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + 1
g:
	o = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	if p < 1 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if J != 56 {
		goto e
	}
	q = m.G1
	r = p + -1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14]))) = r
	b = *(*int32)(unsafe.Add(a, uint32(q+901460+r<<2)+1068))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	K = m.Env.PyObject_Init(m, b, g)
	a = m.M
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	c = b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < w {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w + 1
i:
	N = m.G2
	h = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	i = Fn1815(m, O, N+849, P, c, x, x, Q)
	a = m.M
	if i == 0 {
		f = c
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		d = i
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		E = c
		F = i
		goto f
	}
	d = i
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < G {
		j = d
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	if H != 0 {
		j = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	j = d
	goto a
f:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	d = F
	goto b
c:
	A = m.G1
	Fn1633(m, A+40292, 80, A+1515)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		d = 0
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	D = 0
	if C != 0 {
		d = D
		goto b
	}
	E = f
	F = D
	goto f
e:
	L = *(*int32)(unsafe.Add(a, uint32(g)+152))
	s = m.T0[L].(func(*base.Module, int32, int32) int32)(m, g, 0)
	a = m.M
	if s != 0 {
		c = s
		goto h
	}
	t = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < u {
		f = t
		goto c
	}
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(v))) = u + 1
	f = v
	goto c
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
	Fn2373(m, aF+78160, d, aF+2228)
	a = m.M
	goto b
c:
	aS = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[21])))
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
	m.Env.PyErr_SetString(m, aM, aK+77816)
	a = m.M
	d = E
	goto a
B:
	F = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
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
	Q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[22])))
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
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[23])))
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
	W = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[24])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[25])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[25])))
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
	Fn2373(m, aF+28535, d, aF+2228)
	a = m.M
	goto b
c:
	aS = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[21])))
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
	m.Env.PyErr_SetString(m, aM, aK+77816)
	a = m.M
	d = E
	goto a
B:
	F = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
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
	Q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[22])))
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
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[26])))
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
	W = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[24])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[25])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[25])))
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
	a0 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 58508
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30144
	aK = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = g + 6181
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
	aN = m.Env.PyErr_Format(m, aM, g+122397, b)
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
	Fn2373(m, aD+58478, 164, aD+2228)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 58508
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30144
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, u+122397, b+32)
	a = m.M
	goto e
a:
	X = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[29])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[30])))
	if Y < 1 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aO != 20 {
		goto p
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[30]))) = aa
	f = *(*int32)(unsafe.Add(a, uint32(Z+905908+aa<<2)+3964))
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
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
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
	aH = Fn2868(m, l3, l1+l2<<2, b+64, b+80, l2, z, aG+58508)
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
	V = g + 7131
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
	Fn2373(m, ak+58478, 164, ak+2228)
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
	Fn2373(m, aF+58508, e, aF+2228)
	a = m.M
	goto c
d:
	aS = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[21])))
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
	m.Env.PyErr_SetString(m, aM, aK+77816)
	a = m.M
	e = G
	goto a
A:
	H = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	A = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[20])))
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
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[22])))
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
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[33])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[24])))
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
	l = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[25])))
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
	Fn2373(m, aF+54207, d, aF+2228)
	a = m.M
	goto b
c:
	aS = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[21])))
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
	m.Env.PyErr_SetString(m, aM, aK+77816)
	a = m.M
	d = E
	goto a
B:
	F = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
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
	Q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[22])))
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
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[36])))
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
	W = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[24])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[25])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[25])))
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
	Fn2373(m, aF+60427, d, aF+2228)
	a = m.M
	goto b
c:
	aS = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[21])))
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
	m.Env.PyErr_SetString(m, aM, aK+77816)
	a = m.M
	d = E
	goto a
B:
	F = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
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
	Q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[22])))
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
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[37])))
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
	W = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[24])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[25])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[25])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = au + 66154
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, au+76502, c+16)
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
	m.Env.PyErr_SetString(m, a7, a5+34003)
	a = m.M
	goto a
D:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		X = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = X + 115550
		a8 = m.G27
		a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
		ba = m.Env.PyErr_Format(m, a9, X+10998, c)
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
	ax = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[24])))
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
	j = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[25])))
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
	Fn2373(m, a1+33230, 446, a1+2228)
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
	aX = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[38])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 10871
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 122975
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, u+122397, b)
	a = m.M
a:
	aw = m.G1
	Fn2373(m, aw+10846, 448, aw+2228)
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
	Fn2373(m, at+10846, 450, at+2228)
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
	F = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[39])))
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
	aA = Fn2868(m, l3, l1+l2<<2, b+64, b+60, l2, x, az+10871)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 10871
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 122975
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+122397, b+32)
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
	K = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[40])))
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
	P = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[24])))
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
	V = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[25])))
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
	W = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[25])))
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
func Fn3012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, aK, b, G, aL, aM, H, aN, aO, aP, I, aQ, A, aR, o, J int32
	var K, aS, aT, aU, L, N, f, aV, O, aW, P, aX, aY, c, B, Q int32
	var R, S, aZ, T, C, a0, U, a1, a2, g, a3, V, a4, W, a5, a6 int32
	var e, X, Y, a7, Z, D, a8, aa, a9, ba, h, bb, bc, y, i, ab int32
	var ac, ad, ae, bd, af, E, be, ag, j, ah, ai, p, q, aj, r, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, z, ay, az int32
	var aA, aB, n, s, t, u, aC, aD, v, w, x, aE, aF, k, l, aG int32
	var aH, d, bf, aI, bg, aJ int32
	F = 0
	aK = m.G0
	b = aK - 16
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aL {
	case 0:
		goto u
	case 1:
		goto v
	default:
		aJ = F
	}
w:
	m.G0 = b + 16
	return aJ
h:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aJ = bg
	goto w
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bf == 0 {
		goto b
	}
	Fn2880(m, 0)
	a = m.M
	aI = m.G1
	Fn2373(m, aI+49665, d, aI+2228)
	a = m.M
	goto b
c:
	aV = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[21])))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if P == 0 {
		goto x
	}
	aX = m.T0[P].(func(*base.Module, int32, int32) int32)(m, f, O)
	a = m.M
	c = aX
y:
	B = 720
	if c != 0 {
		goto z
	}
	Q = 0
	n = f
	s = B
	t = Q
	u = Q
d:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	if u == 0 {
		k = s
		l = t
		goto e
	}
	v = s
	w = t
	x = u
j:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		k = v
		l = w
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		k = v
		l = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = v
	l = w
e:
	if l == 0 {
		d = k
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		d = k
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		d = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = k
	goto a
v:
	if l2 != 0 {
		goto A
	}
	d = 720
	goto a
u:
	aM = m.G5
	if l2 == aM {
		goto B
	}
	H = 719
	if l2 == 0 {
		d = H
		goto a
	}
	aN = m.G1
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+77816)
	a = m.M
	d = H
	goto a
B:
	I = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[19])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[20])))
	aR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, A, aR)
	a = m.M
	if o == 0 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		f = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
	f = o
	goto c
C:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto k
	}
	aS = m.G11
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, K, aT)
	a = m.M
	if aU != 0 {
		goto D
	}
	d = 720
	goto a
k:
	L = Fn2376(m, A)
	a = m.M
	if L != 0 {
		f = L
		goto c
	}
	d = 720
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
A:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
x:
	aY = m.Env.PyObject_GetAttr(m, f, O)
	a = m.M
	c = aY
	goto y
z:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aZ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[39])))
	C = *(*int32)(unsafe.Add(a, uint32(G)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if U == 0 {
		goto F
	}
	a1 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, C, T)
	a = m.M
	g = a1
G:
	if g != 0 {
		goto H
	}
	v = 721
	w = 0
	x = c
	goto j
F:
	a2 = m.Env.PyObject_GetAttr(m, C, T)
	a = m.M
	g = a2
	goto G
H:
	a3 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[41])))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if W == 0 {
		goto I
	}
	a5 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, g, V)
	a = m.M
	e = a5
J:
	if e != 0 {
		goto K
	}
	n = g
	s = 721
	t = 0
	u = c
	goto d
I:
	a6 = m.Env.PyObject_GetAttr(m, g, V)
	a = m.M
	e = a6
	goto J
K:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	a7 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[24])))
	D = *(*int32)(unsafe.Add(a, uint32(G)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if aa == 0 {
		goto L
	}
	a9 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, D, Z)
	a = m.M
	h = a9
M:
	if h != 0 {
		goto N
	}
	v = 721
	w = e
	x = c
	goto j
L:
	ba = m.Env.PyObject_GetAttr(m, D, Z)
	a = m.M
	h = ba
	goto M
N:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G43
	if bb != bc {
		goto O
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
P:
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	bd = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[25])))
	if af == 0 {
		goto R
	}
	j = af
	ah = b
	ai = 2
	p = y
	q = i
S:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aj + 1
T:
	r = m.Env.PyObject_Vectorcall(m, p, ah, ai, j)
	a = m.M
	if q == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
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
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	au = 720
	if r == 0 {
		d = au
		goto a
	}
	av = Fn2879(m, l0, r, b+12)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if av == 1 {
		goto U
	}
	if av != 0 {
		d = au
		goto a
	}
	goto b
R:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	n = h
	s = B
	t = e
	u = y
	goto d
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	be = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[25])))
	if ag == E {
		n = h
		s = B
		t = e
		u = c
		goto d
	}
	j = ag
	ah = b + 4
	ai = -2147483647
	p = c
	q = E
	goto S
U:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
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
	Fn2373(m, aF+26581, d, aF+2228)
	a = m.M
	goto b
c:
	aS = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[21])))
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
	m.Env.PyErr_SetString(m, aM, aK+77816)
	a = m.M
	d = E
	goto a
B:
	F = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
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
	Q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[39])))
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
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[42])))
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
	W = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[24])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[25])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[25])))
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
	Fn2373(m, aF+5520, e, aF+2228)
	a = m.M
	goto c
d:
	aS = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[21])))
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
	m.Env.PyErr_SetString(m, aM, aK+77816)
	a = m.M
	e = G
	goto a
A:
	H = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	A = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[20])))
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
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[39])))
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
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[43])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[24])))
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
	l = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[25])))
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
	Fn2373(m, aF+5520, e, aF+2228)
	a = m.M
	goto c
d:
	aS = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[21])))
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
	m.Env.PyErr_SetString(m, aM, aK+77816)
	a = m.M
	e = G
	goto a
A:
	H = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	A = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[20])))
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
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[39])))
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
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[43])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[24])))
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
	l = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[25])))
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
	a3 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 46427
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30144
	aN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	U = g + 6181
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
	aQ = m.Env.PyErr_Format(m, aP, g+122397, b)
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
	Fn2373(m, aC+46402, 952, aC+2228)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 46427
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30144
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, s+122397, b+32)
	a = m.M
	goto e
a:
	W = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[46])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[47])))
	if X < 1 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aR != 20 {
		goto p
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[47]))) = Z
	f = *(*int32)(unsafe.Add(a, uint32(Y+905908+Z<<2)+uint32(_consts[51])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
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
	aG = Fn2868(m, l3, l1+l2<<2, b+64, b+80, l2, x, aF+46427)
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
	U = g + 7131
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
	Fn2373(m, aj+46402, 952, aj+2228)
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
func Fn3085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, aH, b, s, aI, aJ, G, aK, aL, aM, H, aN, A, aO, t, I int32
	var J, aP, aQ, aR, K, L, h, aS, N, aT, O, aU, aV, c, u, P int32
	var Q, R, aW, S, B, aX, T, aY, aZ, i, a0, U, a1, V, a2, a3 int32
	var d, W, X, a4, Y, C, a5, Z, a6, a7, f, a8, a9, D, E, aa int32
	var ab, ac, ad, j, g, ae, af, ba, bb, bc, bd, be, l, ag, v, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, z, av, aw int32
	var ax, ay, n, k, o, p, az, aA, w, x, y, aB, aC, q, r, aD int32
	var aE, e, bf, aF, bg, aG int32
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
	bg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = bg
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bf == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+5380, e, aF+2228)
	a = m.M
	goto c
d:
	aS = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[21])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if O == 0 {
		goto w
	}
	aU = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aU
x:
	u = 1037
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
	e = 1037
	goto a
t:
	aJ = m.G5
	if l2 == aJ {
		goto A
	}
	G = 1030
	if l2 == 0 {
		e = G
		goto a
	}
	aK = m.G1
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+77816)
	a = m.M
	e = G
	goto a
A:
	H = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	A = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[20])))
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
	e = 1037
	goto a
k:
	K = Fn2376(m, A)
	a = m.M
	if K != 0 {
		h = K
		goto d
	}
	e = 1037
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
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[39])))
	B = *(*int32)(unsafe.Add(a, uint32(s)+24))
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
	x = 1038
	y = 0
	goto j
E:
	aZ = m.Env.PyObject_GetAttr(m, B, S)
	a = m.M
	i = aZ
	goto F
G:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[52])))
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
	o = 1038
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
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[24])))
	C = *(*int32)(unsafe.Add(a, uint32(s)+24))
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
	x = 1043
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
	af = -2147483643
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	ba = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	be = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[25])))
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
	ar = 1037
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
	af = 6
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
	a0 = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[53])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 3263
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 122975
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, p+122397, b)
	a = m.M
c:
	aE = m.G1
	Fn3247(m, aE+3240, 7, aE+1919)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB + 3263
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, aB+122931, b+64)
	a = m.M
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 3263
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 122975
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, v+122397, b+32)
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
	Fn3247(m, ap+3240, 7, ap+1919)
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
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[54])))
	g = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[55])))
	s = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[56])))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[57])))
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
	o = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[58])))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[59])))
	if ae < 1 {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aM != 32 {
		goto o
	}
	af = m.G1
	ag = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[59]))) = ag
	f = *(*int32)(unsafe.Add(a, uint32(af+913508+ag<<2)+292))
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
func Fn4231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aA, b, aB, w, x, D, aC, aD, g, q, aE, aF, aG, r, E int32
	var f, aH, F, aI, G, aJ, s, aK, aL, aM, H, I, aN, j, J, K int32
	var aO, L, aP, y, aQ, l, N, O, aR, aS, aT, P, aU, Q, aV, R int32
	var aW, aX, c, S, T, U, aY, aZ, V, W, z, X, Y, Z, d, a0 int32
	var a1, t, h, aa, ab, ac, ad, ae, a2, af, A, ag, a3, ah, n, i int32
	var o, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, u, B, au int32
	var av, e, aw, k, v, ax, ay, az, p int32
	var a4 int64
	_, _ = aG, aM
	C = 0
	aA = m.G0
	b = aA - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	aB = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == C {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 29799
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 122975
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, s+122397, b)
	a = m.M
b:
	az = m.G1
	Fn3995(m, az+29214, 154, az+2258)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
i:
	if j != 0 {
		goto u
	}
	e = 155
a:
	aw = m.G1
	Fn3995(m, aw+29214, e, aw+2258)
	a = m.M
	k = 0
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		p = k
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		p = k
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		p = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = k
	goto c
v:
	aN = m.Env.PyObject_GetAttr(m, f, F)
	a = m.M
	j = aN
	goto i
w:
	if g == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	aH = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[61])))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if G == 0 {
		goto v
	}
	aJ = m.T0[G].(func(*base.Module, int32, int32) int32)(m, f, F)
	a = m.M
	j = aJ
	goto i
g:
	if l2 != 1 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	f = r
	goto d
h:
	aC = m.G1
	aD = Fn4207(m, l3, l1+l2<<2, b+56, b+52, l2, w, aC+29799)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aD < 0 {
		goto w
	}
	if l2 != 0 {
		f = g
		goto d
	}
	if g != 0 {
		f = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 29799
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 122975
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+122397, b+32)
	a = m.M
	goto b
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto h
u:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aO = m.G5
	if j != aO {
		goto z
	}
	L = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[63])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[64])))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aP, y, aQ)
	a = m.M
	if l == 0 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	d = l
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = m.G43
	if a0 != a1 {
		goto B
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
C:
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ab + 1
D:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ae = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[66])))
	if af == 0 {
		goto E
	}
	n = t
	i = af
	o = h
	ai = b + 56
	aj = 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + 1
G:
	al = m.Env.PyObject_Vectorcall(m, n, ai, aj, i)
	a = m.M
	if o == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if al != 0 {
		k = al
		goto j
	}
	e = 156
	goto a
z:
	aU = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[61])))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if R == 0 {
		goto H
	}
	aW = m.T0[R].(func(*base.Module, int32, int32) int32)(m, f, Q)
	a = m.M
	c = aW
I:
	S = 158
	if c == 0 {
		e = S
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
J:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	V = m.Env.PyObject_VectorcallMethod(m, aZ, b+56, int32(-2147483647), U)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto f
	}
	z = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		Y = z
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto f
	}
	Y = X
K:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if V == 0 {
		e = S
		goto a
	}
	k = V
	goto j
A:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto p
	}
	aR = m.G11
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, O, aS)
	a = m.M
	if aT != 0 {
		goto L
	}
	e = 156
	goto a
p:
	P = Fn3998(m, y)
	a = m.M
	if P != 0 {
		d = P
		goto l
	}
	e = 156
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
H:
	aX = m.Env.PyObject_GetAttr(m, f, Q)
	a = m.M
	c = aX
	goto I
q:
	B = 156
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		e = B
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		e = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = B
	goto a
E:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	u = t
	goto q
B:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	ag = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[66])))
	if ah == A {
		u = d
		goto q
	}
	n = d
	i = ah
	o = A
	ai = b + 60
	aj = -2147483648
	goto F
}
func Fn4310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aA, b, aB, w, x, D, aC, aD, g, q, aE, aF, aG, r, E int32
	var f, aH, F, aI, G, aJ, s, aK, aL, aM, H, I, aN, j, J, K int32
	var aO, L, aP, y, aQ, l, N, O, aR, aS, aT, P, aU, Q, aV, R int32
	var aW, aX, c, S, T, U, aY, aZ, V, W, z, X, Y, Z, d, a0 int32
	var a1, t, h, aa, ab, ac, ad, ae, a2, af, A, ag, a3, ah, n, i int32
	var o, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, u, B, au int32
	var av, e, aw, k, v, ax, ay, az, p int32
	var a4 int64
	_, _ = aG, aM
	C = 0
	aA = m.G0
	b = aA - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	aB = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == C {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 29799
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 122975
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, s+122397, b)
	a = m.M
b:
	az = m.G1
	Fn3995(m, az+29382, 529, az+2258)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
i:
	if j != 0 {
		goto u
	}
	e = 530
a:
	aw = m.G1
	Fn3995(m, aw+29382, e, aw+2258)
	a = m.M
	k = 0
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		p = k
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		p = k
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		p = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = k
	goto c
v:
	aN = m.Env.PyObject_GetAttr(m, f, F)
	a = m.M
	j = aN
	goto i
w:
	if g == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	aH = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[67])))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if G == 0 {
		goto v
	}
	aJ = m.T0[G].(func(*base.Module, int32, int32) int32)(m, f, F)
	a = m.M
	j = aJ
	goto i
g:
	if l2 != 1 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	f = r
	goto d
h:
	aC = m.G1
	aD = Fn4207(m, l3, l1+l2<<2, b+56, b+52, l2, w, aC+29799)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aD < 0 {
		goto w
	}
	if l2 != 0 {
		f = g
		goto d
	}
	if g != 0 {
		f = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 29799
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 122975
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+122397, b+32)
	a = m.M
	goto b
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto h
u:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aO = m.G5
	if j != aO {
		goto z
	}
	L = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[63])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[69])))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aP, y, aQ)
	a = m.M
	if l == 0 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	d = l
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = m.G43
	if a0 != a1 {
		goto B
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
C:
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ab + 1
D:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ae = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[66])))
	if af == 0 {
		goto E
	}
	n = t
	i = af
	o = h
	ai = b + 56
	aj = 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + 1
G:
	al = m.Env.PyObject_Vectorcall(m, n, ai, aj, i)
	a = m.M
	if o == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if al != 0 {
		k = al
		goto j
	}
	e = 531
	goto a
z:
	aU = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[68])))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if R == 0 {
		goto H
	}
	aW = m.T0[R].(func(*base.Module, int32, int32) int32)(m, f, Q)
	a = m.M
	c = aW
I:
	S = 533
	if c == 0 {
		e = S
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
J:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	V = m.Env.PyObject_VectorcallMethod(m, aZ, b+56, int32(-2147483647), U)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto f
	}
	z = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		Y = z
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto f
	}
	Y = X
K:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if V == 0 {
		e = S
		goto a
	}
	k = V
	goto j
A:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto p
	}
	aR = m.G11
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, O, aS)
	a = m.M
	if aT != 0 {
		goto L
	}
	e = 531
	goto a
p:
	P = Fn3998(m, y)
	a = m.M
	if P != 0 {
		d = P
		goto l
	}
	e = 531
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
H:
	aX = m.Env.PyObject_GetAttr(m, f, Q)
	a = m.M
	c = aX
	goto I
q:
	B = 531
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		e = B
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		e = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = B
	goto a
E:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	u = t
	goto q
B:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	ag = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[66])))
	if ah == A {
		u = d
		goto q
	}
	n = d
	i = ah
	o = A
	ai = b + 60
	aj = -2147483648
	goto F
}
func Fn5239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, az, b, u, g, J, v, K, w, L, x, N, y, O, z, P int32
	var aA, Q, aB, A, R, B, S, C, T, D, U, E, V, h, aC, aD int32
	var aE, aF, W, aG, X, F, Y, G, aH, Z, aa, H, c, d, aI, aJ int32
	var aK, aL, ab, aM, ac, aN, i, ad, ae, j, af, ag, k, ah, ai, l int32
	var aj, ak, aO, n, al, aP, am, aQ, aR, e, o, aS, aT, aU, p, an int32
	var ao, q, ap, aq, r, ar, as, s, at, au, t, av, aw, ax, f int32
	var ay, aV, aW, aX int64
	_, _ = aE, aU
	I = 0
	az = m.G0
	b = az - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	u = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	if l3 == I {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto n
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 48582
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30144
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, h+122397, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	ax = m.G1
	Fn5024(m, ax+48526, 61, ax+2153)
	a = m.M
	f = 0
e:
	m.G0 = b + 128
	return f
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 48582
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30144
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, o+122397, b+32)
	a = m.M
	goto c
w:
	e = d + 2
	goto a
x:
	e = d + 3
	goto a
b:
	aM = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ac {
		goto y
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = ac + 1
y:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	aO = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if n == 0 {
		f = aO
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	aP = m.G5
	if 1073741823 < al {
		f = aP
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	aQ = m.G5
	if am != 0 {
		f = aQ
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aR = m.G5
	f = aR
	goto e
s:
	X = (1 - l2) & 3
	if X == 0 {
		H = l2
		goto z
	}
	F = b + 96 + l2<<2
	Y = X
	G = l2
A:
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if aH == 0 {
		e = G
		goto a
	}
	Z = G + 1
	aa = Y + -1
	if aa != 0 {
		F = F + 4
		Y = aa
		G = Z
		goto A
	}
	H = Z
z:
	if uint32(l2+-2) < 3 {
		goto b
	}
	c = b + 96 + H<<2
	d = H
B:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI == 0 {
		e = d
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aJ != 0 {
		goto C
	}
	e = d + 1
	goto a
t:
	aF = m.G1
	W = 0
	aG = Fn5240(m, l3, J, b+64, b+96, l2, g, aF+48582, W)
	a = m.M
	if aG < W {
		goto c
	}
	goto s
n:
	if l2 != 5 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	goto b
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	aA = m.G1
	Q = 0
	aB = Fn5240(m, l3, J, b+64, b+96, l2, g, aA+48582, Q)
	a = m.M
	if aB < Q {
		goto c
	}
	if 4 < uint32(l2) {
		goto b
	}
	goto s
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto o
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	goto p
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	goto q
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	goto r
C:
	aK = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aK == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aL == 0 {
		goto x
	}
	ab = d + 4
	if ab != 5 {
		c = c + 16
		d = ab
		goto B
	}
	goto b
	goto b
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
	a3 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[74])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 67411
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30144
	aN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	U = g + 6181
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
	aQ = m.Env.PyErr_Format(m, aP, g+122397, b)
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
	Fn5753(m, aC+67383, 199, aC+1378)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 67411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30144
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, s+122397, b+32)
	a = m.M
	goto e
a:
	W = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[75])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[76])))
	if X < 1 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aR != 20 {
		goto p
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[76]))) = Z
	f = *(*int32)(unsafe.Add(a, uint32(Y+930052+Z<<2)+1068))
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
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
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
	aG = Fn5898(m, l3, l1+l2<<2, b+64, b+80, l2, x, aF+67411)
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
	U = g + 7131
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
	Fn5753(m, aj+67383, 199, aj+1378)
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
	ba = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[83])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 56063
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30144
	aZ = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto u
	}
	ac = i + 6181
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
	a2 = m.Env.PyErr_Format(m, a1, i+122397, b)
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
	Fn6319(m, ak+56045, 606, ak+2662)
	a = m.M
	k = 0
b:
	m.G0 = b + 64
	return k
m:
	am = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[85])))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[86])))
	if an < 1 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if a3 != 60 {
		goto n
	}
	ao = m.G1
	ap = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[86]))) = ap
	c = *(*int32)(unsafe.Add(a, uint32(ao+933348+ap<<2)+2148))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[87])))
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[88])))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[89])))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[90])))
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
	aO = Fn6475(m, l3, l1+l2<<2, b+32, b+48, l2, F, aN+56063)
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
	l = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[84])))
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
	q = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[84])))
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
	ac = i + 7131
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
	Fn6319(m, aA+56045, 606, aA+2662)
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
	a3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[92])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 70938
	aV = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto t
	}
	ae = g + 6181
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
	ag = g + 30144
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, g+122397, b)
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
	Fn6832(m, al+70922, 150, al+1435)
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
	Fn6832(m, aw+70922, 150, aw+1435)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
	at = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[96])))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[97])))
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
	r = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[93])))
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[94])))
	if ab < 1 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aT != 56 {
		goto p
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[94]))) = ad
	c = *(*int32)(unsafe.Add(a, uint32(ac+937076+ad<<2)+1704))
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
	aK = Fn7084(m, l3, l1+l2<<2, b+64, b+80, l2, z, aJ+70938)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 70938
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 122975
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, n+122397, b+32)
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
	ae = g + 7131
	goto u
v:
	af = 1
	goto w
x:
	ag = g + 122975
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
	W = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	X = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[99])))
	Y = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[100])))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[101])))
	y = Fn7209(m, b+60, b+64, X, Y, Z, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[102]))) = y
	if y == x {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	s = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	ac = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[104])))
	ad = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[105])))
	A = Fn7209(m, b+56, b+64, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[106]))) = A
	if A == z {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	t = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[99])))
	ag = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[108])))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[109])))
	C = Fn7209(m, b+52, b+64, af, ag, ah, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[110]))) = C
	if C == B {
		goto a
	}
	i = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	D = Fn7209(m, b+48, b+64, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116]))) = D
	if D == 0 {
		goto a
	}
	e = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	E = Fn7209(m, b+44, b+64, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123]))) = E
	if E == 0 {
		goto a
	}
	n = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99])))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	F = Fn7209(m, b+40, b+64, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127]))) = F
	if F == 0 {
		goto a
	}
	f = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	bu = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bu
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	G = Fn7209(m, b+36, b+64, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133]))) = G
	if G == 0 {
		goto a
	}
	g = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	H = Fn7209(m, b+32, b+64, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138]))) = H
	if H == 0 {
		goto a
	}
	h = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143])))
	I = Fn7209(m, b+28, b+64, aR, aS, aT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144]))) = I
	if I == 0 {
		goto a
	}
	j = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	J = Fn7209(m, b+24, b+64, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148]))) = J
	if J == 0 {
		goto a
	}
	o = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[99])))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
	K = Fn7209(m, b+20, b+64, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[151]))) = K
	if K == 0 {
		goto a
	}
	k = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[146])))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
	L = Fn7209(m, b+16, b+64, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154]))) = L
	if L == 0 {
		goto a
	}
	d = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	N = Fn7209(m, b+12, b+64, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160]))) = N
	if N == 0 {
		goto a
	}
	l = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163])))
	O = Fn7209(m, b+8, b+64, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164]))) = O
	if O == 0 {
		goto a
	}
	p = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[166])))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[167])))
	P = Fn7209(m, b+4, b+64, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[168]))) = P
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
	aA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	aS = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[171])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 98082
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30144
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, j+122397, b)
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
	Fn7555(m, ax+97872, 197, ax+695)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 98082
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30144
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, p+122397, b+32)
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[172])))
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
	aH = Fn7665(m, l3, G, b+64, b+96, l2, i, aG+98082)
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
	aC = Fn7665(m, l3, G, b+64, b+96, l2, i, aB+98082)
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
	Fn7555(m, ag+97872, 203, ag+695)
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
	aA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	aS = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[171])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 98082
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30144
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, j+122397, b)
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
	Fn7555(m, ax+97928, 350, ax+695)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 98082
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30144
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, p+122397, b+32)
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[172])))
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
	aH = Fn7665(m, l3, G, b+64, b+96, l2, i, aG+98082)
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
	aC = Fn7665(m, l3, G, b+64, b+96, l2, i, aB+98082)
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
	Fn7555(m, ag+97928, 356, ag+695)
	a = m.M
	f = 0
	goto q
}
func Fn7717(m *base.Module) int32 {
	a := m.M
	var T, b, w, c, g, U, V, W, X, Y, Z, x, h, aa, ab, ac int32
	var ad, ae, af, y, l, ag, ah, ai, aj, ak, z, n, al, am, an, ao int32
	var ap, A, o, aq, ar, as, at, au, B, i, av, aw, ax, ay, az, aA int32
	var C, p, aB, aC, aD, aE, aF, D, q, aG, aH, aI, aJ, aK, E, d int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, F, j, aV, aW, aX, aY int32
	var aZ, a0, G, r, a1, a2, a3, a4, a5, H, e, a6, a7, I, a8, a9 int32
	var ba, bb, J, s, bc, bd, be, bf, bg, K, k, bh, bi, bj, bk, bl int32
	var L, f, bm, bn, bo, bp, bq, br, bs, N, O, P, u, Q, v, R int32
	var S, t int32
	var bt int64
	T = m.G0
	b = T - 96
	m.G0 = b
	w = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		t = w
		goto b
	}
	g = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176])))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	x = Fn7740(m, b+60, b+64, X, Y, Z, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	y = Fn7740(m, b+56, b+64, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184]))) = y
	if y == 0 {
		goto a
	}
	l = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[176])))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[186])))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[187])))
	z = Fn7740(m, b+52, b+64, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[188]))) = z
	if z == 0 {
		goto a
	}
	n = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[176])))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[190])))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[191])))
	A = Fn7740(m, b+48, b+64, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[192]))) = A
	if A == 0 {
		goto a
	}
	o = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[176])))
	at = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[194])))
	B = Fn7740(m, b+44, b+64, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[195]))) = B
	if B == 0 {
		goto a
	}
	i = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[176])))
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[197])))
	C = Fn7740(m, b+40, b+64, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[198]))) = C
	if C == 0 {
		goto a
	}
	p = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[176])))
	aE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[186])))
	aF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[187])))
	D = Fn7740(m, b+36, b+64, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200]))) = D
	if D == 0 {
		goto a
	}
	q = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[176])))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[190])))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[191])))
	E = Fn7740(m, b+32, b+64, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[202]))) = E
	if E == 0 {
		goto a
	}
	d = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	F = Fn7740(m, b+28, b+64, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211]))) = F
	if F == 0 {
		goto a
	}
	j = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[176])))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190])))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191])))
	G = Fn7740(m, b+24, b+64, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213]))) = G
	if G == 0 {
		goto a
	}
	r = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[176])))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[215])))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[216])))
	H = Fn7740(m, b+20, b+64, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[217]))) = H
	if H == 0 {
		goto a
	}
	e = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	J = Fn7740(m, b+16, b+64, ba, I, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222]))) = J
	if J == 0 {
		goto a
	}
	s = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[176])))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[215])))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[216])))
	K = Fn7740(m, b+12, b+64, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[224]))) = K
	if K == 0 {
		goto a
	}
	k = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	bt = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = base.I64_rotl(bt, int64(32))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[176])))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[226])))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[227])))
	L = Fn7740(m, b+8, b+64, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[228]))) = L
	if L == 0 {
		goto a
	}
	f = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231])))
	N = Fn7740(m, b+4, b+64, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[232]))) = N
	if N == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		t = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	u = 0
	if P == u {
		S = u
		goto c
	}
	t = u
b:
	m.G0 = b + 96
	return t
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = S
	goto b
a:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		t = w
		goto b
	}
	v = -1
	R = Q + v
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		t = v
		goto b
	}
	S = v
	goto c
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
	a3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[234])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 67411
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30144
	aN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = g + 6181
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
	aQ = m.Env.PyErr_Format(m, aP, g+122397, b)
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
	Fn7957(m, aD+67347, 373, aD+1407)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 67411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30144
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, s+122397, b+32)
	a = m.M
	goto e
a:
	X = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[235])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[236])))
	if Y < 1 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aR != 24 {
		goto p
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[236]))) = aa
	f = *(*int32)(unsafe.Add(a, uint32(Z+944804+aa<<2)+1772))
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
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[237])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[239])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[241])))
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
	aG = Fn8126(m, l3, l1+l2<<2, b+64, b+80, l2, x, aF+67411)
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
	V = g + 7131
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
	Fn7957(m, ak+67347, 373, ak+1407)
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
func Fn9388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aF, b, K, z, A, L, B, N, C, O, D, aG, aH, P, aI int32
	var k, Q, l, aJ, E, aK, n, R, F, G, S, H, T, aL, o, U int32
	var g, aM, V, W, aN, aO, aP, e, X, p, I, J, Y, aQ, Z, aa int32
	var f, aR, aS, ab, ac, ad, ae, c, af, ag, ah, aT, h, aU, aV, aW int32
	var aX, aY, q, ai, aj, i, ak, al, am, an, ao, ap, d, r, aq, ar int32
	var s, as, at, t, au, av, aw, u, aZ, a0, a1, v, ax, ay, w, az int32
	var aA, x, aB, aC, aD, j int32
	var a2, a3, aE int64
	_, _, _, _ = aM, aP, aR, a1
	y = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 47596
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30144
	aM = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = g + 6181
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, g+122397, b)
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
	Fn8947(m, aD+47516, 944, aD+918)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 47596
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30144
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, u+122397, b+32)
	a = m.M
	goto e
a:
	X = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[245])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[246])))
	if Y < 1 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aQ != 20 {
		goto p
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[246]))) = aa
	f = *(*int32)(unsafe.Add(a, uint32(Z+952004+aa<<2)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(f))) = aE
	aR = m.Env.PyObject_Init(m, f, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ah + 1
B:
	aT = m.G2
	h = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[247])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[248])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[249])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[251])))
	q = Fn9271(m, aU, aT+5615, aV, c, aW, aX, aY)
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
		F = y
		goto r
	case 1:
		goto C
	default:
		goto t
	}
l:
	D = 0
	aG = m.G1
	aH = Fn9245(m, l3, l1+l2<<2, b+64, D, b+80, l2, z, aG+47596, D)
	a = m.M
	if aH < D {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P != 0 {
		l = P
		goto D
	}
	aI = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[244])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aJ == 0 {
		aw = l2
		goto o
	}
	E = l2 + 1
	if E == 2 {
		e = l
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+80+E<<2)))
	if aK == 0 {
		aw = E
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
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	if F != 0 {
		e = F
		goto a
	}
	aL = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[244])))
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
	F = n
	goto r
u:
	V = g + 7131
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
	Fn8947(m, ak+47516, 944, ak+918)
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
	aS = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ab = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, p, 0)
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
	az = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	a8 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[254])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 59972
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+122397, b)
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
	Fn8947(m, ax+59938, 1975, ax+918)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 59972
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30144
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, u+122397, b+32)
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
	T = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[255])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[256])))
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
	aG = Fn9245(m, l3, I, b+56, C, b+72, l2, n, aF+59972, C)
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
	aB = Fn9245(m, l3, I, b+56, z, b+72, l2, n, aA+59972, z)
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
	Fn8947(m, ao+59938, s, ao+918)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[257])))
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
func Fn9723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, b, J, aG, s, K, z, L, A, N, B, aH, aI, C, O, D int32
	var P, t, aJ, aK, aL, E, aM, aN, Q, F, G, R, aO, S, T, H int32
	var j, k, aP, aQ, aR, aS, U, aT, V, u, c, aU, W, aV, aW, h int32
	var X, Y, Z, aa, ab, ac, ad, aX, ae, aY, af, aZ, a0, d, ag, I int32
	var ah, ai, aj, ak, a1, a2, a3, a4, e, al, am, a5, an, a6, ao, a7 int32
	var a8, l, ap, aq, ar, as, at, n, o, p, au, av, f, g, aw, ax int32
	var i, v, ay, az, q, w, a9, ba, bb, x, aA, aB, y, aC, aD, aE int32
	var r int32
	var bc int64
	_, _ = aL, bb
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	bc = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	if l3 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto j
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 8376
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30144
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+122397, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aE = m.G1
	Fn9575(m, aE+8270, 143, aE+1036)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 8376
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30144
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, w+122397, b+32)
	a = m.M
	goto c
t:
	q = j + 2
	goto a
u:
	q = j + 3
	goto a
f:
	aT = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[260])))
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if W == 0 {
		goto v
	}
	aV = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	h = aV
w:
	X = 0
	Y = 144
	if h != 0 {
		goto x
	}
	Z = 0
	n = Z
	o = Z
	p = Y
g:
	Fn9553(m, n)
	a = m.M
	Fn9553(m, o)
	a = m.M
	au = m.G1
	Fn9575(m, au+8270, p, au+1036)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == 0 {
		i = X
		goto i
	}
	f = av
	g = X
b:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		i = g
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		i = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		r = i
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		r = i
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		r = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = i
	goto e
l:
	Q = (2 - l2) & 3
	if Q == 0 {
		H = l2
		goto y
	}
	F = l2
	G = b + 72 + l2<<2
	R = Q
z:
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if aO == 0 {
		q = F
		goto a
	}
	S = F + 1
	T = R + -1
	if T != 0 {
		F = S
		G = G + 4
		R = T
		goto z
	}
	H = S
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = H
	k = b + 72 + H<<2
A:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if aP == 0 {
		q = j
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aQ != 0 {
		goto B
	}
	q = j + 1
	goto a
q:
	E = 0
	aM = m.G1
	aN = Fn9685(m, l3, K, b+56, E, b+72, l2, s, aM+8376, E)
	a = m.M
	if aN < E {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aH = m.G1
	aI = Fn9685(m, l3, K, b+56, B, b+72, l2, s, aH+8376, B)
	a = m.M
	if aI < B {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto k
B:
	aR = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aR == 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if aS == 0 {
		goto u
	}
	U = j + 4
	if U != 2 {
		j = U
		k = k + 16
		goto A
	}
	goto f
v:
	aW = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	h = aW
	goto w
x:
	aa = 0
	ab = m.Env.PySequence_Contains(m, h, u)
	a = m.M
	if ab < aa {
		n = h
		o = aa
		p = Y
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if ab != 1 {
		goto G
	}
	aX = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[260])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if af == 0 {
		goto H
	}
	aZ = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	d = aZ
I:
	ag = 0
	I = 145
	if d != 0 {
		goto J
	}
	n = ag
	o = 0
	p = I
	goto g
G:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		f = c
		g = ar
		goto b
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	f = c
	g = at
	goto b
H:
	a0 = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	d = a0
	goto I
J:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+56))
	if aj == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if ak == 0 {
		goto n
	}
	a1 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, d, u)
	a = m.M
	e = a1
o:
	if e != 0 {
		goto K
	}
	n = d
	o = 0
	p = I
	goto g
n:
	if ai == 0 {
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if a2 != 0 {
		a3 = Fn9724(m, d, u)
		a = m.M
		e = a3
		goto o
	}
L:
	a4 = Fn9725(m, d, u)
	a = m.M
	e = a4
	goto o
K:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	a5 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[261])))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ao == 0 {
		goto M
	}
	a7 = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, an)
	a = m.M
	l = a7
N:
	if l == 0 {
		n = ag
		o = e
		p = I
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap <= 1073741823 {
		goto O
	}
	f = c
	g = l
	goto b
M:
	a8 = m.Env.PyObject_GetAttr(m, e, an)
	a = m.M
	l = a8
	goto N
O:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		f = c
		g = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = c
	g = l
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
	aA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	aS = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[264])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 98082
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30144
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, j+122397, b)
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
	Fn10638(m, ax+97480, 63, ax+1126)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 98082
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30144
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, p+122397, b+32)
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[265])))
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
	aH = Fn10726(m, l3, G, b+64, b+96, l2, i, aG+98082)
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
	aC = Fn10726(m, l3, G, b+64, b+96, l2, i, aB+98082)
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
	Fn10638(m, ag+97480, 64, ag+1126)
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
	au = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aQ = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[267])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 61390
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30144
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+122397, b)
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
	Fn10781(m, as+61344, 763, as+884)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 61390
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30144
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, p+122397, b+32)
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
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[268])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[269])))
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
	Fn10781(m, aj+61344, h, aj+884)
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
	aB = Fn10947(m, l3, C, b+56, b+72, l2, k, aA+61390)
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
	aw = Fn10947(m, l3, C, b+56, b+72, l2, k, av+61390)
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
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[270])))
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
	a3 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[272])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 59021
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 122975
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, n+122397, b)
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
	Fn11698(m, aa+59002, 181, aa+1643)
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
	Fn11698(m, at+59002, 190, at+1643)
	a = m.M
	h = 0
	goto n
i:
	aX = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[275])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[273])))
	D = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[274])))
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
	aC = Fn11866(m, l3, l1+l2<<2, b+80, w, b+64, l2, u, aB+59021, w)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 59021
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 122975
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, j+122397, b+32)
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
	aB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aT = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[278])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 59546
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30144
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, j+122397, b)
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
	Fn12445(m, ay+59503, 220, ay+854)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 59546
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30144
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, o+122397, b+32)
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
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[279])))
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
	aI = Fn12564(m, l3, I, b+64, E, b+96, l2, i, aH+59546, E)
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
	aD = Fn12564(m, l3, I, b+64, z, b+96, l2, i, aC+59546, z)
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
	Fn12445(m, ah+59503, 221, ah+854)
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
	aU = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[280])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 92552
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 122975
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+122397, b+32)
	a = m.M
b:
	an = m.G1
	Fn12445(m, an+92477, 456, an+854)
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
	Fn12445(m, ai+92477, g, ai+854)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z + 66154
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, Z+76502, b+16)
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
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[281])))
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
	ar = Fn12564(m, l3, l1+l2<<2, b+88, y, b+84, l2, w, aq+92552, y)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p + 92552
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p + 122975
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+122397, b+64)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = Q + 58632
		aE = m.G15
		aF = *(*int32)(unsafe.Add(a, uint32(aE)))
		aG = m.Env.PyErr_Format(m, aF, Q+76502, b)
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
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[282])))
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
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[283])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[284])))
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
