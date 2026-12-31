//go:build !arm64 && !amd64

package p124

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p123"
	"unsafe"
)

func Fn956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, B, ai, s, t, C, u, D, v, aj, ak, E, al, j, F int32
	var w, am, k, an, ao, ap, l, G, H, n, I, x, y, J, aq, o int32
	var K, d, c, z, L, A, ar, e, N, as, at, f, O, P, Q, R int32
	var au, av, p, q, S, h, aw, T, U, V, ax, ay, az, r, W, X int32
	var Y, Z, aa, ab, ac, g, ad, ae, af, ag, i int32
	var aA int64
	_, _, _ = ap, aw, az
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aA = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	if l3 == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto f
	}
	if s == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 29368
	aw = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = h + 7868
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto t
	}
	U = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto v
	}
	V = h + 29262
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, h+106450, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	Y = m.G1
	Fn780(m, Y+29331, 183, Y+2244)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
d:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		i = g
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		i = g
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = g
	goto c
a:
	ac = m.G1
	Fn780(m, ac+29331, 184, ac+2244)
	a = m.M
	g = 0
	goto d
l:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto a
x:
	if 1073741823 < A {
		goto a
	}
	aa = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto a
	}
	ab = c
	goto l
y:
	if 1073741823 < q {
		goto a
	}
	Z = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z == 0 {
		ab = f
		goto l
	}
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		A = z
		goto z
	}
	L = z + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	A = L
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ar = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[3])))
	if e == 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
A:
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[4])))
	f = m.Env.PyObject_VectorcallMethod(m, at, b+56, int32(-2147483647), e)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if f == 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[5])))
	p = m.Env.PyUnicode_Join(m, av, f)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == 0 {
		goto y
	}
	if 1073741823 < q {
		g = p
		goto d
	}
	S = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		g = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	goto d
h:
	switch l2 + -1 {
	case 0:
		x = 0
		goto o
	case 1:
		goto B
	default:
		goto q
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
i:
	v = 0
	aj = m.G1
	ak = Fn927(m, l3, l1+l2<<2, b+56, v, b+72, l2, s, aj+29368, v)
	a = m.M
	if ak < v {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		w = E
		goto C
	}
	al = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[2])))
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	w = j
C:
	if l2 != 0 {
		d = w
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am != 0 {
		d = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 29368
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107070
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+106450, b+32)
	a = m.M
	goto f
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto i
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	if x != 0 {
		d = x
		goto e
	}
	aq = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[2])))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto e
B:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = n
	goto o
r:
	T = h + 8549
	goto s
t:
	U = 1
	goto u
v:
	V = h + 107070
	goto w
}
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
	bf = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[6])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 69479
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 107070
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+106450, b)
	a = m.M
b:
	R = m.G1
	Fn1332(m, R+69461, 21, R+2799)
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
	Fn1332(m, aF+69461, c, aF+2799)
	a = m.M
	j = 0
	goto e
f:
	aX = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[9])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[10])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[11])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[7])))
	D = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[8])))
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
	aL = Fn1408(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aK+69479, C)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 69479
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, q+106450, b+32)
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
	az = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	bb = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[13])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 91714
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 29262
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+106450, b+16)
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
	Fn1541(m, ax+91269, 286, ax+1088)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 91714
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 29262
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, u+106450, b+48)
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[14])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 29536
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, ae+29027, b)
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
	Fn1541(m, aj+91269, 287, aj+1088)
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
	aG = Fn1588(m, l3, J, b+72, b+88, l2, p, aF+91714)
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
	aB = Fn1588(m, l3, J, b+72, b+88, l2, p, aA+91714)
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
	a5 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[15])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 72781
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, s+106450, b)
	a = m.M
a:
	ax = m.G1
	Fn1773(m, ax+72766, 19, ax+1457)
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
	Fn1773(m, as+72766, 22, as+1457)
	a = m.M
	goto l
w:
	ap = m.G1
	Fn1773(m, ap+72766, 22, ap+1457)
	a = m.M
	goto l
n:
	ao = m.G1
	Fn1773(m, ao+72766, 20, ao+1457)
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
	P = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[18])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[19])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[20])))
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
	m.Env.PyErr_SetString(m, a4, a2+53042)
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
	aF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[16])))
	z = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[17])))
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
	aB = Fn1813(m, l3, l1+l2<<2, b+64, b+60, l2, x, aA+72781)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 72781
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107070
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+106450, b+32)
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
	Fn1773(m, an+72766, 20, an+1457)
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
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[18])))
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
func Fn1889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, G, ay, n, H, u, I, v, J, w, az, aA, x, K, y int32
	var L, o, aB, aC, aD, z, aE, aF, N, A, B, O, aG, P, Q, C int32
	var h, i, aH, aI, aJ, aK, R, e, d, f, aL, aM, aN, S, T, U int32
	var p, D, aO, aP, aQ, V, W, aR, aS, c, X, Y, Z, aT, aU, q int32
	var aa, E, ab, ac, ad, ae, af, aV, ag, aW, ah, aX, aY, ai, aj, ak int32
	var al, am, an, F, j, ao, ap, g, aq, ar, k, r, aZ, a0, a1, s int32
	var as, at, t, au, av, aw, l int32
	var a2 int64
	_, _ = aD, a1
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	a2 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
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
	H = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+106450, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	aw = m.G1
	Fn1841(m, aw+83419, 100, aw+1324)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29262
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+106450, b+32)
	a = m.M
	goto b
t:
	k = h + 2
	goto a
u:
	k = h + 3
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto v
	}
	aL = m.G1
	aM = m.G6
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+52889)
	a = m.M
l:
	an = m.G1
	Fn1841(m, an+83419, 101, an+1324)
	a = m.M
	F = 0
	if d == F {
		g = F
		goto g
	}
	j = F
h:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		g = j
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		g = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = j
g:
	if e == 0 {
		l = g
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		l = g
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = g
	goto d
m:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto w
	}
	A = l2
	B = b + 56 + l2<<2
	O = N
x:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if aG == 0 {
		k = A
		goto a
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto x
	}
	C = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = C
	i = b + 56 + C<<2
y:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if aH == 0 {
		k = h
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aI != 0 {
		goto z
	}
	k = h + 1
	goto a
q:
	z = 0
	aE = m.G1
	aF = Fn1882(m, l3, H, b+64, z, b+56, l2, n, aE+86927, z)
	a = m.M
	if aF < z {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = 0
	az = m.G1
	aA = Fn1882(m, l3, H, b+64, w, b+56, l2, n, az+86927, w)
	a = m.M
	if aA < w {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto k
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aJ == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aK == 0 {
		goto u
	}
	R = h + 4
	if R != 2 {
		h = R
		i = i + 16
		goto y
	}
	goto e
v:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	T = b + 68
	U = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[23])))
	D = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[24])))
	if D != aO {
		goto F
	}
	V = 24
G:
	W = *(*int32)(unsafe.Add(a, uint32(p+V)))
	if W == 0 {
		goto n
	}
	aR = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, T, -2147483646, 0)
	a = m.M
	c = aR
H:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if c == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto i
	}
	E = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		ac = E
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab
J:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if q == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	aV = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[26])))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if ah == 0 {
		goto K
	}
	aX = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, d, ag, e)
	a = m.M
	ai = aX
L:
	if -1 < ai {
		goto M
	}
	aj = m.G1
	Fn1841(m, aj+83419, 102, aj+1324)
	a = m.M
	j = 0
	goto h
n:
	aS = m.Env.PyObject_VectorcallDict(m, p, T, int32(-2147483646), int32(0))
	a = m.M
	c = aS
	goto H
F:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if aP&8 == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+28))
	V = aQ
	goto G
K:
	aY = m.Env.PyObject_SetAttr(m, d, ag, e)
	a = m.M
	ai = aY
	goto L
M:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		j = ak
		goto h
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	j = am
	goto h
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
	bf = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[27])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 107070
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+106450, b+16)
	a = m.M
a:
	aC = m.G1
	Fn2266(m, aC+89886, 80, aC+777)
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
	Fn2266(m, ay+89886, p, ay+777)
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
	d = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[28])))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
z:
	aL = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[29])))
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
	aG = Fn2356(m, l3, l1+l2<<2, b+80, z, b+76, l2, x, aF+90405, z)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 107070
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, u+106450, b+48)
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
	L = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[30])))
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
	Q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[31])))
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
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[32])))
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
	U = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[33])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 29536
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, aj+29027, b)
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
	bd = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[27])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 95815
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107070
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, w+106450, b)
	a = m.M
