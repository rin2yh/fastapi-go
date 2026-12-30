//go:build !arm64 && !amd64

package p115

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p114"
	"unsafe"
)

func Fn572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+878996+g<<2)+3052))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn1634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bf = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[1])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 61467
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 99017
	aR = m.G26
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+98397, b)
	a = m.M
b:
	R = m.G1
	Fn1560(m, R+61449, 21, R+2901)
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
	Fn1560(m, aF+61449, c, aF+2901)
	a = m.M
	j = 0
	goto e
f:
	aX = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[4])))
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
	d = Fn1554(m, l, Z, aa, ab)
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
	a3 = m.G33
	if d == a3 {
		goto m
	}
	a4 = m.G34
	if d == a4 {
		goto m
	}
	a5 = m.G5
	if d != a5 {
		goto z
	}
m:
	a6 = m.G33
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
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[5])))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ba = m.G15
	if a9 == ba {
		h = v
		goto C
	}
	al = Fn1636(m, v, a8)
	a = m.M
	if al == 0 {
		c = G
		goto a
	}
	h = al
C:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[6])))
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
	bd = m.G39
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	o = Fn1554(m, be, b+60, -2147483647, an)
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
	Fn1592(m, o, ar, ar)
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
	aU = m.G8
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
	aP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	D = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3])))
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
	aL = Fn1635(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aK+61467, C)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 61467
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 99017
	aM = m.G26
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, q+98397, b+32)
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
	Q = Fn1562(m, D)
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
func Fn1653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	bh = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[8])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 87748
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 26280
	aI = m.G26
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+98397, b)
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
	Fn1560(m, aD+87718, 94, aD+2901)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 87748
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 26280
	be = m.G26
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+98397, b+32)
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
	W = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[9])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[10])))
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
	a1 = m.G26
	if c != aa {
		goto A
	}
	aq = 0
	ar = aa
	as = a0 + 59359
	at = a1
B:
	bd = *(*int32)(unsafe.Add(a, uint32(at)))
	m.Env.PyErr_SetString(m, bd, as)
	a = m.M
	f = aq
	g = ar
a:
	Fn1542(m, e)
	a = m.M
	Fn1542(m, f)
	a = m.M
	Fn1542(m, g)
	a = m.M
	au = m.G1
	Fn1560(m, au+87718, 100, au+2901)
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
	aM = Fn1635(m, l3, L, b+56, C, b+72, l2, n, aL+87748, C)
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
	aH = Fn1635(m, l3, L, b+56, z, b+72, l2, n, aG+87748, z)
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
	a3 = m.G23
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
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[11])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a7)+64))
	if ah == 0 {
		goto N
	}
	a8 = m.G1
	a9 = m.Env.Py_EnterRecursiveCall(m, a8+12836)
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
	a5 = m.G23
	r = Fn1554(m, a5, b+60, -2147483647, J)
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
	bb = m.G28
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc != 0 {
		f = d
		g = aj
		goto a
	}
	aq = d
	ar = aj
	as = ba + 47128
	at = bb
	goto B
}
func Fn1660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[13])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 13161
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 26280
	aC = m.G26
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+98397, b)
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
	Fn1560(m, ay+13136, 186, ay+2901)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 13161
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 26280
	aW = m.G26
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+98397, b+32)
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
	U = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[14])))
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
	aQ = m.G33
	if c == aQ {
		goto m
	}
	aR = m.G34
	if c == aR {
		goto m
	}
	aS = m.G5
	if c != aS {
		goto B
	}
m:
	aT = m.G33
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
	Fn1592(m, g, aa, aa)
	a = m.M
	h = 202
b:
	al = m.G1
	Fn1560(m, al+13136, h, al+2901)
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
	aG = Fn1635(m, l3, J, b+64, C, b+80, l2, n, aF+13161, C)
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
	aB = Fn1635(m, l3, J, b+64, y, b+80, l2, n, aA+13161, y)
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
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[15])))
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
func Fn1828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	bb = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[17])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 64735
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 26280
	aF = m.G26
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, s+98397, b)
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
	Fn1768(m, aA+64721, 188, aA+1169)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 64735
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 26280
	a8 = m.G26
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+98397, b+32)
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
	aP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[18])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[19])))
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
	Z = Fn1816(m, V, e)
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
	Fn1768(m, aq+64721, h, aq+1169)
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
	aJ = Fn1815(m, l3, J, b+56, b+72, l2, r, aI+64735)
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
	aE = Fn1815(m, l3, J, b+56, b+72, l2, r, aD+64735)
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
	aR = m.G8
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, X, aS)
	a = m.M
	if aT != 0 {
		goto H
	}
	h = 189
	goto a
o:
	Y = Fn1770(m, F)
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
	ac = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[20])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[20])))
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
	ae = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[21])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aZ)+64))
	if af == 0 {
		goto N
	}
	G = 190
	a0 = m.G1
	a1 = m.Env.Py_EnterRecursiveCall(m, a0+12836)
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
	a4 = m.G28
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	m.Env.PyErr_SetString(m, a5, a3+47128)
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
func Fn1842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	az = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	bb = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[23])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 82867
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 26280
	aC = m.G26
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+98397, b+16)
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
	Fn1768(m, ax+82422, 286, ax+1169)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 82867
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 26280
	a8 = m.G26
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, u+98397, b+48)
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
	aN = m.G15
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
	aP = m.G15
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[24])))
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
	aT = m.G15
	if ad == aT {
		goto q
	}
	aU = m.G5
	if d == aU {
		goto q
	}
	ae = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	aW = m.G26
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, ae+26051, b)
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
	Fn1768(m, aj+82422, 287, aj+1169)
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
	aG = Fn1815(m, l3, J, b+72, b+88, l2, p, aF+82867)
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
	aB = Fn1815(m, l3, J, b+72, b+88, l2, p, aA+82867)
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
	a1 = m.G33
	if d == a0 {
		l = a1
		goto k
	}
M:
	a7 = m.G34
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
	a3 = m.G33
	if c == d {
		l = a3
		goto k
	}
	a4 = m.G34
	a5 = m.G33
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
func Fn2115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn2068(m, aE+74669, 88, aE+1405)
	a = m.M
	l = i
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 99017
	a6 = m.G26
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+98397, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = az
	goto b
x:
	aG = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[25])))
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
	aI = Fn2109(m, l3, l1+l2<<2, b+64, d, b+60, E, v, aH+77850, 1)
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
	m.Env.PyErr_SetString(m, aO, aM+46945)
	a = m.M
c:
	as = m.G1
	Fn2068(m, as+74669, 89, as+1405)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 99017
	aJ = m.G26
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+98397, b)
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
	s = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[26])))
	x = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[27])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[28])))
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
	a0 = m.Env.Py_EnterRecursiveCall(m, aZ+12836)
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
	a3 = m.G28
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+47128)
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
func Fn2258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aG, b, aH, y, z, I, aI, aJ, g, q, aK, aL, aM, r, J int32
	var e, h, aN, A, i, aO, K, B, s, aP, aQ, aR, L, N, O, C int32
	var P, aS, j, c, d, Q, R, aT, aU, l, S, T, aV, U, V, W int32
	var X, Y, Z, aa, ab, o, aW, k, f, aX, ac, aY, aZ, a0, a1, a2 int32
	var D, ad, ae, E, a3, af, F, ag, a4, a5, G, a6, t, ah, u, ai int32
	var aj, ak, v, al, am, an, ao, ap, aq, ar, w, as, at, au, av, aw int32
	var ax, ay, az, a7, aA, aB, aC, n, x, aD, aE, aF, p int32
	var a8 int64
	_, _ = aM, aR
	H = 0
	aG = m.G0
	b = aG - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aH = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	if l3 == H {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 56320
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 99017
	aP = m.G26
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+98397, b)
	a = m.M
a:
	aF = m.G1
	Fn2141(m, aF+56292, 178, aF+2327)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
q:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 1
y:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	l = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483647), R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto r
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aV = m.G1
	if l == 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto s
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if c == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if j == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if d == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto b
	}
A:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		n = aA
		goto t
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	n = aC
t:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		p = n
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		p = n
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		p = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = n
	goto c
B:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
C:
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
D:
	aS = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	j = i
	c = C
	d = aS
	goto q
E:
	if g == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
h:
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(h)+92))
	A = aN
F:
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	if i == 0 {
		goto G
	}
	aO = m.G5
	if i != aO {
		goto B
	}
G:
	K = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if K != 0 {
		A = K
		goto F
	}
	B = 0
	j = B
	c = B
	d = B
	goto q
o:
	if l2 != 1 {
		goto x
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	e = r
	goto h
p:
	aI = m.G1
	aJ = Fn2227(m, l3, l1+l2<<2, b+56, b+52, l2, y, aI+56320)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aJ < 0 {
		goto E
	}
	if l2 != 0 {
		e = g
		goto h
	}
	if g != 0 {
		e = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 56320
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 99017
	aK = m.G26
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+98397, b+32)
	a = m.M
	goto a
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto p
z:
	o = *(*int32)(unsafe.Add(a, uint32(h)+88))
	aW = m.G37
	if o == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int32)(unsafe.Add(a, uint32(aW)))
	if k != f {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = 0
	u = o
K:
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+92))
	v = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = j
	if v == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq == 0 {
		goto A
	}
	goto b
d:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+92))
	w = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = j
	if w == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto l
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if l != 0 {
		goto L
	}
	aw = 180
M:
	if l != 0 {
		goto N
	}
	ax = aV + 2327
O:
	if d == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	a7 = m.G1
	Fn2141(m, a7+56292, aw, ax)
	a = m.M
	n = 0
	goto t
J:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	if ac&67108864 == 0 {
		goto P
	}
	aY = Fn2254(m, k, f)
	a = m.M
	G = aY
u:
	if G == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+88))
	t = a6
v:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = ah
	if t == ah {
		goto i
	}
	u = t
	goto K
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	if -1 < a0 {
		goto e
	}
	if -1 < ac {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if a1&1073741824 == 0 {
		goto e
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a2&64 == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if D == 0 {
		goto Q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if ad < 1 {
		goto d
	}
	ae = ad
	E = D + 16
R:
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a3 == f {
		t = o
		goto v
	}
	af = ae + -1
	if af == 0 {
		goto d
	}
	ae = af
	E = E + 4
	goto R
e:
	a5 = m.Env.PyErr_GivenExceptionMatches(m, k, f)
	a = m.M
	G = a5
	goto u
Q:
	F = k
S:
	if F == 0 {
		goto T
	}
	ag = *(*int32)(unsafe.Add(a, uint32(F)+128))
	if ag != f {
		F = ag
		goto S
	}
	t = o
	goto v
T:
	a4 = m.G30
	G = base.B2i32(f == a4)
	goto u
L:
	aw = 0
	goto M
N:
	ax = 0
	goto O
}
func Fn2597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bf = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[31])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + 81553
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 99017
	aO = m.G26
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+98397, b+16)
	a = m.M
a:
	aC = m.G1
	Fn2491(m, aC+80982, 80, aC+843)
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
	Fn2491(m, ay+80982, p, ay+843)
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
	d = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[32])))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
z:
	aL = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[33])))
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
	aG = Fn2580(m, l3, l1+l2<<2, b+80, z, b+76, l2, x, aF+81553, z)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 81553
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 99017
	aH = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, u+98397, b+48)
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
	L = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[34])))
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
	Q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[35])))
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
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[36])))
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
	U = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[37])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[38])))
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
	ba = m.G15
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	bc = m.G26
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, aj+26051, b)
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
func Fn2605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aJ, b, I, w, x, J, y, K, z, L, A, aK, aL, N, aM int32
	var O, aN, P, B, Q, aO, R, aP, S, C, aQ, l, aR, aS, aT, n int32
	var T, U, o, V, W, p, X, D, E, F, Y, aU, Z, aV, aa, G int32
	var aW, ab, aX, ac, i, c, aY, ad, f, aZ, ae, a0, g, a1, af, ag int32
	var ah, a2, a3, a4, q, ai, aj, r, ak, al, am, a5, an, ao, a6, a7 int32
	var a8, a9, ap, aq, ba, bb, ar, as, bc, at, d, bd, au, be, av, bf int32
	var bg, aw, s, ax, ay, az, aA, H, aB, e, aC, h, t, aD, aE, u int32
	var aF, aG, v, aH, aI, j int32
	var bh, bi int64
	_, _, _ = aT, a1, a4
	k = 0
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == k {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto e
	}
	if w == 0 {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 77850
	a1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	af = g + 7019
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 1 {
		goto y
	}
	ag = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if l2 < 1 {
		goto A
	}
	ah = g + 26280
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	a2 = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, g+98397, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	am = m.G1
	Fn2491(m, am+75973, 104, am+843)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
o:
	ao = 0
	if ao <= an {
		goto C
	}
	e = 119
a:
	aC = m.G1
	Fn2491(m, aC+75973, e, aC+843)
	a = m.M
	h = ao
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		j = h
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		j = h
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = h
	goto c
D:
	a5 = m.Env.PyObject_SetAttr(m, f, ad, i)
	a = m.M
	an = a5
	goto o
d:
	aY = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[41])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)+76))
	if ae == 0 {
		goto D
	}
	a0 = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, f, ad, i)
	a = m.M
	an = a0
	goto o
