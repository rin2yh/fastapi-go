//go:build !arm64 && !amd64

package p125

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p124"
	"unsafe"
)

func Fn1407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aI, b, aJ, A, B, I, C, aK, aL, g, q, aM, aN, aO, r int32
	var J, s, K, aP, D, aQ, k, L, t, aR, aS, aT, N, O, P, aU int32
	var aV, aW, Q, R, e, aX, S, aY, T, aZ, a0, f, u, U, a1, a2 int32
	var E, F, V, W, X, Y, i, l, Z, aa, ab, d, ac, ad, ae, af int32
	var ag, a3, a4, a5, a6, ah, ai, aj, ak, a7, G, v, a8, a9, ba, al int32
	var h, bb, bc, n, w, am, an, bd, be, o, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, x, y, c, aF, j int32
	var z, aG, aH, p int32
	var bf int64
	_, _ = aO, aT
	H = 0
	aI = m.G0
	b = aI - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aJ = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == H {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 70272
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 107899
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+107279, b)
	a = m.M
b:
	R = m.G1
	Fn1332(m, R+70254, 21, R+2799)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		p = j
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		p = j
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		p = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = j
	goto c
a:
	aF = m.G1
	Fn1332(m, aF+70254, c, aF+2799)
	a = m.M
	j = 0
	goto e
f:
	aX = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[3])))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if T == 0 {
		goto u
	}
	aZ = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	f = aZ
v:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto w
	}
	if 1073741823 < u {
		goto k
	}
	U = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = m.G32
	if a1 == a2 {
		goto x
	}
	i = 0
	l = f
	Z = b + 60
	aa = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	ab = 0
	d = Fn1326(m, l, Z, aa, ab)
	a = m.M
	if i == ab {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	ag = 23
	if d == 0 {
		c = ag
		goto a
	}
	a3 = m.G26
	if d == a3 {
		goto m
	}
	a4 = m.G14
	if d == a4 {
		goto m
	}
	a5 = m.G5
	if d != a5 {
		goto z
	}
m:
	a6 = m.G26
	ai = base.B2i32(d == a6)
A:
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
	if ai != 0 {
		goto B
	}
	a7 = m.G1
	G = 25
	v = m.Env.PyObject_Repr(m, s)
	a = m.M
	if v == 0 {
		c = G
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[4])))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ba = m.G33
	if a9 == ba {
		h = v
		goto C
	}
	al = Fn1409(m, v, a8)
	a = m.M
	if al == 0 {
		c = G
		goto a
	}
	h = al
C:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[5])))
	n = m.Env.PyUnicode_Concat(m, bc, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == 0 {
		goto D
	}
	if 1073741823 < w {
		goto o
	}
	am = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bd = m.G34
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	o = Fn1326(m, be, b+60, -2147483647, an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	aq = 24
	if o == 0 {
		c = aq
		goto a
	}
	ar = 0
	Fn1364(m, o, ar, ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		c = aq
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	au = 24
	if at == 0 {
		x = au
		y = o
		goto d
	}
	c = au
	goto a
E:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto q
	}
	aU = m.G20
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, P, aV)
	a = m.M
	if aW != 0 {
		goto F
	}
	c = 23
	goto a
G:
	if g == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
h:
	K = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[1])))
	D = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aP, D, aQ)
	a = m.M
	if k == 0 {
		goto E
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		e = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
	e = k
	goto f
i:
	if l2 != 1 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	s = r
	goto h
j:
	C = 0
	aK = m.G1
	aL = Fn1408(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aK+70272, C)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aL < C {
		goto G
	}
	if l2 != 0 {
		s = g
		goto h
	}
	if g != 0 {
		s = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 70272
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107899
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, q+107279, b+32)
	a = m.M
	goto b
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
q:
	Q = Fn1334(m, D)
	a = m.M
	if Q != 0 {
		e = Q
		goto f
	}
	c = 23
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
u:
	a0 = m.Env.PyObject_GetAttr(m, e, S)
	a = m.M
	f = a0
	goto v
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = x
	goto a
w:
	if u <= 1073741823 {
		goto J
	}
	c = 23
	goto a
x:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
K:
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
L:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto r
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	i = F
	l = E
	Z = b + 56
	aa = 2
	goto y
D:
	if 1073741823 < w {
		c = G
		goto a
	}
	aB = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	aC = 25
	if aB == 0 {
		x = aC
		y = h
		goto d
	}
	c = aC
	goto a
M:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		c = ag
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	aA = 23
	if az == 0 {
		x = aA
		y = d
		goto d
	}
	c = aA
	goto a
z:
	ah = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ah < 0 {
		goto M
	}
	ai = ah
	goto A
B:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		j = av
		goto e
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	j = ax
	goto e
J:
	aD = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	aE = 23
	if aD != 0 {
		c = aE
		goto a
	}
	x = aE
	y = e
	goto d
}
func Fn1426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, K, aF, n, L, x, N, y, O, z, aG, aH, A, P, B int32
	var Q, o, aI, aJ, aK, C, aL, aM, R, D, E, S, aN, T, U, F int32
	var h, i, aO, aP, aQ, aR, V, aS, W, G, H, aT, X, aU, aV, e int32
	var p, aW, Y, aX, Z, aY, aZ, c, I, a0, aa, a1, a2, a3, a4, q int32
	var ab, ac, J, a5, r, ad, ae, af, d, a6, ag, a7, ah, a8, a9, ai int32
	var ba, aj, bb, bc, ak, al, am, an, ao, ap, aq, ar, as, at, bd, f int32
	var g, au, j, s, av, aw, t, ax, ay, k, u, be, bf, bg, v, az int32
	var aA, w, aB, aC, aD, l int32
	var bh int64
	_, _ = aK, bg
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	bh = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto j
	}
	L = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 96965
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+107279, b)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aD = m.G1
	Fn1332(m, aD+96935, 94, aD+2799)
	a = m.M
	l = 0
f:
	m.G0 = b + 80
	return l
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 96965
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29282
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+107279, b+32)
	a = m.M
	goto d
u:
	k = h + 2
	goto b
v:
	k = h + 3
	goto b
g:
	aS = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[8])))
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if X == 0 {
		goto w
	}
	aU = m.T0[X].(func(*base.Module, int32, int32) int32)(m, H, W)
	a = m.M
	e = aU
x:
	p = 0
	if e == p {
		f = p
		g = p
		goto a
	}
	aW = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[9])))
	aX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Z == 0 {
		goto y
	}
	aY = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, G, Y)
	a = m.M
	c = aY
z:
	I = 0
	if c == I {
		f = I
		g = I
		goto a
	}
	a0 = m.G1
	aa = m.G5
	a1 = m.G16
	if c != aa {
		goto A
	}
	aq = 0
	ar = aa
	as = a0 + 67955
	at = a1
B:
	bd = *(*int32)(unsafe.Add(a, uint32(at)))
	m.Env.PyErr_SetString(m, bd, as)
	a = m.M
	f = aq
	g = ar
a:
	Fn1314(m, e)
	a = m.M
	Fn1314(m, f)
	a = m.M
	Fn1314(m, g)
	a = m.M
	au = m.G1
	Fn1332(m, au+96935, 100, au+2799)
	a = m.M
	j = p
C:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		l = j
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		l = j
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		l = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = j
	goto f
l:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto D
	}
	D = l2
	E = b + 72 + l2<<2
	S = R
E:
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if aN == 0 {
		k = D
		goto b
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto E
	}
	F = T
D:
	if uint32(l2+1) < 3 {
		goto g
	}
	h = F
	i = b + 72 + F<<2
F:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if aO == 0 {
		k = h
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aP != 0 {
		goto G
	}
	k = h + 1
	goto b
r:
	C = 0
	aL = m.G1
	aM = Fn1408(m, l3, L, b+56, C, b+72, l2, n, aL+96965, C)
	a = m.M
	if aM < C {
		goto d
	}
	goto l
j:
	if l2 != 2 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto g
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aG = m.G1
	aH = Fn1408(m, l3, L, b+56, z, b+72, l2, n, aG+96965, z)
	a = m.M
	if aH < z {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto l
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aQ == 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aR == 0 {
		goto v
	}
	V = h + 4
	if V != 2 {
		h = V
		i = i + 16
		goto F
	}
	goto g
w:
	aV = m.Env.PyObject_GetAttr(m, H, W)
	a = m.M
	e = aV
	goto x
y:
	aZ = m.Env.PyObject_GetAttr(m, G, Y)
	a = m.M
	c = aZ
	goto z
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G9
	if a2 != a3 {
		goto L
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4 != 1 {
		goto M
	}
	d = c
c:
	a6 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[10])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a7)+64))
	if ah == 0 {
		goto N
	}
	a8 = m.G1
	a9 = m.Env.Py_EnterRecursiveCall(m, a8+14230)
	a = m.M
	if a9 == 0 {
		goto O
	}
	f = d
	g = 0
	goto a
m:
	f = 0
	g = c
	goto a
n:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = af
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	a5 = m.G9
	r = Fn1326(m, a5, b+60, -2147483647, J)
	a = m.M
	if r == J {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = r
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		d = r
		goto c
	}
	af = r
	goto n
M:
	q = m.Env.PyDict_Copy(m, c)
	a = m.M
	if q == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = q
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		af = q
		goto n
	}
	d = q
	goto c
o:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	j = al
	goto C
N:
	ak = m.Env.PyObject_Call(m, e, ag, d)
	a = m.M
	if ak != 0 {
		al = ak
		goto o
	}
	f = d
	g = 0
	goto a
O:
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, e, ag, d)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ai != 0 {
		al = ai
		goto o
	}
	ba = m.G1
	aj = 0
	bb = m.G24
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc != 0 {
		f = d
		g = aj
		goto a
	}
	aq = d
	ar = aj
	as = ba + 53532
	at = bb
	goto B
}
func Fn1433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, az, b, I, n, J, v, K, w, L, x, N, y, aA, aB, z int32
	var O, A, P, B, Q, o, aC, aD, aE, C, aF, aG, R, S, D, E int32
	var aH, F, G, e, f, aI, aJ, aK, aL, T, aM, U, g, j, d, aN int32
	var V, aO, aP, c, p, aQ, aR, aS, aT, W, X, Y, Z, aa, ab, aU int32
	var aV, q, ac, ad, ae, af, ag, ah, ai, aj, ak, h, al, i, am, an int32
	var ao, ap, aq, ar, k, r, aW, aX, aY, s, as, at, t, au, av, u int32
	var aw, ax, ay, l int32
	var aZ, a0 int64
	_, _ = aE, aY
	H = 0
	az = m.G0
	b = az - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	if l3 == H {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 14555
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+107279, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	ay = m.G1
	Fn1332(m, ay+14530, 186, ay+2799)
	a = m.M
	l = 0
e:
	m.G0 = b + 96
	return l
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 14555
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29282
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+107279, b+32)
	a = m.M
	goto c
w:
	k = f + 2
	goto a
x:
	k = f + 3
	goto a
y:
	k = l2 + E
	goto a
f:
	aM = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[13])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if V == 0 {
		goto z
	}
	aO = m.T0[V].(func(*base.Module, int32, int32) int32)(m, d, U)
	a = m.M
	c = aO
A:
	p = 201
	if c == 0 {
		h = p
		goto b
	}
	aQ = m.G26
	if c == aQ {
		goto m
	}
	aR = m.G14
	if c == aR {
		goto m
	}
	aS = m.G5
	if c != aS {
		goto B
	}
m:
	aT = m.G26
	X = base.B2i32(c == aT)
C:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if X == 0 {
		goto D
	}
	aa = 0
	Fn1364(m, g, aa, aa)
	a = m.M
	h = 202
b:
	al = m.G1
	Fn1332(m, al+14530, h, al+2799)
	a = m.M
	i = 0
o:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if j == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if g == 0 {
		l = i
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		l = i
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		l = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = i
	goto e
q:
	R = 3
	S = l2 & R
	if S == R {
		G = l2
		goto E
	}
	D = b + 80 + l2<<2
	E = 0
F:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if aH == 0 {
		goto y
	}
	F = E + 1
	if S^F != 3 {
		D = D + 4
		E = F
		goto F
	}
	G = l2 + F
E:
	if uint32(l2) < 3 {
		goto f
	}
	e = b + 80 + G<<2
	f = G
G:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI == 0 {
		k = f
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aJ != 0 {
		goto H
	}
	k = f + 1
	goto a
t:
	C = 0
	aF = m.G1
	aG = Fn1408(m, l3, J, b+64, C, b+80, l2, n, aF+14555, C)
	a = m.M
	if aG < C {
		goto c
	}
	goto q
j:
	if l2 != 3 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = 0
	aA = m.G1
	aB = Fn1408(m, l3, J, b+64, y, b+80, l2, n, aA+14555, y)
	a = m.M
	if aB < y {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto q
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto k
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto l
H:
	aK = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aK == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aL == 0 {
		goto x
	}
	T = f + 4
	if T != 3 {
		e = e + 16
		f = T
		goto G
	}
	goto f
z:
	aP = m.Env.PyObject_GetAttr(m, d, U)
	a = m.M
	c = aP
	goto A
O:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		h = p
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		h = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = p
	goto b
B:
	W = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if W < 0 {
		goto O
	}
	X = W
	goto C
D:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	q = m.Env.PyObject_VectorcallMethod(m, aV, b+64, int32(-2147483645), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if q == 0 {
		h = 203
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		i = ag
		goto o
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	i = ai
	goto o
}
func Fn1601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, I, aC, r, J, y, K, z, L, aD, aE, A, N, B, O int32
	var s, aF, aG, aH, aI, aJ, P, C, D, Q, aK, R, S, E, l, n int32
	var aL, aM, aN, aO, T, U, V, c, aP, F, aQ, o, W, X, aR, aS int32
	var aT, Y, e, Z, aa, ab, aU, ac, aV, ad, aW, aX, d, aY, ae, aZ int32
	var af, G, a0, a1, ag, a2, a3, a4, a5, ah, t, ai, aj, ak, a6, a7 int32
	var al, am, an, f, g, ao, ap, h, aq, H, ar, i, j, as, at, k int32
	var u, au, av, p, v, a8, a9, ba, w, aw, ax, x, ay, az, aA, q int32
	var bb int64
	_, _ = aH, ba
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	bb = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	if l3 == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto k
	}
	J = l1 + l2<<2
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 73850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 29282
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, s+107279, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	aA = m.G1
	Fn1541(m, aA+73836, 188, aA+1088)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 73850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29282
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+107279, b+32)
	a = m.M
	goto c
v:
	p = l + 2
	goto b
w:
	p = l + 3
	goto b
f:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[17])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[18])))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aP, F, aQ)
	a = m.M
	if o == 0 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		e = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
	e = o
m:
	Z = Fn1589(m, V, e)
	a = m.M
	if 0 <= Z {
		goto y
	}
	f = e
	g = 189
g:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		h = g
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		h = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = g
a:
	aq = m.G1
	Fn1541(m, aq+73836, h, aq+1088)
	a = m.M
	H = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ar == H {
		k = H
		goto j
	}
	i = ar
	j = H
h:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		k = j
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		k = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		q = k
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		q = k
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		q = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q = k
	goto e
n:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto z
	}
	C = l2
	D = b + 72 + l2<<2
	Q = P
A:
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if aK == 0 {
		p = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto A
	}
	E = R
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = E
	n = b + 72 + E<<2
B:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if aL == 0 {
		p = l
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if aM != 0 {
		goto C
	}
	p = l + 1
	goto b
s:
	aI = m.G1
	aJ = Fn1588(m, l3, J, b+56, b+72, l2, r, aI+73850)
	a = m.M
	if aJ < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aD = m.G1
	aE = Fn1588(m, l3, J, b+56, b+72, l2, r, aD+73850)
	a = m.M
	if aE < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto l
C:
	aN = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if aN == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if aO == 0 {
		goto w
	}
	T = l + 4
	if T != 2 {
		l = T
		n = n + 16
		goto B
	}
	goto f
x:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto o
	}
	aR = m.G20
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, X, aS)
	a = m.M
	if aT != 0 {
		goto H
	}
	h = 189
	goto a
o:
	Y = Fn1543(m, F)
	a = m.M
	if Y != 0 {
		e = Y
		goto m
	}
	h = 189
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
y:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if Z == 0 {
		goto I
	}
	aU = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[19])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if ad == 0 {
		goto J
	}
	aW = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	d = aW
K:
	if d != 0 {
		goto L
	}
	h = 190
	goto a
I:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	al = m.Env.PyObject_VectorcallMethod(m, a7, b+56, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if al != 0 {
		i = c
		j = al
		goto h
	}
	h = 192
	goto a
J:
	aX = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	d = aX
	goto K
L:
	aY = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[20])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aZ)+64))
	if af == 0 {
		goto N
	}
	G = 190
	a0 = m.G1
	a1 = m.Env.Py_EnterRecursiveCall(m, a0+14230)
	a = m.M
	if a1 != 0 {
		f = d
		g = G
		goto g
	}
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, d, ae, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ag != 0 {
		t = ag
		goto r
	}
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 != 0 {
		f = d
		g = G
		goto g
	}
	a3 = m.G1
	a4 = m.G24
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	m.Env.PyErr_SetString(m, a5, a3+53532)
	a = m.M
	f = d
	g = G
	goto g
r:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		i = c
		j = t
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		i = c
		j = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = c
	j = t
	goto h
N:
	ah = m.Env.PyObject_Call(m, d, ae, int32(0))
	a = m.M
	if ah != 0 {
		t = ah
		goto r
	}
	f = d
	g = 190
	goto g
}
func Fn1615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, I, az, p, J, x, K, y, L, aA, aB, z, N, A, O int32
	var q, aC, aD, aE, aF, aG, P, B, C, Q, aH, R, S, D, g, h int32
	var aI, aJ, aK, aL, T, i, j, aM, aN, U, V, c, aO, aP, W, X int32
	var Y, E, aQ, r, F, e, G, aR, aS, d, Z, H, aa, ab, ac, ad int32
	var aT, aU, ae, aV, aW, aX, aY, k, af, ag, ah, ai, aj, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, ak, a7, l, al, am, an, ao, f, s, ap, aq int32
	var t, ar, as, n, u, a8, a9, ba, v, at, au, w, av, aw, ax, o int32
	var bb int64
	_, _, _ = aE, aY, ba
	ay = m.G0
	b = ay - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	I = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	bb = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	if l3 == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto l
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto m
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 92543
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 29282
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+107279, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if w == 0 {
		goto g
	}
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
	ax = m.G1
	Fn1541(m, ax+92098, 286, ax+1088)
	a = m.M
	o = 0