a:
	S = m.G1
	Fn2266(m, S+95650, 211, S+777)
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
	Fn2266(m, aA+95650, p, aA+777)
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
	T = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[29])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[35])))
	E = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[36])))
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
	aH = Fn2356(m, l3, l1+l2<<2, b+56, D, b+52, l2, B, aG+95815, D)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 95815
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107070
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, u+106450, b+32)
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
	ac = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[29])))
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
	W = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[30])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[38])))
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
	ae = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[37])))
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
	bc = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[27])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 25300
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107070
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, u+106450, b)
	a = m.M
b:
	az = m.G1
	Fn2266(m, az+25228, 372, az+777)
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
	Fn2266(m, aw+25228, h, aw+777)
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
	I = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[39])))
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
	aD = Fn2356(m, l3, l1+l2<<2, b+64, B, b+76, l2, z, aC+25300, B)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 25300
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107070
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, s+106450, b+32)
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
	P = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[40])))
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
	v = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[41])))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[42])))
	if S < 1 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aT != 44 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[42]))) = U
	f = *(*int32)(unsafe.Add(a, uint32(T+924116+U<<2)+1704))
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
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43])))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[47])))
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
	al = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[39])))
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
	as = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[39])))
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
	Fn2266(m, af+34822, 375, af+777)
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
	Fn2454(m, aQ+55133, i, aQ+1298)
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
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[48])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[49])))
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
	m.Env.PyErr_SetString(m, aW, aU+38840)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[50])))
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
	Fn2591(m, aF+77042, 1193, aF+2886)
	a = m.M
	n = j
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 77065
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107070
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, s+106450, b+32)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = aA
	goto b
z:
	aH = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[51])))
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
	aJ = Fn2694(m, l3, l1+l2<<2, b+64, c, b+76, C, t, aI+77065, 1)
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
	P = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[52])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[53])))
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
	Fn2591(m, at+77042, 1194, at+2886)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 77065
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107070
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+106450, b)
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
	aT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[54])))
	aU = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[55])))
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
	m.Env.PyErr_SetString(m, a8, a6+53042)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107070
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, s+106450, b+32)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = aA
	goto b
z:
	aH = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[51])))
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
	P = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[52])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[56])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107070
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+106450, b)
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
	aT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[54])))
	aU = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[57])))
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
	m.Env.PyErr_SetString(m, a8, a6+53042)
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
	Fn3552(m, aV+37198, i, aV+3459)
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
		*(*int32)(unsafe.Add(a, uint32(c))) = F + 98260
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
	bb = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[58])))
	B = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[59])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af + 22208
	bi = m.G17
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, af+67446, c+16)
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
	h = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[60])))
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
	bf = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[61])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107070
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, v+106450, b)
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
	az = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[62])))
	A = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[63])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107070
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, t+106450, b+32)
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
	U = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[64])))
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
	q = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[65])))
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
	ae = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[66])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[67])))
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
	a2 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[69])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 53433
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, n+106450, b)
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
	Fn4659(m, aE+53406, 1283, aE+1823)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 53433
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29262
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, u+106450, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[70])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[71])))
	if Z < 1 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aS != 48 {
		goto o
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[71]))) = ab
	c = *(*int32)(unsafe.Add(a, uint32(aa+943364+ab<<2)+uint32(_consts[72])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[76])))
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
	aM = Fn4926(m, l3, O, b+64, b+80, l2, l, aL+53433)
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
	aH = Fn4926(m, l3, O, b+64, b+80, l2, l, aG+53433)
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
	Fn4659(m, am+53406, 1283, am+1823)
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
func Fn5039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aE, b, L, j, N, x, O, y, P, z, Q, aF, aG, A, R int32
	var B, S, C, T, k, aH, aI, aJ, aK, aL, U, V, D, E, aM, F int32
	var G, e, f, aN, aO, aP, aQ, W, X, l, H, I, J, Y, aR, Z int32
	var aa, n, aS, aT, ab, ac, ad, ae, c, af, ag, ah, aU, o, aV, aW int32
	var ai, aX, p, aj, ak, g, al, am, an, ao, ap, aq, d, q, ar, as int32
	var r, at, au, s, av, aw, h, t, aY, aZ, a0, u, ax, ay, v, az int32
	var aA, w, aB, aC, aD, i int32
	var a1, a2 int64
	_, _, _ = aJ, aS, a0
	K = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == K {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	N = l1 + l2<<2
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 23149
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29262
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, k+106450, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn4659(m, aD+23122, 1300, aD+1823)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 23149
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29262
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+106450, b+32)
	a = m.M
	goto b
u:
	h = f + 2
	goto a
v:
	h = f + 3
	goto a
w:
	h = l2 + E
	goto a
e:
	X = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[79])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[80])))
	if Y < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aR != 104 {
		goto o
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[80]))) = aa
	n = *(*int32)(unsafe.Add(a, uint32(Z+943364+aa<<2)+uint32(_consts[81])))
	base.MemoryFill(m, n, int32(0), int32(104))
	aS = m.Env.PyObject_Init(m, n, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
x:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = I
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
A:
	aU = m.G2
	o = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[82])))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83])))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[76])))
	p = Fn4943(m, aV, aU+2567, aW, c, ai, ai, aX)
	a = m.M
	if p == 0 {
		g = c
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		d = p
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		i = d
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		i = d
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = d
	goto d
q:
	U = 3
	V = l2 & U
	if V == U {
		G = l2
		goto B
	}
	D = b + 80 + l2<<2
	E = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if aM == 0 {
		goto w
	}
	F = E + 1
	if V^F != 3 {
		D = D + 4
		E = F
		goto C
	}
	G = l2 + F
B:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + G<<2
	f = G
D:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN == 0 {
		h = f
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aO != 0 {
		goto E
	}
	h = f + 1
	goto a
r:
	aK = m.G1
	aL = Fn4926(m, l3, N, b+64, b+80, l2, j, aK+23149)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aF = m.G1
	aG = Fn4926(m, l3, N, b+64, b+80, l2, j, aF+23149)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aQ == 0 {
		goto v
	}
	W = f + 4
	if W != 3 {
		e = e + 16
		f = W
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	d = aq
	goto f
i:
	al = m.G1
	Fn4659(m, al+23122, 1300, al+1823)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		d = 0
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	ao = 0
	if an != 0 {
		d = ao
		goto f
	}
	ap = g
	aq = ao
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+152))
	ab = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto x
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		g = ac
		goto i
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	g = ae
	goto i
}
func Fn5845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, z, aA, t, A, aB, aC, c, aD, B, C, aE, aF, aG, aH int32
	var aI, D, E, u, aJ, aK, aL, aM, aN, F, aO, G, aP, aQ, d, H int32
	var aR, aS, aT, aU, I, J, K, L, aV, n, aW, N, aX, aY, v, aZ int32
	var O, a0, a1, f, o, a2, P, a3, Q, a4, a5, e, p, R, a6, S int32
	var a7, T, a8, a9, U, ba, bb, bc, bd, V, W, g, X, Y, Z, aa int32
	var be, bf, ab, ac, w, ad, ae, af, ag, ah, ai, aj, ak, q, bg, bh int32
	var bi, al, am, an, x, y, ao, ap, aq, h, ar, j, k, as, at, i int32
	var r, au, av, s, aw, ax, ay, l int32
	var bj int64
	_, _, _ = aI, aM, bi
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto j
	}
	if l2 != 0 {
		goto k
	}
	A = 0
	aB = m.G1
	aC = Fn5817(m, l3, l1+l2<<2, b+56, b+72, A, t, aB+640)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aC < A {
		goto q
	}
	if c != 0 {
		goto r
	}
	B = b + 56
s:
	C = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 640
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, C+96562, b+48)
	a = m.M
q:
	if c == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn5720(m, ay+618, 273, ay+1906)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = i
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		l = i
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = i
	goto c
e:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		i = k
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		i = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i = k
	goto d
a:
	ar = m.G1
	Fn5720(m, ar+618, h, ar+1906)
	a = m.M
	j = c
	k = 0
	goto e
h:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5720(m, ao+618, y, ao+1906)
	a = m.M
	aq = 0
	if ap != 0 {
		j = ap
		k = aq
		goto e
	}
	i = aq
	goto d
f:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		h = o
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	an = 276
	if am != 0 {
		h = an
		goto a
	}
	x = e
	y = an
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 640
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 29262
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, q+106450, b+16)
	a = m.M
	goto b
t:
	aN = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[87])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if G == 0 {
		goto u
	}
	aP = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	d = aP
v:
	H = 274
	if d == 0 {
		h = H
		goto a
	}
	aR = m.G26
	if d == aR {
		goto l
	}
	aS = m.G14
	if d == aS {
		goto l
	}
	aT = m.G5
	if d != aT {
		goto w
	}
l:
	aU = m.G26
	J = base.B2i32(d == aU)
x:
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
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if J == 0 {
		goto y
	}
	aW = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[87])))
	if n == 0 {
		goto z
	}
	aX = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	v = aX