k:
	switch l2 + -1 {
	case 0:
		D = 0
		E = k
		goto q
	case 1:
		W = k
		goto r
	case 2:
		goto E
	default:
		goto v
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
l:
	A = 0
	aK = m.G1
	aL = Fn2580(m, l3, l1+l2<<2, b+64, A, b+80, l2, w, aK+77850, A)
	a = m.M
	if aL < A {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N != 0 {
		B = N
		goto F
	}
	aM = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < O {
		goto G
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = O + 1
G:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	B = P
F:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		C = Q
		goto H
	}
	aO = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < R {
		goto I
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = R + 1
I:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	C = S
H:
	if l2 != 0 {
		i = B
		c = C
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aQ != 0 {
		i = B
		c = C
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 99017
	aR = m.G26
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, l+98397, b+32)
	a = m.M
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	goto l
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if D != 0 {
		G = D
		goto N
	}
	aU = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < Z {
		goto O
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = Z + 1
O:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	G = aa
N:
	if E != 0 {
		i = G
		c = E
		goto d
	}
	aW = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ab {
		goto P
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = ab + 1
P:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	i = G
	c = ac
	goto d
r:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	D = p
	E = W
	goto q
E:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	W = o
	goto r
w:
	af = g + 7679
	goto x
y:
	ag = 1
	goto z
A:
	ah = g + 99017
	goto B
C:
	a6 = m.G33
	if c == a6 {
		goto s
	}
	a7 = m.G34
	if c == a7 {
		goto s
	}
	a8 = m.G5
	if c != a8 {
		goto S
	}
s:
	a9 = m.G33
	aq = base.B2i32(c == a9)
T:
	if aq == 0 {
		goto U
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G16
	if ba != bb {
		goto V
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		d = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
	d = c
j:
	bd = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[42])))
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(be)+76))
	if av == 0 {
		goto W
	}
	bf = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, f, au, d)
	a = m.M
	aw = bf
X:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw < 0 {
		goto Y
	}
	if 1073741823 < s {
		goto t
	}
	ax = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		h = ay
		goto p
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	h = aA
	goto p
S:
	ap = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ap {
		aq = ap
		goto T
	}
	e = 120
	goto a
U:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bc = m.G16
	at = Fn2482(m, bc, b+68, -2147483648, 0)
	a = m.M
	if at != 0 {
		d = at
		goto j
	}
	e = 120
	goto a
V:
	as = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if as != 0 {
		d = as
		goto j
	}
	e = 120
	goto a
W:
	bg = m.Env.PyObject_SetAttr(m, f, au, d)
	a = m.M
	aw = bg
	goto X
Y:
	H = 120
	if 1073741823 < s {
		e = H
		goto a
	}
	aB = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		e = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = H
	goto a
}
func Fn2768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2688(m, l0)
	a = m.M
	goto l
a:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bl == 0 {
		goto d
	}
	aQ = m.G1
	Fn2775(m)
	a = m.M
	Fn2678(m, aQ+49243, i, aQ+1379)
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
	bd = m.G22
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
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[43])))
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
	aD = Fn2774(m, l0, q, b+12)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[44])))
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
	aV = m.G26
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+35711)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[45])))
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
	a0 = m.G33
	if f == a0 {
		goto w
	}
	a1 = m.G34
	if f == a1 {
		goto w
	}
	a2 = m.G5
	if f != a2 {
		goto N
	}
w:
	a3 = m.G33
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
	a8 = m.G22
	if ag == a8 {
		goto O
	}
	a9 = m.G16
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
	bf = m.G37
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = Fn2702(m, as, bg)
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
func Fn2780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bb = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[47])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 35307
	a2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	aj = h + 7019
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
	al = h + 26280
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	a3 = m.G26
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, h+98397, b)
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
	Fn2678(m, aq+35291, 43, aq+1379)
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
	Fn2678(m, aB+35291, 43, aB+1379)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[51])))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[52])))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[53])))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[54])))
	w = Fn2769(m, a8, a7+1325, a9, c, ay, ay, ba)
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
	s = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[49])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[50])))
	if ag < 1 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if a0 != 36 {
		goto q
	}
	ah = m.G1
	ai = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[50]))) = ai
	d = *(*int32)(unsafe.Add(a, uint32(ah+899780+ai<<2)+500))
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
	aP = Fn2767(m, l3, l1+l2<<2, b+64, b+80, l2, B, aO+35307)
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
	l = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[48])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 35307
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 99017
	aU = m.G26
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, n+98397, b+32)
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
	r = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[48])))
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
	aj = h + 7679
	goto w
x:
	ak = 1
	goto y
z:
	al = h + 99017
	goto A
}
func Fn3017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a5 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[56])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 4591
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 26280
	aJ = m.G26
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+98397, b)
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
	Fn2814(m, aF+4568, 1021, aF+3024)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 4591
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 26280
	a2 = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+98397, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[57])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[58])))
	if ab < 1 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aT != 56 {
		goto o
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[58]))) = ad
	c = *(*int32)(unsafe.Add(a, uint32(ac+900372+ad<<2)+2520))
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
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	q = Fn2982(m, aX, aW+1398, aY, d, aZ, a0, a1)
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
	aN = Fn2916(m, l3, Q, b+64, F, b+80, l2, n, aM+4591, F)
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
	aI = Fn2916(m, l3, Q, b+64, B, b+80, l2, n, aH+4591, B)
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
	Fn2814(m, an+4568, 1021, an+3024)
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
func Fn4266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, I, aH, p, J, y, K, z, L, aI, aJ, A, N, B, O int32
	var q, aK, aL, aM, aN, aO, P, C, D, Q, aP, R, S, E, f, g int32
	var aQ, aR, aS, aT, T, aU, U, V, h, aV, W, aW, aX, X, Y, Z int32
	var aY, F, aZ, k, aa, ab, a0, a1, a2, ac, c, a3, a4, G, H, ad int32
	var ae, af, ag, i, l, ah, ai, aj, d, ak, al, am, an, r, a5, ao int32
	var a6, ap, a7, a8, aq, s, ar, as, at, au, av, e, aw, j, t, ax int32
	var ay, u, az, aA, n, v, a9, ba, bb, w, aB, aC, x, aD, aE, aF int32
	var o int32
	var bc int64
	_, _ = aM, bb
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	bc = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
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
	J = l1 + l2<<2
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 26280
	aK = m.G26
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+98397, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aF = m.G1
	Fn4118(m, aF+74069, 86, aF+924)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 26280
	a9 = m.G26
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, v+98397, b+32)
	a = m.M
	goto c
v:
	n = f + 2
	goto b
w:
	n = f + 3
	goto b
f:
	aU = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[66])))
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	if W == 0 {
		goto x
	}
	aW = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, h, U, V)
	a = m.M
	X = aW
y:
	Y = 0
	if Y <= X {
		goto z
	}
	e = 87
a:
	aw = m.G1
	Fn4118(m, aw+74069, e, aw+924)
	a = m.M
	j = Y
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		o = j
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		o = j
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		o = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = j
	goto e
m:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto A
	}
	C = l2
	D = b + 72 + l2<<2
	Q = P
B:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if aP == 0 {
		n = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto B
	}
	E = R
A:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = E
	g = b + 72 + E<<2
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aQ == 0 {
		n = f
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aR != 0 {
		goto D
	}
	n = f + 1
	goto b
s:
	aN = m.G1
	aO = Fn4246(m, l3, J, b+56, b+72, l2, p, aN+77850)
	a = m.M
	if aO < 0 {
		goto c
	}
	goto m
j:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aI = m.G1
	aJ = Fn4246(m, l3, J, b+56, b+72, l2, p, aI+77850)
	a = m.M
	if aJ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto k
D:
	aS = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aS == 0 {
		goto v
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aT == 0 {
		goto w
	}
	T = f + 4
	if T != 2 {
		f = T
		g = g + 16
		goto C
	}
	goto f
x:
	aX = m.Env.PyObject_SetAttr(m, h, U, V)
	a = m.M
	X = aX
	goto y
z:
	Z = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[67])))
	F = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[68])))
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aY, F, aZ)
	a = m.M
	if k == 0 {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		c = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
	c = k
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = m.G32
	if a3 == a4 {
		goto J
	}
	i = 0
	l = c
	ah = b + 60
	ai = -2147483648
K:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	d = Fn4114(m, l, ah, ai)
	a = m.M
	if i == aj {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	r = 88
	if d == 0 {
		e = r
		goto a
	}
	a5 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[69])))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(a6)+76))
	if ap == 0 {
		goto L
	}
	a7 = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, h, ao, d)
	a = m.M
	aq = a7
M:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq < 0 {
		goto N
	}
	if 1073741823 < s {
		goto p
	}
	ar = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		j = as
		goto l
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	j = au
	goto l
I:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto q
	}
	a0 = m.G8
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, ab, a1)
	a = m.M
	if a2 != 0 {
		goto O
	}
	e = 88
	goto a
q:
	ac = Fn4121(m, F)
	a = m.M
	if ac != 0 {
		c = ac
		goto n
	}
	e = 88
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
J:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
P:
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
Q:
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
	i = H
	l = G
	ah = b + 56
	ai = 1
	goto K
L:
	a8 = m.Env.PyObject_SetAttr(m, h, ao, d)
	a = m.M
	aq = a8
	goto M
N:
	if 1073741823 < s {
		e = r
		goto a
	}
	av = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = r
	goto a
}
func Fn4552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, az, b, aA, v, C, aB, aC, d, D, aD, aE, aF, aG, aH, w int32
	var aI, aJ, aK, aL, E, F, aM, G, aN, H, aO, aP, g, I, J, aQ int32
	var K, L, N, O, aR, x, aS, j, P, Q, aT, aU, aV, R, r, aW int32
	var aX, aY, c, aZ, S, a0, T, a1, a2, h, a3, a4, y, z, U, V int32
	var W, X, Y, k, i, Z, l, aa, ab, ac, ad, ae, af, ag, a5, A int32
	var a6, n, ah, ai, a7, a8, a9, aj, f, ak, s, al, ba, bb, o, am int32
	var an, ao, ap, aq, ar, as, p, at, au, t, av, e, u, aw, ax, ay int32
	var q int32
	var bc int64
	_, _, _ = aH, aL, aY
	B = 0
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	aA = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	if l3 == B {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
	C = 0
	aB = m.G1
	aC = Fn4532(m, l3, l1+l2<<2, b+72, b+68, C, v, aB+60753)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aC < C {
		goto u
	}
	if d != 0 {
		goto v
	}
	D = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D + 60753
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	aF = m.G26
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, D+88246, b+48)
	a = m.M
a:
	ay = m.G1
	Fn4446(m, ay+60725, 128, ay+2028)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		q = e
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		q = e
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q = e
	goto c
d:
	av = m.G1
	Fn4446(m, av+60725, t, av+2028)
	a = m.M
	e = 0
	goto b
e:
	aZ = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[72])))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if T == 0 {
		goto w
	}
	a1 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, S)
	a = m.M
	h = a1
x:
	if h == 0 {
		goto y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = m.G32
	if a3 == a4 {
		goto z
	}
	Y = b + 76
	k = c
	i = 0
	Z = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	l = Fn4444(m, k, Y, Z)
	a = m.M
	if i == 0 {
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
		goto j
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if l != 0 {
		goto B
	}
	t = 131
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 60753
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 26280
	aW = m.G26
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+98397, b+16)
	a = m.M
	goto a
v:
	aM = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[72])))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if H == 0 {
		goto C
	}
	aO = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	g = aO
D:
	if g != 0 {
		goto E
	}
	t = 129
	goto d
u:
	if d == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
h:
	if l2 != 0 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 60753
	aI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	aJ = m.G26
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, w+88246, b)
	a = m.M
	goto a
C:
	aP = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	g = aP
	goto D
E:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aQ = m.G5
	if g != aQ {
		goto F
	}
	K = m.G34
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		e = K
		goto b
	}
	N = m.G34
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	e = N
	goto b
F:
	O = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[73])))
	x = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[74])))
	aS = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aR, x, aS)
	a = m.M
	if j == 0 {
		goto G
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		c = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = P + 1
	c = j
	goto e
G:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto m
	}
	aT = m.G8
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Q, aU)
	a = m.M
	if aV != 0 {
		goto H
	}
	t = 131
	goto d
m:
	R = Fn4449(m, x)
	a = m.M
	if R != 0 {
		c = R
		goto e
	}
	t = 131
	goto d
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
w:
	a2 = m.Env.PyObject_GetAttr(m, d, S)
	a = m.M
	h = a2
	goto x
g:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		e = p
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		e = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = p
	goto b
n:
	p = 0
	goto g
o:
	as = m.G1
	Fn4446(m, as+60725, 132, as+2028)
	a = m.M
	goto n
y:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ar = m.G1
	Fn4446(m, ar+60725, 131, ar+2028)
	a = m.M
	e = 0
	goto b
z:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
I:
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = V + 1
J:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto q
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	Y = b + 72
	k = y
	i = z
	Z = 2
	goto A
B:
	ag = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[73])))
	A = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[75])))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a5, A, a6)
	a = m.M
	if n == 0 {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		f = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	f = n
r:
	ak = m.Env.PyObject_IsInstance(m, l, f)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak == -1 {
		goto L
	}
	if 1073741823 < s {
		goto s
	}
	al = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	ba = m.G34
	bb = m.G33
	if ak != 0 {
		goto M
	}
	o = ba
N:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		p = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
	p = o
	goto g
K:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto O
	}
	a7 = m.G8
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ai, a8)
	a = m.M
	if a9 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	aj = Fn4449(m, A)
	a = m.M
	if aj == 0 {
		goto o
	}
	f = aj
	goto r
L:
	if 1073741823 < s {
		goto t
	}
	an = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	ao = m.G1
	Fn4446(m, ao+60725, 132, ao+2028)
	a = m.M
	goto n