d:
	m.G0 = b + 96
	return o
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 92543
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 29282
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, u+107279, b+48)
	a = m.M
	goto b
x:
	n = g + 2
	goto a
y:
	n = g + 3
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aN = m.G33
	if aM != aN {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		c = j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	c = j
n:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = m.G33
	if aO != aP {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		e = i
		goto o
	}
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	r = i
	F = X
B:
	if 1073741823 < F {
		e = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
	e = r
o:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	d = m.Env.PyObject_VectorcallMethod(m, aS, b+72, int32(-2147483647), G)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto h
	}
	H = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		ab = H
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa
C:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if d == 0 {
		k = G
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = m.G33
	if ad == aT {
		goto q
	}
	aU = m.G5
	if d == aU {
		goto q
	}
	ae = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, ae+29047, b)
	a = m.M
	k = d
p:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if k == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	aj = m.G1
	Fn1541(m, aj+92098, 287, aj+1088)
	a = m.M
	f = 0
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if t == 0 {
		o = f
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		o = f
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		o = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = f
	goto d
s:
	P = (2 - l2) & 3
	if P == 0 {
		D = l2
		goto D
	}
	B = l2
	C = b + 88 + l2<<2
	Q = P
E:
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if aH == 0 {
		n = B
		goto a
	}
	R = B + 1
	S = Q + -1
	if S != 0 {
		B = R
		C = C + 4
		Q = S
		goto E
	}
	D = R
D:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = D
	h = b + 88 + D<<2
F:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if aI == 0 {
		n = g
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aJ != 0 {
		goto G
	}
	n = g + 1
	goto a
u:
	aF = m.G1
	aG = Fn1588(m, l3, J, b+72, b+88, l2, p, aF+92543)
	a = m.M
	if aG < 0 {
		goto b
	}
	goto s
l:
	if l2 != 2 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	goto e
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	aA = m.G1
	aB = Fn1588(m, l3, J, b+72, b+88, l2, p, aA+92543)
	a = m.M
	if aB < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	goto m
G:
	aK = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aK == 0 {
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aL == 0 {
		goto y
	}
	T = g + 4
	if T != 2 {
		g = T
		h = h + 16
		goto F
	}
	goto e
q:
	aZ = m.G5
	if c != aZ {
		goto L
	}
	a0 = m.G5
	a1 = m.G26
	if d == a0 {
		l = a1
		goto k
	}
M:
	a7 = m.G14
	l = a7
k:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		f = l
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		f = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = l
	goto i
z:
	V = m.Env.PyObject_Str(m, j)
	a = m.M
	if V == 0 {
		goto f
	}
	c = V
	goto n
A:
	Y = 0
	E = m.Env.PyObject_Str(m, i)
	a = m.M
	if E == Y {
		k = Y
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	r = E
	F = aQ
	goto B
L:
	a2 = m.G5
	if d == a2 {
		goto M
	}
	a3 = m.G26
	if c == d {
		l = a3
		goto k
	}
	a4 = m.G14
	a5 = m.G26
	a6 = m.Env.PyUnicode_Equal(m, c, d)
	a = m.M
	if a6 != 0 {
		goto N
	}
	ak = a4
O:
	l = ak
	goto k
N:
	ak = a5
	goto O
}
func Fn1812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ay, b, az, x, y, C, aA, aB, f, p, aC, aD, aE, q, D int32
	var r, E, aF, z, aG, k, F, s, aH, aI, aJ, G, H, I, aK, aL int32
	var aM, J, d, aN, aO, t, g, K, L, N, O, aP, aQ, P, aR, A int32
	var aS, Q, h, l, n, R, S, T, i, U, V, W, X, Y, Z, aT int32
	var aa, aU, ab, aV, aW, c, aX, ac, aY, ad, aZ, a0, ae, a1, a2, a3 int32
	var a4, af, ag, u, ah, ai, aj, ak, v, al, am, an, ao, ap, aq, ar int32
	var as, j, at, au, e, w, av, aw, ax, o int32
	var a5 int64
	_, _ = aE, aJ
	B = 0
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	az = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == B {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 73601
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107899
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, s+107279, b)
	a = m.M
a:
	ax = m.G1
	Fn1773(m, ax+73586, 19, ax+1457)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		o = e
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		o = e
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		o = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = e
	goto c
d:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		e = j
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		e = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = j
	goto b
l:
	j = 0
	goto d
e:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	as = m.G1
	Fn1773(m, as+73586, 22, as+1457)
	a = m.M
	goto l
w:
	ap = m.G1
	Fn1773(m, ap+73586, 22, ap+1457)
	a = m.M
	goto l
n:
	ao = m.G1
	Fn1773(m, ao+73586, 20, ao+1457)
	a = m.M
	e = 0
	goto b
g:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = m.G32
	if aN != aO {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
y:
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
z:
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
	aP = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aQ = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[27])))
	if P == 0 {
		goto A
	}
	h = P
	l = t
	n = g
	R = b + 64
	S = 2
B:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = T + 1
C:
	i = m.Env.PyObject_Vectorcall(m, l, R, S, h)
	a = m.M
	if n == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if i == 0 {
		goto f
	}
	aT = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[28])))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if ab == 0 {
		goto D
	}
	aV = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, i, aa)
	a = m.M
	c = aV
E:
	if c == 0 {
		goto w
	}
	aX = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[29])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aY)+64))
	if ad == 0 {
		goto F
	}
	aZ = m.G1
	a0 = m.Env.Py_EnterRecursiveCall(m, aZ+14230)
	a = m.M
	if a0 != 0 {
		goto e
	}
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, c, ac, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ae != 0 {
		u = ae
		goto r
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		goto e
	}
	a2 = m.G1
	a3 = m.G24
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+53532)
	a = m.M
	goto e
G:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto H
	}
	aK = m.G20
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_GivenExceptionMatches(m, I, aL)
	a = m.M
	if aM == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	J = Fn1814(m, z)
	a = m.M
	if J == 0 {
		goto n
	}
	d = J
	goto g
I:
	if f == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
i:
	E = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[25])))
	z = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[26])))
	aG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aF, z, aG)
	a = m.M
	if k == 0 {
		goto G
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		d = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	d = k
	goto g
j:
	if l2 != 1 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	r = q
	goto i
k:
	aA = m.G1
	aB = Fn1813(m, l3, l1+l2<<2, b+64, b+60, l2, x, aA+73601)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB < 0 {
		goto I
	}
	if l2 != 0 {
		r = f
		goto i
	}
	if f != 0 {
		r = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 73601
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107899
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+107279, b+32)
	a = m.M
	goto a
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < C {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = C + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto k
f:
	an = m.G1
	Fn1773(m, an+73586, 20, an+1457)
	a = m.M
	e = 0
	goto b
s:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto f
A:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	v = t
	goto s
x:
	aR = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	aS = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[27])))
	if Q == A {
		v = d
		goto s
	}
	h = Q
	l = d
	n = A
	R = b + 68
	S = -2147483647
	goto B
D:
	aW = m.Env.PyObject_GetAttr(m, i, aa)
	a = m.M
	c = aW
	goto E
r:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		j = u
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		j = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = u
	goto d
F:
	af = 0
	ag = m.Env.PyObject_Call(m, c, ac, af)
	a = m.M
	if ag == af {
		goto e
	}
	u = ag
	goto r
}
func Fn1888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aF, b, d, y, z, f, A, B, aG, v, w, C, D, E, aH int32
	var aI, g, F, G, H, I, J, K, L, N, O, P, q, Q, r, aJ int32
	var aK, aL, n, j, aM, aN, aO, R, S, T, s, x, aP, aQ, aR, U int32
	var V, aS, aT, h, W, X, aU, Y, aV, Z, aW, aX, c, aa, ab, e int32
	var aY, ac, aZ, a0, ad, a1, a2, a3, a4, ae, t, af, ag, ah, ai, aj int32
	var ak, al, am, an, k, ao, ap, aq, ar, as, a5, o, p, at, au, av int32
	var aw, ax, ay, az, u, a6, a7, a8, aA, aB, aC, aD, aE, l int32
	var a9 int64
	_, _ = aL, a8
	i = 0
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == i {
		l = i
		goto b
	}
	y = 1
	if y < l2 {
		goto v
	}
	z = y
w:
	f = m.Env.PyTuple_FromArray(m, l1+4, z+-1)
	a = m.M
	if f != 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		l = i
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B == 0 {
		az = i
		goto g
	}
	l = i
b:
	m.G0 = b + 80
	return l
a:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aE = m.G1
	Fn1841(m, aE+84213, 88, aE+1324)
	a = m.M
	l = i
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107899
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+107279, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = az
	goto b
x:
	aG = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
	if l2 == 0 {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
y:
	D = 1
	if l2 < D {
		goto A
	}
	E = D
B:
	aH = m.G1
	aI = Fn1882(m, l3, l1+l2<<2, b+64, d, b+60, E, v, aH+87756, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aI < 0 {
		goto C
	}
	if 0 < l2 {
		n = g
		goto e
	}
	F = (1 - l2) & 7
	if F == 0 {
		K = l2
		goto D
	}
	G = l2
	H = F
E:
	if g == 0 {
		goto j
	}
	I = G + 1
	J = H + -1
	if J != 0 {
		G = I
		H = J
		goto E
	}
	K = I
D:
	if uint32(l2+6) < 7 {
		n = g
		goto e
	}
	L = K + -1
F:
	if g == 0 {
		goto j
	}
	N = L + 8
	if N != 0 {
		L = N
		goto F
	}
	n = g
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto G
	}
	aM = m.G1
	aN = m.G6
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	m.Env.PyErr_SetString(m, aO, aM+53379)
	a = m.M
c:
	as = m.G1
	Fn1841(m, as+84213, 89, as+1324)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = a5
	p = 0
l:
	if o == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto m
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		l = p
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		l = p
		goto b
	}
	az = p
	goto g
v:
	z = l2
	goto w
k:
	if l2 < 1 {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	n = q
	goto e
A:
	E = l2
	goto B
C:
	if g == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107899
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+107279, b)
	a = m.M
	goto a
G:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	S = b + 68
	T = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[31])))
	x = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[32])))
	if x != aP {
		goto K
	}
	U = 24
L:
	V = *(*int32)(unsafe.Add(a, uint32(s+U)))
	if V == 0 {
		goto n
	}
	aS = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, S, -2147483646, 0)
	a = m.M
	h = aS
M:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if h == 0 {
		goto c
	}
	aU = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[33])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if Z == 0 {
		goto N
	}
	aW = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, h, Y)
	a = m.M
	c = aW
O:
	if c == 0 {
		k = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		goto P
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aY)+64))
	if ac == 0 {
		goto Q
	}
	aZ = m.G1
	a0 = m.Env.Py_EnterRecursiveCall(m, aZ+14230)
	a = m.M
	if a0 != 0 {
		k = e
		goto d
	}
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ad != 0 {
		t = ad
		goto q
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		k = e
		goto d
	}
	a2 = m.G1
	a3 = m.G24
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+53532)
	a = m.M
	k = e
d:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if c == 0 {
		goto c
	}
P:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
n:
	aT = m.Env.PyObject_VectorcallDict(m, s, S, int32(-2147483646), int32(0))
	a = m.M
	h = aT
	goto M
K:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aQ&8 == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)+28))
	U = aR
	goto L
N:
	aX = m.Env.PyObject_GetAttr(m, h, Y)
	a = m.M
	c = aX
	goto O
q:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		o = n
		p = al
		goto l
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	o = n
	p = an
	goto l
Q:
	ae = m.Env.PyObject_Call(m, c, f, e)
	a = m.M
	if ae == 0 {
		k = e
		goto d
	}
	t = ae
	goto q
}
func Fn2373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aD, b, aE, x, y, E, z, aF, aG, h, u, aH, aI, aJ, v int32
	var F, c, aK, d, G, aL, H, aM, I, aN, w, aO, aP, aQ, J, K int32
	var aR, e, A, aS, L, aT, N, aU, aV, f, O, P, aW, Q, aX, R int32
	var aY, aZ, g, B, a0, S, a1, T, a2, a3, i, a4, U, a5, V, a6 int32
	var a7, q, a8, a9, j, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ba, ai, aj, bb, bc, bd, be, ak, al, am, an, k, l, n, o int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, p, ay, C, az, r, s int32
	var aA, aB, aC, t int32
	var bf int64
	_, _, _ = aJ, aQ, be
	D = 0
	aD = m.G0
	b = aD - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	aE = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	if l3 == D {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + 91234
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 107899
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+107279, b+16)
	a = m.M
a:
	aC = m.G1
	Fn2266(m, aC+90715, 80, aC+777)
	a = m.M
	t = 0
c:
	m.G0 = b + 112
	return t
j:
	A = 0
	if e != 0 {
		goto u
	}
	an = 0
v:
	k = 0
	l = an
	n = A
	o = 82
d:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if l == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if k == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	if n == 0 {
		p = o
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		p = o
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		p = o
		goto b
	}
	aw = n
	ax = o
w:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	p = ax
b:
	ay = m.G1
	Fn2266(m, ay+90715, p, ay+777)
	a = m.M
	C = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az == C {
		t = C
		goto c
	}
	r = C
	s = az
l:
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		t = r
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		t = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	t = r
	goto c
x:
	aR = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	e = aR
	goto j
y:
	if h == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
g:
	aK = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[35])))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
z:
	aL = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[36])))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if I == 0 {
		goto x
	}
	aN = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	e = aN
	goto j
h:
	if l2 != 1 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	c = v
	goto g
i:
	z = 0
	aF = m.G1
	aG = Fn2356(m, l3, l1+l2<<2, b+80, z, b+76, l2, x, aF+91234, z)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aG < z {
		goto y
	}
	if l2 != 0 {
		c = h
		goto g
	}
	if h != 0 {
		c = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 91234
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 107899
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, u+107279, b+48)
	a = m.M
	goto a
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto i
u:
	aS = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[37])))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if N == 0 {
		goto C
	}
	aU = m.T0[N].(func(*base.Module, int32, int32) int32)(m, e, L)
	a = m.M
	f = aU
D:
	if f == 0 {
		an = e
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aW = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[38])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if R == 0 {
		goto E
	}
	aY = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	g = aY
F:
	B = 83
	if g != 0 {
		goto G
	}
	k = f
	l = 0
	n = A
	o = B
	goto d
C:
	aV = m.Env.PyObject_GetAttr(m, e, L)
	a = m.M
	f = aV
	goto D
E:
	aZ = m.Env.PyObject_GetAttr(m, c, Q)
	a = m.M
	g = aZ
	goto F
G:
	a0 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[39])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if T == 0 {
		goto H
	}
	a2 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	i = a2
I:
	if i == 0 {
		k = f
		l = g
		n = A
		o = B
		goto d
	}
	a4 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[40])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if V == 0 {
		goto J
	}
	a6 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	q = a6
K:
	if q != 0 {
		goto L
	}
	k = f
	l = g
	n = i
	o = B
	goto d
H:
	a3 = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	i = a3
	goto I
J:
	a7 = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	q = a7
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	j = m.Env.PyObject_VectorcallMethod(m, a9, b+80, int32(-2147483643), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	ag = 81
	if j == 0 {
		p = ag
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ba = m.G33
	if ah == ba {
		r = j
		s = c
		goto l
	}
	ai = m.G5
	if j == ai {
		r = ai
		s = c
		goto l
	}
	aj = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, aj+29047, b)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		p = ag
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	am = 81
	if al != 0 {
		p = am
		goto b
	}
	aw = j
	ax = am
	goto w
}
func Fn2396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aE, b, aF, B, C, J, D, aG, aH, k, u, aI, aJ, aK, v int32
	var K, c, L, aL, E, aM, q, N, w, aN, aO, aP, O, P, Q, aQ int32
	var aR, aS, R, S, l, aT, T, aU, U, aV, aW, d, V, x, aX, W int32
	var aY, X, aZ, a0, n, Y, Z, aa, ab, a1, ac, a2, ad, a3, a4, e int32
	var a5, ae, a6, af, a7, a8, r, ag, ah, ai, a9, ba, aj, ak, y, o int32
	var al, F, bb, bc, G, am, an, s, ao, ap, f, g, h, i, j, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, p, aA, H, aB, z, A, aC int32
	var aD, t int32
	var bd int64
	_, _ = aK, aP
	I = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aF = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	if l3 == I {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 96644
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107899
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, w+107279, b)
	a = m.M
a:
	S = m.G1
	Fn2266(m, S+96479, 211, S+777)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
l:
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		t = A
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		t = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = A
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = l
	z = c
	A = s
	goto l
b:
	aA = m.G1
	Fn2266(m, aA+96479, p, aA+777)
	a = m.M
	H = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB == H {
		t = H
		goto c
	}
	z = aB
	A = H
	goto l
e:
	aT = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[36])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if U == 0 {
		goto v
	}
	aV = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	d = aV
w:
	V = 215
	x = 0
	if d != 0 {
		goto x
	}
	Y = 0
y:
	Z = 0
	f = Y
	g = Z
	h = Z
	i = V
	j = x
d:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if f == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if g == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if h == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if j == 0 {
		p = i
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		p = i
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		p = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = i
	goto b
z:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto n
	}
	aQ = m.G20
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, Q, aR)
	a = m.M
	if aS != 0 {
		goto A
	}
	p = 213
	goto b
B:
	if k == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
i:
	L = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[42])))
	E = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[43])))
	aM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aL, E, aM)
	a = m.M
	if q == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		l = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 1
	l = q
	goto e
j:
	if l2 != 1 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	c = v
	goto i
k:
	D = 0
	aG = m.G1
	aH = Fn2356(m, l3, l1+l2<<2, b+56, D, b+52, l2, B, aG+96644, D)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < D {
		goto B
	}
	if l2 != 0 {
		c = k
		goto i
	}
	if k != 0 {
		c = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 96644
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107899
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, u+107279, b+32)
	a = m.M
	goto a
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto k
n:
	R = Fn2273(m, E)
	a = m.M
	if R != 0 {
		l = R
		goto e
	}
	p = 213
	goto b
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
v:
	aW = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	d = aW
	goto w
E:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	a1 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[36])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ad == 0 {
		goto F
	}
	a3 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	e = a3
G:
	if e != 0 {
		goto H
	}
	ag = 0
I:
	f = ag
	g = n
	h = 0
	i = 216
	j = x
	goto d