A:
	if v != 0 {
		j = c
		k = v
		goto e
	}
	h = 275
	goto a
j:
	if l2 != 0 {
		goto k
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 640
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, u+96562, b)
	a = m.M
	goto b
r:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aD != 0 {
		goto t
	}
	B = b + 56 | 4
	goto s
u:
	aQ = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	d = aQ
	goto v
B:
	if 1073741823 < p {
		h = o
		goto a
	}
	aj = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	ak = 276
	if aj == 0 {
		x = f
		y = ak
		goto h
	}
	h = ak
	goto a
C:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		h = H
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	ai = 274
	if ah != 0 {
		h = ai
		goto a
	}
	x = d
	y = ai
	goto h
w:
	I = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if I < 0 {
		goto C
	}
	J = I
	goto x
y:
	aZ = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[88])))
	if n == 0 {
		goto D
	}
	a0 = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	f = a0
E:
	o = 276
	if f == 0 {
		h = o
		goto a
	}
	a2 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[89])))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if Q == 0 {
		goto F
	}
	a4 = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, P)
	a = m.M
	e = a4
G:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == 0 {
		goto B
	}
	if 1073741823 < p {
		goto n
	}
	R = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	a6 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[90])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a7)+64))
	if T == 0 {
		goto H
	}
	a8 = m.G1
	a9 = m.Env.Py_EnterRecursiveCall(m, a8+14230)
	a = m.M
	if a9 != 0 {
		goto f
	}
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, e, S, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if U != 0 {
		g = U
		goto o
	}
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba != 0 {
		goto f
	}
	bb = m.G1
	bc = m.G24
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+53042)
	a = m.M
	goto f
z:
	aY = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	v = aY
	goto A
D:
	a1 = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	f = a1
	goto E
F:
	a5 = m.Env.PyObject_GetAttr(m, f, P)
	a = m.M
	e = a5
	goto G
o:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
I:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ab = m.Env.PyObject_VectorcallMethod(m, bf, b+56, int32(-2147483647), aa)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto i
	}
	w = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		ae = w
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad
J:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if ab == 0 {
		h = o
		goto a
	}
	j = c
	k = ab
	goto e
H:
	V = 0
	W = m.Env.PyObject_Call(m, e, S, V)
	a = m.M
	if W == V {
		goto f
	}
	g = W
	goto o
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
	a1 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[92])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 39483
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107070
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, w+106450, b)
	a = m.M
b:
	P = m.G1
	Fn7155(m, P+39392, 87, P+2472)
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
	Fn7155(m, az+39392, i, az+2472)
	a = m.M
	s = 0
	goto k
d:
	Q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[93])))
	B = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[95])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[96])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[93])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[94])))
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
	aF = Fn7261(m, l3, l1+l2<<2, b+64, b+60, l2, y, aE+39483)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 39483
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107070
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, u+106450, b+32)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	h = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[98])))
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
func Fn7439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, H, aF, A, B, I, C, J, aG, aH, K, aI, L, aJ, N int32
	var D, aK, q, aL, aM, aN, r, O, P, s, Q, E, F, R, aO, S int32
	var aP, T, aQ, k, aR, U, V, W, aS, aT, aU, t, X, Y, Z, d int32
	var aa, u, G, aV, aW, ab, n, c, g, ac, f, o, e, aX, ad, aY int32
	var ae, aZ, a0, af, ag, ah, a1, ai, a2, aj, a3, a4, j, a5, a6, h int32
	var ak, al, a7, am, a8, an, a9, ba, ao, v, ap, aq, ar, as, at, au int32
	var w, x, av, aw, ax, ay, i, az, l, y, aA, aB, z, aC, aD, p int32
	var bb int64
	_, _, _ = aN, aR, aU
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	bb = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto f
	}
	if A == 0 {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 86927
	aR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto t
	}
	U = k + 7868
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if l2 < 1 {
		goto v
	}
	V = 2
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	if l2 < 1 {
		goto x
	}
	W = k + 29262
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, k+106450, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	Z = m.G1
	Fn7312(m, Z+83636, 666, Z+3488)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		p = l
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		p = l
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		p = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = l
	goto e
a:
	az = m.G1
	Fn7312(m, az+83636, i, az+3488)
	a = m.M
	l = 0
	goto h
b:
	if n == 0 {
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		e = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
	e = g
c:
	aX = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[101])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aY)+76))
	if ae == 0 {
		goto A
	}
	aZ = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, e)
	a = m.M
	af = aZ
B:
	if 0 <= af {
		goto C
	}
	w = 677
	x = e
D:
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		i = w
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aw
	if aw != 0 {
		i = w
		goto a
	}
	ax = w
	ay = x
E:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	i = ax
	goto a
j:
	aa = m.G26
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = base.B2i32(d == aa)
	if d == aa {
		n = G
		c = u
		g = d
		goto b
	}
	aV = m.G14
	if d == aV {
		n = G
		c = u
		g = d
		goto b
	}
	aW = m.G5
	if d == aW {
		n = G
		c = u
		g = d
		goto b
	}
	ab = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ab {
		n = ab
		c = u
		g = d
		goto b
	}
	i = 684
	goto a
k:
	switch l2 + -1 {
	case 0:
		E = 0
		goto n
	case 1:
		goto F
	default:
		goto s
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
l:
	aG = m.G1
	aH = Fn7418(m, l3, l1+l2<<2, b+56, b+72, l2, A, aG+86927)
	a = m.M
	if aH < 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K != 0 {
		D = K
		goto G
	}
	aI = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < L {
		goto H
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = L + 1
H:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	D = N
G:
	if l2 != 0 {
		d = D
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aK != 0 {
		d = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, q+106450, b+32)
	a = m.M
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	goto l
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	if E != 0 {
		d = E
		goto j
	}
	aO = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < S {
		goto L
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = S + 1
L:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = 0
	c = aQ
	g = T
	goto b
F:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	E = s
	goto n
t:
	U = k + 8549
	goto u
v:
	V = 1
	goto w
x:
	W = k + 107070
	goto y
z:
	f = m.Env.PyList_New(m, int32(0))
	a = m.M
	if f == 0 {
		i = 684
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	if o == 1073741823 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		e = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = f
	goto c
A:
	a0 = m.Env.PyObject_SetAttr(m, c, ad, e)
	a = m.M
	af = a0
	goto B
C:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	a1 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[101])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if aj == 0 {
		goto N
	}
	a3 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	j = a3
O:
	if j != 0 {
		goto P
	}
	i = 693
	goto a
N:
	a4 = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	j = a4
	goto O
P:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[102])))
	h = m.Env.PyUnicode_Join(m, a6, j)
	a = m.M
	if h == 0 {
		w = 693
		x = j
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	a7 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[103])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if an == 0 {
		goto Q
	}
	a9 = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, h)
	a = m.M
	ao = a9
R:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if ao < 0 {
		goto S
	}
	if 1073741823 < v {
		goto q
	}
	ap = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		l = aq
		goto h
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	l = as
	goto h
Q:
	ba = m.Env.PyObject_SetAttr(m, c, am, h)
	a = m.M
	ao = ba
	goto R
S:
	if !(v <= 1073741823) {
		i = 685
		goto a
	}
	at = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	au = 685
	if at != 0 {
		i = au
		goto a
	}
	ax = au
	ay = h
	goto E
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
	aE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aZ = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[105])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, o+106450, b)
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
	Fn7457(m, aA+93741, 87, aA+2538)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29262
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, x+106450, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[106])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[107])))
	if W < 1 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aR != 20 {
		goto l
	}
	X = m.G1
	Y = W + -1
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[107]))) = Y
	h = *(*int32)(unsafe.Add(a, uint32(X+971300+Y<<2)+432))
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
	q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109])))
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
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
	aL = Fn7545(m, l3, K, b+56, b+72, l2, n, aK+94558)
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
	aG = Fn7545(m, l3, K, b+56, b+72, l2, n, aF+94558)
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
	Fn7457(m, am+93741, 87, am+2538)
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
func Fn8376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, d, aE, g, aF, A, aG, aH, aI, t, B, aJ, aK, C, aL, aM int32
	var aN, h, D, E, aO, aP, e, F, G, n, aQ, aR, aS, aT, H, I int32
	var J, K, aU, L, u, aV, N, aW, aX, f, j, aY, O, aZ, P, a0 int32
	var a1, Q, a2, a3, a4, a5, R, S, b, T, U, a6, a7, a8, a9, V int32
	var W, k, X, v, Y, ba, l, Z, o, aa, ab, bb, p, bc, bd, ac int32
	var q, w, ad, be, bf, bg, ae, bh, af, x, ag, bi, bj, bk, ah, bl int32
	var ai, aj, i, ak, al, bm, bn, r, am, y, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, c, z, bo, aB, s, aC int32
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
	A = 202
	if l2 == 0 {
		c = A
		goto a
	}
	aG = m.G1
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	m.Env.PyErr_SetString(m, aI, aG+68036)
	a = m.M
	c = A