M:
	o = bb
	goto N
}
func Fn4979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, J, aE, o, K, A, L, B, N, aF, aG, C, O, D, P int32
	var p, aH, aI, aJ, aK, aL, Q, E, F, R, aM, S, T, G, i, j int32
	var aN, aO, aP, aQ, U, V, q, H, I, W, aR, X, Y, d, aS, aT int32
	var Z, aa, ab, ac, e, ad, ae, r, s, g, t, aU, c, af, aV, ag int32
	var u, ah, ai, k, aj, ak, al, am, an, ao, ap, aq, ar, as, f, v int32
	var at, au, w, av, aw, l, x, aW, aX, aY, y, ax, ay, z, az, aA int32
	var aB, n int32
	var aZ, h, aC int64
	_, _, _ = aJ, aS, aY
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aZ = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 4457
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 26280
	aH = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+98397, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aB = m.G1
	Fn4607(m, aB+4430, 1243, aB+1913)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 4457
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 26280
	aW = m.G26
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, x+98397, b+32)
	a = m.M
	goto b
t:
	l = i + 2
	goto a
u:
	l = i + 3
	goto a
e:
	V = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[78])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[79])))
	if W < 1 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aR != 60 {
		goto l
	}
	X = m.G1
	Y = W + -1
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[79]))) = Y
	d = *(*int32)(unsafe.Add(a, uint32(X+914436+Y<<2)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	aS = m.Env.PyObject_Init(m, d, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	e = d
v:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
w:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = H
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
x:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[81])))
	g = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[82])))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[83])))
	aU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[84])))
	c = m.Env.X_PyObject_GC_New(m, aU)
	a = m.M
	if c == 0 {
		k = e
		goto h
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+67)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	aV = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aV + 2466
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
y:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	if g == u {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	if s == 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	if t == 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		f = c
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		f = c
		goto f
	}
	ar = e
	as = c
B:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	f = as
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		n = f
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		n = f
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		n = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	n = f
	goto d
p:
	Q = (2 - l2) & 3
	if Q == 0 {
		G = l2
		goto C
	}
	E = l2
	F = b + 72 + l2<<2
	R = Q
D:
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if aM == 0 {
		l = E
		goto a
	}
	S = E + 1
	T = R + -1
	if T != 0 {
		E = S
		F = F + 4
		R = T
		goto D
	}
	G = S
C:
	if uint32(l2+1) < 3 {
		goto e
	}
	i = G
	j = b + 72 + G<<2
E:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if aN == 0 {
		l = i
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aO != 0 {
		goto F
	}
	l = i + 1
	goto a
q:
	aK = m.G1
	aL = Fn4873(m, l3, K, b+56, b+72, l2, o, aK+4457)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto p
j:
	if l2 != 2 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto e
k:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aF = m.G1
	aG = Fn4873(m, l3, K, b+56, b+72, l2, o, aF+4457)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto k
F:
	aP = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aP == 0 {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aQ == 0 {
		goto u
	}
	U = i + 4
	if U != 2 {
		i = U
		j = j + 16
		goto E
	}
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto m
h:
	aj = m.G1
	Fn4607(m, aj+4430, 1243, aj+1913)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		f = 0
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	am = 0
	if al != 0 {
		f = am
		goto f
	}
	ar = k
	as = am
	goto B
l:
	aT = *(*int32)(unsafe.Add(a, uint32(q)+152))
	Z = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if Z != 0 {
		e = Z
		goto v
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		k = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	k = ac
	goto h
}
func Fn4982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a2 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[86])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 47519
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 26280
	aI = m.G26
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, n+98397, b)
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
	Fn4607(m, aE+47492, 1283, aE+1913)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 47519
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 26280
	aZ = m.G26
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, u+98397, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[87])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[88])))
	if Z < 1 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aS != 48 {
		goto o
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[88]))) = ab
	c = *(*int32)(unsafe.Add(a, uint32(aa+914436+ab<<2)+uint32(_consts[89])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[90])))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[91])))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[92])))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[81])))
	q = Fn4890(m, aW, aV+2467, aX, d, aj, aj, aY)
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
	aM = Fn4873(m, l3, O, b+64, b+80, l2, l, aL+47519)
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
	aH = Fn4873(m, l3, O, b+64, b+80, l2, l, aG+47519)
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
	Fn4607(m, am+47492, 1283, am+1913)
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
func Fn4992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aG, j, aH, t, o, I, aI, aJ, aK, J, aL, aM, K, L, u, aN int32
	var N, c, w, O, k, aO, aP, P, aQ, x, Q, y, R, z, S, A int32
	var T, U, aR, aS, aT, V, W, X, Y, Z, aa, ab, v, ac, ad, aU int32
	var ae, B, aV, af, aW, aX, d, p, C, ag, ah, aY, aZ, b, ai, D int32
	var aj, ak, al, a0, q, a1, a2, E, a3, a4, a5, a6, g, a7, a8, a9 int32
	var ba, bb, F, am, an, ao, bc, r, bd, be, G, bf, bg, bh, h, bi int32
	var bj, bk, bl, bm, H, ap, aq, bn, s, ar, as, at, au, bo, av, bp int32
	var aw, bq, ax, br, bs, ay, e, i, f, az, aA, aB, aC, l, bt, aD int32
	var aE, n, aF int32
	_ = aK
	aG = m.G0
	j = aG - 16
	m.G0 = j
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aH != 0 {
		aF = 0
		goto w
	}
	if l2 != 0 {
		goto x
	}
	l = 1450
b:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bt != 0 {
		goto y
	}
	n = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4618(m, l0)
	a = m.M
	aF = n
w:
	m.G0 = j + 16
	return aF
x:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if o == 0 {
		I = m.G1
		*(*int32)(unsafe.Add(a, uint32(j))) = I + 89567
		aI = m.G50
		aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
		aK = m.Env.PyErr_Format(m, aJ, I+9653, j)
		a = m.M
		l = 1451
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aL = m.G22
	if J == aL {
		goto z
	}
	aM = m.G16
	if J != aM {
		goto A
	}
z:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		L = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
	L = 0
B:
	c = o
	w = L
	O = 0
C:
	k = O
D:
	if w != 0 {
		goto E
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = m.G22
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != aP {
		goto F
	}
	if P <= k {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aQ+k<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1073741824 {
		z = x
		S = Q
		goto l
	}
	A = x
m:
	aa = A
	ab = k + 1
G:
	v = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aa
	if v == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	aU = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[93])))
	B = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if af == 0 {
		goto H
	}
	aW = m.T0[af].(func(*base.Module, int32, int32) int32)(m, B, ae)
	a = m.M
	d = aW
I:
	p = 1450
	C = 0
	if d == C {
		e = p
		i = c
		f = C
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ag + 1
J:
	ah = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	b = m.Env.PyObject_VectorcallMethod(m, aZ, j+8, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto i
	}
	D = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		ak = D
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj
K:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if b == 0 {
		e = p
		i = c
		f = C
		goto a
	}
	a0 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[96])))
	a1 = m.G5
	if q != a1 {
		goto L
	}
	a2 = m.G5
	if b != a2 {
		goto e
	}
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
k:
	bo = m.G33
	av = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < av {
		goto M
	}
	bp = m.G33
	*(*int32)(unsafe.Add(a, uint32(bp))) = av + 1
M:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = m.G33
	if 1073741823 < aw {
		n = bq
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	br = m.G33
	if ax != 0 {
		n = br
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bs = m.G33
	n = bs
	goto c
a:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if f == 0 {
		l = e
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		l = e
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		l = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = e
	goto b
o:
	e = 1451
	i = ay
	f = 0
	goto a
A:
	u = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if u == 0 {
		l = 1451
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	if N == 0 {
		ay = u
		goto o
	}
	c = u
	w = N
	O = -1
	goto C
d:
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
	X = m.G34
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		n = X
		goto c
	}
	Z = m.G34
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	n = Z
	goto c
E:
	T = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if T != 0 {
		aa = T
		ab = k
		goto G
	}
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto d
	}
	aR = m.G37
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = Fn4642(m, U, aS)
	a = m.M
	if aT == 0 {
		ay = c
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
	A = z
	goto m
F:
	if P <= k {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+16+k<<2)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		A = y
		goto m
	}
	z = y
	S = R
	goto l
H:
	aX = m.Env.PyObject_GetAttr(m, B, ae)
	a = m.M
	d = aX
	goto I
q:
	if ao != 0 {
		goto j
	}
	bc = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[97])))
	bd = m.G5
	if r != bd {
		goto N
	}
	be = m.G5
	if b != be {
		goto f
	}
	s = 1
g:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	if s == 0 {
		k = ab
		goto D
	}
	goto k
e:
	g = m.Env.PyObject_RichCompare(m, b, q, int32(2))
	a = m.M
	if g != 0 {
		goto O
	}
	e = p
	i = c
	f = b
	goto a
L:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a3 = m.G12
	if E == a3 {
		goto e
	}
	a4 = m.G11
	if E != a4 {
		goto P
	}
	if b == q {
		goto j
	}
	goto e
P:
	a5 = m.G15
	if E != a5 {
		goto e
	}
	if b == q {
		goto j
	}
	a6 = m.Env.PyUnicode_Equal(m, b, q)
	a = m.M
	ao = base.B2i32(a6 != 0)
	goto q
O:
	a7 = m.G33
	if g == a7 {
		goto s
	}
	a8 = m.G34
	if g == a8 {
		goto s
	}
	a9 = m.G5
	if g != a9 {
		goto Q
	}
s:
	ba = m.G33
	F = base.B2i32(g == ba)
R:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if 0 <= F {
		ao = F
		goto q
	}
	e = p
	i = c
	f = b
	goto a
Q:
	bb = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	F = bb
	goto R
S:
	bn = m.Env.PyUnicode_Equal(m, b, r)
	a = m.M
	s = base.B2i32(bn != 0)
	goto g
f:
	h = m.Env.PyObject_RichCompare(m, b, r, int32(2))
	a = m.M
	if h != 0 {
		goto T
	}
	e = p
	i = c
	f = b
	goto a
N:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = m.G12
	if G == bf {
		goto f
	}
	bg = m.G11
	if G != bg {
		goto U
	}
	if b != r {
		goto f
	}
	s = 1
	goto g
U:
	bh = m.G15
	if G != bh {
		goto f
	}
	if b != r {
		goto S
	}
	s = 1
	goto g
T:
	bi = m.G33
	if h == bi {
		goto u
	}
	bj = m.G34
	if h == bj {
		goto u
	}
	bk = m.G5
	if h != bk {
		goto V
	}
u:
	bl = m.G33
	H = base.B2i32(h == bl)
W:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if 0 <= H {
		s = H
		goto g
	}
	e = p
	i = c
	f = b
	goto a
V:
	bm = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	H = bm
	goto W
y:
	aD = 0
	Fn4896(m, aD)
	a = m.M
	aE = m.G1
	Fn4607(m, aE+34517, l, aE+1913)
	a = m.M
	n = aD
	goto c
}
func Fn5636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, J, aD, p, K, y, L, z, N, aE, aF, A, O, B, P int32
	var q, aG, aH, aI, aJ, aK, Q, C, D, R, aL, S, T, E, g, h int32
	var aM, aN, aO, aP, U, V, i, aQ, F, aR, k, W, X, aS, aT, aU int32
	var Y, c, aV, Z, aW, aa, aX, aY, d, r, ab, aZ, a0, G, H, ac int32
	var ad, ae, af, l, ag, j, ah, a1, a2, ai, s, aj, ak, al, am, an int32
	var ao, a3, a4, ap, aq, I, ar, e, as, f, t, at, au, u, av, aw int32
	var n, v, a5, a6, a7, w, ax, ay, x, az, aA, aB, o int32
	var a8 int64
	_, _ = aI, a7
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	a8 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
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
	K = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 56144
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 26280
	aG = m.G26
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, q+98397, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aB = m.G1
	Fn5539(m, aB+56073, 26, aB+2066)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 56144
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 26280
	a5 = m.G26
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, v+98397, b+32)
	a = m.M
	goto c
w:
	n = g + 2
	goto b
x:
	n = g + 3
	goto b
f:
	V = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[100])))
	F = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[101])))
	aR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, F, aR)
	a = m.M
	if k == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		c = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
	c = k
m:
	aV = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[102])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if aa == 0 {
		goto z
	}
	aX = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	d = aX
A:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto B
	}
	if 1073741823 < r {
		goto n
	}
	ab = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = m.G32
	if aZ == a0 {
		goto C
	}
	l = d
	ag = b + 60
	j = 0
	ah = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	ai = 0
	s = Fn5552(m, l, ag, ah, ai)
	a = m.M
	if j == ai {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if s != 0 {
		goto E
	}
	e = 28
a:
	as = m.G1
	Fn5539(m, as+56073, e, as+2066)
	a = m.M
	f = 0
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		o = f
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		o = f
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		o = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = f
	goto e
p:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto F
	}
	C = l2
	D = b + 72 + l2<<2
	R = Q
G:
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if aL == 0 {
		n = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto G
	}
	E = S
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = E
	h = b + 72 + E<<2
H:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if aM == 0 {
		n = g
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aN != 0 {
		goto I
	}
	n = g + 1
	goto b
t:
	aJ = m.G1
	aK = Fn5629(m, l3, K, b+56, b+72, l2, p, aJ+56144)
	a = m.M
	if aK < 0 {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aE = m.G1
	aF = Fn5629(m, l3, K, b+56, b+72, l2, p, aE+56144)
	a = m.M
	if aF < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto l
I:
	aO = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aO == 0 {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aP == 0 {
		goto x
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto H
	}
	goto f
y:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto q
	}
	aS = m.G8
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, X, aT)
	a = m.M
	if aU != 0 {
		goto N
	}
	e = 28
	goto a
q:
	Y = Fn5560(m, F)
	a = m.M
	if Y != 0 {
		c = Y
		goto m
	}
	e = 28
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
z:
	aY = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	d = aY
	goto A
B:
	I = 28
	if 1073741823 < r {
		e = I
		goto a
	}
	ar = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		e = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = I
	goto a
C:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
O:
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
P:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	l = G
	ag = b + 56
	j = H
	ah = 2
	goto D
E:
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a4 = m.G15
	if a3 != a4 {
		goto Q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		f = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ap + 1
	f = i
	goto i
Q:
	aq = m.Env.PyObject_Str(m, i)
	a = m.M
	if aq != 0 {
		f = aq
		goto i
	}
	e = 32
	goto a
}
func Fn6668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bb, j, bc, p, bd, V, be, bf, bg, bh, W, C, bi, X, bj, bk int32
	var h, Y, Z, aa, bl, bm, o, ab, D, ac, ad, ae, bn, bo, bp, bq int32
	var af, ag, br, ah, E, bs, ai, bt, bu, b, y, bv, bw, bx, by, aj int32
	var ak, al, am, z, an, F, bz, bA, s, A, ao, ap, aq, ar, as, at int32
	var G, au, bB, av, aw, c, bC, t, H, bD, d, bE, e, bF, bG, bH int32
	var bI, ax, bJ, ay, I, az, J, K, aA, aB, L, aC, bK, u, aD, N int32
	var O, aE, bL, aF, P, q, bM, bN, bO, B, Q, aG, R, aH, bP, aI int32
	var S, aJ, bQ, aK, v, T, bR, U, bS, f, aL, aM, bT, aN, g, aO int32
	var i, aP, aQ, aR, aS, w, aT, aU, aV, aW, k, l, n, aX, aY, aZ int32
	var a0, a1, a2, a3, bU, bV, r, a4, a5, bW, bX, a6, a7, a8, a9, x int32
	var ba int32
	bb = m.G0
	j = bb - 16
	m.G0 = j
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bc != 0 {
		ba = 0
		goto v
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bd = m.G5
	if l2 == bd {
		goto w
	}
	V = 87
	if l2 == 0 {
		c = V
		goto a
	}
	be = m.G1
	bf = m.G26
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+60006)
	a = m.M
	c = V
a:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bC == 0 {
		goto x
	}
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(t)+88))
	if H != 0 {
		goto y
	}
	d = 0
z:
	bE = m.G37
	e = *(*int32)(unsafe.Add(a, uint32(bE)))
	if d == e {
		f = H
		goto A
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+84))
	if -1 < bG {
		goto h
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if bH&64 == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bI)+84))
	if -1 < ax {
		goto m
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if bJ&64 == 0 {
		goto m
	}
	ay = 1
	if d == e {
		u = ay
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if I == 0 {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 1 <= az {
		goto C
	}
	aD = 0
D:
	U = aD
n:
	if U == 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(t)+88))
	f = bS
A:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = aL
	if f != 0 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	k = bT
	l = aL
	n = aN
d:
	if k == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3 + 43988
	bU = m.G6
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	r = m.Env.PyObject_CallFunction(m, bV, a3+26280, j)
	a = m.M
	if r != 0 {
		goto F
	}
	if f == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 == 0 {
		a8 = f
		goto o
	}
b:
	a9 = m.G1
	Fn6574(m, a9+85870, c, a9+2648)
	a = m.M
x:
	x = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6585(m, l0)
	a = m.M
	ba = x
v:
	m.G0 = j + 16
	return ba
w:
	bh = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[104])))
	C = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if X == 0 {
		goto G
	}
	bj = m.T0[X].(func(*base.Module, int32, int32) int32)(m, C, W)
	a = m.M
	h = bj
H:
	Y = 88
	if h == 0 {
		c = Y
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
I:
	aa = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	o = m.Env.PyObject_VectorcallMethod(m, bm, j+8, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	D = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		ad = D
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac
J:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if o == 0 {
		c = Y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	bn = m.G33
	if o == bn {
		goto p
	}
	bo = m.G34
	if o == bo {
		goto p
	}
	bp = m.G5
	if o != bp {
		goto K
	}
p:
	bq = m.G33
	ag = base.B2i32(o == bq)
L:
	if ag != 0 {
		goto M
	}
	br = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[107])))
	E = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ai == 0 {
		goto N
	}
	bt = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, E, ah)
	a = m.M
	b = bt
O:
	y = 90
	if b == 0 {
		c = y
		goto a
	}
	bv = m.G33
	if b == bv {
		goto q
	}
	bw = m.G34
	if b == bw {
		goto q
	}
	bx = m.G5
	if b != bx {
		goto P
	}
q:
	by = m.G33
	ak = base.B2i32(b == by)
Q:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	if ak == 0 {
		goto R
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+16))
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = an + 1
S:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[108])))
	s = m.Env.PyObject_VectorcallMethod(m, bA, j+8, int32(-2147483647), F)
	a = m.M
	Fn6559(m, z)
	a = m.M
	A = 91
	if s == F {
		c = A
		goto a
	}
	ao = 0
	Fn6605(m, s, ao, ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		c = A
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		c = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = A
	goto a
G:
	bk = m.Env.PyObject_GetAttr(m, C, W)
	a = m.M
	h = bk
	goto H
K:
	af = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= af {
		ag = af
		goto L
	}
	c = 89
	goto a
T:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < av {
		c = y
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	if aw != 0 {
		c = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = y
	goto a
M:
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < au {
		x = G
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = au + 1
	bB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	x = bB
	goto g
N:
	bu = m.Env.PyObject_GetAttr(m, E, ah)
	a = m.M
	b = bu
	goto O
P:
	aj = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if aj < 0 {
		goto T
	}
	ak = aj
	goto Q
R:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		x = ar
		goto g
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	x = at
	goto g
y:
	bD = *(*int32)(unsafe.Add(a, uint32(H)+4))
	d = bD
	goto z
h:
	bR = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	U = bR
	goto n
m:
	if ax&67108864 == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= N {
		goto U
	}
	T = 0
s:
	U = T
	goto n
c:
	aD = u
	goto D
B:
	L = d
V:
	if L == 0 {
		goto W
	}
	aC = *(*int32)(unsafe.Add(a, uint32(L)+128))
	if aC != e {
		L = aC
		goto V
	}
	u = ay
	goto c
C:
	J = I + 16
	K = az + -1
X:
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	aB = base.B2i32(aA == e)
	if aA == e {
		u = aB
		goto c
	}
	if K != 0 {
		J = J + 4
		K = K + -1
		goto X
	}
	u = aB
	goto c
W:
	bK = m.G30
	u = base.B2i32(e == bK)
	goto c
U:
	O = e + 16
	aE = N
Y:
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if d == bL {
		goto Z
	}
	aF = aE + -1
	if aF != 0 {
		O = O + 4
		aE = aF
		goto Y
	}
	P = 0
aa:
	q = *(*int32)(unsafe.Add(a, uint32(e+16+P<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+84))
	if -1 < bN {
		goto e
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if bO&64 == 0 {
		goto e
	}
	B = 1
	if d == q {
		v = B
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if Q == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aG < 1 {
		goto e
	}
	R = Q + 16
	aH = aG
ac:
	bP = *(*int32)(unsafe.Add(a, uint32(R)))
	if bP == q {
		v = B
		goto f
	}
	aI = aH + -1
	if aI == 0 {
		goto e
	}
	R = R + 4
	aH = aI
	goto ac
Z:
	T = 1
	goto s
f:
	T = v
	goto s
ad:
	v = 0
	goto f
e:
	aK = P + 1
	if aK != N {
		P = aK
		goto aa
	}
	goto ad
ab:
	S = d
ae:
	if S == 0 {
		goto af
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if aJ != q {
		S = aJ
		goto ae
	}
	v = B
	goto f
af:
	bQ = m.G30
	if q == bQ {
		v = B
		goto f
	}
	goto e
E:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aO + 1
ag:
	i = m.Env.PyException_GetTraceback(m, f)
	a = m.M
	if i == 0 {
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + 1
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ + 1
ah:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aR + 1
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(t)+92))
	w = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = f
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	if i == 0 {
		k = w
		l = g
		n = 0
		goto d
	}
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		k = w
		l = g
		n = i
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		k = w
		l = g
		n = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = w
	l = g
	n = i
	goto d
u:
	if i != 0 {
		goto aj
	}
	k = w
	l = g
	n = 0
	goto d
o:
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto b
F:
	m.Env.PyException_SetCause(m, r, f)
	a = m.M
	bW = m.G6
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	m.Env.PyErr_SetObject(m, bX, r)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto b
	}
	a8 = r
	goto o
}
func Fn7452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, C, aA, q, D, v, E, w, F, aB, aC, x, G, y, H int32
	var r, aD, aE, aF, aG, aH, I, z, A, J, aI, K, L, B, h, i int32
	var aJ, aK, aL, aM, N, aN, O, j, c, aO, P, aP, aQ, Q, R, e int32
	var aR, S, aS, T, aT, aU, U, V, W, f, aV, X, aW, Y, aX, aY int32
	var Z, aa, ab, g, aZ, ac, a0, ad, a1, a2, ae, af, ag, a3, ah, a4 int32
	var ai, a5, a6, a7, a8, aj, ak, al, am, l, n, an, ao, d, ap, k int32
	var aq, ar, as, at, o, s, a9, ba, bb, t, au, av, u, aw, ax, ay int32
	var p int32
	var bc int64
	_, _ = aF, bb
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	bc = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	if l3 == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto h
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto i
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 26280
	aD = m.G26
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+98397, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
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
	ay = m.G1
	Fn7271(m, ay+75325, 104, ay+1091)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 26280
	a9 = m.G26
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, s+98397, b+32)
	a = m.M
	goto c
t:
	o = h + 2
	goto b
u:
	o = h + 3
	goto b
f:
	aN = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[111])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if P == 0 {
		goto v
	}
	aP = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, j)
	a = m.M
	Q = aP
w:
	R = 0
	if R <= Q {
		goto x
	}
	d = 105
a:
	ap = m.G1
	Fn7271(m, ap+75325, d, ap+1091)
	a = m.M
	k = R
j:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if j == 0 {
		p = k
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		p = k
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		p = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = k
	goto e
l:
	I = (2 - l2) & 3
	if I == 0 {
		B = l2
		goto y
	}
	z = l2
	A = b + 72 + l2<<2
	J = I
z:
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if aI == 0 {
		o = z
		goto b
	}
	K = z + 1
	L = J + -1
	if L != 0 {
		z = K
		A = A + 4
		J = L
		goto z
	}
	B = K
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = B
	i = b + 72 + B<<2
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aJ == 0 {
		o = h
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aK != 0 {
		goto B
	}
	o = h + 1
	goto b
q:
	aG = m.G1
	aH = Fn7424(m, l3, D, b+56, b+72, l2, q, aG+77850)
	a = m.M
	if aH < 0 {
		goto c
	}
	goto l
h:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aB = m.G1
	aC = Fn7424(m, l3, D, b+56, b+72, l2, q, aB+77850)
	a = m.M
	if aC < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
B:
	aL = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aL == 0 {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aM == 0 {
		goto u
	}
	N = h + 4
	if N != 2 {
		h = N
		i = i + 16
		goto A
	}
	goto f
v:
	aQ = m.Env.PyObject_SetAttr(m, c, O, j)
	a = m.M
	Q = aQ
	goto w
x:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		d = 106
		goto a
	}
	aR = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[112])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	if T == 0 {
		goto G
	}
	aT = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, e)
	a = m.M
	U = aT
H:
	if 0 <= U {
		goto I
	}
	l = e
	n = 106
m:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		d = n
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = n
	goto a
G:
	aU = m.Env.PyObject_SetAttr(m, c, S, e)
	a = m.M
	U = aU
	goto H
I:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	f = m.Env.PySet_New(m, int32(0))
	a = m.M
	if f == 0 {
		d = 107
		goto a
	}
	aV = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[113])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if Y == 0 {
		goto J
	}
	aX = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, X, f)
	a = m.M
	Z = aX
K:
	if 0 <= Z {
		goto L
	}
	l = f
	n = 107
	goto m
J:
	aY = m.Env.PyObject_SetAttr(m, c, X, f)
	a = m.M
	Z = aY
	goto K
L:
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
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		d = 108
		goto a
	}
	aZ = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[114])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if ad == 0 {
		goto M
	}
	a1 = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, c, ac, g)
	a = m.M
	ae = a1
N:
	if 0 <= ae {
		goto O
	}
	l = g
	n = 108
	goto m
M:
	a2 = m.Env.PyObject_SetAttr(m, c, ac, g)
	a = m.M
	ae = a2
	goto N
O:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	a3 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[115])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a4)+76))
	if ai == 0 {
		goto P
	}
	a5 = m.G5
	a6 = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ah, a5)
	a = m.M
	aj = a6
Q:
	if 0 <= aj {
		goto R
	}
	d = 109
	goto a
P:
	a7 = m.G5
	a8 = m.Env.PyObject_SetAttr(m, c, ah, a7)
	a = m.M
	aj = a8
	goto Q
R:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		k = ak
		goto j
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	k = am
	goto j
}
func Fn7471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	A = 197
	if l2 == 0 {
		c = A
		goto a
	}
	aG = m.G1
	aH = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	m.Env.PyErr_SetString(m, aI, aG+60006)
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
	Fn7449(m)
	a = m.M
	Fn7271(m, aB+66751, c, aB+1091)
	a = m.M
	s = z
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7282(m, l0)
	a = m.M
	aC = s