x:
	aX = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[37])))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if X == 0 {
		goto J
	}
	aZ = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	n = aZ
K:
	if n != 0 {
		goto E
	}
	Y = d
	goto y
J:
	a0 = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	n = a0
	goto K
F:
	a4 = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	e = a4
	goto G
L:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G33
	if a9 != ba {
		goto M
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		y = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	y = c
q:
	o = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if o == 0 {
		f = y
		g = n
		h = r
		i = V
		j = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = n
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
N:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	G = m.Env.PyObject_VectorcallMethod(m, bc, b+56, int32(-2147483647), F)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if G != 0 {
		goto O
	}
	ao = 0
	ap = 219
P:
	f = ao
	g = F
	h = 0
	i = ap
	j = o
	goto d
H:
	a5 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[44])))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if af == 0 {
		goto Q
	}
	a7 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	r = a7
R:
	if r != 0 {
		goto L
	}
	ag = e
	goto I
Q:
	a8 = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	r = a8
	goto R
M:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak != 0 {
		y = ak
		goto q
	}
	f = 0
	g = n
	h = r
	i = 217
	j = x
	goto d
O:
	s = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if s != 0 {
		goto u
	}
	ao = G
	ap = 213
	goto P
}
func Fn2409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aA, b, aB, z, A, G, B, aC, aD, i, s, aE, aF, aG, t int32
	var H, c, aH, I, aI, J, aJ, u, aK, aL, aM, K, L, aN, k, N int32
	var O, aO, aP, P, aQ, Q, aR, aS, e, l, R, v, S, aT, T, U int32
	var f, aU, aV, V, W, X, Y, j, Z, aW, n, aX, aY, aZ, a0, a1 int32
	var d, aa, ab, ac, ad, a2, a3, ae, o, af, ag, ah, ai, aj, C, D int32
	var w, ak, g, a4, al, a5, am, a6, a7, an, x, ao, ap, aq, ar, a8 int32
	var as, a9, at, ba, bb, E, au, av, h, aw, p, y, ax, ay, az, q int32
	var bc, r int64
	_, _, _ = aG, aM, aU
	F = 0
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	aB = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == F {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 25320
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107899
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, u+107279, b)
	a = m.M
b:
	az = m.G1
	Fn2266(m, az+25248, 372, az+777)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
j:
	if k != 0 {
		goto t
	}
	h = 374
a:
	aw = m.G1
	Fn2266(m, aw+25248, h, aw+777)
	a = m.M
	p = 0
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		q = p
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		q = p
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = p
	goto c
v:
	aN = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	k = aN
	goto j
w:
	if i == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
e:
	aH = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[46])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if J == 0 {
		goto v
	}
	aJ = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	k = aJ
	goto j
h:
	if l2 != 1 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	c = t
	goto e
i:
	B = 0
	aC = m.G1
	aD = Fn2356(m, l3, l1+l2<<2, b+64, B, b+76, l2, z, aC+25320, B)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aD < B {
		goto w
	}
	if l2 != 0 {
		c = i
		goto e
	}
	if i != 0 {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 25320
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107899
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, s+107279, b+32)
	a = m.M
	goto b
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto i
t:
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
	aO = m.G5
	if k != aO {
		goto d
	}
	aP = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[47])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if Q == 0 {
		goto z
	}
	aR = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	e = aR
A:
	l = 375
	if e == 0 {
		h = l
		goto a
	}
	R = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[48])))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[49])))
	if S < 1 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aT != 44 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[49]))) = U
	f = *(*int32)(unsafe.Add(a, uint32(T+931204+U<<2)+1704))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(f))) = r
	aU = m.Env.PyObject_Init(m, f, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	j = f
B:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
C:
	aW = m.G2
	n = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[50])))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[51])))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[52])))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[53])))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54])))
	d = Fn2387(m, aX, aW+1109, aY, j, aZ, a0, a1)
	a = m.M
	if d == 0 {
		o = j
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = m.G13
	if a2 != a3 {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae <= 1073741823 {
		goto E
	}
	g = d
g:
	a4 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[46])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(a5)+76))
	if am == 0 {
		goto F
	}
	a6 = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, g)
	a = m.M
	an = a6
G:
	if 0 <= an {
		goto H
	}
	x = g
I:
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		h = l
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap == 0 {
		av = x
		goto o
	}
	h = l
	goto a
o:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	h = l
	goto a
J:
	if 1073741823 < C {
		h = l
		goto a
	}
	au = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		h = l
		goto a
	}
	av = d
	goto o
d:
	a8 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[46])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if at == 0 {
		goto K
	}
	ba = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	E = ba
L:
	if E != 0 {
		p = E
		goto u
	}
	h = 377
	goto a
z:
	aS = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	e = aS
	goto A
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
p:
	if 1073741823 < D {
		g = w
		goto g
	}
	ak = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		g = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = w
	goto g
D:
	aj = m.Env.PySequence_Tuple(m, d)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj == 0 {
		goto J
	}
	D = C
	w = aj
	goto p
E:
	ai = ae + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	D = ai
	w = d
	goto p
f:
	af = m.G1
	Fn2266(m, af+34888, 375, af+777)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	x = e
	goto I
l:
	aV = *(*int32)(unsafe.Add(a, uint32(v)+152))
	V = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if V != 0 {
		j = V
		goto B
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		o = W
		goto f
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	o = Y
	goto f
F:
	a7 = m.Env.PyObject_SetAttr(m, c, al, g)
	a = m.M
	an = a7
	goto G
K:
	bb = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	E = bb
	goto L
}
func Fn2545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, aR, b, d, aS, aT, L, aU, aV, aW, B, N, aX, O, u, P int32
	var Q, l, R, S, aY, aZ, f, T, U, a0, a1, a2, a3, V, W, X int32
	var Y, a4, a5, Z, aa, ab, n, ac, ad, a6, a7, e, ae, af, ag, a8 int32
	var a9, ah, ai, aj, ak, v, ba, al, bb, w, x, y, C, am, p, c int32
	var j, k, bc, bd, an, be, D, ao, E, ap, aq, F, G, ar, as, bf int32
	var bg, bh, at, au, H, av, z, aw, ax, o, ay, az, bi, bj, q, aA int32
	var aB, aC, aD, aE, aF, I, aG, aH, A, aI, aJ, aK, aL, bk, r, s int32
	var t, aM, aN, g, h, aO, aP, i, bl, aQ, bm, J int32
	K = 0
	aR = m.G0
	b = aR - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aS {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
		J = K
	}
k:
	m.G0 = b + 16
	return J
l:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = bm
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2464(m, l0)
	a = m.M
	goto l
a:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bl == 0 {
		goto d
	}
	aQ = m.G1
	Fn2552(m)
	a = m.M
	Fn2454(m, aQ+55623, i, aQ+1298)
	a = m.M
	goto d
b:
	if g == 0 {
		i = h
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		i = h
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		i = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = h
	goto a
g:
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		g = r
		h = s
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		g = r
		h = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	g = r
	h = s
	goto b
e:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		goto d
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = aL + 1
	goto d
c:
	k = p
B:
	if j != 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G11
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bc != bd {
		goto D
	}
	if an <= k {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(be+k<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if ao < 1073741824 {
		aq = ao
		F = D
		goto m
	}
	G = D
n:
	H = k + 1
	av = G
E:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = av
	if z == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ay + 1
F:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	q = m.Env.PyObject_VectorcallMethod(m, bj, b+4, int32(-2147483647), az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	aC = 28
	if q == 0 {
		g = c
		h = aC
		goto b
	}
	aD = Fn2551(m, l0, q, b+12)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if aD == 1 {
		goto q
	}
	if aD != 0 {
		g = c
		h = aC
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	k = H
	goto B
s:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto t
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if Z == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ac + 1
G:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	e = m.Env.PyObject_VectorcallMethod(m, a7, b+4, int32(-2147483647), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto u
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if e != 0 {
		goto H
	}
	i = 27
	goto a
A:
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Y
	if l2 == Y {
		goto I
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = a5
	c = X
	j = a4
	goto c
z:
	if l2 != 0 {
		goto J
	}
	i = 25
	goto a
y:
	aT = m.G5
	if l2 == aT {
		goto K
	}
	L = 19
	if l2 == 0 {
		i = L
		goto a
	}
	aU = m.G1
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+38944)
	a = m.M
	i = L
	goto a
K:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		O = B
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = aX
L:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	if Q != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	J = O
	goto k
J:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
M:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	f = m.Env.PyObject_VectorcallMethod(m, aZ, b+4, int32(-2147483647), S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto v
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if f == 0 {
		i = 26
		goto a
	}
	a0 = m.G26
	if f == a0 {
		goto w
	}
	a1 = m.G14
	if f == a1 {
		goto w
	}
	a2 = m.G5
	if f != a2 {
		goto N
	}
w:
	a3 = m.G26
	Z = base.B2i32(f == a3)
	goto s
N:
	V = 0
	W = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if V <= W {
		Z = W
		goto s
	}
	r = V
	s = 26
	t = f
	goto g
I:
	g = X
	h = 28
	goto b
H:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a8 = m.G11
	if ag == a8 {
		goto O
	}
	a9 = m.G13
	if ag != a9 {
		goto P
	}
O:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if ah <= 1073741823 {
		goto Q
	}
	p = 0
	c = e
	j = 0
	goto c
x:
	if 1073741823 < C {
		p = w
		c = x
		j = y
		goto c
	}
	am = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		p = w
		c = x
		j = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = w
	c = x
	j = y
	goto c
P:
	ak = 27
	v = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if v != 0 {
		goto R
	}
	r = 0
	s = ak
	t = e
	goto g
Q:
	ai = ah + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	aj = 0
	w = aj
	x = e
	y = aj
	C = ai
	goto x
R:
	ba = *(*int32)(unsafe.Add(a, uint32(v)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ba)+112))
	if al == 0 {
		r = v
		s = ak
		t = e
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	w = -1
	x = v
	y = al
	C = bb
	goto x
q:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto l
f:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
C:
	ar = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ar != 0 {
		H = k
		av = ar
		goto E
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto f
	}
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = Fn2478(m, as, bg)
	a = m.M
	if bh != 0 {
		goto S
	}
	g = c
	h = 27
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(F))) = aq + 1
	G = F
	goto n
D:
	if an <= k {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16+k<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ap {
		G = E
		goto n
	}
	aq = ap
	F = E
	goto m
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
	goto q
}
func Fn2557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aN, b, N, B, C, O, D, P, E, Q, aO, aP, R, aQ, l int32
	var S, F, T, aR, U, aS, V, G, aT, n, aU, aV, aW, o, W, X int32
	var p, Y, Z, q, aa, H, I, J, ab, aX, r, ac, K, aY, ad, aZ int32
	var ae, f, g, af, s, L, ag, a0, ah, ai, d, a1, h, a2, aj, ak int32
	var al, a3, a4, a5, t, am, an, u, ao, ap, aq, a6, ar, as, at, au int32
	var c, av, aw, ax, a7, v, a8, a9, ay, ba, w, az, aA, i, aB, aC int32
	var aD, aE, aF, aG, e, x, aH, aI, y, aJ, aK, z, aL, aM, j int32
	var bb, bc, A int64
	_, _, _, _ = aW, a1, a2, a5
	k = 0
	aN = m.G0
	b = aN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == k {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 38540
	a2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	aj = h + 7868
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 1 {
		goto x
	}
	ak = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	if l2 < 1 {
		goto z
	}
	al = h + 29282
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, h+107279, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn2454(m, aq+38524, 43, aq+1298)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		j = e
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		j = e
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = e
	goto c
o:
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	e = aG
	goto a
j:
	aB = m.G1
	Fn2454(m, aB+38524, 43, aB+1298)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		e = 0
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	aE = 0
	if aD != 0 {
		e = aE
		goto a
	}
	aF = i
	aG = aE
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < av {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = av + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
D:
	a7 = m.G2
	v = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[63])))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[64])))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[65])))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[66])))
	w = Fn2546(m, a8, a7+1231, a9, c, ay, ay, ba)
	a = m.M
	if w == 0 {
		i = c
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		e = w
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA == 0 {
		aF = c
		aG = w
		goto o
	}
	e = w
	goto a
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+152))
	ar = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, s, 0)
	a = m.M
	if ar != 0 {
		c = ar
		goto p
	}
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		i = as
		goto j
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	i = au
	goto j
d:
	af = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[61])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[62])))
	if ag < 1 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if a0 != 36 {
		goto q
	}
	ah = m.G1
	ai = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[62]))) = ai
	d = *(*int32)(unsafe.Add(a, uint32(ah+933028+ai<<2)+500))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(d))) = A
	a1 = m.Env.PyObject_Init(m, d, s)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
	goto p
k:
	switch l2 + -1 {
	case 0:
		H = 0
		I = k
		goto r
	case 1:
		Z = k
		goto s
	case 2:
		goto E
	default:
		goto u
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
l:
	aO = m.G1
	aP = Fn2544(m, l3, l1+l2<<2, b+64, b+80, l2, B, aO+38540)
	a = m.M
	if aP < 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R != 0 {
		F = R
		goto F
	}
	aQ = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[60])))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	F = l
F:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T != 0 {
		G = T
		goto H
	}
	aR = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < U {
		goto I
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = U + 1
I:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	G = V
H:
	if l2 != 0 {
		f = F
		g = G
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aT != 0 {
		f = F
		g = G
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 38540
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, n+107279, b+32)
	a = m.M
	goto e
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	goto l
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto m
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto n
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	if H != 0 {
		K = H
		goto N
	}
	aX = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[60])))
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	K = r
N:
	if I != 0 {
		f = K
		g = I
		goto d
	}
	aY = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ad {
		goto P
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ad + 1
P:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	f = K
	g = ae
	goto d
s:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	H = q
	I = Z
	goto r
E:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	Z = p
	goto s
v:
	aj = h + 8549
	goto w
x:
	ak = 1
	goto y
z:
	al = h + 107899
	goto A
}
func Fn2795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aG, b, P, n, Q, y, R, z, S, A, T, B, aH, aI, C int32
	var U, D, V, E, W, o, aJ, aK, aL, F, aM, aN, X, Y, G, H int32
	var aO, I, J, g, h, aP, aQ, aR, aS, Z, aa, p, K, L, N, ab int32
	var aT, ac, ad, c, aU, aV, ae, af, ag, ah, d, ai, aj, ak, aW, i int32
	var aX, aY, aZ, a0, a1, q, al, am, j, an, ao, ap, aq, ar, as, e int32
	var r, at, au, s, av, aw, t, ax, ay, k, u, a2, a3, a4, v, az int32
	var aA, w, aB, aC, x, aD, aE, aF, l int32
	var a5, a6, f int64
	_, _, _ = aL, aU, a4
	O = 0
	aG = m.G0
	b = aG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == O {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 4358
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+107279, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aF = m.G1
	Fn2591(m, aF+4335, 1021, aF+2886)
	a = m.M
	l = 0
d:
	m.G0 = b + 96
	return l
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 4358
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29282
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+107279, b+32)
	a = m.M
	goto b
u:
	k = h + 2
	goto a
v:
	k = h + 3
	goto a
w:
	k = l2 + H
	goto a
e:
	aa = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[69])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[70])))
	if ab < 1 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aT != 56 {
		goto o
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[70]))) = ad
	c = *(*int32)(unsafe.Add(a, uint32(ac+933620+ad<<2)+2520))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	aU = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
x:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
A:
	aW = m.G2
	i = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	q = Fn2760(m, aX, aW+1305, aY, d, aZ, a0, a1)
	a = m.M
	if q == 0 {
		j = d
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		e = q
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am == 0 {
		ar = d
		as = q
		goto p
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		l = e
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		l = e
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = e
	goto d
q:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto B
	}
	G = b + 80 + l2<<2
	H = 0
C:
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if aO == 0 {
		goto w
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto C
	}
	J = l2 + I
B:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 80 + J<<2
	h = J
D:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if aP == 0 {
		k = h
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aQ != 0 {
		goto E
	}
	k = h + 1
	goto a
r:
	F = 0
	aM = m.G1
	aN = Fn2694(m, l3, Q, b+64, F, b+80, l2, n, aM+4358, F)
	a = m.M
	if aN < F {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aH = m.G1
	aI = Fn2694(m, l3, Q, b+64, B, b+80, l2, n, aH+4358, B)
	a = m.M
	if aI < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aR = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aR == 0 {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aS == 0 {
		goto v
	}
	Z = h + 4
	if Z != 3 {
		g = g + 16
		h = Z
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	e = as
	goto f
i:
	an = m.G1
	Fn2591(m, an+4335, 1021, an+2886)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		e = 0
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	aq = 0
	if ap != 0 {
		e = aq
		goto f
	}
	ar = j
	as = aq
	goto p
o:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ae = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ae != 0 {
		d = ae
		goto x
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		j = af
		goto i
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	j = ah
	goto i
}
func Fn2814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aG, b, c, w, x, i, y, z, aH, t, u, A, B, C, aI int32
	var aJ, h, D, E, F, G, H, I, J, K, L, N, p, O, q, aK int32
	var aL, aM, f, aN, P, aO, Q, aP, aQ, d, R, aR, aS, g, S, e int32
	var T, U, aT, aU, aV, v, aW, aX, aY, aZ, a0, a1, V, W, a2, X int32
	var a3, a4, Y, a5, a6, a7, a8, Z, r, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, k, l, al, am, an, ao, ap, aq, ar, as, at, o int32
	var au, av, aw, ax, ay, az, aA, s, a9, ba, bb, aB, aC, aD, aE, aF int32
	var n int32
	var bc int64
	_, _ = aM, bb
	j = 0
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == j {
		n = j
		goto b
	}
	w = 1
	if w < l2 {
		goto x
	}
	x = w
y:
	i = m.Env.PyTuple_FromArray(m, l1+4, x+-1)
	a = m.M
	if i != 0 {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		n = j
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		aA = j
		goto i
	}
	n = j
b:
	m.G0 = b + 80
	return n
a:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aF = m.G1
	Fn2591(m, aF+77871, 1193, aF+2886)
	a = m.M
	n = j
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 77894
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107899
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, s+107279, b+32)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = aA
	goto b
z:
	aH = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto m
	}
	if l2 == 0 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
A:
	B = 1
	if l2 < B {
		goto C
	}
	C = B
D:
	aI = m.G1
	aJ = Fn2694(m, l3, l1+l2<<2, b+64, c, b+76, C, t, aI+77894, 1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aJ < 0 {
		goto E
	}
	if 0 < l2 {
		f = h
		goto c
	}
	D = (1 - l2) & 7
	if D == 0 {
		I = l2
		goto F
	}
	E = l2
	F = D
G:
	if h == 0 {
		goto l
	}
	G = E + 1
	H = F + -1
	if H != 0 {
		E = G
		F = H
		goto G
	}
	I = G
F:
	if uint32(l2+6) < 7 {
		f = h
		goto c
	}
	J = I + -1
H:
	if h == 0 {
		goto l
	}
	K = J + 8
	if K != 0 {
		J = K
		goto H
	}
	f = h
c:
	aN = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[77])))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if Q == 0 {
		goto I
	}
	aP = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, P)
	a = m.M
	d = aP