a:
	z = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bo == z {
		s = z
		goto d
	}
	aB = m.G1
	Fn8354(m)
	a = m.M
	Fn8160(m, aB+75299, c, aB+1010)
	a = m.M
	s = z
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8171(m, l0)
	a = m.M
	aC = s
p:
	m.G0 = d + 32
	return aC
q:
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	B = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aJ = m.G9
	aK = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[113])))
	if B == aJ {
		goto r
	}
	aL = m.G10
	if B != aL {
		goto s
	}
r:
	aM = Fn8361(m, t, C)
	a = m.M
	h = aM
t:
	if h != 0 {
		goto u
	}
	c = 204
	goto a
s:
	aN = m.Env.PyObject_GetItem(m, t, C)
	a = m.M
	h = aN
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
v:
	E = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	e = m.Env.PyObject_VectorcallMethod(m, aP, d+24, int32(-2147483646), int32(0))
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	n = 205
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
		goto w
	}
h:
	aT = m.G26
	I = base.B2i32(e == aT)
x:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if I == 0 {
		goto b
	}
	aU = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[116])))
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if N == 0 {
		goto y
	}
	aW = m.T0[N].(func(*base.Module, int32, int32) int32)(m, u, L)
	a = m.M
	f = aW
z:
	j = 206
	if f == 0 {
		c = j
		goto a
	}
	aY = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[117])))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aZ)+64))
	if P == 0 {
		goto A
	}
	a0 = m.G1
	a1 = m.Env.Py_EnterRecursiveCall(m, a0+14230)
	a = m.M
	if a1 != 0 {
		goto e
	}
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, f, O, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Q != 0 {
		b = Q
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
	m.Env.PyErr_SetString(m, a5, a3+53042)
	a = m.M
e:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		c = j
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = j
	goto a
B:
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ax {
		c = j
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	if ay != 0 {
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = j
	goto a
C:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		c = n
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = n
	goto a
w:
	H = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if H < 0 {
		goto C
	}
	I = H
	goto x
b:
	bb = m.G1
	p = 207
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[118])))
	ac = m.Env.PySequence_Contains(m, bc, bd)
	a = m.M
	if ac < 0 {
		c = p
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ac != 1 {
		goto D
	}
	w = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if w != 0 {
		goto E
	}
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 4489
	be = m.G17
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, ad+67446, d)
	a = m.M
	c = p
	goto a
y:
	aX = m.Env.PyObject_GetAttr(m, u, L)
	a = m.M
	f = aX
	goto z
j:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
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
		goto F
	}
l:
	a9 = m.G26
	W = base.B2i32(b == a9)
G:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if W != 0 {
		goto H
	}
	if 1073741823 < k {
		goto m
	}
	X = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		l = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Y + 1
	ba = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = ba
c:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = l
	if o == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
A:
	R = 0
	S = m.Env.PyObject_Call(m, f, O, R)
	a = m.M
	if S == R {
		goto e
	}
	b = S
	goto j
F:
	V = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if V < 0 {
		goto B
	}
	W = V
	goto G
H:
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
	i = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + 1
I:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = al
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	r = m.Env.PyObject_VectorcallMethod(m, bn, d+24, int32(-2147483647), al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto f
	}
	y = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	if y != 0 {
		ao = y
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto f
	}
	ao = an
J:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	if r == 0 {
		c = p
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		s = as
		goto d
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	s = au
	goto d
D:
	x = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if x != 0 {
		goto K
	}
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag + 78662
	bi = m.G17
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, ag+67446, d+16)
	a = m.M
	c = p
	goto a
E:
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ae {
		af = q
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ae + 1
	bh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	af = bh
L:
	aj = af + 24
	goto n
K:
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		ai = q
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ah + 1
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = bl
M:
	aj = ai + 8
	goto n
}
func Fn8737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bp = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[120])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107070
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, u+106450, b)
	a = m.M
a:
	aG = m.G1
	Fn8579(m, aG+89982, 449, aG+1614)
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
	Fn8550(m, l)
	a = m.M
	Fn8550(m, n)
	a = m.M
	Fn8550(m, o)
	a = m.M
	Fn8550(m, p)
	a = m.M
	aC = m.G1
	Fn8579(m, aC+89982, q, aC+1614)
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
	O = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[121])))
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
	aK = Fn8680(m, l3, l1+l2<<2, b+64, b+60, l2, B, aJ+90405)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107070
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+106450, b+32)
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
	T = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[122])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[123])))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a2 = m.G33
	if a1 == a2 {
		d = w
		goto E
	}
	Y = Fn8716(m, w, a0)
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
	ab = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[124])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[123])))
	bh = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bi = m.G33
	if bh == bi {
		g = y
		goto K
	}
	al = Fn8716(m, y, bg)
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
	bj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[127])))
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
	ar = Fn8717(m, b+64, 6, bm+bn+bo+4, ap<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(ap)>>(uint(H)%32))&I|(ao<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(ao)>>(uint(H)%32))&I)|(aq<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(aq)>>(uint(H)%32))&I))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[123])))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ba = m.G33
	if a9 == ba {
		e = x
		goto L
	}
	ae = Fn8716(m, x, a8)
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
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[128])))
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
func Fn8738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bq = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[120])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 89616
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107070
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, w+106450, b)
	a = m.M
a:
	aG = m.G1
	Fn8579(m, aG+89364, 454, aG+1614)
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
	V = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[129])))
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
	x = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[124])))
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
	Q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[128])))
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
	aK = Fn8680(m, l3, l1+l2<<2, b+64, b+60, l2, D, aJ+89616)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 89616
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107070
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, u+106450, b+32)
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
	Fn8550(m, o)
	a = m.M
	Fn8550(m, p)
	a = m.M
	Fn8550(m, r)
	a = m.M
	aC = m.G1
	Fn8579(m, aC+89364, q, aC+1614)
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
	Y = Fn8687(m, aZ)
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
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[123])))
	bc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bd = m.G33
	if bc == bd {
		f = A
		goto K
	}
	ah = Fn8716(m, A, bb)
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
	ak = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[128])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[123])))
	bk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bl = m.G33
	if bk == bl {
		j = B
		goto r
	}
	am = Fn8716(m, B, bj)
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
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[130])))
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
	C = Fn8717(m, b+64, 3, bo+bp+1, aq<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(aq)>>(uint(at)%32))&au|(ap<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(ap)>>(uint(at)%32))&au))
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
func Fn9069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, aF, G, H, e, j, s, I, J, t, aG, aH, K, L, N int32
	var u, v, w, O, P, x, Q, y, aI, R, S, aJ, aK, z, T, A int32
	var U, V, aL, aM, g, W, X, Y, Z, aa, ab, ac, ad, k, ae, l int32
	var aN, aO, aP, f, aQ, af, aR, ag, aS, aT, c, B, aU, ah, ai, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, n, C, D, aj, ak, d int32
	var al, a6, a7, a8, am, h, o, an, a9, ba, i, ao, ap, E, aq, ar int32
	var as, at, F, au, p, av, aw, ax, ay, q, bb, bc, bd, r, az, aA int32
	var aB, aC, aD int32
	var be int64
	_, _ = aP, bd
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aF = m.G1
	G = 1
	if G < l2 {
		goto p
	}
	H = G
q:
	e = m.Env.PyTuple_FromArray(m, l1+4, H+-1)
	a = m.M
	be = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto h
	}
	if l2 == 0 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
r:
	J = 1
	if l2 < J {
		goto t
	}
	t = J
u:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+87)))
	if aH&4 == 0 {
		goto v
	}
	K = 2
	L = l1 + l2<<(uint(K)%32)
	N = t << (uint(K) % 32)
	u = b + 64 + N
	v = 0
w:
	w = v << 2
	O = *(*int32)(unsafe.Add(a, uint32(l3+16+w)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if P == 0 {
		goto x
	}
	x = u + 4
	Q = P
	y = b + 52 + N
y:
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aI == O {
		goto z
	}
	R = 4
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if S != 0 {
		x = x + R
		Q = S
		y = y + R
		goto y
	}
x:
	aJ = m.G1
	aK = Fn9017(m, O, b+64, u, b+56, aJ+88044)
	a = m.M
	switch aK + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto A
	}
i:
	V = v + 1
	if V != j {
		v = V
		goto w
	}
B:
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < l2 {
		f = g
		goto d
	}
	W = (1 - l2) & 7
	if W == 0 {
		ab = l2
		goto C
	}
	X = l2
	Y = W
D:
	if g == 0 {
		goto j
	}
	Z = X + 1
	aa = Y + -1
	if aa != 0 {
		X = Z
		Y = aa
		goto D
	}
	ab = Z
C:
	if uint32(l2+6) < 7 {
		f = g
		goto d
	}
	ac = ab + -1
E:
	if g == 0 {
		goto j
	}
	ad = ac + 8
	if ad != 0 {
		ac = ad
		goto E
	}
	f = g
d:
	aQ = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[132])))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if ag == 0 {
		goto F
	}
	aS = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, f, af)
	a = m.M
	c = aS