p:
	m.G0 = d + 32
	return aC
q:
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	B = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aJ = m.G23
	aK = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[116])))
	if B == aJ {
		goto r
	}
	aL = m.G18
	if B != aL {
		goto s
	}
r:
	aM = Fn7456(m, t, C)
	a = m.M
	h = aM
t:
	if h != 0 {
		goto u
	}
	c = 199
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
	aO = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[118])))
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
	n = 200
	if e == 0 {
		c = n
		goto a
	}
	aQ = m.G33
	if e == aQ {
		goto h
	}
	aR = m.G34
	if e == aR {
		goto h
	}
	aS = m.G5
	if e != aS {
		goto w
	}
h:
	aT = m.G33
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
	L = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[119])))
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
	j = 201
	if f == 0 {
		c = j
		goto a
	}
	aY = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[120])))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aZ)+64))
	if P == 0 {
		goto A
	}
	a0 = m.G1
	a1 = m.Env.Py_EnterRecursiveCall(m, a0+12836)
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
	a4 = m.G28
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	m.Env.PyErr_SetString(m, a5, a3+47128)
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
	p = 202
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[121])))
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
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 4722
	be = m.G9
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, ad+59457, d)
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
	a6 = m.G33
	if b == a6 {
		goto l
	}
	a7 = m.G34
	if b == a7 {
		goto l
	}
	a8 = m.G5
	if b != a8 {
		goto F
	}
l:
	a9 = m.G33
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
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[122])))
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
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag + 69978
	bi = m.G9
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, ag+59457, d+16)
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
func Fn7817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bp = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[123])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 81553
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 99017
	aR = m.G26
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, u+98397, b)
	a = m.M
a:
	aG = m.G1
	Fn7660(m, aG+81130, 449, aG+1735)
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
	Fn7631(m, l)
	a = m.M
	Fn7631(m, n)
	a = m.M
	Fn7631(m, o)
	a = m.M
	Fn7631(m, p)
	a = m.M
	aC = m.G1
	Fn7660(m, aC+81130, q, aC+1735)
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
	O = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[124])))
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
	aK = Fn7760(m, l3, l1+l2<<2, b+64, b+60, l2, B, aJ+81553)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 81553
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 99017
	aL = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+98397, b+32)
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
	T = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[125])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[126])))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a2 = m.G15
	if a1 == a2 {
		d = w
		goto E
	}
	Y = Fn7796(m, w, a0)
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
	ab = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[127])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[126])))
	bh = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bi = m.G15
	if bh == bi {
		g = y
		goto K
	}
	al = Fn7796(m, y, bg)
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
	bj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[130])))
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
	ar = Fn7797(m, b+64, 6, bm+bn+bo+4, ap<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(ap)>>(uint(H)%32))&I|(ao<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(ao)>>(uint(H)%32))&I)|(aq<<(uint(F)%32)>>(uint(G)%32)+int32(uint32(aq)>>(uint(H)%32))&I))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[126])))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ba = m.G15
	if a9 == ba {
		e = x
		goto L
	}
	ae = Fn7796(m, x, a8)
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
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[131])))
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
func Fn7818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bq = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[123])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 80712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 99017
	aR = m.G26
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, w+98397, b)
	a = m.M
a:
	aG = m.G1
	Fn7660(m, aG+80460, 454, aG+1735)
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
	V = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[132])))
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
	x = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[127])))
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
	a6 = m.G15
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
	Q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[131])))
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
	aK = Fn7760(m, l3, l1+l2<<2, b+64, b+60, l2, D, aJ+80712)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 80712
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 99017
	aL = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, u+98397, b+32)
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
	Fn7631(m, o)
	a = m.M
	Fn7631(m, p)
	a = m.M
	Fn7631(m, r)
	a = m.M
	aC = m.G1
	Fn7660(m, aC+80460, q, aC+1735)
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
	aW = m.G11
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
	aY = m.G12
	if W == aY {
		br = *(*float64)(unsafe.Add(a, uint32(d)+8))
		s = base.F64_eq(br, float64(1))
		goto e
	}
	X = 0
	aZ = m.Env.PyObject_RichCompare(m, d, V, int32(2))
	a = m.M
	Y = Fn7767(m, aZ)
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
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[126])))
	bc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bd = m.G15
	if bc == bd {
		f = A
		goto K
	}
	ah = Fn7796(m, A, bb)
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
	ak = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[131])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[126])))
	bk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bl = m.G15
	if bk == bl {
		j = B
		goto r
	}
	am = Fn7796(m, B, bj)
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
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[133])))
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
	C = Fn7797(m, b+64, 3, bo+bp+1, aq<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(aq)>>(uint(at)%32))&au|(ap<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(ap)>>(uint(at)%32))&au))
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
func Fn7844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, N, aJ, v, O, D, P, E, Q, aK, aL, F, R, G, S int32
	var w, aM, aN, aO, aP, aQ, T, H, I, U, aR, V, W, J, k, l int32
	var aS, aT, aU, aV, X, aW, Y, n, e, aX, Z, aY, aZ, c, f, a0 int32
	var aa, a1, ab, a2, a3, g, K, ac, h, ad, ae, af, ag, a4, ah, a5 int32
	var ai, a6, a7, d, L, a8, aj, a9, ak, ba, bb, i, o, al, am, an int32
	var ao, ap, aq, ar, as, p, q, r, s, at, au, av, aw, ax, ay, x int32
	var y, az, aA, j, z, aB, aC, t, A, bc, bd, be, B, aD, aE, C int32
	var aF, aG, aH, u int32
	var bf int64
	_, _ = aO, be
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	bf = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto i
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto j
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 5717
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 26280
	aM = m.G26
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, w+98397, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	aH = m.G1
	Fn7660(m, aH+5698, 864, aH+1735)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 5717
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 26280
	bc = m.G26
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, A+98397, b+32)
	a = m.M
	goto b
x:
	t = k + 2
	goto a
y:
	t = k + 3
	goto a
e:
	aW = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[136])))
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Z == 0 {
		goto z
	}
	aY = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, e, Y)
	a = m.M
	c = aY
A:
	f = 0
	if c == f {
		p = f
		q = f
		r = f
		s = f
		goto f
	}
	a0 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[137])))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if ab == 0 {
		goto B
	}
	a2 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, n, aa)
	a = m.M
	g = a2
C:
	if g != 0 {
		goto D
	}
	K = 0
	p = K
	q = c
	r = K
	s = K
f:
	Fn7631(m, q)
	a = m.M
	Fn7631(m, r)
	a = m.M
	Fn7631(m, s)
	a = m.M
	Fn7631(m, p)
	a = m.M
	at = m.G1
	Fn7660(m, at+5698, 866, at+1735)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au != 0 {
		x = au
		y = f
		goto k
	}
	j = f
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		u = j
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		u = j
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	if aC != 0 {
		u = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = j
	goto d
l:
	T = (2 - l2) & 3
	if T == 0 {
		J = l2
		goto E
	}
	H = l2
	I = b + 72 + l2<<2
	U = T
F:
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if aR == 0 {
		t = H
		goto a
	}
	V = H + 1
	W = U + -1
	if W != 0 {
		H = V
		I = I + 4
		U = W
		goto F
	}
	J = V
E:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = J
	l = b + 72 + J<<2
G:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if aS == 0 {
		t = k
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aT != 0 {
		goto H
	}
	t = k + 1
	goto a
u:
	aP = m.G1
	aQ = Fn7760(m, l3, O, b+56, b+72, l2, v, aP+5717)
	a = m.M
	if aQ < 0 {
		goto b
	}
	goto l
i:
	if l2 != 2 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto e
j:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	aK = m.G1
	aL = Fn7760(m, l3, O, b+56, b+72, l2, v, aK+5717)
	a = m.M
	if aL < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto j
H:
	aU = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if aU == 0 {
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if aV == 0 {
		goto y
	}
	X = k + 4
	if X != 2 {
		k = X
		l = l + 16
		goto G
	}
	goto e
z:
	aZ = m.Env.PyObject_GetAttr(m, e, Y)
	a = m.M
	c = aZ
	goto A
k:
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		j = y
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		j = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = y
	goto h
M:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto m
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	x = e
	y = ap
	goto k
B:
	a3 = m.Env.PyObject_GetAttr(m, n, aa)
	a = m.M
	g = a3
	goto C
D:
	ac = 0
	h = Fn7776(m, c, g, ac)
	a = m.M
	if h == 0 {
		p = ac
		q = c
		r = g
		s = 0
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	a4 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[137])))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ai == 0 {
		goto N
	}
	a6 = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, e, ah)
	a = m.M
	d = a6
O:
	L = 0
	if d == L {
		aq = L
		goto q
	}
	a8 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[136])))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ak == 0 {
		goto P
	}
	ba = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, n, aj)
	a = m.M
	i = ba
Q:
	if i == 0 {
		ar = L
		as = d
		goto r
	}
	o = Fn7776(m, d, i, 0)
	a = m.M
	if o != 0 {
		goto R
	}
	p = 0
	q = i
	r = d
	s = h
	goto f
N:
	a7 = m.Env.PyObject_GetAttr(m, e, ah)
	a = m.M
	d = a7
	goto O
r:
	p = ar
	q = 0
	r = as
	s = h
	goto f
q:
	ar = aq
	as = 0
	goto r
P:
	bb = m.Env.PyObject_GetAttr(m, n, aj)
	a = m.M
	i = bb
	goto Q
R:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	ap = m.Env.PyNumber_FloorDivide(m, h, o)
	a = m.M
	if ap != 0 {
		goto M
	}
	aq = o
	goto q
}
func Fn8173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aI, b, aJ, G, H, Q, I, aK, aL, h, y, aM, aN, aO, z int32
	var R, c, aP, S, aQ, T, aR, A, aS, aT, aU, U, V, aV, B, J int32
	var W, f, aW, X, aX, Y, aY, aZ, i, Z, C, a0, aa, a1, ab, a2 int32
	var a3, o, ac, ad, D, a4, ae, a5, af, a6, a7, d, ag, a8, a9, ba int32
	var bb, ah, ai, aj, j, ak, al, am, an, g, bc, ao, bd, ap, be, bf int32
	var e, bg, bh, bi, bj, aq, ar, k, as, at, au, av, l, n, p, K int32
	var L, aw, bk, ax, N, O, ay, az, aA, aB, aC, q, r, s, t, u int32
	var v, w, aD, aE, E, F, aF, aG, aH, x int32
	var bl int64
	_, _ = aO, aU
	P = 0
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	aJ = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == P {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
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
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 87212
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 99017
	aS = m.G26
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, A+98397, b)
	a = m.M
a:
	aH = m.G1
	Fn7935(m, aH+87120, 400, aH+1860)
	a = m.M
	x = 0
d:
	m.G0 = b + 80
	return x
i:
	J = 401
	W = 0
	if B != 0 {
		goto r
	}
	Z = 0
s:
	C = 0
	ay = C
	az = C
	aA = Z
	aB = C
	aC = C
t:
	q = ay
	r = az
	s = 0
	t = J
	u = aA
	v = aB
	w = aC
e:
	Fn7894(m, s)
	a = m.M
	Fn7894(m, u)
	a = m.M
	Fn7894(m, v)
	a = m.M
	Fn7894(m, w)
	a = m.M
	Fn7894(m, r)
	a = m.M
	Fn7894(m, q)
	a = m.M
	aD = m.G1
	Fn7935(m, aD+87120, t, aD+1860)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aE == 0 {
		x = W
		goto d
	}
	E = aE
	F = W
u:
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aF {
		x = F
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aG
	if aG != 0 {
		x = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	x = F
	goto d
v:
	aV = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	B = aV
	goto i
w:
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	aP = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[139])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if T == 0 {
		goto v
	}
	aR = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	B = aR
	goto i
g:
	if l2 != 1 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	c = z
	goto f
h:
	I = 0
	aK = m.G1
	aL = Fn8095(m, l3, l1+l2<<2, b+64, I, b+76, l2, G, aK+87212, I)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aL < I {
		goto w
	}
	if l2 != 0 {
		c = h
		goto f
	}
	if h != 0 {
		c = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 87212
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 99017
	aM = m.G26
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, y+98397, b+32)
	a = m.M
	goto a
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Q + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto h
z:
	a4 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[141])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if af == 0 {
		goto A
	}
	a6 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	d = a6
B:
	if d != 0 {
		goto C
	}
	ag = 0
	N = ag
	O = ag
j:
	q = 0
	r = N
	s = i
	t = 402
	u = f
	v = o
	w = O
	goto e
k:
	D = 0
	q = D
	r = D
	s = ac
	t = J
	u = ad
	v = D
	w = D
	goto e
D:
	a0 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[140])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if ab == 0 {
		goto E
	}
	a2 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	o = a2
F:
	if o != 0 {
		goto z
	}
	ac = i
	ad = f
	goto k
r:
	f = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if f == 0 {
		ac = B
		ad = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	aW = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[139])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Y == 0 {
		goto G
	}
	aY = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	i = aY
H:
	if i != 0 {
		goto D
	}
	Z = f
	goto s
G:
	aZ = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	i = aZ
	goto H
E:
	a3 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	o = a3
	goto F
A:
	a7 = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	d = a7
	goto B
C:
	a8 = m.G33
	if d == a8 {
		goto l
	}
	a9 = m.G34
	if d == a9 {
		goto l
	}
	ba = m.G5
	if d != ba {
		goto I
	}
l:
	bb = m.G33
	aj = base.B2i32(d == bb)
J:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj != 0 {
		goto K
	}
	if 1073741823 < j {
		goto m
	}
	ak = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		g = al
		goto b
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	g = an
b:
	bc = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[142])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ap == 0 {
		goto L
	}
	be = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	e = be
M:
	if e != 0 {
		goto N
	}
	N = 0
	O = g
	goto j
I:
	ah = 0
	ai = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ai < ah {
		N = d
		O = ah
		goto j
	}
	aj = ai
	goto J
K:
	if 1073741823 < j {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	if j == 1073741823 {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		g = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = d
	goto b
L:
	bf = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	e = bf
	goto M
N:
	bg = m.G33
	if e == bg {
		goto n
	}
	bh = m.G34
	if e == bh {
		goto n
	}
	bi = m.G5
	if e != bi {
		goto O
	}
n:
	bj = m.G33
	ar = base.B2i32(e == bj)
P:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar != 0 {
		goto Q
	}
	if 1073741823 < k {
		goto o
	}
	as = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		l = at
		goto c
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	l = av
c:
	n = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if n != 0 {
		goto R
	}
	q = 0
	r = l
	s = i
	t = J
	u = f
	v = o
	w = g
	goto e
O:
	aq = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aq {
		ar = aq
		goto P
	}
	q = e
	r = 0
	s = i
	t = 402
	u = f
	v = o
	w = g
	goto e
Q:
	if 1073741823 < k {
		l = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	if k == 1073741823 {
		l = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = e
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = i
	p = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if p == 0 {
		K = 0
		ay = n
		az = K
		aA = f
		aB = K
		aC = K
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		ax = L
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aw + 1
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = bk
S:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ax
	E = c
	F = p
	goto u
}
func Fn8239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, H, aE, p, I, x, J, y, K, z, aF, aG, A, L, B int32
	var N, q, aH, aI, aJ, C, aK, aL, O, D, E, P, aM, Q, R, F int32
	var i, j, aN, aO, aP, aQ, S, aR, T, d, c, aS, U, aT, aU, V int32
	var G, aV, W, aW, X, aX, aY, aZ, a0, Y, a1, Z, a2, aa, a3, a4 int32
	var e, a5, ab, a6, ac, a7, a8, ad, ae, af, a9, ag, ba, ah, bb, bc int32
	var f, bd, ai, be, aj, bf, bg, ak, al, am, an, ao, ap, r, s, aq int32
	var ar, g, as, at, k, l, au, av, h, t, aw, ax, n, u, bh, bi int32
	var bj, v, ay, az, w, aA, aB, aC, o int32
	var bk int64
	_, _ = aJ, bj
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	bk = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	if l3 == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto i
	}
	I = l1 + l2<<2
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 26280
	aH = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, q+98397, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	aC = m.G1
	Fn7935(m, aC+73784, 1138, aC+1860)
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
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 26280
	bh = m.G26
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+98397, b+32)
	a = m.M
	goto c
r:
	n = i + 2
	goto b
s:
	n = i + 3
	goto b
f:
	aR = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[139])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	if U == 0 {
		goto t
	}
	aT = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, d)
	a = m.M
	V = aT
u:
	G = 0
	if G <= V {
		goto v
	}
	g = 1139
a:
	as = m.G1
	Fn7935(m, as+73784, g, as+1860)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		h = G
		goto h
	}
	k = G
	l = at
k:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		h = k
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		h = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = k
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = h
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		o = h
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		o = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = h
	goto e
l:
	O = (2 - l2) & 3
	if O == 0 {
		F = l2
		goto w
	}
	D = l2
	E = b + 72 + l2<<2
	P = O
x:
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if aM == 0 {
		n = D
		goto b
	}
	Q = D + 1
	R = P + -1
	if R != 0 {
		D = Q
		E = E + 4
		P = R
		goto x
	}
	F = Q
w:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = F
	j = b + 72 + F<<2
y:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if aN == 0 {
		n = i
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aO != 0 {
		goto z
	}
	n = i + 1
	goto b
o:
	C = 0
	aK = m.G1
	aL = Fn8095(m, l3, I, b+56, C, b+72, l2, p, aK+77850, C)
	a = m.M
	if aL < C {
		goto c
	}
	goto l
i:
	if l2 != 2 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aF = m.G1
	aG = Fn8095(m, l3, I, b+56, z, b+72, l2, p, aF+77850, z)
	a = m.M
	if aG < z {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto j
z:
	aP = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aP == 0 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aQ == 0 {
		goto s
	}
	S = i + 4
	if S != 2 {
		i = S
		j = j + 16
		goto y
	}
	goto f
t:
	aU = m.Env.PyObject_SetAttr(m, c, T, d)
	a = m.M
	V = aU
	goto u
v:
	aV = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[145])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if X == 0 {
		goto E
	}
	aX = m.G5
	aY = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, aX)
	a = m.M
	Y = aY
F:
	if 0 <= Y {
		goto G
	}
	g = 1140
	goto a
E:
	aZ = m.G5
	a0 = m.Env.PyObject_SetAttr(m, c, W, aZ)
	a = m.M
	Y = a0
	goto F
G:
	a1 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[146])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if aa == 0 {
		goto H
	}
	a3 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	e = a3
I:
	if e != 0 {
		goto J
	}
	g = 1141
	goto a
H:
	a4 = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	e = a4
	goto I
J:
	a5 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[146])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a6)+76))
	if ac == 0 {
		goto K
	}
	a7 = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, e)
	a = m.M
	ad = a7
L:
	if 0 <= ad {
		goto M
	}
	r = 1141
	s = e
N:
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		g = r
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		g = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = r
	goto a
K:
	a8 = m.Env.PyObject_SetAttr(m, c, ab, e)
	a = m.M
	ad = a8
	goto L
M:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	a9 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[147])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ah == 0 {
		goto O
	}
	bb = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, d, ag)
	a = m.M
	f = bb
P:
	if f != 0 {
		goto Q
	}
	g = 1142
	goto a
O:
	bc = m.Env.PyObject_GetAttr(m, d, ag)
	a = m.M
	f = bc
	goto P
Q:
	bd = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[147])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(be)+76))
	if aj == 0 {
		goto R
	}
	bf = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, c, ai, f)
	a = m.M
	ak = bf
S:
	if 0 <= ak {
		goto T
	}
	r = 1142
	s = f
	goto N
R:
	bg = m.Env.PyObject_SetAttr(m, c, ai, f)
	a = m.M
	ak = bg
	goto S
T:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		k = an
		l = c
		goto k
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	k = ap
	l = c
	goto k
}
func Fn9062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aI, b, aJ, C, D, I, aK, aL, i, v, aM, aN, aO, w, J int32
	var d, aP, K, aQ, L, aR, x, aS, aT, aU, N, O, aV, e, p, aW int32
	var P, aX, Q, aY, aZ, j, R, S, T, a0, y, a1, a2, a3, U, c int32
	var V, W, a4, X, a5, Y, a6, a7, g, Z, a8, z, a9, ba, bb, aa int32
	var h, ab, ac, A, bc, bd, be, ad, bf, bg, ae, af, ag, ah, ai, aj int32
	var ak, al, E, bh, f, B, am, an, bi, ao, ap, aq, o, F, q, r int32
	var G, ar, bj, as, at, au, bk, av, aw, ax, ay, az, aA, bl, bm, bn int32
	var aB, aC, aD, k, l, n, aE, bo, s, t, aF, aG, aH, u int32
	var bp int64
	_, _ = aO, aU
	H = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	aJ = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == H {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 81553
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 99017
	aS = m.G26
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, x+98397, b)
	a = m.M
a:
	aH = m.G1
	Fn9008(m, aH+81501, 202, aH+3429)
	a = m.M
	u = 0
c:
	m.G0 = b + 96
	return u
i:
	p = 0
	if e == p {
		k = p
		l = p
		n = p
		goto b
	}
	aW = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[149])))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Q == 0 {
		goto u
	}
	aY = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, e, P)
	a = m.M
	j = aY
v:
	if j != 0 {
		goto w
	}
	R = 0
	k = R
	l = R
	n = e
b:
	Fn8993(m, n)
	a = m.M
	Fn8993(m, k)
	a = m.M
	Fn8993(m, l)
	a = m.M
	aE = m.G1
	Fn9008(m, aE+81501, 203, aE+3429)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = bo
	t = p
x:
	if s == 0 {
		u = t
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		u = t
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		u = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	u = t
	goto c
y:
	aV = m.Env.PyObject_GetAttr(m, d, K)
	a = m.M
	e = aV
	goto i
z:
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
e:
	aP = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[150])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if L == 0 {
		goto y
	}
	aR = m.T0[L].(func(*base.Module, int32, int32) int32)(m, d, K)
	a = m.M
	e = aR
	goto i
g:
	if l2 != 1 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	d = w
	goto e
h:
	aK = m.G1
	aL = Fn9048(m, l3, l1+l2<<2, b+64, b+60, l2, C, aK+81553)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aL < 0 {
		goto z
	}
	if l2 != 0 {
		d = i
		goto e
	}
	if i != 0 {
		d = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 81553
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 99017
	aM = m.G26
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, v+98397, b+32)
	a = m.M
	goto a
s:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto h
u:
	aZ = m.Env.PyObject_GetAttr(m, e, P)
	a = m.M
	j = aZ
	goto v
w:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	a0 = m.G1
	y = m.Env.PyObject_Str(m, j)
	a = m.M
	if y == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[151])))
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a3 = m.G15
	if a2 == a3 {
		c = y
		goto C
	}
	U = Fn9063(m, y, a1)
	a = m.M
	if U == 0 {
		goto k
	}
	c = U
C:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	a4 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[152])))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Y == 0 {
		goto D
	}
	a6 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	g = a6
E:
	if g != 0 {
		goto F
	}
	Z = 0
	k = Z
	l = Z
	n = c
	goto b
k:
	aD = 0
	k = j
	l = aD
	n = aD
	goto b
D:
	a7 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	g = a7
	goto E
F:
	a8 = m.G1
	z = m.Env.PyObject_Str(m, g)
	a = m.M
	if z == 0 {
		k = g
		l = 0
		n = c
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[151])))
	ba = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bb = m.G15
	if ba == bb {
		h = z
		goto m
	}
	aa = Fn9063(m, z, a9)
	a = m.M
	if aa != 0 {
		h = aa
		goto m
	}
	k = g
	l = 0
	n = c
	goto b
m:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	A = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = bf + bg + 3
	af = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ag = 25
	ah = 31
	ai = 2
	aj = 7
	ak = af<<(uint(ag)%32)>>(uint(ah)%32) + int32(uint32(af)>>(uint(ai)%32))&aj | (ad<<(uint(ag)%32)>>(uint(ah)%32) + int32(uint32(ad)>>(uint(ai)%32))&aj)
	al = 4
	if ak < al {
		goto G
	}
	E = al
H:
	bh = *(*int32)(unsafe.Add(a, uint32(A+496208+E<<2)))
	f = m.Env.PyUnicode_New(m, ae, bh)
	a = m.M
	if f == 0 {
		goto d
	}
	B = E >> 1
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if am&32 == 0 {
		goto I
	}
	if am&64 != 0 {
		goto J
	}
	an = 28
K:
	ao = f + an
L:
	ap = int32(base.Ui32(int32(2147483647)) >> (uint(B) % 32))
	if ap < ae {
		goto o
	}
	aq = 0
	o = aq
	F = aq
M:
	q = *(*int32)(unsafe.Add(a, uint32(b+64+F)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r == 0 {
		av = o
		goto N
	}
	if ap-r < o {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if G&32 == 0 {
		goto O
	}
	if G&64 != 0 {
		goto P
	}
	ar = 28
Q:
	as = q + ar
R:
	if int32(uint32(G)>>2)&7 != int32(1)<<(uint(B)%32) {
		goto S
	}
	at = r << (uint(B) % 32)
	if at == 0 {
		goto f
	}
	base.MemoryCopy(m, int32(int64(ao)+int64(o<<(uint(B)%32))), as, at)
f:
	av = r + o
N:
	aw = F + 4
	if aw != 20 {
		o = av
		F = aw
		goto M
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	s = d
	t = f
	goto x
d:
	k = 0
	l = h
	n = c
	goto b
G:
	E = ak
	goto H
I:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ao = bi
	goto L
J:
	an = 20
	goto K
r:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
o:
	bl = m.G1
	bm = m.G35
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+51833)
	a = m.M
	goto r
O:
	bj = *(*int32)(unsafe.Add(a, uint32(q)+28))
	as = bj
	goto R
P:
	ar = 20
	goto Q
S:
	au = 0
	bk = m.Env.PyUnicode_CopyCharacters(m, f, o, q, au, r)
	a = m.M
	if bk < au {
		goto r
	}
	goto f
	goto f
}
func Fn9533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	a1 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[157])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 64688
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 26280
	aF = m.G26
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+98397, b)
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
	Fn9379(m, aA+64662, 650, aA+2242)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 64688
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 26280
	aY = m.G26
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+98397, b+32)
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
	aQ = m.G15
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
	aR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[158])))
	F = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[159])))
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
	l = Fn9371(m, k, ae, af)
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
	aJ = Fn9470(m, l3, J, b+56, b+72, l2, p, aI+64688)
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
	aE = Fn9470(m, l3, J, b+56, b+72, l2, p, aD+64688)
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
	Fn9379(m, ap+64662, 652, ap+2242)
	a = m.M
	goto q