J:
	if d == 0 {
		goto d
	}
	R = 0
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[78])))
	g = m.Env.PyNumber_Add(m, aS, i)
	a = m.M
	if g != 0 {
		goto K
	}
	k = R
	l = 0
f:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if g == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if k == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if l == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	at = m.G1
	Fn2591(m, at+77871, 1194, at+2886)
	a = m.M
	o = 0
o:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		n = o
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		n = o
		goto b
	}
	aA = o
	goto i
x:
	x = l2
	goto y
m:
	if l2 < 1 {
		goto L
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		f = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	f = p
	goto c
C:
	C = l2
	goto D
E:
	if h == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 77894
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107899
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+107279, b)
	a = m.M
	goto a
I:
	aQ = m.Env.PyObject_GetAttr(m, f, P)
	a = m.M
	d = aQ
	goto J
K:
	S = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == S {
		k = R
		l = S
		goto f
	}
	T = 0
	U = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[79])))
	aU = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[80])))
	aV = m.Env.PyDict_SetItem(m, e, aT, aU)
	a = m.M
	if !(T <= aV) {
		k = T
		l = e
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(v)+84))
	aX = m.G10
	if v == aX {
		goto r
	}
	if aW&536870912 != 0 {
		goto r
	}
	aY = m.G10
	aZ = m.Env.PyType_IsSubtype(m, v, aY)
	a = m.M
	if aZ == 0 {
		goto M
	}
r:
	a0 = Fn2815(m, e, c)
	a = m.M
	V = a0
N:
	W = 0
	if V < W {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a2)+64))
	if X == 0 {
		goto O
	}
	a3 = m.G1
	a4 = m.Env.Py_EnterRecursiveCall(m, a3+14230)
	a = m.M
	if a4 != 0 {
		goto e
	}
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, d, g, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Y != 0 {
		r = Y
		goto s
	}
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 != 0 {
		goto e
	}
	a6 = m.G1
	a7 = m.G24
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+53532)
	a = m.M
e:
	k = e
	l = W
	goto f
M:
	a1 = Fn2816(m, e, c)
	a = m.M
	V = a1
	goto N
s:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto t
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto u
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto w
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		o = ai
		goto o
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	o = ak
	goto o
O:
	Z = m.Env.PyObject_Call(m, d, g, e)
	a = m.M
	if Z == 0 {
		goto e
	}
	r = Z
	goto s
}
func Fn2818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aG, b, c, w, x, i, y, z, aH, t, u, A, B, C, aI int32
	var aJ, h, D, E, F, G, H, I, J, K, L, N, p, O, q, aK int32
	var aL, aM, f, aN, P, aO, Q, aP, aQ, d, R, aR, aS, g, S, e int32
	var T, U, aT, aU, aV, v, aW, aX, aY, aZ, a0, a1, V, W, a2, X int32
	var a3, a4, Y, a5, a6, a7, a8, Z, r, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, k, l, al, am, an, ao, ap, aq, ar, as, at, o int32
	var au, av, aw, ax, ay, az, aA, s, a9, ba, bb, aB, aC, aD, aE, aF int32
	var n int32
	var bc int64
	_, _ = aM, bb
	j = 0
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == j {
		n = j
		goto b
	}
	w = 1
	if w < l2 {
		goto x
	}
	x = w
y:
	i = m.Env.PyTuple_FromArray(m, l1+4, x+-1)
	a = m.M
	if i != 0 {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		n = j
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		aA = j
		goto i
	}
	n = j
b:
	m.G0 = b + 80
	return n
a:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aF = m.G1
	Fn2591(m, aF+10928, 1199, aF+2886)
	a = m.M
	n = j
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 10951
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107899
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, s+107279, b+32)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = aA
	goto b
z:
	aH = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto m
	}
	if l2 == 0 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
A:
	B = 1
	if l2 < B {
		goto C
	}
	C = B
D:
	aI = m.G1
	aJ = Fn2694(m, l3, l1+l2<<2, b+64, c, b+76, C, t, aI+10951, 1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aJ < 0 {
		goto E
	}
	if 0 < l2 {
		f = h
		goto c
	}
	D = (1 - l2) & 7
	if D == 0 {
		I = l2
		goto F
	}
	E = l2
	F = D
G:
	if h == 0 {
		goto l
	}
	G = E + 1
	H = F + -1
	if H != 0 {
		E = G
		F = H
		goto G
	}
	I = G
F:
	if uint32(l2+6) < 7 {
		f = h
		goto c
	}
	J = I + -1
H:
	if h == 0 {
		goto l
	}
	K = J + 8
	if K != 0 {
		J = K
		goto H
	}
	f = h
c:
	aN = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[77])))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if Q == 0 {
		goto I
	}
	aP = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, P)
	a = m.M
	d = aP
J:
	if d == 0 {
		goto d
	}
	R = 0
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[81])))
	g = m.Env.PyNumber_Add(m, aS, i)
	a = m.M
	if g != 0 {
		goto K
	}
	k = R
	l = 0
f:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if g == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if k == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if l == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	at = m.G1
	Fn2591(m, at+10928, 1200, at+2886)
	a = m.M
	o = 0
o:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		n = o
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		n = o
		goto b
	}
	aA = o
	goto i
x:
	x = l2
	goto y
m:
	if l2 < 1 {
		goto L
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		f = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	f = p
	goto c
C:
	C = l2
	goto D
E:
	if h == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 10951
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107899
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+107279, b)
	a = m.M
	goto a
I:
	aQ = m.Env.PyObject_GetAttr(m, f, P)
	a = m.M
	d = aQ
	goto J
K:
	S = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == S {
		k = R
		l = S
		goto f
	}
	T = 0
	U = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[79])))
	aU = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[82])))
	aV = m.Env.PyDict_SetItem(m, e, aT, aU)
	a = m.M
	if !(T <= aV) {
		k = T
		l = e
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(v)+84))
	aX = m.G10
	if v == aX {
		goto r
	}
	if aW&536870912 != 0 {
		goto r
	}
	aY = m.G10
	aZ = m.Env.PyType_IsSubtype(m, v, aY)
	a = m.M
	if aZ == 0 {
		goto M
	}
r:
	a0 = Fn2815(m, e, c)
	a = m.M
	V = a0
N:
	W = 0
	if V < W {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a2)+64))
	if X == 0 {
		goto O
	}
	a3 = m.G1
	a4 = m.Env.Py_EnterRecursiveCall(m, a3+14230)
	a = m.M
	if a4 != 0 {
		goto e
	}
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, d, g, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Y != 0 {
		r = Y
		goto s
	}
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 != 0 {
		goto e
	}
	a6 = m.G1
	a7 = m.G24
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+53532)
	a = m.M
e:
	k = e
	l = W
	goto f
M:
	a1 = Fn2816(m, e, c)
	a = m.M
	V = a1
	goto N
s:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto t
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto u
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto w
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		o = ai
		goto o
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	o = ak
	goto o
O:
	Z = m.Env.PyObject_Call(m, d, g, e)
	a = m.M
	if Z == 0 {
		goto e
	}
	r = Z
	goto s
}
func Fn3178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, j, b, ah, ai, s, aj, ak, al, e, C, am, an, ao, k, ap int32
	var aq, D, E, l, n, F, G, H, ar, f, t, c, as, I, at, u int32
	var J, v, K, L, w, x, au, N, O, g, y, P, Q, av, aw, ax int32
	var h, R, S, T, U, V, W, z, X, Y, o, Z, aa, i, ay, az int32
	var ab, ac, A, p, ad, ae, d, q, aA, af, r, B int32
	_ = ao
	ag = m.G0
	j = ag - 16
	m.G0 = j
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ah {
	case 0:
		goto n
	case 1:
		goto o
	default:
		B = 0
	}
g:
	m.G0 = j + 16
	return B
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3072(m, l0)
	a = m.M
	B = r
	goto g
a:
	Fn3045(m, d)
	a = m.M
	q = 0
	Fn3045(m, q)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aA == q {
		r = q
		goto b
	}
	af = m.G1
	Fn3168(m)
	a = m.M
	Fn3061(m, af+37302, 168, af+1860)
	a = m.M
	r = q
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	if o == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = m.G33
	if ay != az {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		A = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
	A = i
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	B = A
	goto g
c:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		r = T
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	r = V
	goto b
k:
	P = m.T0[y].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if P != 0 {
		W = O
		z = g
		X = y
		Y = P
		goto h
	}
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		h = g
		goto c
	}
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = Fn3083(m, Q, aw)
	a = m.M
	if ax == 0 {
		d = g
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	h = g
	goto c
q:
	au = *(*int32)(unsafe.Add(a, uint32(l)+4))
	N = *(*int32)(unsafe.Add(a, uint32(au)+112))
	if N == 0 {
		d = l
		goto a
	}
	O = -1
	g = l
	y = N
	goto k
f:
	as = m.G11
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != as {
		goto r
	}
	if I <= f {
		h = c
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(at+f<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if J < 1073741824 {
		L = J
		w = u
		goto l
	}
	x = u
m:
	W = f + 1
	z = c
	X = 0
	Y = x
	goto h
o:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	if l2 == F {
		d = n
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if H != 0 {
		O = G
		g = n
		y = H
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = G
	t = ar
	c = n
	goto f
n:
	ai = m.G5
	if l2 == ai {
		goto s
	}
	s = 0
	if l2 == s {
		d = s
		goto a
	}
	aj = m.G1
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.Env.PyErr_SetString(m, al, aj+38944)
	a = m.M
	d = s
	goto a
s:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		C = m.G1
		*(*int32)(unsafe.Add(a, uint32(j))) = C + 99089
		am = m.G43
		an = *(*int32)(unsafe.Add(a, uint32(am)))
		ao = m.Env.PyErr_Format(m, an, C+10711, j)
		a = m.M
		d = 0
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = m.G11
	if k == ap {
		goto t
	}
	aq = m.G13
	if k != aq {
		goto u
	}
t:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		f = D
		t = k
		c = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
	f = D
	t = k
	c = e
	goto f
u:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l != 0 {
		goto q
	}
	d = 0
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
	x = w
	goto m
r:
	if I <= f {
		h = c
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+f<<2+16)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		x = v
		goto m
	}
	L = K
	w = v
	goto l
p:
	ac = m.Env.PyObject_Str(m, i)
	a = m.M
	if ac == 0 {
		d = z
		goto a
	}
	A = ac
	goto i
}
func Fn3674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aX, c, aY, k, l, F, aZ, a0, a1, G, a2, a3, H, I, u, a4 int32
	var J, b, w, K, f, a5, a6, L, a7, x, N, y, O, z, P, A int32
	var Q, R, a8, a9, ba, S, T, U, V, W, X, Y, v, Z, aa, ab int32
	var bb, B, bc, s, ac, ad, bd, be, bf, ae, d, bg, bh, af, bi, bj int32
	var bk, ag, bl, bm, C, D, ah, ai, aj, ak, n, al, g, am, bn, bo int32
	var bp, bq, h, an, e, ao, ap, aq, ar, as, at, au, av, aw, br, bs int32
	var bt, bu, ax, ay, az, aA, aB, bv, aC, bw, aD, bx, aE, by, bz, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, o, p, q, t, r, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, i, E, bA, aV, j, aW int32
	_, _ = a1, bk
	aX = m.G0
	c = aX - 32
	m.G0 = c
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aY != 0 {
		aW = 0
		goto w
	}
	if l2 != 0 {
		goto x
	}
	i = 266
a:
	E = 0
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bA == E {
		j = E
		goto b
	}
	aV = m.G1
	Fn3678(m)
	a = m.M
	Fn3552(m, aV+37302, i, aV+3459)
	a = m.M
	j = E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3565(m, l0)
	a = m.M
	aW = j
w:
	m.G0 = c + 32
	return aW
x:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 0 {
		F = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = F + 99089
		aZ = m.G43
		a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
		a1 = m.Env.PyErr_Format(m, a0, F+10711, c)
		a = m.M
		i = 267
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a2 = m.G11
	if G == a2 {
		goto y
	}
	a3 = m.G13
	if G != a3 {
		goto z
	}
y:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		I = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H + 1
	I = 0
A:
	b = l
	w = I
	K = 0
B:
	f = K
C:
	if w != 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a6 = m.G11
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a5 != a6 {
		goto E
	}
	if L <= f {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(a7+f<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if N < 1073741824 {
		z = x
		P = N
		goto h
	}
	A = x
i:
	X = A
	Y = f + 1
F:
	v = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = X
	if v == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
d:
	ab = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[83])))
	B = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[84])))
	bc = *(*int32)(unsafe.Add(a, uint32(B)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bb, B, bc)
	a = m.M
	if s == 0 {
		goto G
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		d = s
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ac + 1
	d = s
j:
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if bh != 0 {
		goto H
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af + 22228
	bi = m.G17
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, af+68239, c+16)
	a = m.M
	ag = 0
	o = d
	p = ag
	q = 266
	t = b
	r = ag
k:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if p == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	if r == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	if o == 0 {
		i = q
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		i = q
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		i = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = q
	goto a
m:
	o = 0
	p = aJ
	q = aK
	t = aL
	r = aM
	goto k
n:
	aI = 0
	aJ = aI
	aK = aG
	aL = aH
	aM = aI
	goto m
o:
	aG = 267
	aH = aF
	goto n
z:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if u == 0 {
		i = 267
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	J = *(*int32)(unsafe.Add(a, uint32(a4)+112))
	if J == 0 {
		aF = u
		goto o
	}
	b = u
	w = J
	K = -1
	goto B
p:
	aG = 266
	aH = b
	goto n
I:
	bv = m.G26
	aC = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aC {
		goto J
	}
	bw = m.G26
	*(*int32)(unsafe.Add(a, uint32(bw))) = aC + 1
J:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	bx = m.G26
	if 1073741823 < aD {
		j = bx
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	by = m.G26
	if aE != 0 {
		j = by
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	bz = m.G26
	j = bz
	goto b
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto q
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	U = m.G14
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		j = U
		goto b
	}
	W = m.G14
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	j = W
	goto b
D:
	Q = m.T0[w].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if Q != 0 {
		X = Q
		Y = f
		goto F
	}
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto c
	}
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = Fn3576(m, R, a9)
	a = m.M
	if ba == 0 {
		aF = b
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
	A = z
	goto i
E:
	if L <= f {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		A = y
		goto i
	}
	z = y
	P = O
	goto h
G:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto K
	}
	bd = m.G20
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ad, be)
	a = m.M
	if bf == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	ae = Fn3555(m, B)
	a = m.M
	if ae == 0 {
		goto p
	}
	d = ae
	goto j
H:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G32
	if bl == bm {
		goto L
	}
	n = d
	al = -2147483647
	g = 0
	am = c + 24
M:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	bn = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bp
	bq = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[85])))
	if h == 0 {
		av = n
		aw = g
		goto N
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = an + 1
O:
	e = m.Env.PyObject_Vectorcall(m, n, am, al, h)
	a = m.M
	if g == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if e != 0 {
		goto P
	}
	au = 0
	av = au
	aw = au
N:
	o = av
	p = 0
	q = 266
	t = b
	r = aw
	goto k
L:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ah + 1
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ai + 1
R:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	n = C
	al = 2
	g = D
	am = c + 20
	goto M
P:
	br = m.G26
	if e == br {
		goto u
	}
	bs = m.G14
	if e == bs {
		goto u
	}
	bt = m.G5
	if e != bt {
		goto S
	}
u:
	bu = m.G26
	az = base.B2i32(e == bu)
T:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if az == 0 {
		f = Y
		goto C
	}
	goto I
S:
	ax = 0
	ay = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ax <= ay {
		az = ay
		goto T
	}
	aJ = e
	aK = 266
	aL = b
	aM = ax
	goto m
}
func Fn5005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, as, b, at, y, z, F, au, av, j, t, aw, ax, ay, u, G int32
	var d, H, az, A, aA, p, I, v, aB, aC, aD, J, K, L, aE, aF int32
	var aG, N, k, O, P, Q, R, S, T, aH, U, aI, V, aJ, aK, e int32
	var B, aL, q, aM, aN, aO, C, aP, aQ, aR, aS, aT, aU, aV, aW, W int32
	var X, c, Y, Z, aX, aY, aZ, a0, aa, ab, ac, l, ad, a1, ae, a2 int32
	var af, a3, a4, f, a5, ag, a6, ah, a7, a8, a9, ba, ai, bb, bc, bd int32
	var aj, ak, g, al, am, r, D, an, n, o, ao, be, w, x, h, i int32
	var ap, aq, ar, s int32
	var bf int64
	var bg float64
	_, _ = ay, aD
	E = 0
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	at = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == E {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 7691
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107899
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, v+107279, b)
	a = m.M
c:
	ar = m.G1
	Fn4659(m, ar+7664, 944, ar+1823)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
a:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		s = i
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		s = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	s = i
	goto d
g:
	if w == 0 {
		s = x
		goto d
	}
	h = w
	i = x
	goto a
b:
	Fn4616(m, n)
	a = m.M
	Fn4616(m, o)
	a = m.M
	ao = m.G1
	Fn4659(m, ao+7664, 946, ao+1823)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(b)+76))
	w = be
	x = 0
	goto g
m:
	an = 0
	n = an
	o = an
	goto b
h:
	O = m.Env.PyObject_IsInstance(m, d, k)
	a = m.M
	if O != -1 {
		goto v
	}
	n = k
	o = 0
	goto b
w:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto x
	}
	aE = m.G20
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, L, aF)
	a = m.M
	if aG == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	N = Fn4666(m, A)
	a = m.M
	if N == 0 {
		goto m
	}
	k = N
	goto h
y:
	if j == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