G:
	if c == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G33
	if B != aU {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		d = c
		goto I
	}
	ai = ah + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	D = ai
	aj = c
J:
	if 1073741823 < D {
		goto k
	}
	ak = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	d = aj
I:
	al = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = Fn9070(m, b+64, 3, a8+38, am<<25>>31+int32(uint32(am)>>2)&7)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto K
	}
	if 1073741823 < o {
		goto l
	}
	an = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	i = Fn8843(m, ba, b+60, -2147483647)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		goto a
	}
	E = 0
	Fn8888(m, i, E, E, E)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar == 0 {
		F = i
		goto e
	}
a:
	au = m.G1
	Fn8855(m, au+88017, 282, au+1770)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	m.G0 = b + 80
	return 0
p:
	H = l2
	goto q
b:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aD = m.G1
	Fn8855(m, aD+88017, 281, aD+1770)
	a = m.M
	goto g
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 88044
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, q+106450, b+32)
	a = m.M
	goto c
h:
	if l2 < 1 {
		goto L
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	f = k
	goto d
t:
	t = l2
	goto u
v:
	aL = m.G1
	aM = Fn9019(m, l3, b+64, b+52, t, j, aL+88044, 1)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto B
A:
	A = *(*int32)(unsafe.Add(a, uint32(L+w)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto i
z:
	z = *(*int32)(unsafe.Add(a, uint32(L+w)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 88044
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 107070
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, l+106450, b)
	a = m.M
	goto b
F:
	aT = m.Env.PyObject_GetAttr(m, f, af)
	a = m.M
	c = aT
	goto G
e:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto a
K:
	if 1073741823 < o {
		goto a
	}
	at = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto a
	}
	F = d
	goto e
P:
	if 1073741823 < C {
		goto a
	}
	as = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as == 0 {
		F = c
		goto e
	}
	goto a
H:
	aV = m.G27
	if B != aV {
		goto Q
	}
	aW = m.G27
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+44))
	aY = m.T0[aX].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	n = aY
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto P
	}
	D = C
	aj = n
	goto J
Q:
	aZ = m.G25
	if B == aZ {
		a0 = m.G25
		a1 = *(*int32)(unsafe.Add(a, uint32(a0)+44))
		a2 = m.T0[a1].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		n = a2
		goto o
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[135])))
	a5 = m.Env.PyObject_Format(m, c, a4)
	a = m.M
	n = a5
	goto o
}
func Fn9380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aE, b, L, j, N, x, O, y, P, z, Q, aF, aG, A, R int32
	var B, S, C, T, k, aH, aI, aJ, aK, aL, U, V, D, E, aM, F int32
	var G, e, f, aN, aO, aP, aQ, W, X, l, H, I, J, Y, aR, Z int32
	var aa, n, aS, aT, ab, ac, ad, ae, c, af, ag, ah, aU, o, aV, aW int32
	var ai, aX, p, aj, ak, g, al, am, an, ao, ap, aq, d, q, ar, as int32
	var r, at, au, s, av, aw, h, t, aY, aZ, a0, u, ax, ay, v, az int32
	var aA, w, aB, aC, aD, i int32
	var a1, a2 int64
	_, _, _ = aJ, aS, a0
	K = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == K {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	N = l1 + l2<<2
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 40147
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29262
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, k+106450, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn9199(m, aD+40142, 164, aD+3054)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 40147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29262
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+106450, b+32)
	a = m.M
	goto b
u:
	h = f + 2
	goto a
v:
	h = f + 3
	goto a
w:
	h = l2 + E
	goto a
e:
	X = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[138])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[139])))
	if Y < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aR != 92 {
		goto o
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[139]))) = aa
	n = *(*int32)(unsafe.Add(a, uint32(Z+985924+aa<<2)+1628))
	base.MemoryFill(m, n, int32(0), int32(92))
	aS = m.Env.PyObject_Init(m, n, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
A:
	aU = m.G2
	o = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[141])))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143])))
	p = Fn9362(m, aV, aU+5271, aW, c, ai, ai, aX)
	a = m.M
	if p == 0 {
		g = c
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		d = p
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		i = d
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		i = d
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = d
	goto d
q:
	U = 3
	V = l2 & U
	if V == U {
		G = l2
		goto B
	}
	D = b + 80 + l2<<2
	E = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if aM == 0 {
		goto w
	}
	F = E + 1
	if V^F != 3 {
		D = D + 4
		E = F
		goto C
	}
	G = l2 + F
B:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + G<<2
	f = G
D:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN == 0 {
		h = f
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aO != 0 {
		goto E
	}
	h = f + 1
	goto a
r:
	aK = m.G1
	aL = Fn9350(m, l3, N, b+64, b+80, l2, j, aK+40147)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aF = m.G1
	aG = Fn9350(m, l3, N, b+64, b+80, l2, j, aF+40147)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aQ == 0 {
		goto v
	}
	W = f + 4
	if W != 3 {
		e = e + 16
		f = W
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	d = aq
	goto f
i:
	al = m.G1
	Fn9199(m, al+40142, 164, al+3054)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		d = 0
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	ao = 0
	if an != 0 {
		d = ao
		goto f
	}
	ap = g
	aq = ao
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+152))
	ab = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto x
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		g = ac
		goto i
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	g = ae
	goto i
}
func Fn9389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, au, c, av, A, B, N, aw, ax, h, u, ay, az, aA, v, O int32
	var g, aB, P, aC, aD, aE, aF, Q, w, aG, aH, aI, R, S, aJ, x int32
	var b, aK, T, aL, aM, aN, aO, k, C, U, V, aP, W, aQ, aR, aS int32
	var aT, aU, X, aV, Y, aW, l, aX, D, d, aY, aZ, Z, a0, E, aa int32
	var a1, ab, f, a2, a3, a4, a5, a6, y, ac, ad, a7, z, F, ae, af int32
	var ag, ah, ai, n, aj, G, H, I, a8, a9, J, ak, ba, bb, o, p int32
	var q, al, bc, bd, K, e, am, an, i, ao, ap, be, bf, r, aq, j int32
	var ar, as, at, s int32
	var bg int64
	var t float64
	_, _ = aA, aI
	L = 0
	au = m.G0
	c = au - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = L
	av = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bg
	if l3 == L {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 50899
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w + 107070
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, w+106450, c)
	a = m.M
b:
	at = m.G1
	Fn9199(m, at+50894, 252, at+3054)
	a = m.M
	s = 0
f:
	m.G0 = c + 80
	return s
j:
	if g == 0 {
		s = j
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		s = j
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		s = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = j
	goto f
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	be = m.G14
	bf = m.G26
	if i != 0 {
		goto u
	}
	r = be
v:
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		j = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
	j = r
	goto j
a:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		i = e
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = e
	goto c
d:
	e = 0
	goto a
k:
	e = base.B2i32(K == 0)
	goto a
w:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = bc - bd
	goto k
e:
	Fn9167(m, p)
	a = m.M
	Fn9167(m, q)
	a = m.M
	al = m.G1
	Fn9199(m, al+50894, 253, al+3054)
	a = m.M
	j = 0
	goto j
x:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	x = 0
	b = Fn9390(m, g, x, x)
	a = m.M
	if b != 0 {
		goto y
	}
	p = 0
	q = x
	goto e
z:
	if h == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
g:
	aB = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[145])))
	aC = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aC != 0 {
		goto x
	}
	aD = m.G1
	aE = m.G19
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+72122)
	a = m.M
	Q = 0
	p = Q
	q = Q
	goto e
m:
	if l2 != 1 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		g = v
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
	g = v
	goto g
n:
	aw = m.G1
	ax = Fn9350(m, l3, l1+l2<<2, c+64, c+76, l2, A, aw+50899)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ax < 0 {
		goto z
	}
	if l2 != 0 {
		g = h
		goto g
	}
	if h != 0 {
		g = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u + 50899
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u + 107070
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, u+106450, c+32)
	a = m.M
	goto b
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = B
	goto n