N:
	ao = m.G1
	Fn9379(m, ao+64662, 651, ao+2242)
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
	aT = m.G8
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Y, aU)
	a = m.M
	if aV == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	Z = Fn9372(m, F)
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
	Fn9379(m, an+64662, 652, an+2242)
	a = m.M
	goto q
}
func Fn10231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, H, aB, p, I, y, J, z, K, aC, L, aD, A, N, B int32
	var O, q, aE, aF, aG, aH, P, aI, Q, C, D, R, aJ, S, T, E int32
	var g, h, aK, aL, aM, aN, U, d, aO, aP, aQ, aR, V, W, X, Y int32
	var r, F, aS, aT, aU, Z, aa, aV, aW, c, ab, ac, ad, ae, aX, aY int32
	var af, i, ag, G, ah, ai, aj, aZ, ak, a0, a1, j, a2, s, al, a3 int32
	var am, a4, a5, e, f, an, ao, k, l, ap, aq, t, ar, as, u, at int32
	var au, n, v, a6, a7, a8, w, av, aw, x, ax, ay, az, o int32
	var a9 int64
	_, _ = aG, a8
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	H = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 83647
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 26280
	aE = m.G26
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+98397, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	az = m.G1
	Fn10176(m, az+83523, 90, az+1462)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 83647
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 26280
	a6 = m.G26
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, v+98397, b+32)
	a = m.M
	goto c
s:
	n = g + 2
	goto b
t:
	n = g + 3
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto u
	}
	aO = m.G1
	aP = m.G6
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+46945)
	a = m.M
	e = 0
	f = 100
a:
	an = m.G1
	Fn10176(m, an+83523, f, an+1462)
	a = m.M
	k = e
	l = 0
v:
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		o = l
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		o = l
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = l
	goto e
m:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto w
	}
	C = l2
	D = b + 56 + l2<<2
	R = Q
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aJ == 0 {
		n = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto x
	}
	E = S
w:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = E
	h = b + 56 + E<<2
y:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if aK == 0 {
		n = g
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aL != 0 {
		goto z
	}
	n = g + 1
	goto b
p:
	aH = m.G1
	P = 0
	aI = Fn10222(m, l3, I, b+64, b+56, l2, p, aH+83647, P)
	a = m.M
	if aI < P {
		goto c
	}
	goto m
k:
	if l2 != 2 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aC = m.G1
	L = 0
	aD = Fn10222(m, l3, I, b+64, b+56, l2, p, aC+83647, L)
	a = m.M
	if aD < L {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto l
z:
	aM = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aM == 0 {
		goto s
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aN == 0 {
		goto t
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto y
	}
	goto f
E:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ao + 1
F:
	k = i
	l = i
	goto v
u:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
G:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	X = b + 68
	Y = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[162])))
	F = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[163])))
	if F != aS {
		goto H
	}
	Z = 24
I:
	aa = *(*int32)(unsafe.Add(a, uint32(r+Z)))
	if aa == 0 {
		goto n
	}
	aV = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, X, -2147483646, 0)
	a = m.M
	c = aV
J:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ad = 100
	if c != 0 {
		goto K
	}
	e = 0
	f = ad
	goto a
n:
	aW = m.Env.PyObject_VectorcallDict(m, r, X, int32(-2147483646), int32(0))
	a = m.M
	c = aW
	goto J
H:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(F)+85)))
	if aT&8 == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)+28))
	Z = aU
	goto I
K:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	af = 0
	i = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483646), af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto j
	}
	G = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		ai = G
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah
M:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if i == 0 {
		e = af
		f = ad
		goto a
	}
	aZ = m.G5
	if i != aZ {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	a0 = m.G38
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	j = Fn10173(m, a1, b+68, -2147483647)
	a = m.M
	a2 = m.G5
	s = 102
	if j == ak {
		e = a2
		f = s
		goto a
	}
	Fn10232(m, j)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	a3 = m.G5
	if 1073741823 < al {
		e = a3
		f = s
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	a4 = m.G5
	if am != 0 {
		e = a4
		f = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	a5 = m.G5
	e = a5
	f = s
	goto a
}
func Fn10241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a2 = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[165])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 51354
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 99017
	aK = m.G26
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+98397, b)
	a = m.M
b:
	az = m.G1
	Fn10176(m, az+51285, 119, az+1462)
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
	Fn10176(m, aw+51285, 120, aw+1462)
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
	s = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[162])))
	x = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[163])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[166])))
	y = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[167])))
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
	i = Fn10173(m, k, Z, aa)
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
	g = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[168])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[169])))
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
	m.Env.PyErr_SetString(m, aJ, aH+46945)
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
	aD = Fn10222(m, l3, l1+l2<<2, b+64, b+60, l2, u, aC+51354, E)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 51354
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 99017
	aE = m.G26
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+98397, b+32)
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
	aU = m.G8
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, T, aV)
	a = m.M
	if aW == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn10178(m, y)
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
func Fn11164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	a5 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[171])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 87963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 26280
	az = m.G26
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, o+98397, b)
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
	Fn10864(m, au+87940, 593, au+1359)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 87963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 26280
	a2 = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, s+98397, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[172])))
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
	aD = Fn11049(m, l3, F, b+56, b+72, l2, n, aC+87963)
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
	ay = Fn11049(m, l3, F, b+56, b+72, l2, n, ax+87963)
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
	aN = m.G11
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
	aQ = m.G11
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[173])))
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
	Fn10864(m, al+87940, 596, al+1359)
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
	aX = Fn11108(m, c, f)
	a = m.M
	e = aX
	goto a
p:
	aV = m.G11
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
func Fn11187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, O, aN, t, P, C, Q, D, R, aO, aP, E, S, F, T int32
	var u, aQ, aR, aS, aT, aU, U, G, H, V, aV, W, X, I, l, n int32
	var aW, aX, aY, aZ, Y, a0, Z, d, c, a1, aa, a2, a3, g, ab, J int32
	var ac, ad, ae, K, af, a4, ag, a5, ah, a6, a7, h, ai, aj, ak, al int32
	var L, am, a8, an, a9, ao, ba, bb, i, ap, aq, ar, as, N, at, bc int32
	var au, bd, av, be, bf, j, aw, ax, ay, az, bg, bh, v, aA, w, o int32
	var x, p, q, aB, aC, e, f, aD, aE, k, y, aF, aG, r, z, bi int32
	var bj, bk, A, aH, aI, B, aJ, aK, aL, s int32
	var bl int64
	_, _ = aS, bk
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	bl = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto l
	}
	P = l1 + l2<<2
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 18397
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 26280
	aQ = m.G26
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, u+98397, b)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	aL = m.G1
	Fn10864(m, aL+18374, 743, aL+1359)
	a = m.M
	s = 0
f:
	m.G0 = b + 80
	return s
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 18397
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 26280
	bi = m.G26
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+98397, b+32)
	a = m.M
	goto d
v:
	r = l + 2
	goto a
w:
	r = l + 3
	goto a
g:
	a0 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[174])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if aa == 0 {
		goto x
	}
	a2 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	g = a2
y:
	ab = 745
	J = 0
	if g == J {
		x = ab
		goto h
	}
	ac = m.Env.PySequence_Contains(m, d, g)
	a = m.M
	if ac < 0 {
		p = g
		q = ab
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if ac != 1 {
		goto z
	}
	K = m.G33
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if af < 1073741824 {
		w = af
		o = K
		goto i
	}
	e = c
	f = K
c:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		k = f
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		k = f
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = f
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		s = k
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		s = k
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		s = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = k
	goto f
o:
	U = (2 - l2) & 3
	if U == 0 {
		I = l2
		goto A
	}
	G = l2
	H = b + 72 + l2<<2
	V = U
B:
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	if aV == 0 {
		r = G
		goto a
	}
	W = G + 1
	X = V + -1
	if X != 0 {
		G = W
		H = H + 4
		V = X
		goto B
	}
	I = W
A:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = I
	n = b + 72 + I<<2
C:
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if aW == 0 {
		r = l
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if aX != 0 {
		goto D
	}
	r = l + 1
	goto a
s:
	aT = m.G1
	aU = Fn11049(m, l3, P, b+56, b+72, l2, t, aT+18397)
	a = m.M
	if aU < 0 {
		goto d
	}
	goto o
l:
	if l2 != 2 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto g
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aO = m.G1
	aP = Fn11049(m, l3, P, b+56, b+72, l2, t, aO+18397)
	a = m.M
	if aP < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
D:
	aY = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if aY == 0 {
		goto v
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if aZ == 0 {
		goto w
	}
	Y = l + 4
	if Y != 2 {
		l = Y
		n = n + 16
		goto C
	}
	goto g
x:
	a3 = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	g = a3
	goto y
b:
	Fn10823(m, p)
	a = m.M
	aB = m.G1
	Fn10864(m, aB+18374, q, aB+1359)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aC == 0 {
		k = J
		goto k
	}
	e = aC
	f = J
	goto c
h:
	p = 0
	q = x
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
	e = c
	f = o
	goto c
z:
	a4 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[175])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ah == 0 {
		goto I
	}
	a6 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	h = a6
J:
	ai = 746
	if h == 0 {
		x = ai
		goto h
	}
	aj = m.Env.PySequence_Contains(m, d, h)
	a = m.M
	if aj < 0 {
		p = h
		q = ai
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if aj != 1 {
		goto K
	}
	L = m.G33
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	if am < 1073741824 {
		w = am
		o = L
		goto i
	}
	e = c
	f = L
	goto c
I:
	a7 = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	h = a7
	goto J
K:
	a8 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[174])))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ao == 0 {
		goto L
	}
	ba = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	i = ba
M:
	ap = 747
	if i == 0 {
		x = ap
		goto h
	}
	aq = m.Env.PySequence_Contains(m, c, i)
	a = m.M
	if aq < 0 {
		p = i
		q = ap
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if aq != 1 {
		goto N
	}
	N = m.G33
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if at < 1073741824 {
		w = at
		o = N
		goto i
	}
	e = c
	f = N
	goto c
L:
	bb = m.Env.PyObject_GetAttr(m, d, an)
	a = m.M
	i = bb
	goto M
N:
	bc = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[175])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if av == 0 {
		goto O
	}
	be = m.T0[av].(func(*base.Module, int32, int32) int32)(m, d, au)
	a = m.M
	j = be
P:
	aw = 748
	if j == 0 {
		x = aw
		goto h
	}
	ax = m.Env.PySequence_Contains(m, c, j)
	a = m.M
	if ax < 0 {
		p = j
		q = aw
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	bg = m.G34
	bh = m.G33
	if ax == 1 {
		goto Q
	}
	v = bg
R:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741824 <= aA {
		e = c
		f = v
		goto c
	}
	w = aA
	o = v
	goto i
O:
	bf = m.Env.PyObject_GetAttr(m, d, au)
	a = m.M
	j = bf
	goto P
Q:
	v = bh
	goto R
}
func Fn11200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, aM, b, N, B, C, O, D, P, E, Q, aN, aO, R, aP, o int32
	var S, F, T, aQ, U, aR, V, G, aS, p, aT, aU, aV, q, W, X int32
	var r, Y, Z, s, aa, H, I, J, ab, aW, t, ac, K, aX, ad, aY int32
	var ae, f, g, af, u, L, ag, aZ, ah, ai, c, a0, h, a1, aj, ak int32
	var al, a2, a3, a4, v, am, an, w, ao, ap, aq, a5, ar, as, at, au int32
	var d, av, aw, ax, a6, j, a7, a8, a9, ba, bb, x, ay, az, k, aA int32
	var aB, aC, aD, aE, aF, e, y, aG, aH, z, aI, aJ, A, aK, aL, l int32
	var bc, bd, i int64
	_, _, _, _ = aV, a0, a1, a4
	n = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == n {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 15997
	a1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	aj = h + 7019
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
	al = h + 26280
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	a2 = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, h+98397, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aq = m.G1
	Fn10864(m, aq+15974, 921, aq+1359)
	a = m.M
	l = 0
c:
	m.G0 = b + 96
	return l
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		l = e
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		l = e
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	l = e
	goto c
o:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	e = aF
	goto a
j:
	aA = m.G1
	Fn10864(m, aA+15974, 921, aA+1359)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		e = 0
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	aD = 0
	if aC != 0 {
		e = aD
		goto a
	}
	aE = k
	aF = aD
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = L
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < av {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = av + 1
B:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
D:
	a6 = m.G2
	j = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181])))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183])))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	x = Fn11068(m, a7, a6+5982, a8, d, a9, ba, bb)
	a = m.M
	if x == 0 {
		k = d
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		e = x
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az == 0 {
		aE = d
		aF = x
		goto o
	}
	e = x
	goto a
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+152))
	ar = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if ar != 0 {
		d = ar
		goto p
	}
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		k = as
		goto j
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	k = au
	goto j