i:
	H = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[87])))
	A = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[88])))
	aA = *(*int32)(unsafe.Add(a, uint32(A)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, az, A, aA)
	a = m.M
	if p == 0 {
		goto w
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < I {
		k = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = I + 1
	k = p
	goto h
k:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	d = u
	goto i
l:
	au = m.G1
	av = Fn4926(m, l3, l1+l2<<2, b+64, b+76, l2, y, au+7691)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av < 0 {
		goto y
	}
	if l2 != 0 {
		d = j
		goto i
	}
	if j != 0 {
		d = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 7691
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107899
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, t+107279, b+32)
	a = m.M
	goto c
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto l
v:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if O != 0 {
		goto B
	}
	R = m.G14
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		w = d
		x = R
		goto g
	}
	T = m.G14
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	w = d
	x = T
	goto g
B:
	aH = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[89])))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if V == 0 {
		goto C
	}
	aJ = m.T0[V].(func(*base.Module, int32, int32) int32)(m, d, U)
	a = m.M
	e = aJ
D:
	B = 0
	if e != 0 {
		goto E
	}
	n = 0
	o = B
	goto b
C:
	aK = m.Env.PyObject_GetAttr(m, d, U)
	a = m.M
	e = aK
	goto D
E:
	aL = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[90])))
	aM = m.G5
	if q != aM {
		goto F
	}
	aN = m.G5
	aO = m.G26
	if e != aN {
		goto e
	}
	c = aO
f:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aX = m.G26
	if c == aX {
		goto p
	}
	aY = m.G14
	if c == aY {
		goto p
	}
	aZ = m.G5
	if c != aZ {
		goto G
	}
p:
	a0 = m.G26
	ac = base.B2i32(c == a0)
H:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac == 0 {
		goto I
	}
	if 1073741823 < l {
		goto q
	}
	ad = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	a1 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[91])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if af == 0 {
		goto J
	}
	a3 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, d, ae)
	a = m.M
	f = a3
K:
	if f != 0 {
		goto L
	}
	n = 0
	o = B
	goto b
e:
	X = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if X == 0 {
		n = e
		o = B
		goto b
	}
	c = X
	goto f
F:
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aP = m.G25
	if C == aP {
		goto e
	}
	aQ = m.G27
	if C != aQ {
		goto M
	}
	aR = m.G26
	if e == q {
		c = aR
		goto f
	}
	goto e
M:
	aS = m.G33
	if C != aS {
		goto e
	}
	aT = m.G26
	if e == q {
		c = aT
		goto f
	}
	aU = m.G14
	aV = m.G26
	aW = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	if aW != 0 {
		goto N
	}
	W = aU
O:
	c = W
	goto f
N:
	W = aV
	goto O
G:
	aa = 0
	ab = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aa <= ab {
		ac = ab
		goto H
	}
	n = aa
	o = c
	goto b
r:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	h = d
	i = D
	goto a
L:
	a5 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[92])))
	a6 = m.G26
	if f == ag {
		g = a6
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G27
	if ah != a7 {
		goto P
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	a9 = m.G14
	ba = m.G26
	if a8&1 != 0 {
		goto Q
	}
	ai = a9
R:
	g = ai
j:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		h = d
		i = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	if r == 1073741823 {
		h = d
		i = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		h = d
		i = g
		goto a
	}
	D = g
	goto r
I:
	if 1073741823 < l {
		h = d
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
	if l == 1073741823 {
		h = d
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		D = c
		goto r
	}
	h = d
	i = c
	goto a
J:
	a4 = m.Env.PyObject_GetAttr(m, d, ae)
	a = m.M
	f = a4
	goto K
P:
	bb = m.G25
	if ah != bb {
		goto S
	}
	bg = *(*float64)(unsafe.Add(a, uint32(f)+8))
	bc = m.G14
	bd = m.G26
	if base.F64_eq(bg, float64(0)) != 0 {
		goto T
	}
	aj = bc
U:
	g = aj
	goto j
Q:
	ai = ba
	goto R
S:
	ak = m.Env.PyObject_RichCompare(m, f, ag, int32(2))
	a = m.M
	if ak != 0 {
		g = ak
		goto j
	}
	n = 0
	o = f
	goto b
T:
	aj = bd
	goto U
}
func Fn5035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aF, b, N, l, O, y, P, z, Q, A, R, aG, aH, B, S int32
	var C, T, D, U, n, aI, aJ, aK, aL, aM, V, W, E, F, aN, G int32
	var H, f, g, aO, aP, aQ, aR, X, Y, o, I, J, K, Z, aS, aa int32
	var ab, c, aT, aU, ac, ad, ae, af, d, ag, ah, ai, aV, p, aW, aX int32
	var aj, aY, q, ak, al, i, am, an, ao, ap, aq, ar, e, r, as, at int32
	var s, au, av, t, aw, ax, j, u, aZ, a0, a1, v, ay, az, w, aA int32
	var aB, x, aC, aD, aE, k int32
	var a2, a3, h int64
	_, _, _ = aK, aT, a1
	L = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	if l3 == L {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 53923
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, n+107279, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aE = m.G1
	Fn4659(m, aE+53896, 1283, aE+1823)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 53923
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29282
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, u+107279, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + F
	goto a
e:
	Y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[95])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[96])))
	if Z < 1 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aS != 48 {
		goto o
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[96]))) = ab
	c = *(*int32)(unsafe.Add(a, uint32(aa+950452+ab<<2)+uint32(_consts[97])))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	aT = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
x:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = J
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = I
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
A:
	aV = m.G2
	p = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98])))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[100])))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[101])))
	q = Fn4943(m, aW, aV+2565, aX, d, aj, aj, aY)
	a = m.M
	if q == 0 {
		i = d
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		e = q
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al == 0 {
		aq = d
		ar = q
		goto p
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		k = e
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		k = e
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = e
	goto d
q:
	V = 3
	W = l2 & V
	if W == V {
		H = l2
		goto B
	}
	E = b + 80 + l2<<2
	F = 0
C:
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if aN == 0 {
		goto w
	}
	G = F + 1
	if W^G != 3 {
		E = E + 4
		F = G
		goto C
	}
	H = l2 + G
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + H<<2
	g = H
D:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		j = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aP != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	aL = m.G1
	aM = Fn4926(m, l3, O, b+64, b+80, l2, l, aL+53923)
	a = m.M
	if aM < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aG = m.G1
	aH = Fn4926(m, l3, O, b+64, b+80, l2, l, aG+53923)
	a = m.M
	if aH < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aQ == 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aR == 0 {
		goto v
	}
	X = g + 4
	if X != 3 {
		f = f + 16
		g = X
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	e = ar
	goto f
i:
	am = m.G1
	Fn4659(m, am+53896, 1283, am+1823)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		e = 0
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	ap = 0
	if ao != 0 {
		e = ap
		goto f
	}
	aq = i
	ar = ap
	goto p
o:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ac = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ac != 0 {
		d = ac
		goto x
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto i
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto i
}
func Fn6617(m *base.Module, l0 int32) {
	a := m.M
	var aJ, aK, aL, aM, aN, aO, aP, b, E, F, c, G, H, d, I, J int32
	var e, K, L, f, N, O, g, P, Q, h, R, S, i, T, U, j int32
	var V, W, k, X, Y, l, Z, aa, n, ab, ac, o, ad, ae, p, af int32
	var ag, q, ah, ai, r, aj, ak, s, al, am, t, an, ao, u, ap, aq int32
	var v, ar, as, w, at, au, x, av, aw, y, ax, ay, z, az, aA, A int32
	var aB, aC, B, aD, aE, C, aF, aG, aQ, aH, D, aR, aI, aS int32
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+196))
	if aK == 0 {
		goto a
	}
	aL = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aL != 0 {
		goto a
	}
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	if aO != aM+3494 {
		goto a
	}
	aP = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aP != 0 {
		goto C
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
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
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto i
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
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
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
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
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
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
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aw
	if aw != 0 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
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
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aD {
		goto A
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	if aE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	aQ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[102])))
	if 7 < D {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if aR != 116 {
		goto D
	}
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[102]))) = D + 1
	*(*int32)(unsafe.Add(a, uint32(aI+965924+D<<2)+uint32(_consts[103]))) = l0
	return
C:
	return
D:
	aS = *(*int32)(unsafe.Add(a, uint32(aH)+160))
	m.T0[aS].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto C
}
func Fn6686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, H, aB, p, I, x, J, y, K, z, aC, aD, A, L, B int32
	var N, q, aE, aF, aG, C, aH, aI, O, D, E, P, aJ, Q, R, F int32
	var i, j, aK, aL, aM, aN, S, aO, T, d, c, aP, U, aQ, aR, aS int32
	var aT, V, G, aU, aV, aW, aX, W, aY, X, aZ, a0, e, a1, Y, a2 int32
	var Z, a3, a4, aa, ab, ac, a5, a6, a7, a8, ad, a9, ae, ba, bb, f int32
	var bc, af, bd, ag, be, bf, ah, ai, aj, ak, al, am, r, s, an, ao int32
	var g, ap, aq, k, l, ar, as, h, t, at, au, n, u, bg, bh, bi int32
	var v, av, aw, w, ax, ay, az, o int32
	var bj int64
	_, _ = aG, bi
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	bj = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto k
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto l
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29282
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+107279, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	az = m.G1
	Fn6255(m, az+86216, 143, az+2714)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29282
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+107279, b+32)
	a = m.M
	goto c
s:
	n = i + 2
	goto b
t:
	n = i + 3
	goto b
f:
	aO = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[106])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	if U == 0 {
		goto u
	}
	aQ = m.G14
	aR = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, aQ)
	a = m.M
	V = aR
v:
	G = 0
	if G <= V {
		goto w
	}
	g = 144
a:
	ap = m.G1
	Fn6255(m, ap+86216, g, ap+2714)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq == 0 {
		h = G
		goto j
	}
	k = G
	l = aq
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		h = k
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		h = k
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = k
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = h
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		o = h
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		o = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = h
	goto e
n:
	O = (2 - l2) & 3
	if O == 0 {
		F = l2
		goto x
	}
	D = l2
	E = b + 72 + l2<<2
	P = O
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if aJ == 0 {
		n = D
		goto b
	}
	Q = D + 1
	R = P + -1
	if R != 0 {
		D = Q
		E = E + 4
		P = R
		goto y
	}
	F = Q
x:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = F
	j = b + 72 + F<<2
z:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if aK == 0 {
		n = i
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aL != 0 {
		goto A
	}
	n = i + 1
	goto b
p:
	C = 0
	aH = m.G1
	aI = Fn6687(m, l3, I, b+56, C, b+72, l2, p, aH+87756, C)
	a = m.M
	if aI < C {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aC = m.G1
	aD = Fn6687(m, l3, I, b+56, z, b+72, l2, p, aC+87756, z)
	a = m.M
	if aD < z {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto l
A:
	aM = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aM == 0 {
		goto s
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aN == 0 {
		goto t
	}
	S = i + 4
	if S != 2 {
		i = S
		j = j + 16
		goto z
	}
	goto f
u:
	aS = m.G14
	aT = m.Env.PyObject_SetAttr(m, c, T, aS)
	a = m.M
	V = aT
	goto v
w:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[107])))
	aW = m.Env.PyObject_HasAttrWithError(m, d, aV)
	a = m.M
	switch aW + 1 {
	case 0:
		g = 146
		goto a
	case 1:
		goto g
	default:
	}
	aX = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[107])))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if X == 0 {
		goto F
	}
	aZ = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	e = aZ
G:
	if e != 0 {
		goto H
	}
	g = 147
	goto a
o:
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		g = r
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		g = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = r
	goto a
g:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[108])))
	a7 = m.Env.PyObject_HasAttrWithError(m, d, a6)
	a = m.M
	switch a7 + 1 {
	case 0:
		g = 148
		goto a
	case 1:
		goto h
	default:
	}
	a8 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[108])))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ae == 0 {
		goto I
	}
	ba = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, d, ad)
	a = m.M
	f = ba
J:
	if f != 0 {
		goto K
	}
	g = 149
	goto a
F:
	a0 = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	e = a0
	goto G
H:
	a1 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[107])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a2)+76))
	if Z == 0 {
		goto L
	}
	a3 = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, c, Y, e)
	a = m.M
	aa = a3
M:
	if 0 <= aa {
		goto N
	}
	r = 147
	s = e
	goto o
L:
	a4 = m.Env.PyObject_SetAttr(m, c, Y, e)
	a = m.M
	aa = a4
	goto M
N:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto g
h:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		k = ak
		l = c
		goto m
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	k = am
	l = c
	goto m
I:
	bb = m.Env.PyObject_GetAttr(m, d, ad)
	a = m.M
	f = bb
	goto J
K:
	bc = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[108])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bd)+76))
	if ag == 0 {
		goto O
	}
	be = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, c, af, f)
	a = m.M
	ah = be
P:
	if 0 <= ah {
		goto Q
	}
	r = 149
	s = f
	goto o
O:
	bf = m.Env.PyObject_SetAttr(m, c, af, f)
	a = m.M
	ah = bf
	goto P
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto h
}
func Fn6894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aG, b, P, n, Q, y, R, z, S, A, T, B, aH, aI, C int32
	var U, D, V, E, W, o, aJ, aK, aL, F, aM, aN, X, Y, G, H int32
	var aO, I, J, f, g, aP, aQ, aR, aS, Z, aa, p, K, L, N, ab int32
	var aT, ac, ad, c, aU, aV, ae, af, ag, ah, d, ai, aj, ak, aW, h int32
	var aX, aY, aZ, a0, a1, q, al, am, i, an, ao, ap, aq, ar, as, e int32
	var r, at, au, s, av, aw, t, ax, ay, j, u, a2, a3, a4, v, az int32
	var aA, w, aB, aC, x, aD, aE, aF, k int32
	var a5, a6, l int64
	_, _, _ = aL, aU, a4
	O = 0
	aG = m.G0
	b = aG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == O {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 66021
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+107279, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aF = m.G1
	Fn6255(m, aF+65984, 2319, aF+2714)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 66021
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29282
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+107279, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + H
	goto a
e:
	aa = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[111])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[112])))
	if ab < 1 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aT != 44 {
		goto o
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[112]))) = ad
	c = *(*int32)(unsafe.Add(a, uint32(ac+965924+ad<<2)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	aU = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
x:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
A:
	aW = m.G2
	h = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	q = Fn6695(m, aX, aW+3536, aY, d, aZ, a0, a1)
	a = m.M
	if q == 0 {
		i = d
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		e = q
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am == 0 {
		ar = d
		as = q
		goto p
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		k = e
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		k = e
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = e
	goto d
q:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto B
	}
	G = b + 80 + l2<<2
	H = 0
C:
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if aO == 0 {
		goto w
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto C
	}
	J = l2 + I
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + J<<2
	g = J
D:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP == 0 {
		j = g
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aQ != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	F = 0
	aM = m.G1
	aN = Fn6687(m, l3, Q, b+64, F, b+80, l2, n, aM+66021, F)
	a = m.M
	if aN < F {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aH = m.G1
	aI = Fn6687(m, l3, Q, b+64, B, b+80, l2, n, aH+66021, B)
	a = m.M
	if aI < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aR = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aR == 0 {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aS == 0 {
		goto v
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	e = as
	goto f
i:
	an = m.G1
	Fn6255(m, an+65984, 2319, an+2714)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		e = 0
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	aq = 0
	if ap != 0 {
		e = aq
		goto f
	}
	ar = i
	as = aq
	goto p
o:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ae = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ae != 0 {
		d = ae
		goto x
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		i = af
		goto i
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	i = ah
	goto i
}
func Fn7267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aC, b, aD, y, z, G, aE, aF, g, u, aG, aH, aI, v, H int32
	var e, I, aJ, A, aK, p, J, w, aL, aM, aN, K, L, N, aO, aP int32
	var aQ, O, P, c, Q, aR, B, aS, q, R, S, aT, aU, aV, T, f int32
	var U, C, aW, aX, j, V, W, aY, aZ, D, E, X, Y, Z, aa, k int32
	var ab, d, ac, ad, a0, h, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, l, r, n, o, at, au, av, aw, ax, ay, i int32
	var az, s, x, aA, aB, t int32
	var a1 int64
	_, _ = aI, aN
	F = 0
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	aD = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	if l3 == F {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 39587
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107899
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, w+107279, b)
	a = m.M
b:
	P = m.G1
	Fn7155(m, P+39496, 87, P+2472)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		t = s
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		t = s
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	t = s
	goto c
a:
	az = m.G1
	Fn7155(m, az+39496, i, az+2472)
	a = m.M
	s = 0
	goto k
d:
	Q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[120])))
	B = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[122])))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aR, B, aS)
	a = m.M
	if q == 0 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		f = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = R + 1
	f = q
l:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
z:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	j = m.Env.PyObject_VectorcallMethod(m, aX, b+64, int32(-2147483647), C)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if j != 0 {
		goto A
	}
	l = f
	r = c
	n = 91
	o = C
n:
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if l == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if o == 0 {
		i = n
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		i = n
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		i = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = n
	goto a
B:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto p
	}
	aO = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, N, aP)
	a = m.M
	if aQ != 0 {
		goto C
	}
	i = 88
	goto a
D:
	if g == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
f:
	I = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[120])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[121])))
	aK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, A, aK)
	a = m.M
	if p == 0 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < J {
		c = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = J + 1
	c = p
	goto d
i:
	if l2 != 1 {
		goto x
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	e = v
	goto f
j:
	aE = m.G1
	aF = Fn7261(m, l3, l1+l2<<2, b+64, b+60, l2, y, aE+39587)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF < 0 {
		goto D
	}
	if l2 != 0 {
		e = g
		goto f
	}
	if g != 0 {
		e = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 39587
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107899
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, u+107279, b+32)
	a = m.M
	goto b
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto j
p:
	O = Fn7158(m, A)
	a = m.M
	if O != 0 {
		c = O
		goto d
	}
	i = 88
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
q:
	as = 0
	l = as
	r = c
	n = 89
	o = as
	goto n
y:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto G
	}
	aT = m.G20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, S, aU)
	a = m.M
	if aV == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	T = Fn7158(m, B)
	a = m.M
	if T == 0 {
		goto q
	}
	f = T
	goto l
A:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = m.G32
	if aY == aZ {
		goto H
	}
	k = c
	ab = b + 64 | 4
	d = 0
	ac = -2147483648
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	ad = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	h = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[125])))
	if h == 0 {
		goto J
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + 1
K:
	af = m.Env.PyObject_Vectorcall(m, k, ab, ac, h)
	a = m.M
	if d == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if af != 0 {
		s = af
		goto k
	}
	i = 88
	goto a
H:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
L:
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
M:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto v
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	k = D
	ab = b + 64
	d = E
	ac = 1
	goto I
J:
	if d == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	l = f
	r = k
	n = 88
	o = j
	goto n
}
func Fn7551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, J, aE, n, K, A, L, B, N, aF, aG, C, O, D, P int32
	var o, aH, aI, aJ, aK, aL, Q, E, F, R, aM, S, T, G, f, g int32
	var aN, aO, aP, aQ, U, V, p, H, I, W, aR, X, Y, h, aS, aT int32
	var Z, aa, ab, ac, d, ad, ae, i, q, r, s, t, aU, c, aV, af int32
	var u, ag, ah, ai, aj, ak, al, j, am, an, ao, ap, aq, ar, e, v int32
	var as, at, w, au, av, k, x, aW, aX, aY, y, aw, ax, z, ay, az int32
	var aA, l int32
	var aZ, aB, aC int64
	_, _, _ = aJ, aS, aY
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aZ = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 95387
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, o+107279, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto g
	}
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
	aA = m.G1
	Fn7457(m, aA+94570, 87, aA+2538)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 95387
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29282
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, x+107279, b+32)
	a = m.M
	goto b
v:
	k = f + 2
	goto a
w:
	k = f + 3
	goto a
e:
	V = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[128])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[129])))
	if W < 1 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aR != 20 {
		goto l
	}
	X = m.G1
	Y = W + -1
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[129]))) = Y
	h = *(*int32)(unsafe.Add(a, uint32(X+978388+Y<<2)+432))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(h))) = aB
	aS = m.Env.PyObject_Init(m, h, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	d = h
x:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
z:
	i = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133])))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	c = m.Env.X_PyObject_GC_New(m, aU)
	a = m.M
	if c == 0 {
		j = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aV = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aV + 4269
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 1
A:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	if r == u {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	if s == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	if q == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai + 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	if t == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		e = c
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al == 0 {
		aq = d
		ar = c
		goto q
	}
	e = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		l = e
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		l = e
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = e
	goto d
r:
	Q = (2 - l2) & 3
	if Q == 0 {
		G = l2
		goto B
	}
	E = l2
	F = b + 72 + l2<<2
	R = Q
C:
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if aM == 0 {
		k = E
		goto a
	}
	S = E + 1
	T = R + -1
	if T != 0 {
		E = S
		F = F + 4
		R = T
		goto C
	}
	G = S
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = G
	g = b + 72 + G<<2
D:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if aN == 0 {
		k = f
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aO != 0 {
		goto E
	}
	k = f + 1
	goto a
s:
	aK = m.G1
	aL = Fn7545(m, l3, K, b+56, b+72, l2, n, aK+95387)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto r
j:
	if l2 != 2 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto e
k:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aF = m.G1
	aG = Fn7545(m, l3, K, b+56, b+72, l2, n, aF+95387)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto r
t:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto k
E:
	aP = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aP == 0 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aQ == 0 {
		goto w
	}
	U = f + 4
	if U != 2 {
		f = U
		g = g + 16
		goto D
	}
	goto e
q:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	e = ar
	goto f
h:
	am = m.G1
	Fn7457(m, am+94570, 87, am+2538)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		e = 0
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	ap = 0
	if ao != 0 {
		e = ap
		goto f
	}
	aq = j
	ar = ap
	goto q
l:
	aT = *(*int32)(unsafe.Add(a, uint32(p)+152))
	Z = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if Z != 0 {
		d = Z
		goto x
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		j = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	j = ac
	goto h
}
func Fn8459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, d, aE, g, aF, z, aG, aH, aI, t, A, aJ, aK, B, aL, aM int32
	var aN, h, C, D, aO, aP, e, E, F, n, aQ, aR, aS, aT, G, H int32
	var I, J, aU, K, u, aV, L, aW, aX, f, j, aY, N, aZ, O, a0 int32
	var a1, P, a2, a3, a4, a5, Q, R, b, S, T, a6, a7, a8, a9, U int32
	var V, k, W, v, X, ba, l, Y, o, Z, aa, bb, p, bc, bd, ab int32
	var q, w, ac, be, bf, bg, ad, bh, ae, x, af, bi, bj, bk, ag, bl int32
	var ah, ai, i, aj, ak, bm, bn, r, al, y, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, c, bo, aA, aB, s, aC int32
	_, _ = bg, bk
	aD = m.G0
	d = aD - 32
	m.G0 = d
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aE != 0 {
		aC = 0
		goto p
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = m.G5
	if l2 == aF {
		goto q
	}
	z = 219
	if l2 == 0 {
		c = z
		goto a
	}
	aG = m.G1
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	m.Env.PyErr_SetString(m, aI, aG+68829)
	a = m.M
	c = z
a:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bo != 0 {
		goto r
	}
	s = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8178(m, l0)
	a = m.M
	aC = s
p:
	m.G0 = d + 32
	return aC
q:
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	A = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aJ = m.G9
	aK = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[135])))
	if A == aJ {
		goto s
	}
	aL = m.G10
	if A != aL {
		goto t
	}
s:
	aM = Fn8438(m, t, B)
	a = m.M
	h = aM
u:
	if h != 0 {
		goto v
	}
	c = 221
	goto a
t:
	aN = m.Env.PyObject_GetItem(m, t, B)
	a = m.M
	h = aN
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
w:
	D = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	e = m.Env.PyObject_VectorcallMethod(m, aP, d+24, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto g
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	n = 222
	if e == 0 {
		c = n
		goto a
	}
	aQ = m.G26
	if e == aQ {
		goto h
	}
	aR = m.G14
	if e == aR {
		goto h
	}
	aS = m.G5
	if e != aS {
		goto x
	}
h:
	aT = m.G26
	H = base.B2i32(e == aT)
y:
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
	if H == 0 {
		goto b
	}
	aU = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[138])))
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if L == 0 {
		goto z
	}
	aW = m.T0[L].(func(*base.Module, int32, int32) int32)(m, u, K)
	a = m.M
	f = aW
A:
	j = 223
	if f == 0 {
		c = j
		goto a
	}
	aY = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[139])))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aZ)+64))
	if O == 0 {
		goto B
	}
	a0 = m.G1
	a1 = m.Env.Py_EnterRecursiveCall(m, a0+14230)
	a = m.M
	if a1 != 0 {
		goto e
	}
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, f, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if P != 0 {
		b = P
		goto j
	}
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 != 0 {
		goto e
	}
	a3 = m.G1
	a4 = m.G24
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	m.Env.PyErr_SetString(m, a5, a3+53532)
	a = m.M
e:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		c = j
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = j
	goto a
C:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		c = j
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	if ax != 0 {
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = j
	goto a
D:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		c = n
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = n
	goto a
x:
	G = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if G < 0 {
		goto D
	}
	H = G
	goto y
b:
	bb = m.G1
	p = 224
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[140])))
	ab = m.Env.PySequence_Contains(m, bc, bd)
	a = m.M
	if ab < 0 {
		c = p
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ab != 1 {
		goto E
	}
	w = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if w != 0 {
		goto F
	}
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 4489
	be = m.G17
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, ac+68239, d)
	a = m.M
	c = p
	goto a
z:
	aX = m.Env.PyObject_GetAttr(m, u, K)
	a = m.M
	f = aX
	goto A
j:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	a6 = m.G26
	if b == a6 {
		goto l
	}
	a7 = m.G14
	if b == a7 {
		goto l
	}
	a8 = m.G5
	if b != a8 {
		goto G
	}
l:
	a9 = m.G26
	V = base.B2i32(b == a9)
H:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if V != 0 {
		goto I
	}
	if 1073741823 < k {
		goto m
	}
	W = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < X {
		l = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = X + 1
	ba = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = ba
c:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = l
	if o == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
B:
	Q = 0
	R = m.Env.PyObject_Call(m, f, N, Q)
	a = m.M
	if R == Q {
		goto e
	}
	b = R
	goto j
G:
	U = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if U < 0 {
		goto C
	}
	V = U
	goto H
I:
	if 1073741823 < k {
		l = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
	if k == 1073741823 {
		l = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		l = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	l = b
	goto c
n:
	i = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + 1
J:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ak
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	r = m.Env.PyObject_VectorcallMethod(m, bn, d+24, int32(-2147483647), ak)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto f
	}
	y = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	if y != 0 {
		an = y
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto f
	}
	an = am
K:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	if r == 0 {
		c = p
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		s = ar
		goto d
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	s = at
	goto d
E:
	x = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if x != 0 {
		goto L
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = af + 79491
	bi = m.G17
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, af+68239, d+16)
	a = m.M
	c = p
	goto a
F:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ad {
		ae = q
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ad + 1
	bh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = bh
M:
	ai = ae + 24
	goto n
L:
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		ah = q
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag + 1
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = bl
N:
	ai = ah + 8
	goto n
r:
	aA = 0
	Fn8430(m, aA)
	a = m.M
	aB = m.G1
	Fn8167(m, aB+76128, c, aB+1010)
	a = m.M
	s = aA
	goto d
}
func Fn8835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aH, b, aI, B, C, L, aJ, aK, h, s, aL, aM, aN, t, N int32
	var c, aO, O, aP, P, aQ, u, aR, aS, aT, Q, R, aU, f, D, S int32
	var v, aV, T, aW, U, aX, aY, i, V, W, X, aZ, w, a0, a1, a2 int32
	var Y, d, Z, aa, a3, ab, a4, ac, a5, a6, j, ad, a7, x, a8, a9 int32
	var ba, ae, e, af, ag, bb, ah, bc, ai, bd, be, k, aj, ak, bf, y int32
	var bg, bh, bi, al, g, am, an, E, bj, bk, bl, ao, ap, bm, bn, bo int32
	var F, G, H, I, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var J, l, n, o, p, q, aC, aD, z, A, aE, aF, aG, r int32
	var bp int64
	_, _ = aN, aT
	K = 0
	aH = m.G0
	b = aH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	aI = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == K {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 91234
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107899
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, u+107279, b)
	a = m.M
a:
	aG = m.G1
	Fn8677(m, aG+90811, 449, aG+1614)
	a = m.M
	r = 0
c:
	m.G0 = b + 96
	return r
g:
	D = 451
	S = 0
	if f != 0 {
		goto t
	}
	v = 0
	l = v
	n = v
	o = v
	p = v
	q = D
b:
	Fn8648(m, l)
	a = m.M
	Fn8648(m, n)
	a = m.M
	Fn8648(m, o)
	a = m.M
	Fn8648(m, p)
	a = m.M
	aC = m.G1
	Fn8677(m, aC+90811, q, aC+1614)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD == 0 {
		r = S
		goto c
	}
	z = aD
	A = S
u:
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		r = A
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		r = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = A
	goto c
v:
	aU = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	f = aU
	goto g
w:
	if h == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	aO = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[143])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if P == 0 {
		goto v
	}
	aQ = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	f = aQ
	goto g
e:
	if l2 != 1 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = N + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	c = t
	goto d
f:
	aJ = m.G1
	aK = Fn8778(m, l3, l1+l2<<2, b+64, b+60, l2, B, aJ+91234)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aK < 0 {
		goto w
	}
	if l2 != 0 {
		c = h
		goto d
	}
	if h != 0 {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 91234
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107899
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+107279, b+32)
	a = m.M
	goto a
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto f
t:
	aV = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[144])))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if U == 0 {
		goto z
	}
	aX = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	i = aX
A:
	if i != 0 {
		goto B
	}
	V = 0
	as = f
	at = V
	au = V
C:
	l = as
	n = 0
	o = at
	p = au
	q = D
	goto b
z:
	aY = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	i = aY
	goto A
h:
	J = 0
	l = J
	n = i
	o = J
	p = J
	q = D
	goto b
i:
	aB = 0
	l = d
	n = j
	o = aB
	p = aB
	q = 452
	goto b
j:
	l = d
	n = k
	o = e
	p = 0
	q = 452
	goto b
D:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	z = c
	A = ar
	goto u
B:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aZ = m.G1
	w = m.Env.PyObject_Str(m, i)
	a = m.M
	if w == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[145])))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a2 = m.G33
	if a1 == a2 {
		d = w
		goto E
	}
	Y = Fn8814(m, w, a0)
	a = m.M
	if Y == 0 {
		goto h
	}
	d = Y
E:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	a3 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[146])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ac == 0 {
		goto F
	}
	a5 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	j = a5
G:
	if j != 0 {
		goto H
	}
	ad = 0
	aj = ad
	ak = ad
I:
	l = d
	n = 0
	o = aj
	p = ak
	q = 452
	goto b
F:
	a6 = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	j = a6
	goto G
J:
	bf = m.G1
	y = m.Env.PyObject_Str(m, k)
	a = m.M
	if y == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[145])))
	bh = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bi = m.G33
	if bh == bi {
		g = y
		goto K
	}
	al = Fn8814(m, y, bg)
	a = m.M
	if al == 0 {
		goto j
	}
	g = al
K:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	E = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = 25
	G = 31
	H = 2
	I = 7
	aq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ar = Fn8815(m, b+64, 6, bm+bn+bo+4, ap<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(ap)>>(uint(H)%32))&I|(ao<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(ao)>>(uint(H)%32))&I)|(aq<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(aq)>>(uint(H)%32))&I))
	a = m.M
	if ar != 0 {
		goto D
	}
	as = d
	at = e
	au = g
	goto C
H:
	a7 = m.G1
	x = m.Env.PyObject_Str(m, j)
	a = m.M
	if x == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[145])))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ba = m.G33
	if a9 == ba {
		e = x
		goto L
	}
	ae = Fn8814(m, x, a8)
	a = m.M
	if ae == 0 {
		goto i
	}
	e = ae
L:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	bb = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[150])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ai == 0 {
		goto M
	}
	bd = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	k = bd
N:
	if k != 0 {
		goto J
	}
	aj = e
	ak = 0
	goto I
M:
	be = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	k = be
	goto N
}
func Fn8836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aH, b, aI, D, E, O, aJ, aK, k, u, aL, aM, aN, v, P int32
	var c, aO, Q, aP, R, aQ, w, aR, aS, aT, S, T, aU, d, U, F int32
	var aV, V, W, aW, aX, aY, X, aZ, Y, a0, s, Z, aa, a1, x, a2 int32
	var y, a3, a4, e, ab, a5, a6, ac, ad, ae, af, a7, G, z, ag, a8 int32
	var a9, l, n, ba, A, bb, bc, bd, ah, f, ai, aj, be, ak, bf, al int32
	var bg, bh, i, bi, B, bj, bk, bl, am, j, an, ao, bm, bn, ap, bo int32
	var bp, aq, ar, as, at, au, C, H, I, J, av, aw, ax, ay, az, aA int32
	var aB, K, L, o, p, q, r, aC, aD, g, h, aE, aF, aG, t int32
	var bq int64
	var br float64
	_, _ = aN, aT
	N = 0
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aI = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == N {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto a
	}
	if D == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 90445
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107899
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, w+107279, b)
	a = m.M
a:
	aG = m.G1
	Fn8677(m, aG+90193, 454, aG+1614)
	a = m.M
	t = 0
d:
	m.G0 = b + 80
	return t
k:
	U = 456
	F = 0
	if d == F {
		K = U
		goto f
	}
	aV = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[151])))
	if d != V {
		goto v
	}
	s = 1
e:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	a1 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[146])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if s == 0 {
		goto w
	}
	if y == 0 {
		goto x
	}
	a3 = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	e = a3
y:
	ab = 457
	if e == 0 {
		K = ab
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = m.G33
	if a5 != a6 {
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac <= 1073741823 {
		goto A
	}
	g = c
	h = e
b:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		t = h
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		t = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = h
	goto d
B:
	aU = m.Env.PyObject_GetAttr(m, c, Q)
	a = m.M
	d = aU
	goto k
C:
	if k == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
g:
	aO = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[150])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if R == 0 {
		goto B
	}
	aQ = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	d = aQ
	goto k
i:
	if l2 != 1 {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	c = v
	goto g
j:
	aJ = m.G1
	aK = Fn8778(m, l3, l1+l2<<2, b+64, b+60, l2, D, aJ+90445)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aK < 0 {
		goto C
	}
	if l2 != 0 {
		c = k
		goto g
	}
	if k != 0 {
		c = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 90445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107899
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, u+107279, b+32)
	a = m.M
	goto a
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto j
c:
	Fn8648(m, o)
	a = m.M
	Fn8648(m, p)
	a = m.M
	Fn8648(m, r)
	a = m.M
	aC = m.G1
	Fn8677(m, aC+90193, q, aC+1614)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD == 0 {
		t = F
		goto d
	}
	g = aD
	h = F
	goto b
f:
	L = 0
	o = L
	p = L
	q = K
	r = L
	goto c
m:
	aB = 0
	o = aB
	p = l
	q = n
	r = aB
	goto c
n:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	g = c
	h = aA
	goto b
F:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto o
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if ax <= 1073741823 {
		goto G
	}
	g = c
	h = C
	goto b
h:
	o = H
	p = 0
	q = I
	r = J
	goto c
v:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = m.G27
	if W != aW {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aX&-6 != 8 {
		s = 0
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = base.B2i32(a0 == 1)
	goto e
H:
	aY = m.G25
	if W == aY {
		br = *(*float64)(unsafe.Add(a, uint32(d)+8))
		s = base.F64_eq(br, float64(1))
		goto e
	}
	X = 0
	aZ = m.Env.PyObject_RichCompare(m, d, V, int32(2))
	a = m.M
	Y = Fn8785(m, aZ)
	a = m.M
	if X <= Y {
		s = Y
		goto e
	}
	H = d
	I = U
	J = X
	goto h
w:
	if y == 0 {
		goto I
	}
	a8 = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	l = a8
J:
	n = 459
	if l == 0 {
		K = n
		goto f
	}
	ba = m.G1
	A = m.Env.PyObject_Str(m, l)
	a = m.M
	if A == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[145])))
	bc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bd = m.G33
	if bc == bd {
		f = A
		goto K
	}
	ah = Fn8814(m, A, bb)
	a = m.M
	if ah == 0 {
		goto m
	}
	f = ah
K:
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	be = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[150])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if al == 0 {
		goto L
	}
	bg = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	i = bg
M:
	if i != 0 {
		goto N
	}
	H = f
	I = n
	J = 0
	goto h
x:
	a4 = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	e = a4
	goto y
q:
	if 1073741823 < G {
		g = c
		h = z
		goto b
	}
	ag = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag == 0 {
		az = e
		aA = z
		goto n
	}
	g = c
	h = z
	goto b