y:
	aK = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[146])))
	if b == T {
		i = 1
		goto c
	}
	aL = m.G5
	if b == aL {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = m.G33
	if aM != aN {
		goto B
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aO != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = k & 32
	U = int32(uint32(k)>>2) & 7
	if U == 1 {
		goto C
	}
	if U != 2 {
		goto D
	}
	if C == 0 {
		goto E
	}
	if k&64 != 0 {
		goto F
	}
	V = 28
G:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(b+V))))
	l = aP
h:
	if l == 46 {
		i = 1
		goto c
	}
l:
	d = m.Env.PyLong_FromLong(m, aJ)
	a = m.M
	if d == 0 {
		p = b
		q = x
		goto e
	}
	aY = m.G5
	if d != aY {
		goto H
	}
	aZ = m.G5
	if b != aZ {
		goto p
	}
	e = 1
	goto a
B:
	aX = m.Env.PyObject_RichCompare(m, b, T, int32(2))
	a = m.M
	D = Fn9374(m, aX)
	a = m.M
	if 0 <= D {
		goto I
	}
	p = b
	q = 0
	goto e
D:
	if C == 0 {
		goto J
	}
	if k&64 != 0 {
		goto K
	}
	X = 28
L:
	Y = b + X
M:
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	l = aW
	goto h
E:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	l = aU
	goto h
C:
	if C == 0 {
		goto N
	}
	if k&64 != 0 {
		goto O
	}
	W = 28
P:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+W))))
	l = aQ
	goto h
F:
	V = 20
	goto G
N:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	l = aS
	goto h
O:
	W = 20
	goto P
J:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Y = aV
	goto M
K:
	X = 20
	goto L
I:
	if D != 0 {
		i = D
		goto c
	}
	goto l
q:
	p = b
	q = d
	goto e
i:
	if 0 <= o {
		e = o
		goto a
	}
	goto q
p:
	ba = m.Env.PyObject_RichCompare(m, b, d, int32(2))
	a = m.M
	bb = Fn9374(m, ba)
	a = m.M
	o = bb
	goto i
H:
	if b == d {
		e = 1
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = m.G25
	if Z != a0 {
		goto Q
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(E) {
		goto R
	}
	aa = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_eq(t, base.F64_convert_i32_s(a1*(aa-E&3))) != 0 {
		e = aa
		goto a
	}
	goto d
Q:
	a7 = m.G27
	if Z != a7 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z != F {
		goto S
	}
	n = int32(uint32(z) >> 3)
T:
	if n == 0 {
		e = 1
		goto a
	}
	if n == 1 {
		goto w
	}
	aj = n<<2 + 8
	G = n
	H = b + aj
	I = d + aj
U:
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	J = a8 - a9
	if uint32(G) < 2 {
		K = J
		goto k
	}
	ak = -4
	if J == 0 {
		G = G + -1
		H = H + ak
		I = I + ak
		goto U
	}
	K = J
	goto k
R:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(t)<<1) {
		goto d
	}
	ab = E & 3
	if base.F64_ge(t, float64(0)) == 0 {
		goto V
	}
	if 1 < uint32(ab) {
		goto d
	}
	if base.F64_lt(t, float64(1.073741824e+09)) != 0 {
		goto d
	}
W:
	f = m.Env.PyObject_RichCompare(m, b, d, int32(2))
	a = m.M
	if f == 0 {
		goto q
	}
	a2 = m.G26
	if f == a2 {
		goto r
	}
	a3 = m.G14
	if f == a3 {
		goto r
	}
	a4 = m.G5
	if f != a4 {
		goto X
	}
r:
	a5 = m.G26
	y = base.B2i32(f == a5)
Y:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		o = y
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		o = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = y
	goto i
V:
	if ab == 0 {
		goto d
	}
	if base.F64_gt(t, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto W
X:
	a6 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	y = a6
	goto Y
S:
	ae = 3
	af = z & ae
	if af != F&ae {
		e = 0
		goto a
	}
	ag = 0
	ah = 3
	ai = int32(uint32(z) >> (uint(ah) % 32))
	if base.B2i32(ai-int32(uint32(F)>>(uint(ah)%32)) != ag)&base.B2i32(af != 1) != 0 {
		e = ag
		goto a
	}
	n = ai
	goto T
u:
	r = bf
	goto v
}
func Fn9635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	a4 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[148])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 74196
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+106450, b)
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
	Fn9539(m, aA+74190, 148, aA+2456)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 74196
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29262
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+106450, b+32)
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
	d = Fn9626(m, F, p, p)
	a = m.M
	if d == p {
		goto x
	}
	W = 0
	aQ = Fn9627(m, F, W, aP)
	a = m.M
	if W <= aQ {
		goto y
	}
	r = 160
h:
	aq = m.G1
	Fn9539(m, aq+74190, r, aq+2456)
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
	aJ = Fn9618(m, l3, L, b+64, b+56, l2, n, aI+74196)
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
	aE = Fn9618(m, l3, L, b+64, b+56, l2, n, aD+74196)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	q = Fn9538(m, j, ag, ah)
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
	Fn9539(m, ab+74190, 159, ab+2456)
	a = m.M
	e = p
	goto f
y:
	X = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[150])))
	G = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[151])))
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
	aa = Fn9548(m, G)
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
func Fn9647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	a4 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[148])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+106450, b)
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
	Fn9539(m, aA+5296, 192, aA+2456)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29262
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+106450, b+32)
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
	d = Fn9626(m, F, p, p)
	a = m.M
	if d == p {
		goto x
	}
	W = 0
	aQ = Fn9627(m, F, W, aP)
	a = m.M
	if W <= aQ {
		goto y
	}
	r = 195
h:
	aq = m.G1
	Fn9539(m, aq+5296, r, aq+2456)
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
	aJ = Fn9618(m, l3, L, b+64, b+56, l2, n, aI+5302)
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
	aE = Fn9618(m, l3, L, b+64, b+56, l2, n, aD+5302)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	q = Fn9538(m, j, ag, ah)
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
	Fn9539(m, ab+5296, 194, ab+2456)
	a = m.M
	e = p
	goto f
y:
	X = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[150])))
	G = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[152])))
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
	aa = Fn9548(m, G)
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
func Fn9796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bb = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[153])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 37502
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107070
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+106450, b)
	a = m.M
a:
	av = m.G1
	Fn9695(m, av+37497, 29, av+3039)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[157])))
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
	Fn9695(m, aA+37497, 36, aA+3039)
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
	aa = Fn9700(m, k, X, Y)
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
	Fn9695(m, au+37497, at, au+3039)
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
	aK = Fn9797(m, l3, l1+l2<<2, b+56, b+52, l2, A, aJ+37502)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 37502
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107070
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+106450, b+32)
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
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[155])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[154])))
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
func Fn9822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a7 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[159])))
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
	ai = d + 29262
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, d+106450, b)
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
	Fn9695(m, an+5414, 220, an+3039)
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
	Fn9695(m, aB+5414, 237, aB+3039)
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
	aw = Fn9700(m, g, au, av)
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
	ap = Fn9707(m, I)
	a = m.M
	if ap == 0 {
		goto i
	}
	c = ap
	goto j
c:
	ae = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[161])))
	I = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[162])))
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
	aK = Fn9797(m, l3, l1+l2<<2, b+80, b+64, l2, y, aJ+5419)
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
	k = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[160])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107070
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, l+106450, b+32)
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
	q = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[160])))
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
	ai = d + 107070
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
func Fn9985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a0 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[164])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 81598
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+106450, b)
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
	Fn9932(m, au+81582, 196, au+3230)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 81598
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29262
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, p+106450, b+32)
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
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[165])))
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
	V = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[166])))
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
	Fn9932(m, ag+81582, af, ag+3230)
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
	aC = Fn9972(m, l3, G, b+64, b+80, l2, l, aB+81598)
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
	ax = Fn9972(m, l3, G, b+64, b+80, l2, l, aw+81598)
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
	Fn9932(m, ad+81582, 197, ad+3230)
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
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[167])))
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
func Fn10172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aw, b, ax, t, u, B, v, ay, az, g, l, aA, aB, aC, n int32
	var C, c, h, aD, aE, aF, o, aG, aH, aI, D, E, F, G, H, p int32
	var w, aJ, aK, aL, I, J, aM, aN, e, K, L, N, O, aO, aP, q int32
	var P, x, Q, R, S, T, U, aQ, V, aR, W, aS, aT, d, r, aU int32
	var aV, aW, aX, X, Y, Z, aa, aY, ab, aZ, ac, a0, a1, f, ad, ae int32
	var af, a2, a3, s, ag, y, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var i, ar, as, at, z, j, au, av, k int32
	var a4 int64
	_, _ = aC, aI
	A = 0
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	ax = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == A {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 56971
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107070
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, o+106450, b)
	a = m.M
a:
	as = m.G1
	Fn10023(m, as+56946, 466, as+1036)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
d:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		k = j
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto c
f:
	at = m.G1
	Fn10023(m, at+56946, 467, at+1036)
	a = m.M
	z = 0
	if c == z {
		k = z
		goto c
	}
	j = z
	goto d
s:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	G = b + 68
	H = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[169])))
	w = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[170])))
	if w != aJ {
		goto u
	}
	I = 24
v:
	J = *(*int32)(unsafe.Add(a, uint32(p+I)))
	if J == 0 {
		goto l
	}
	aM = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, G, -2147483646, 0)
	a = m.M
	e = aM
w:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if e == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
x:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	q = m.Env.PyObject_VectorcallMethod(m, aP, b+64, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto g
	}
	x = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		R = x
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto g
	}
	R = Q
y:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if q == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	aQ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[172])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if W == 0 {
		goto z
	}
	aS = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = aS
A:
	r = 468
	if d == 0 {
		i = r
		goto b
	}
	aU = m.G26
	if d == aU {
		goto o
	}
	aV = m.G14
	if d == aV {
		goto o
	}
	aW = m.G5
	if d != aW {
		goto B
	}
o:
	aX = m.G26
	Y = base.B2i32(d == aX)
C:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if Y == 0 {
		goto h
	}
	aY = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[172])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if ac == 0 {
		goto D
	}
	a0 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	f = a0
E:
	ad = 469
	if f == 0 {
		i = ad
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
F:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	s = m.Env.PyObject_VectorcallMethod(m, a3, b+64, int32(-2147483647), af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto i
	}
	y = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		ai = y
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah
G:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if s == 0 {
		i = ad
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		j = am
		goto d
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	j = ao
	goto d
H:
	if g == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto s
	}
	aD = m.G1
	aE = m.G6
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+52889)
	a = m.M
	goto f
j:
	if l2 != 1 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		c = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
	c = n
	goto e
k:
	v = 0
	ay = m.G1
	az = Fn10124(m, l3, l1+l2<<2, b+64, v, b+60, l2, t, ay+56971, v)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az < v {
		goto H
	}
	if l2 != 0 {
		c = g
		goto e
	}
	if g != 0 {
		c = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 56971
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107070
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, l+106450, b+32)
	a = m.M
	goto a
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < B {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto k
l:
	aN = m.Env.PyObject_VectorcallDict(m, p, G, int32(-2147483646), int32(0))
	a = m.M
	e = aN
	goto w
u:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(w)+85)))
	if aK&8 == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)+28))
	I = aL
	goto v
z:
	aT = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = aT
	goto A
b:
	ar = m.G1
	Fn10023(m, ar+56946, i, ar+1036)
	a = m.M
	j = 0
	goto d
J:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		i = r
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		i = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = r
	goto b
B:
	X = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if X < 0 {
		goto J
	}
	Y = X
	goto C
D:
	a1 = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	f = a1
	goto E
}
func Fn10459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	a1 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[174])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 72983
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29262
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+106450, b)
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
	Fn10304(m, aA+72957, 650, aA+2132)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 72983
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29262
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+106450, b+32)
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
	aR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[175])))
	F = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[176])))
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
	l = Fn10296(m, k, ae, af)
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
	aJ = Fn10396(m, l3, J, b+56, b+72, l2, p, aI+72983)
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
	aE = Fn10396(m, l3, J, b+56, b+72, l2, p, aD+72983)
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
	Fn10304(m, ap+72957, 652, ap+2132)
	a = m.M
	goto q
N:
	ao = m.G1
	Fn10304(m, ao+72957, 651, ao+2132)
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
	Z = Fn10297(m, F)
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
	Fn10304(m, an+72957, 652, an+2132)
	a = m.M
	goto q
}
func Fn10607(m *base.Module) int32 {
	a := m.M
	var S, b, w, c, d, T, U, V, W, X, Y, Z, aa, x, r, ab int32
	var ac, ad, ae, af, y, j, ag, ah, ai, aj, ak, al, z, s, am, an int32
	var ao, ap, aq, A, k, ar, as, at, au, av, aw, B, l, ax, ay, az int32
	var aA, aB, aC, C, n, aD, aE, aF, aG, aH, aI, D, f, aJ, aK, aL int32
	var aM, aN, aO, aP, E, o, aQ, aR, aS, aT, aU, aV, F, g, aW, aX int32
	var aY, aZ, a0, a1, a2, G, p, a3, a4, a5, a6, a7, a8, H, e, a9 int32
	var ba, bb, bc, bd, be, bf, bg, I, h, bh, bi, bj, bk, bl, bm, bn int32
	var J, q, bo, bp, bq, br, bs, bt, K, i, bu, bv, bw, bx, by, bz int32
	var bA, L, N, O, u, P, v, Q, R, t int32
	S = m.G0
	b = S - 80
	m.G0 = b
	w = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		t = w
		goto b
	}
	d = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	x = Fn10627(m, b+60, b+64, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185]))) = x
	if x == 0 {
		goto a
	}
	r = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[182])))
	ae = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[188])))
	af = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[189])))
	y = Fn10627(m, b+56, b+64, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[190]))) = y
	if y == 0 {
		goto a
	}
	j = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[193])))
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[194])))
	z = Fn10627(m, b+52, b+64, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[195]))) = z
	if z == 0 {
		goto a
	}
	s = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[182])))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[188])))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[189])))
	A = Fn10627(m, b+48, b+64, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[197]))) = A
	if A == 0 {
		goto a
	}
	k = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[193])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194])))
	B = Fn10627(m, b+44, b+64, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[199]))) = B
	if B == 0 {
		goto a
	}
	l = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[182])))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[202])))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[203])))
	C = Fn10627(m, b+40, b+64, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[204]))) = C
	if C == 0 {
		goto a
	}
	n = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182])))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[207])))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[208])))
	D = Fn10627(m, b+36, b+64, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[209]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213])))
	E = Fn10627(m, b+32, b+64, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214]))) = E
	if E == 0 {
		goto a
	}
	o = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[182])))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[216])))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[217])))
	F = Fn10627(m, b+28, b+64, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[218]))) = F
	if F == 0 {
		goto a
	}
	g = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221])))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[222])))
	G = Fn10627(m, b+24, b+64, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[223]))) = G
	if G == 0 {
		goto a
	}
	p = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[182])))
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[225])))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[217])))
	H = Fn10627(m, b+20, b+64, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[226]))) = H
	if H == 0 {
		goto a
	}
	e = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228])))
	I = Fn10627(m, b+16, b+64, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[229]))) = I
	if I == 0 {
		goto a
	}
	h = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	J = Fn10627(m, b+12, b+64, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234]))) = J
	if J == 0 {
		goto a
	}
	q = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[182])))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[236])))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[237])))
	K = Fn10627(m, b+8, b+64, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[238]))) = K
	if K == 0 {
		goto a
	}
	i = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240])))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	L = Fn10627(m, b+4, b+64, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[241]))) = L
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		t = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	u = 0
	if O == u {
		R = u
		goto c
	}
	t = u
b:
	m.G0 = b + 80
	return t
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = R
	goto b
a:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		t = w
		goto b
	}
	v = -1
	Q = P + v
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		t = v
		goto b
	}
	R = v
	goto c
}
func Fn10998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aE, b, aF, v, w, G, x, aG, aH, f, r, aI, aJ, aK, s int32
	var H, y, I, aL, z, aM, i, J, t, aN, aO, aP, K, L, N, aQ int32
	var aR, aS, O, c, P, aT, A, aU, j, Q, R, aV, aW, aX, S, d int32
	var aY, T, aZ, U, a0, a1, e, V, W, a2, a3, B, C, X, Y, Z int32
	var aa, k, g, ab, ac, ad, l, ae, af, ag, ah, a4, a5, D, E, ai int32
	var aj, ak, al, n, h, am, an, ao, ap, aq, ar, as, at, au, av, o int32
	var aw, ax, ay, az, aA, p, u, aB, aC, aD, q int32
	var a6 int64
	_, _ = aK, aP
	F = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	aF = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	if l3 == F {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 14811
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 107070
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+106450, b)
	a = m.M
b:
	aD = m.G1
	Fn10735(m, aD+14779, 504, aD+3421)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		q = p
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		q = p
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q = p
	goto c
a:
	aA = m.G1
	Fn10735(m, aA+14779, 511, aA+3421)
	a = m.M
	p = 0
	goto k