d:
	af = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[179])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[180])))
	if ag < 1 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aZ != 52 {
		goto q
	}
	ah = m.G1
	ai = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[180]))) = ai
	c = *(*int32)(unsafe.Add(a, uint32(ah+985892+ai<<2)+4036))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	a0 = m.Env.PyObject_Init(m, c, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto p
k:
	switch l2 + -1 {
	case 0:
		H = 0
		I = n
		goto r
	case 1:
		Z = n
		goto s
	case 2:
		goto E
	default:
		goto u
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
l:
	aN = m.G1
	aO = Fn11049(m, l3, l1+l2<<2, b+64, b+80, l2, B, aN+15997)
	a = m.M
	if aO < 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R != 0 {
		F = R
		goto F
	}
	aP = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[178])))
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	F = o
F:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T != 0 {
		G = T
		goto H
	}
	aQ = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < U {
		goto I
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = U + 1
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
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aS != 0 {
		f = F
		g = G
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 15997
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 99017
	aT = m.G26
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, p+98397, b+32)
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
	aW = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[178])))
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	K = t
N:
	if I != 0 {
		f = K
		g = I
		goto d
	}
	aX = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ad {
		goto P
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = ad + 1
P:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	f = K
	g = ae
	goto d
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	H = s
	I = Z
	goto r
E:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	Z = r
	goto s
v:
	aj = h + 7679
	goto w
x:
	ak = 1
	goto y
z:
	al = h + 99017
	goto A
}
func Fn11756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a3, p, b, a4, a5, C, W, a6, a7, a8, a9, X, ba, bb, k, t int32
	var bc, bd, Y, Z, D, aa, u, be, ab, ac, ad, v, ae, af, ag, E int32
	var ah, bf, ai, F, aj, ak, bg, bh, bi, bj, h, G, g, bk, al, bl int32
	var H, am, I, an, ao, J, K, ap, l, L, aq, ar, bm, bn, bo, N int32
	var as, c, O, w, at, au, av, bp, P, bq, q, aw, ax, br, bs, bt int32
	var ay, i, bu, az, aA, aB, bv, aC, bw, aD, bx, aE, by, bz, bA, r int32
	var aF, aG, bB, bC, bD, aH, bE, aI, n, aJ, aK, aL, aM, aN, Q, aO int32
	var bF, R, bG, bH, x, bI, bJ, s, o, aP, aQ, aR, y, aS, aT, aU int32
	var bK, aV, z, aW, aX, S, aY, bL, aZ, A, a0, a1, T, U, d, e int32
	var f, V, bM, a2, j, B int32
	var bN float64
	a3 = m.G0
	p = a3 - 16
	m.G0 = p
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a4 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
		B = 0
	}
d:
	m.G0 = p + 16
	return B
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11665(m, l0)
	a = m.M
	B = j
	goto d
a:
	Fn11623(m, f)
	a = m.M
	Fn11623(m, d)
	a = m.M
	V = 0
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bM == V {
		j = V
		goto b
	}
	a2 = m.G1
	Fn11758(m)
	a = m.M
	Fn11639(m, a2+20358, e, a2+3007)
	a = m.M
	j = V
	goto b
e:
	d = T
	e = U
	f = 0
	goto a
l:
	d = 0
	e = 125
	f = c
	goto a
y:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aY {
		aZ = S
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aY + 1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = bL
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	B = aZ
	goto d
m:
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		aV = y
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aU + 1
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aV = bK
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	B = aV
	goto d
n:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bF = m.G5
	if aO != bF {
		aR = N
		y = aO
		aS = c
		aT = O
		goto m
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = R
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bH
	x = 130
	bI = m.G39
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	s = Fn11643(m, bJ, p+12, -2147483647)
	a = m.M
	if s == R {
		d = R
		e = x
		f = c
		goto a
	}
	o = 0
	Fn11684(m, s, o, o, o)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aP {
		d = o
		e = x
		f = c
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ
	if aQ != 0 {
		d = o
		e = x
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = o
	e = x
	f = c
	goto a
h:
	if Q == 0 {
		goto y
	}
	goto n
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto o
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		j = aL
		goto b
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	j = aN
	goto b
B:
	m.Env.PyErr_Clear(m)
	a = m.M
	n = l
	goto c
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	if w == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	av = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[186])))
	P = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[187])))
	bq = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bp, P, bq)
	a = m.M
	if q == 0 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		i = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aw + 1
	i = q
q:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = Fn11757(m, bu, i)
	a = m.M
	if 0 <= az {
		goto D
	}
	d = i
	e = 125
	f = c
	goto a
r:
	aq = m.T0[L].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aq != 0 {
		N = ap
		as = aq
		c = l
		O = L
		goto p
	}
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		n = l
		goto c
	}
	bm = m.G37
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = Fn11660(m, ar, bn)
	a = m.M
	if bo != 0 {
		goto B
	}
	d = 0
	e = 123
	f = l
	goto a
j:
	bk = m.G22
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if G != bk {
		goto E
	}
	if al <= h {
		n = g
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	H = *(*int32)(unsafe.Add(a, uint32(bl+h<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	if am < 1073741824 {
		ao = am
		J = H
		goto s
	}
	K = H
t:
	N = h + 1
	as = K
	c = g
	O = 0
	goto p
k:
	if ag != 0 {
		ap = af
		l = v
		L = ag
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = af
	G = bj
	g = v
	goto j
F:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aR = bh
	y = bg
	aS = ac
	aT = bi
	goto m
x:
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	if l2 != 0 {
		goto G
	}
	d = ae
	e = 133
	f = v
	goto a
w:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	if l2 != 0 {
		goto F
	}
	d = ad
	e = 132
	f = ac
	goto a
v:
	a5 = m.G5
	if l2 == a5 {
		goto H
	}
	C = 0
	W = 121
	if l2 == C {
		T = C
		U = W
		goto e
	}
	a6 = m.G1
	a7 = m.G26
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+35711)
	a = m.M
	T = C
	U = W
	goto e
H:
	a9 = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < X {
		goto I
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = X + 1
I:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bc = m.G22
	if t == bc {
		goto J
	}
	bd = m.G16
	if t != bd {
		goto K
	}
J:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		h = Y
		G = t
		g = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	h = Y
	G = t
	g = k
	goto j
K:
	D = 0
	aa = 123
	u = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if u == D {
		T = D
		U = aa
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(be)+112))
	if ab == 0 {
		d = D
		e = aa
		f = u
		goto a
	}
	ap = -1
	l = u
	L = ab
	goto r
G:
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ah {
		ai = E
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ah + 1
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = bf
L:
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto k
s:
	*(*int32)(unsafe.Add(a, uint32(J))) = ao + 1
	K = J
	goto t
E:
	if al <= h {
		n = g
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(g+h<<2+16)))
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < an {
		K = I
		goto t
	}
	ao = an
	J = I
	goto s
C:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto M
	}
	br = m.G8
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, ax, bs)
	a = m.M
	if bt == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ay = Fn11659(m, P)
	a = m.M
	if ay == 0 {
		goto l
	}
	i = ay
	goto q
D:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if az == 0 {
		goto N
	}
	bv = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aC {
		goto O
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = aC + 1
O:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = m.G5
	if 1073741823 < aD {
		j = bx
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	by = m.G5
	if aE != 0 {
		j = by
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bz = m.G5
	j = bz
	goto b
N:
	bA = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[189])))
	if r == aF {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bB = m.G11
	if aG == bB {
		bC = *(*int32)(unsafe.Add(a, uint32(r)+8))
		Q = bC & 1
		goto h
	}
	bD = m.G12
	if aG == bD {
		bN = *(*float64)(unsafe.Add(a, uint32(r)+8))
		Q = base.F64_eq(bN, float64(0))
		goto h
	}
	aH = 0
	bE = m.Env.PyObject_RichCompare(m, r, aF, int32(2))
	a = m.M
	aI = Fn11752(m, bE)
	a = m.M
	if aH <= aI {
		Q = aI
		goto h
	}
	d = aH
	e = 128
	f = c
	goto a
}
func Fn11786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, H, aJ, I, w, x, J, y, K, aK, aL, L, o, N, z int32
	var aM, p, aN, aO, aP, q, O, P, r, Q, A, B, R, s, S, c int32
	var aQ, T, U, aR, C, aS, h, V, e, aT, W, X, Y, aU, aV, aW int32
	var t, Z, aa, ab, ac, aX, aY, aZ, ad, d, a0, a1, D, E, ae, af int32
	var ag, ah, f, i, ai, aj, j, ak, al, am, an, a2, a3, F, G, ao int32
	var ap, aq, ar, g, as, k, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, l, u, aE, aF, v, aG, aH, n int32
	var a4 int64
	_, _, _ = aP, aT, aW
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	a4 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto e
	}
	if w == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 52368
	aT = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	W = e + 7019
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 1 {
		goto z
	}
	X = 2
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	if l2 < 1 {
		goto B
	}
	Y = e + 26280
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aU = m.G26
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, e+98397, b)
	a = m.M
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	ab = m.G1
	Fn11639(m, ab+52361, 326, ab+3007)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		n = l
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		n = l
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		n = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = l
	goto b
c:
	aD = m.G1
	Fn11639(m, aD+52361, 328, aD+3007)
	a = m.M
	l = 0
	goto o
h:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = m.G32
	if a0 == a1 {
		goto D
	}
	f = 0
	i = d
	ai = b + 60
	aj = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	j = Fn11643(m, i, ai, aj)
	a = m.M
	if f == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if j == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G32
	if a2 == a3 {
		goto F
	}
	g = 0
	as = b + 60
	k = c
	at = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	au = Fn11643(m, k, as, at)
	a = m.M
	if g == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if au == 0 {
		goto c
	}
	l = au
	goto o
H:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto I
	}
	aX = m.G8
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, ac, aY)
	a = m.M
	if aZ == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	ad = Fn11659(m, C)
	a = m.M
	if ad == 0 {
		goto h
	}
	d = ad
	goto i
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
J:
	U = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[186])))
	C = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[192])))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aR, C, aS)
	a = m.M
	if h == 0 {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		d = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
	d = h
	goto i
l:
	switch l2 + -1 {
	case 0:
		A = 0
		goto s
	case 1:
		goto K
	default:
		goto w
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
m:
	aK = m.G1
	aL = Fn11735(m, l3, l1+l2<<2, b+56, b+72, l2, w, aK+52368)
	a = m.M
	if aL < 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L != 0 {
		z = L
		goto L
	}
	o = *(*int32)(unsafe.Add(a, uint32(I)+8))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = o
L:
	if l2 != 0 {
		c = z
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aM != 0 {
		c = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 52368
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 99017
	aN = m.G26
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, p+98397, b+32)
	a = m.M
	goto e
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	goto m
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto n
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if A != 0 {
		c = A
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(I)+8))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	c = s
	goto d
K:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	A = r
	goto s
x:
	W = e + 7679
	goto y
z:
	X = 1
	goto A
B:
	Y = e + 99017
	goto C
D:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
S:
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = af + 1
T:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	f = E
	i = D
	ai = b + 56
	aj = 2
	goto E
F:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ao {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ao + 1
U:
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ap + 1
V:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	g = G
	as = b + 56
	k = F
	at = 2
	goto G
}
func Fn12342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, F, aH, w, x, G, y, H, aI, aJ, I, aK, J, aL, K int32
	var z, aM, o, aN, aO, aP, p, L, N, q, O, A, B, P, aQ, Q int32
	var aR, R, h, S, aS, aT, C, aU, i, T, g, aV, U, V, W, aW int32
	var aX, aY, r, X, Y, Z, aa, aZ, a0, a1, ab, c, a2, a3, s, e int32
	var ac, ad, ae, af, a4, ag, D, a5, ah, j, f, k, ai, aj, ak, d int32
	var al, am, an, ao, ap, aq, ar, a6, a7, as, at, E, au, av, aw, ax int32
	var ay, t, az, aA, aB, l, u, aC, aD, v, aE, aF, n int32
	var a8 int64
	_, _, _ = aP, aV, aY
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	a8 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	if l3 == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto e
	}
	if w == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 64125
	aV = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	U = g + 7019
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if l2 < 1 {
		goto y
	}
	V = 2
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	if l2 < 1 {
		goto A
	}
	W = g + 26280
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	aW = m.G26
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, g+98397, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	Z = m.G1
	Fn12298(m, Z+64103, 35, Z+3591)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		n = l
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		n = l
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = l
	goto c
a:
	aB = m.G1
	Fn12298(m, aB+64103, 47, aB+3591)
	a = m.M
	l = 0
	goto n
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G32
	if a2 != a3 {
		goto C
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
D:
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ad + 1
E:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	a4 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[197])))
	if ag == 0 {
		goto F
	}
	j = s
	f = ag
	k = e
	ai = b + 56
	aj = 1
G:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
H:
	d = m.Env.PyObject_Vectorcall(m, j, ai, aj, f)
	a = m.M
	if k == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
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
	if d == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	as = m.Env.PyObject_VectorcallMethod(m, a7, b+56, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto j
	}
	E = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		av = E
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto j
	}
	av = au
J:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if as == 0 {
		goto a
	}
	l = as
	goto n
K:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto L
	}
	aZ = m.G8
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, aa, a0)
	a = m.M
	if a1 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	ab = Fn12295(m, C)
	a = m.M
	if ab == 0 {
		goto a
	}
	c = ab
	goto h
d:
	S = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[195])))
	C = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[196])))
	aU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aT, C, aU)
	a = m.M
	if i == 0 {
		goto K
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		c = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	c = i
	goto h
k:
	switch l2 + -1 {
	case 0:
		A = 0
		goto r
	case 1:
		goto M
	default:
		goto v
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
l:
	aI = m.G1
	aJ = Fn12337(m, l3, l1+l2<<2, b+56, b+72, l2, w, aI+64125)
	a = m.M
	if aJ < 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I != 0 {
		z = I
		goto N
	}
	aK = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < J {
		goto O
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = J + 1
O:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	z = K
N:
	if l2 != 0 {
		h = z
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aM != 0 {
		h = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 64125
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 99017
	aN = m.G26
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, o+98397, b+32)
	a = m.M
	goto e
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	goto l
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto m
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if A != 0 {
		h = A
		goto d
	}
	aQ = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Q {
		goto S
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = Q + 1
S:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	h = R
	goto d
M:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	A = q
	goto r
w:
	U = g + 7679
	goto x
y:
	V = 1
	goto z
A:
	W = g + 99017
	goto B
s:
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
F:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	t = s
	goto s
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	a5 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[197])))
	if ah == D {
		t = c
		goto s
	}
	j = c
	f = ah
	k = D
	ai = b + 60
	aj = -2147483648
	goto G
}