z:
	ae = m.Env.PyObject_Str(m, e)
	a = m.M
	if ae != 0 {
		goto O
	}
	af = 0
	o = e
	p = af
	q = ab
	r = af
	goto c
A:
	ad = ac + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	G = ad
	z = e
	goto q
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	G = a7
	z = ae
	goto q
I:
	a9 = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	l = a9
	goto J
L:
	bh = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	i = bh
	goto M
N:
	bi = m.G1
	B = m.Env.PyObject_Str(m, i)
	a = m.M
	if B == 0 {
		o = f
		p = i
		q = n
		r = 0
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[145])))
	bk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bl = m.G33
	if bk == bl {
		j = B
		goto r
	}
	am = Fn8814(m, B, bj)
	a = m.M
	if am != 0 {
		j = am
		goto r
	}
	o = f
	p = i
	q = n
	r = 0
	goto c
r:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ar = 25
	as = 31
	at = 2
	au = 7
	C = Fn8815(m, b+64, 3, bo+bp+1, aq<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(aq)>>(uint(at)%32))&au|(ap<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(ap)>>(uint(at)%32))&au))
	a = m.M
	if C != 0 {
		goto F
	}
	H = f
	I = n
	J = j
	goto h
G:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		g = c
		h = C
		goto b
	}
	az = j
	aA = C
	goto n
}
func Fn9733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, K, aC, n, L, y, N, z, O, aD, aE, A, P, B, Q int32
	var o, aF, aG, aH, aI, aJ, R, C, D, S, aK, T, U, E, f, g int32
	var aL, aM, aN, aO, V, aP, p, F, d, W, aQ, X, aR, G, aS, i int32
	var Y, Z, aT, aU, aV, aa, ab, c, aW, aX, H, I, ac, ad, ae, af int32
	var h, j, ag, ah, aY, aZ, q, ai, aj, ak, al, am, an, ao, ap, r int32
	var aq, a0, J, s, ar, e, t, as, at, u, au, av, k, v, a1, a2 int32
	var a3, w, aw, ax, x, ay, az, aA, l int32
	var a4 int64
	_, _ = aH, a3
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	a4 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto m
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 75016
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+107279, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aA = m.G1
	Fn9637(m, aA+75010, 148, aA+2456)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 75016
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29282
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+107279, b+32)
	a = m.M
	goto b
v:
	k = f + 2
	goto a
w:
	k = f + 3
	goto a
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = Fn9724(m, F, p, p)
	a = m.M
	if d == p {
		goto x
	}
	W = 0
	aQ = Fn9725(m, F, W, aP)
	a = m.M
	if W <= aQ {
		goto y
	}
	r = 160
h:
	aq = m.G1
	Fn9637(m, aq+75010, r, aq+2456)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	J = a0
	s = 0
z:
	if 1073741823 < J {
		e = s
		goto f
	}
	ar = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		e = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = s
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		l = e
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		l = e
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = e
	goto d
n:
	R = (2 - l2) & 3
	if R == 0 {
		E = l2
		goto A
	}
	C = l2
	D = b + 56 + l2<<2
	S = R
B:
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if aK == 0 {
		k = C
		goto a
	}
	T = C + 1
	U = S + -1
	if U != 0 {
		C = T
		D = D + 4
		S = U
		goto B
	}
	E = T
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = E
	g = b + 56 + E<<2
C:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if aL == 0 {
		k = f
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aM != 0 {
		goto D
	}
	k = f + 1
	goto a
s:
	aI = m.G1
	aJ = Fn9716(m, l3, L, b+64, b+56, l2, n, aI+75016)
	a = m.M
	if aJ < 0 {
		goto b
	}
	goto n
l:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aD = m.G1
	aE = Fn9716(m, l3, L, b+64, b+56, l2, n, aD+75016)
	a = m.M
	if aE < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto m
D:
	aN = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aN == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aO == 0 {
		goto w
	}
	V = f + 4
	if V != 2 {
		f = V
		g = g + 16
		goto C
	}
	goto e
j:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G32
	if aW == aX {
		goto I
	}
	h = 0
	j = c
	ag = b + 68
	ah = -2147483646
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	q = Fn9636(m, j, ag, ah)
	a = m.M
	if h == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if q != 0 {
		goto K
	}
	r = 161
	goto h
x:
	ab = m.G1
	Fn9637(m, ab+75010, 159, ab+2456)
	a = m.M
	e = p
	goto f
y:
	X = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[156])))
	G = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[157])))
	aS = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aR, G, aS)
	a = m.M
	if i == 0 {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		c = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	c = i
	goto j
L:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto p
	}
	aT = m.G20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Z, aU)
	a = m.M
	if aV != 0 {
		goto M
	}
	r = 161
	goto h
p:
	aa = Fn9646(m, G)
	a = m.M
	if aa != 0 {
		c = aa
		goto j
	}
	r = 161
	goto h
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
I:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
N:
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
O:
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
	h = I
	j = H
	ag = b + 64
	ah = 3
	goto J
K:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(ao <= 1073741823) {
		e = d
		goto f
	}
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	J = ap
	s = d
	goto z
}
func Fn9745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, K, aC, n, L, y, N, z, O, aD, aE, A, P, B, Q int32
	var o, aF, aG, aH, aI, aJ, R, C, D, S, aK, T, U, E, f, g int32
	var aL, aM, aN, aO, V, aP, p, F, d, W, aQ, X, aR, G, aS, i int32
	var Y, Z, aT, aU, aV, aa, ab, c, aW, aX, H, I, ac, ad, ae, af int32
	var h, j, ag, ah, aY, aZ, q, ai, aj, ak, al, am, an, ao, ap, r int32
	var aq, a0, J, s, ar, e, t, as, at, u, au, av, k, v, a1, a2 int32
	var a3, w, aw, ax, x, ay, az, aA, l int32
	var a4 int64
	_, _ = aH, a3
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	a4 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto m
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 5302
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+107279, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aA = m.G1
	Fn9637(m, aA+5296, 192, aA+2456)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 5302
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29282
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+107279, b+32)
	a = m.M
	goto b
v:
	k = f + 2
	goto a
w:
	k = f + 3
	goto a
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = Fn9724(m, F, p, p)
	a = m.M
	if d == p {
		goto x
	}
	W = 0
	aQ = Fn9725(m, F, W, aP)
	a = m.M
	if W <= aQ {
		goto y
	}
	r = 195
h:
	aq = m.G1
	Fn9637(m, aq+5296, r, aq+2456)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	J = a0
	s = 0
z:
	if 1073741823 < J {
		e = s
		goto f
	}
	ar = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		e = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = s
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		l = e
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		l = e
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = e
	goto d
n:
	R = (2 - l2) & 3
	if R == 0 {
		E = l2
		goto A
	}
	C = l2
	D = b + 56 + l2<<2
	S = R
B:
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if aK == 0 {
		k = C
		goto a
	}
	T = C + 1
	U = S + -1
	if U != 0 {
		C = T
		D = D + 4
		S = U
		goto B
	}
	E = T
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = E
	g = b + 56 + E<<2
C:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if aL == 0 {
		k = f
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aM != 0 {
		goto D
	}
	k = f + 1
	goto a
s:
	aI = m.G1
	aJ = Fn9716(m, l3, L, b+64, b+56, l2, n, aI+5302)
	a = m.M
	if aJ < 0 {
		goto b
	}
	goto n
l:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aD = m.G1
	aE = Fn9716(m, l3, L, b+64, b+56, l2, n, aD+5302)
	a = m.M
	if aE < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto m
D:
	aN = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aN == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aO == 0 {
		goto w
	}
	V = f + 4
	if V != 2 {
		f = V
		g = g + 16
		goto C
	}
	goto e
j:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G32
	if aW == aX {
		goto I
	}
	h = 0
	j = c
	ag = b + 68
	ah = -2147483646
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	q = Fn9636(m, j, ag, ah)
	a = m.M
	if h == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if q != 0 {
		goto K
	}
	r = 196
	goto h
x:
	ab = m.G1
	Fn9637(m, ab+5296, 194, ab+2456)
	a = m.M
	e = p
	goto f
y:
	X = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[156])))
	G = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[158])))
	aS = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aR, G, aS)
	a = m.M
	if i == 0 {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		c = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	c = i
	goto j
L:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto p
	}
	aT = m.G20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Z, aU)
	a = m.M
	if aV != 0 {
		goto M
	}
	r = 196
	goto h
p:
	aa = Fn9646(m, G)
	a = m.M
	if aa != 0 {
		c = aa
		goto j
	}
	r = 196
	goto h
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
I:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
N:
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
O:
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
	h = I
	j = H
	ag = b + 64
	ah = 3
	goto J
K:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(ao <= 1073741823) {
		e = d
		goto f
	}
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	J = ap
	s = d
	goto z
}
func Fn9894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aH, b, aI, A, B, N, aJ, aK, f, p, aL, aM, aN, q, O int32
	var c, C, aO, P, Q, r, aP, aQ, aR, R, S, s, aS, aT, D, E int32
	var T, U, V, W, X, g, k, Y, Z, aa, ab, ac, ad, ae, F, aU int32
	var aV, af, ag, ah, h, aW, aX, aY, aZ, G, a0, ai, aj, a1, H, a2 int32
	var i, d, t, a3, a4, a5, a6, a7, ak, al, am, I, an, u, a8, ao int32
	var ap, aq, ar, as, at, au, av, J, v, K, e, w, aw, a9, ba, ax int32
	var ay, az, aA, x, j, y, aB, aC, l, n, aD, aE, z, aF, aG, o int32
	var bb int64
	_, _ = aN, aR
	L = 0
	aH = m.G0
	b = aH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	aI = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	if l3 == L {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 37606
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107899
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+107279, b)
	a = m.M
a:
	av = m.G1
	Fn9793(m, av+37601, 29, av+3039)
	a = m.M
	o = 0
b:
	m.G0 = b + 64
	return o
l:
	if l == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		o = n
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		o = n
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		o = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	o = n
	goto b
c:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto m
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	l = y
	n = x
	goto l
e:
	aw = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	ax = m.Env.PyObject_VectorcallMethod(m, ba, b+56, int32(-2147483646), int32(0))
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if ax != 0 {
		x = ax
		j = e
		y = w
		goto c
	}
	aA = m.G1
	Fn9793(m, aA+37601, 36, aA+3039)
	a = m.M
	x = 0
	j = e
	y = w
	goto c
o:
	if 1073741823 < J {
		e = v
		w = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
	e = v
	w = K
	goto e
v:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+64))
	if aS == 0 {
		goto w
	}
	if 1073741823 < s {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
x:
	aT = m.G32
	if C == aT {
		goto y
	}
	X = b + 60
	g = 0
	k = c
	Y = -2147483648
z:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	aa = Fn9798(m, k, X, Y)
	a = m.M
	if g == Z {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if aa != 0 {
		h = aa
		goto q
	}
	ar = 0
A:
	as = ar
	at = 33
B:
	au = m.G1
	Fn9793(m, au+37601, at, au+3039)
	a = m.M
	l = as
	n = 0
	goto l
C:
	if f == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if aO&16 == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		e = c
		w = 0
		goto e
	}
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	J = Q
	v = c
	K = 0
	goto o
j:
	if l2 != 1 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	c = q
	goto g
k:
	aJ = m.G1
	aK = Fn9895(m, l3, l1+l2<<2, b+56, b+52, l2, A, aJ+37606)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aK < 0 {
		goto C
	}
	if l2 != 0 {
		c = f
		goto g
	}
	if f != 0 {
		c = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 37606
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107899
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+107279, b+32)
	a = m.M
	goto a
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto k
q:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[161])))
	aY = m.Env.PyObject_GetOptionalAttr(m, h, aX, b+56)
	a = m.M
	if aY != 0 {
		goto F
	}
	aZ = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < G {
		aj = G
		goto G
	}
	a0 = m.G5
	ai = G + 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ai
	aj = ai
G:
	a1 = m.G5
	i = aj
	d = a1
H:
	if 1073741823 < i {
		goto h
	}
	t = i + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if i == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 2
	if 1073741821 < i {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t == 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	am = t
	I = a4
J:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		u = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	u = I
i:
	if u&268435456 == 0 {
		goto K
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	J = a8
	v = d
	K = h
	goto o
w:
	if 1073741823 < s {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
L:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	af = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483647), F)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if af == 0 {
		ar = F
		goto A
	}
	h = af
	goto q
y:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
M:
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
N:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	X = b + 56
	g = E
	k = D
	Y = 1
	goto z
F:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		as = h
		at = 34
		goto B
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	i = a2
	d = H
	goto H
I:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		u = ak
		goto i
	}
	am = al
	I = ak
	goto J
h:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+84))
	u = a6
	goto i
K:
	ao = m.G14
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		x = ao
		j = d
		y = h
		goto c
	}
	aq = m.G14
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	x = aq
	j = d
	y = h
	goto c
}
func Fn9920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aI, b, L, y, z, N, A, O, B, P, aJ, aK, Q, aL, R int32
	var aM, S, C, T, aN, k, U, D, aO, l, aP, aQ, aR, n, V, W int32
	var o, X, Y, p, Z, E, F, G, aa, aS, ab, aT, ac, H, aU, q int32
	var ad, r, s, ae, aV, aW, I, aX, f, af, d, aY, ag, ah, ai, aZ int32
	var a0, a1, t, aj, ak, u, al, am, an, ao, a2, a3, a4, ap, c, a5 int32
	var a6, J, K, aq, ar, as, at, e, g, au, av, aw, ax, ay, az, aA int32
	var aB, h, v, aC, aD, w, aE, aF, x, aG, aH, i int32
	var a7, a8 int64
	_, _, _ = aR, aY, a1
	j = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	L = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	if l3 == j {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 5419
	aY = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	ag = d + 7868
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto y
	}
	ah = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto A
	}
	ai = d + 29282
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, d+107279, b)
	a = m.M
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if t == 0 {
		goto e
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	an = m.G1
	Fn9793(m, an+5414, 220, an+3039)
	a = m.M
	i = 0
b:
	m.G0 = b + 96
	return i
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		i = h
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		i = h
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	i = h
	goto b
i:
	aB = m.G1
	Fn9793(m, aB+5414, 237, aB+3039)
	a = m.M
	h = 0
	goto p
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = m.G32
	if a5 == a6 {
		goto C
	}
	e = 0
	g = c
	au = b + 80 | 4
	av = -2147483645
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	aw = Fn9798(m, g, au, av)
	a = m.M
	if e == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if aw != 0 {
		h = aw
		goto p
	}
	goto i
E:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto F
	}
	a2 = m.G20
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, ao, a3)
	a = m.M
	if a4 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	ap = Fn9805(m, I)
	a = m.M
	if ap == 0 {
		goto i
	}
	c = ap
	goto j
c:
	ae = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[167])))
	I = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[168])))
	aX = *(*int32)(unsafe.Add(a, uint32(I)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aW, I, aX)
	a = m.M
	if f == 0 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		c = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
	c = f
	goto j
l:
	switch l2 + -1 {
	case 0:
		E = 0
		F = j
		goto r
	case 1:
		Y = j
		goto s
	case 2:
		goto G
	default:
		goto v
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
m:
	aJ = m.G1
	aK = Fn9895(m, l3, l1+l2<<2, b+80, b+64, l2, y, aJ+5419)
	a = m.M
	if aK < 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q != 0 {
		C = Q
		goto H
	}
	aL = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < R {
		goto I
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = R + 1
I:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	C = S
H:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T != 0 {
		D = T
		goto J
	}
	aN = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[166])))
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	D = k
J:
	if l2 != 0 {
		r = C
		s = D
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aO != 0 {
		r = C
		s = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 5419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107899
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, l+107279, b+32)
	a = m.M
	goto d
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	goto m
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto n
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	goto o
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	if E != 0 {
		H = E
		goto P
	}
	aS = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ab {
		goto Q
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = ab + 1
Q:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	H = ac
P:
	if F != 0 {
		r = H
		s = F
		goto c
	}
	aU = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[166])))
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = H
	s = q
	goto c
s:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	E = p
	F = Y
	goto r
G:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	Y = o
	goto s
w:
	ag = d + 8549
	goto x
y:
	ah = 1
	goto z
A:
	ai = d + 107899
	goto B
C:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
U:
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ar {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ar + 1
V:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	e = K
	g = J
	au = b + 80
	av = 4
	goto D
}
func Fn10083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, av, b, F, l, G, t, H, u, I, v, J, aw, ax, w, K int32
	var x, L, y, N, n, ay, az, aA, aB, aC, O, P, z, A, aD, B int32
	var C, f, g, aE, aF, aG, aH, Q, aI, h, e, i, R, aJ, aK, aL int32
	var S, c, T, aM, U, aN, aO, V, aP, W, aQ, aR, X, Y, aS, Z int32
	var aT, aa, aU, aV, ab, ac, ad, ae, af, ag, aW, o, D, ah, d, ai int32
	var aj, ak, al, am, an, j, p, aX, aY, aZ, q, ao, ap, r, aq, ar int32
	var s, as, at, au, k int32
	var a0, a1 int64
	_, _ = aA, aZ
	E = 0
	av = m.G0
	b = av - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	if l3 == E {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto k
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 82427
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+107279, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	au = m.G1
	Fn10030(m, au+82411, 196, au+3230)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 82427
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29282
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, p+107279, b+32)
	a = m.M
	goto b
s:
	j = g + 2
	goto a
t:
	j = g + 3
	goto a
u:
	j = l2 + A
	goto a
e:
	aI = m.G33
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	R = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < R {
		goto v
	}
	aJ = m.G33
	*(*int32)(unsafe.Add(a, uint32(aJ))) = R + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[171])))
	S = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	c = m.Env.PyObject_VectorcallMethod(m, aL, b+64, int32(-2147483645), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto n
	}
	aM = m.G33
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = U
	if U != 0 {
		goto n
	}
	aN = m.G33
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	if c == 0 {
		goto w
	}
	aO = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[172])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	if W == 0 {
		goto x
	}
	aQ = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, e)
	a = m.M
	X = aQ
y:
	Y = 0
	if Y <= X {
		goto z
	}
	af = 198
A:
	ag = m.G1
	Fn10030(m, ag+82411, af, ag+3230)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	o = Y
	D = aW
B:
	if 1073741823 < D {
		d = o
		goto f
	}
	ah = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		d = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = o