d:
	P = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[243])))
	A = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[245])))
	aU = *(*int32)(unsafe.Add(a, uint32(A)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aT, A, aU)
	a = m.M
	if j == 0 {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		d = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
	d = j
l:
	aY = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[246])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if U == 0 {
		goto x
	}
	a0 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	e = a0
y:
	if e == 0 {
		o = d
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = m.G32
	if a2 == a3 {
		goto z
	}
	k = e
	g = 0
	ab = b + 60
	ac = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ad = 0
	l = Fn10727(m, k, ab, ac, ad)
	a = m.M
	if g == ad {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if l == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = m.G32
	if a4 == a5 {
		goto B
	}
	n = c
	h = 0
	am = b + 60
	an = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ao = 0
	ap = Fn10727(m, n, am, an, ao)
	a = m.M
	if h == ao {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if ap != 0 {
		p = ap
		goto k
	}
	goto a
D:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto E
	}
	aQ = m.G20
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, N, aR)
	a = m.M
	if aS == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	O = Fn10742(m, z)
	a = m.M
	if O == 0 {
		goto a
	}
	c = O
	goto d
F:
	if f == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
h:
	I = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[243])))
	z = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[244])))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aL, z, aM)
	a = m.M
	if i == 0 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
	c = i
	goto d
i:
	if l2 != 1 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	y = s
	goto h
j:
	x = 0
	aG = m.G1
	aH = Fn10924(m, l3, l1+l2<<2, b+56, x, b+52, l2, v, aG+14811, x)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < x {
		goto F
	}
	if l2 != 0 {
		y = f
		goto h
	}
	if f != 0 {
		y = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 14811
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 107070
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+106450, b+32)
	a = m.M
	goto b
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto j
m:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if o == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
f:
	o = 0
	goto m
w:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto I
	}
	aV = m.G20
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, R, aW)
	a = m.M
	if aX == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	S = Fn10742(m, A)
	a = m.M
	if S == 0 {
		goto f
	}
	d = S
	goto l
x:
	a1 = m.Env.PyObject_GetAttr(m, d, T)
	a = m.M
	e = a1
	goto y
z:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
J:
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
K:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto s
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	k = B
	g = C
	ab = b + 56
	ac = 2
	goto A
B:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ai {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ai + 1
L:
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 1
M:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	n = D
	h = E
	am = b + 56
	an = 2
	goto C
}
func Fn11020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aB, b, aC, v, w, E, x, aD, aE, f, q, aF, aG, aH, r int32
	var F, d, G, H, aI, aJ, k, I, J, K, aK, y, aL, l, L, s int32
	var aM, aN, aO, N, O, P, aP, aQ, aR, Q, c, aS, R, aT, S, aU int32
	var aV, h, aW, aX, z, A, T, U, V, W, n, X, i, Y, Z, e int32
	var aa, ab, ac, ad, ae, af, aY, aZ, B, C, ag, ah, ai, aj, j, ak int32
	var o, al, am, an, ao, ap, aq, ar, as, at, au, t, av, aw, ax, g int32
	var u, ay, az, aA, p int32
	var a0 int64
	_, _ = aH, aO
	D = 0
	aB = m.G0
	b = aB - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	aC = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	if l3 == D {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 20181
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, s+106450, b)
	a = m.M
b:
	aA = m.G1
	Fn10735(m, aA+20149, 685, aA+3421)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		p = g
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		p = g
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		p = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = g
	goto c
t:
	ax = m.G1
	Fn10735(m, ax+20149, 686, ax+3421)
	a = m.M
	g = 0
	goto d
k:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		g = t
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		g = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = t
	goto d
a:
	au = m.G1
	Fn10735(m, au+20149, 687, au+3421)
	a = m.M
	t = 0
	goto k
e:
	aS = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[251])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if S == 0 {
		goto u
	}
	aU = m.T0[S].(func(*base.Module, int32, int32) int32)(m, d, R)
	a = m.M
	h = aU
v:
	if h == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G32
	if aW == aX {
		goto x
	}
	n = c
	X = b + 60
	i = 0
	Y = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	Z = 0
	e = Fn10727(m, n, X, Y, Z)
	a = m.M
	if i == Z {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if e == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = m.G32
	if aY == aZ {
		goto z
	}
	j = 0
	ak = b + 60
	o = e
	al = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	am = 0
	an = Fn10727(m, o, ak, al, am)
	a = m.M
	if j == am {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if an == 0 {
		goto a
	}
	t = an
	goto k
B:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto C
	}
	aP = m.G20
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, P, aQ)
	a = m.M
	if aR == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	Q = Fn10742(m, y)
	a = m.M
	if Q == 0 {
		goto a
	}
	c = Q
	goto e
D:
	if f == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
E:
	H = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	k = m.Env.PyObject_VectorcallMethod(m, aJ, b+56, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto o
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if k == 0 {
		goto t
	}
	K = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[243])))
	y = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[250])))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aK, y, aL)
	a = m.M
	if l == 0 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		c = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = L + 1
	c = l
	goto e
i:
	if l2 != 1 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	d = r
	goto h
j:
	x = 0
	aD = m.G1
	aE = Fn10924(m, l3, l1+l2<<2, b+56, x, b+52, l2, v, aD+20181, x)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE < x {
		goto D
	}
	if l2 != 0 {
		d = f
		goto h
	}
	if f != 0 {
		d = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 20181
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+106450, b+32)
	a = m.M
	goto b
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto j
u:
	aV = m.Env.PyObject_GetAttr(m, d, R)
	a = m.M
	h = aV
	goto v
w:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
x:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
H:
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
I:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	n = z
	X = b + 56
	i = A
	Y = 2
	goto y
z:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ag {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ag + 1
J:
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ah + 1
K:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	j = C
	ak = b + 56
	o = B
	al = 2
	goto A
}
func Fn11343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	a5 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[253])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 25352
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29262
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+106450, b)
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
	Fn11268(m, aA+25310, 99, aA+896)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 25352
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29262
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+106450, b+32)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[254])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[255])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[256])))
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
	Fn11268(m, aq+25310, 118, aq+896)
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
	aJ = Fn11323(m, l3, H, b+64, b+56, l2, p, aI+25352)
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
	aE = Fn11323(m, l3, H, b+64, b+56, l2, p, aD+25352)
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
	W = Fn11277(m, E)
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
	f = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[257])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[258])))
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
func Fn12446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aJ, b, D, j, E, F, U, G, V, H, W, I, X, J, Y int32
	var aK, aL, Z, k, aa, e, ab, l, ac, f, aM, K, aN, L, aO, n int32
	var ad, ae, o, af, N, O, P, ag, Q, ah, R, ai, p, aj, S, q int32
	var ak, g, aP, al, am, aQ, aR, aS, c, d, aT, aU, aV, r, s, an int32
	var ao, t, ap, aq, u, ar, as, v, at, au, w, av, aw, T, x, aW int32
	var aX, aY, y, ax, ay, z, az, aA, A, aB, aC, B, aD, aE, C, aF int32
	var aG, aH, h int32
	var aI, aZ, a0, a1 int64
	_, _, _ = aP, aS, aY
	i = 0
	aJ = m.G0
	b = aJ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	D = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == i {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto d
	}
	if E == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4644
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29262
	aP = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto x
	}
	al = g + 7868
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	if l2 < 3 {
		goto z
	}
	am = 5
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, g+106450, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	aH = m.G1
	Fn12340(m, aH+4631, 221, aH+2383)
	a = m.M
	h = 0
c:
	m.G0 = b + 128
	return h
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 4644
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29262
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, x+106450, b+32)
	a = m.M
	goto d
a:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	r = Fn12447(m, aT, aU, aV, d, c)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		h = r
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		h = r
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		h = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	h = r
	goto c
n:
	switch l2 + -3 {
	case 0:
		N = i
		O = 0
		goto t
	case 1:
		ae = i
		goto u
	case 2:
		goto B
	default:
		goto w
	}
o:
	aK = m.G1
	aL = Fn12418(m, l3, l1+l2<<2, b+64, b+96, l2, E, aK+4644)
	a = m.M
	if aL < 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z != 0 {
		e = Z
		goto C
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	e = k
C:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ab != 0 {
		f = ab
		goto E
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	f = l
E:
	if 2 < uint32(l2) {
		c = f
		d = e
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aM != 0 {
		goto G
	}
	T = l2
	goto i
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	goto o
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto p
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto r
v:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	goto s
G:
	K = l2 + 1
	if K == 3 {
		c = f
		d = e
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+96+K<<2)))
	if aN == 0 {
		T = K
		goto i
	}
	L = l2 + 2
	if L == 3 {
		c = f
		d = e
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if aO == 0 {
		T = L
		goto i
	}
	c = f
	d = e
	goto a
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	if O != 0 {
		S = O
		goto P
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	S = p
P:
	if N != 0 {
		c = N
		d = S
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	c = q
	d = S
	goto a
u:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = af + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	N = ae
	O = o
	goto t
B:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	ae = n
	goto u
x:
	al = g + 8549
	goto y
z:
	am = 3
	goto A
}