f:
	if i == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if e == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if h == 0 {
		k = d
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		k = d
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = d
	goto d
o:
	O = 3
	P = l2 & O
	if P == O {
		C = l2
		goto C
	}
	z = b + 80 + l2<<2
	A = 0
D:
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if aD == 0 {
		goto u
	}
	B = A + 1
	if P^B != 3 {
		z = z + 4
		A = B
		goto D
	}
	C = l2 + B
C:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + C<<2
	g = C
E:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = g
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto F
	}
	j = g + 1
	goto a
p:
	aB = m.G1
	aC = Fn10070(m, l3, G, b+64, b+80, l2, l, aB+82427)
	a = m.M
	if aC < 0 {
		goto b
	}
	goto o
k:
	if l2 != 3 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto e
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	aw = m.G1
	ax = Fn10070(m, l3, G, b+64, b+80, l2, l, aw+82427)
	a = m.M
	if ax < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto o
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto l
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	goto m
F:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto t
	}
	Q = g + 4
	if Q != 3 {
		f = f + 16
		g = Q
		goto E
	}
	goto e
M:
	ae = ac + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	o = c
	D = ae
	goto B
w:
	ad = m.G1
	Fn10030(m, ad+82411, 197, ad+3230)
	a = m.M
	d = 0
	goto f
x:
	aR = m.Env.PyObject_SetAttr(m, c, V, e)
	a = m.M
	X = aR
	goto y
z:
	aS = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[173])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+76))
	if aa == 0 {
		goto N
	}
	aU = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, h)
	a = m.M
	ab = aU
O:
	if 0 <= ab {
		goto P
	}
	af = 199
	goto A
N:
	aV = m.Env.PyObject_SetAttr(m, c, Z, h)
	a = m.M
	ab = aV
	goto O
P:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac <= 1073741823 {
		goto M
	}
	d = c
	goto f
}
func Fn10557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, I, aC, p, J, y, K, z, L, aD, aE, A, N, B, O int32
	var q, aF, aG, aH, aI, aJ, P, C, D, Q, aK, R, S, E, f, g int32
	var aL, aM, aN, aO, T, h, aP, aQ, U, V, c, W, aR, F, aS, j int32
	var X, Y, aT, aU, aV, Z, d, aW, aX, G, H, aa, ab, ac, ad, k int32
	var ae, i, af, l, ag, ah, ai, aj, r, ak, al, am, an, ao, ap, s int32
	var aq, ar, e, t, as, at, u, au, av, n, v, aY, aZ, a0, w, aw int32
	var ax, x, ay, az, aA, o int32
	var a1 int64
	_, _ = aH, a0
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	a1 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto k
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 73803
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29282
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+107279, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	aA = m.G1
	Fn10402(m, aA+73777, 650, aA+2132)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 73803
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29282
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+107279, b+32)
	a = m.M
	goto b
w:
	n = f + 2
	goto a
x:
	n = f + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aQ = m.G33
	if aP != aQ {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		c = h
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
	c = h
m:
	W = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[176])))
	F = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[177])))
	aS = *(*int32)(unsafe.Add(a, uint32(F)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aR, F, aS)
	a = m.M
	if j == 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		d = j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	d = j
n:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G32
	if aW == aX {
		goto A
	}
	k = d
	ae = b + 60
	i = 0
	af = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	l = Fn10394(m, k, ae, af)
	a = m.M
	if i == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if l == 0 {
		goto h
	}
	r = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if r == 0 {
		goto C
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
D:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = c
	s = r
E:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		e = s
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		e = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = s
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		o = e
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		o = e
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		o = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = e
	goto d
p:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto F
	}
	C = l2
	D = b + 72 + l2<<2
	Q = P
G:
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if aK == 0 {
		n = C
		goto a
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto G
	}
	E = R
F:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = E
	g = b + 72 + E<<2
H:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if aL == 0 {
		n = f
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aM != 0 {
		goto I
	}
	n = f + 1
	goto a
t:
	aI = m.G1
	aJ = Fn10494(m, l3, J, b+56, b+72, l2, p, aI+73803)
	a = m.M
	if aJ < 0 {
		goto b
	}
	goto p
k:
	if l2 != 2 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto e
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aD = m.G1
	aE = Fn10494(m, l3, J, b+56, b+72, l2, p, aD+73803)
	a = m.M
	if aE < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto l
I:
	aN = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aN == 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aO == 0 {
		goto x
	}
	T = f + 4
	if T != 2 {
		f = T
		g = g + 16
		goto H
	}
	goto e
q:
	s = 0
	goto E
h:
	ap = m.G1
	Fn10402(m, ap+73777, 652, ap+2132)
	a = m.M
	goto q
N:
	ao = m.G1
	Fn10402(m, ao+73777, 651, ao+2132)
	a = m.M
	e = 0
	goto i
y:
	V = m.Env.PyObject_Str(m, h)
	a = m.M
	if V == 0 {
		goto N
	}
	c = V
	goto m
z:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto O
	}
	aT = m.G20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Y, aU)
	a = m.M
	if aV == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	Z = Fn10395(m, F)
	a = m.M
	if Z == 0 {
		goto h
	}
	d = Z
	goto n
A:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
P:
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	k = G
	ae = b + 56
	i = H
	af = 2
	goto B
C:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	an = m.G1
	Fn10402(m, an+73777, 652, an+2132)
	a = m.M
	goto q
}
func Fn11100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ay, b, az, v, w, E, x, aA, aB, g, q, aC, aD, aE, r int32
	var F, y, z, aF, aG, G, aH, f, aI, aJ, c, j, H, I, J, K int32
	var aK, A, aL, k, L, s, aM, aN, aO, N, O, P, aP, aQ, aR, Q int32
	var d, aS, R, aT, S, aU, aV, e, T, U, aW, aX, B, C, V, W int32
	var X, Y, l, i, Z, aa, ab, n, ac, ad, ae, af, aY, aZ, ag, ah int32
	var ai, aj, ak, al, am, an, o, ao, ap, aq, ar, as, t, at, au, h int32
	var u, av, aw, ax, p int32
	var a0 int64
	_, _ = aE, aO
	D = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	az = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	if l3 == D {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 73156
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107899
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, s+107279, b)
	a = m.M
a:
	ax = m.G1
	Fn10833(m, ax+73124, 545, ax+3421)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		p = h
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		p = h
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		p = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = h
	goto c
m:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		h = t
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		h = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = t
	goto d
b:
	as = m.G1
	Fn10833(m, as+73124, 550, as+3421)
	a = m.M
	t = 0
	goto m
n:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if o == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
f:
	o = 0
	goto n
e:
	an = m.G1
	Fn10833(m, an+73124, 548, an+3421)
	a = m.M
	h = 0
	goto d
x:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto e
g:
	aS = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[182])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if S == 0 {
		goto y
	}
	aU = m.T0[S].(func(*base.Module, int32, int32) int32)(m, d, R)
	a = m.M
	e = aU
z:
	if e == 0 {
		o = d
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto p
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = m.G32
	if aW == aX {
		goto A
	}
	l = e
	i = 0
	Z = b + 60
	aa = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	ab = 0
	n = Fn10825(m, l, Z, aa, ab)
	a = m.M
	if i == ab {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, aZ, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if ag != 0 {
		t = ag
		goto m
	}
	goto b
C:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto D
	}
	aP = m.G20
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, P, aQ)
	a = m.M
	if aR == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	Q = Fn10840(m, A)
	a = m.M
	if Q == 0 {
		goto f
	}
	d = Q
	goto g
E:
	if g == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
i:
	z = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[180])))
	G = 1
	aH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[181])))
	f = Fn10818(m, aG, b+56, G, aH, G)
	a = m.M
	if f == 0 {
		goto e
	}
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[179])))
	c = Fn10819(m, f, aJ)
	a = m.M
	if c == 0 {
		goto x
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto t
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
F:
	K = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	A = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[185])))
	aL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aK, A, aL)
	a = m.M
	if k == 0 {
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		d = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
	d = k
	goto g
k:
	if l2 != 1 {
		goto w
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	y = r
	goto i
l:
	x = 0
	aA = m.G1
	aB = Fn11022(m, l3, l1+l2<<2, b+56, x, b+52, l2, v, aA+73156, x)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < x {
		goto E
	}
	if l2 != 0 {
		y = g
		goto i
	}
	if g != 0 {
		y = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 73156
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107899
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+107279, b+32)
	a = m.M
	goto a
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto l
y:
	aV = m.Env.PyObject_GetAttr(m, d, R)
	a = m.M
	e = aV
	goto z
A:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
I:
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
J:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto u
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	l = B
	i = C
	Z = b + 56
	aa = 2
	goto B
}
func Fn11266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aA, b, aB, u, v, D, aC, E, aD, e, p, aE, aF, aG, q int32
	var F, w, f, aH, aI, aJ, r, aK, aL, aM, G, H, I, J, K, s int32
	var x, aN, aO, aP, L, N, aQ, aR, c, O, P, Q, R, aS, y, aT int32
	var j, S, T, aU, aV, aW, U, d, aX, aY, z, A, V, W, X, Y int32
	var h, Z, k, aa, ab, i, ac, ad, ae, af, aZ, g, ag, a0, a1, ah int32
	var ai, aj, ak, al, am, an, ao, ap, l, aq, B, ar, as, at, au, av int32
	var aw, n, t, ax, ay, az, o int32
	var a2 int64
	_, _ = aG, aM
	C = 0
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	aB = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == C {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 58936
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107899
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+107279, b)
	a = m.M
b:
	az = m.G1
	Fn11201(m, az+58867, 119, az+1381)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		o = n
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		o = n
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = n
	goto c
a:
	aw = m.G1
	Fn11201(m, aw+58867, 120, aw+1381)
	a = m.M
	n = 0
	goto j
w:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	J = b + 68
	K = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[187])))
	x = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[188])))
	if x != aN {
		goto y
	}
	L = 24
z:
	N = *(*int32)(unsafe.Add(a, uint32(s+L)))
	if N == 0 {
		goto k
	}
	aQ = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, J, -2147483646, 0)
	a = m.M
	c = aQ
A:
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
	if c == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
B:
	R = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[189])))
	y = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[190])))
	aT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aS, y, aT)
	a = m.M
	if j == 0 {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		d = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	d = j
m:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = m.G32
	if aX == aY {
		goto D
	}
	h = 0
	Z = b + 68
	k = d
	aa = -2147483648
E:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	i = Fn11198(m, k, Z, aa)
	a = m.M
	if h == ab {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aZ = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[191])))
	if g == 0 {
		l = i
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + 1
F:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[192])))
	ah = m.Env.PyObject_VectorcallMethod(m, a1, b+64, int32(-2147483647), g)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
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
	if ah != 0 {
		n = ah
		goto j
	}
	goto a
G:
	if e == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto w
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+53379)
	a = m.M
	goto a
h:
	if l2 != 1 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	w = q
	goto f
i:
	aC = m.G1
	E = 0
	aD = Fn11247(m, l3, l1+l2<<2, b+64, b+60, l2, u, aC+58936, E)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD < E {
		goto G
	}
	if l2 != 0 {
		w = e
		goto f
	}
	if e != 0 {
		w = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 58936
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107899
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+107279, b+32)
	a = m.M
	goto b
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto i
k:
	aR = m.Env.PyObject_VectorcallDict(m, s, J, int32(-2147483646), int32(0))
	a = m.M
	c = aR
	goto A
y:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aO&8 == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)+28))
	L = aP
	goto z
o:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto g
	}
	B = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		as = B
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto g
	}
	as = ar
J:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if l == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
e:
	l = 0
	goto o
C:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	aU = m.G20
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, T, aV)
	a = m.M
	if aW == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn11203(m, y)
	a = m.M
	if U == 0 {
		goto e
	}
	d = U
	goto m
D:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
L:
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
M:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto t
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	h = A
	Z = b + 64
	k = z
	aa = 1
	goto E
}
func Fn11441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, G, aC, p, H, x, I, y, J, aD, aE, z, K, A, L int32
	var q, aF, aG, aH, aI, aJ, N, B, C, O, aK, P, Q, D, h, i int32
	var aL, aM, aN, aO, R, c, S, aP, T, aQ, E, aR, j, U, V, aS int32
	var aT, aU, W, d, aV, X, aW, Y, aX, aY, e, Z, aa, aZ, f, ab int32
	var a0, a1, ac, ad, ae, af, ag, ah, ai, aj, k, l, ak, al, am, an int32
	var ao, ap, aq, F, ar, r, s, as, at, g, t, au, av, n, u, a2 int32
	var a3, a4, v, aw, ax, w, ay, az, aA, o int32
	var a5 int64
	_, _ = aH, a4
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	a5 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	H = l1 + l2<<2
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 25372
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29282
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+107279, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aA = m.G1
	Fn11366(m, aA+25330, 99, aA+896)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 25372
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29282
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+107279, b+32)
	a = m.M
	goto c
x:
	n = h + 2
	goto a
y:
	n = h + 3
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
z:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[195])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[196])))
	aR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, E, aR)
	a = m.M
	if j == 0 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		d = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	d = j
l:
	aV = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[197])))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if Y == 0 {
		goto B
	}
	aX = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	e = aX
C:
	if e != 0 {
		goto D
	}
	k = d
	l = 0
E:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if k == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if l == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
b:
	aq = m.G1
	Fn11366(m, aq+25330, 118, aq+896)
	a = m.M
	F = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar == F {
		g = F
		goto i
	}
	r = ar
	s = F
F:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		g = s
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		g = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	g = s
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		o = g
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		o = g
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = g
	goto e
n:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto G
	}
	B = l2
	C = b + 56 + l2<<2
	O = N
H:
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if aK == 0 {
		n = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto H
	}
	D = P
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = D
	i = b + 56 + D<<2
I:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if aL == 0 {
		n = h
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aM != 0 {
		goto J
	}
	n = h + 1
	goto a
u:
	aI = m.G1
	aJ = Fn11421(m, l3, H, b+64, b+56, l2, p, aI+25372)
	a = m.M
	if aJ < 0 {
		goto c
	}
	goto n
j:
	if l2 != 2 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	aD = m.G1
	aE = Fn11421(m, l3, H, b+64, b+56, l2, p, aD+25372)
	a = m.M
	if aE < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto k
J:
	aN = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aN == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aO == 0 {
		goto y
	}
	R = h + 4
	if R != 2 {
		h = R
		i = i + 16
		goto I
	}
	goto f
o:
	k = 0
	l = aj
	goto E
p:
	aj = 0
	goto o
A:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto O
	}
	aS = m.G20
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, V, aT)
	a = m.M
	if aU == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	W = Fn11375(m, E)
	a = m.M
	if W == 0 {
		goto p
	}
	d = W
	goto l
B:
	aY = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	e = aY
	goto C
D:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aZ = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[198])))
	if f == 0 {
		aj = e
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 1
P:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[199])))
	ac = m.Env.PyObject_VectorcallMethod(m, a1, b+64, int32(-2147483646), f)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if ac != 0 {
		r = c
		s = ac
		goto F
	}
	goto b
	goto b
}
func Fn12191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, E, aw, n, F, v, G, w, H, ax, ay, x, I, y, J int32
	var o, az, aA, aB, aC, aD, K, z, A, L, aE, N, O, B, h, i int32
	var aF, aG, aH, aI, P, f, aJ, aK, aL, p, Q, d, C, R, D, aM int32
	var aN, S, c, aO, aP, aQ, T, U, aR, V, W, aS, aT, aU, X, aV int32
	var Y, Z, aW, aX, aY, aZ, e, aa, ab, a0, a1, ac, ad, ae, af, ag int32
	var j, ah, ai, aj, ak, al, g, q, am, an, r, ao, ap, k, s, a2 int32
	var a3, a4, t, aq, ar, u, as, at, au, l int32
	var a5 int64
	_, _ = aB, a4
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	a5 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	if l3 == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto l
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto m
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 97108
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, o+107279, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	au = m.G1
	Fn11890(m, au+97085, 593, au+1278)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 97108
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29282
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, s+107279, b+32)
	a = m.M
	goto c
y:
	k = h + 2
	goto b
z:
	k = h + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+87)))
	if aK&1 != 0 {
		goto A
	}
	aL = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[202])))
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		g = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Q + 1
	g = p
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = g
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		l = g
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		l = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = g
	goto e
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto B
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
C:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if aE == 0 {
		k = z
		goto b
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto C
	}
	B = N
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = B
	i = b + 72 + B<<2
D:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if aF == 0 {
		k = h
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aG != 0 {
		goto E
	}
	k = h + 1
	goto b
v:
	aC = m.G1
	aD = Fn12076(m, l3, F, b+56, b+72, l2, n, aC+97108)
	a = m.M
	if aD < 0 {
		goto c
	}
	goto n
l:
	if l2 != 2 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	ax = m.G1
	ay = Fn12076(m, l3, F, b+56, b+72, l2, n, ax+97108)
	a = m.M
	if ay < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
w:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto m
E:
	aH = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aH == 0 {
		goto y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aI == 0 {
		goto z
	}
	P = h + 4
	if P != 2 {
		h = P
		i = i + 16
		goto D
	}
	goto f
A:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		D = C
		goto J
	}
	R = C + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	D = R
J:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = m.G27
	if aM != aN {
		goto K
	}
	if 1073741823 < D {
		c = d
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
	c = d
o:
	aO = m.G5
	if c == aO {
		goto L
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQ = m.G27
	if aP != aQ {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(T) {
		goto M
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(U) {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = aR * (1 - U&3)
	if V != 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
	e = c
a:
	if e == 0 {
		j = c
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto r
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ac = m.Env.PyObject_VectorcallMethod(m, a1, b+56, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if ac != 0 {
		g = ac
		goto i
	}
g:
	al = m.G1
	Fn11890(m, al+97085, 596, al+1278)
	a = m.M
	g = 0
	goto i
q:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if j == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto g
K:
	S = m.Env.PyNumber_Long(m, d)
	a = m.M
	if S != 0 {
		c = S
		goto o
	}
	j = 0
	goto q
L:
	aY = m.G5
	aZ = m.Env.PyNumber_Subtract(m, aY, f)
	a = m.M
	e = aZ
	goto a
k:
	aX = Fn12135(m, c, f)
	a = m.M
	e = aX
	goto a
p:
	aV = m.G27
	Y = *(*int32)(unsafe.Add(a, uint32(aV)+48))
	if Y == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if Z == 0 {
		goto k
	}
	aW = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	e = aW
	goto a
M:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aU&1 == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
	e = c
	goto a
N:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = m.Env.PyLong_FromSsize_t(m, aS*(1-T&3)-V)
	a = m.M
	e = aT
	goto a
}
