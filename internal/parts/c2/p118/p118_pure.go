//go:build !arm64 && !amd64

package p118

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p117"
	"unsafe"
)

func Fn511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, al, b, am, s, t, z, u, an, ao, f, o, ap, aq, ar, p int32
	var A, c, B, C, as, v, at, h, D, q, au, av, aw, E, F, G int32
	var ax, ay, az, H, d, aA, I, aB, J, aC, aD, e, K, L, aE, aF int32
	var w, x, N, O, P, Q, i, g, R, S, T, j, U, V, W, X int32
	var aG, aH, Y, Z, aa, ab, ac, k, ad, ae, af, ag, ah, l, r, ai int32
	var aj, ak, n int32
	var aI int64
	_, _ = ar, aw
	y = 0
	al = m.G0
	b = al - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	am = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	if l3 == y {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 41488
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 104795
	au = m.G13
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, q+104387, b)
	a = m.M
a:
	ak = m.G1
	Fn225(m, ak+41475, 1170, ak+2828)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		n = l
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		n = l
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	n = l
	goto c
b:
	ah = m.G1
	Fn225(m, ah+41475, 1174, ah+2828)
	a = m.M
	l = 0
	goto j
k:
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
	if k == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
d:
	k = 0
	goto k
e:
	aA = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[3])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if J == 0 {
		goto t
	}
	aC = m.T0[J].(func(*base.Module, int32, int32) int32)(m, d, I)
	a = m.M
	e = aC
u:
	if e == 0 {
		k = d
		goto k
	}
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
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = m.G22
	if aE == aF {
		goto v
	}
	i = e
	g = 0
	R = b + 60
	S = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	T = 0
	j = Fn236(m, i, R, S, T)
	a = m.M
	if g == T {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Y = m.Env.PyObject_VectorcallMethod(m, aH, b+56, int32(-2147483646), int32(0))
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
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if Y != 0 {
		l = Y
		goto j
	}
	goto b
x:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto y
	}
	ax = m.G17
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, G, ay)
	a = m.M
	if az == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	H = Fn244(m, v)
	a = m.M
	if H == 0 {
		goto d
	}
	d = H
	goto e
z:
	if f == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
A:
	C = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[1])))
	v = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2])))
	at = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, as, v, at)
	a = m.M
	if h == 0 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		d = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	d = h
	goto e
h:
	if l2 != 1 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	c = p
	goto g
i:
	u = 0
	an = m.G1
	ao = Fn351(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, an+41488, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao < u {
		goto z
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 41488
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 104795
	ap = m.G13
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, o+104387, b+32)
	a = m.M
	goto a
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto i
t:
	aD = m.Env.PyObject_GetAttr(m, d, I)
	a = m.M
	e = aD
	goto u
v:
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
D:
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
E:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto q
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	i = w
	g = x
	R = b + 56
	S = 2
	goto w
}
func Fn517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, C, al, k, D, r, E, s, F, t, am, an, u, G, v int32
	var H, l, ao, ap, aq, w, ar, as, I, x, y, J, at, K, L, z int32
	var e, f, au, av, aw, ax, N, h, c, A, O, B, ay, az, d, P int32
	var aA, aB, n, Q, R, S, T, U, V, W, X, Y, Z, aa, g, ab int32
	var ac, ad, ae, i, o, aC, aD, aE, p, af, ag, q, ah, ai, aj, j int32
	var aF int64
	_, _ = aq, aE
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	C = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	aF = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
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
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 54895
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, l+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aj = m.G1
	Fn225(m, aj+54882, 1232, aj+2828)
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
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 54895
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+104387, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto u
	}
	O = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	B = O
u:
	ay = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	az = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[7])))
	if d == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
w:
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[8])))
	n = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483646), d)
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
	if n == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		g = W
		goto m
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	g = Y
m:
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
	if h == 0 {
		j = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		j = g
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto d
o:
	I = (2 - l2) & 3
	if I == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 56 + l2<<2
	J = I
y:
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if at == 0 {
		i = x
		goto a
	}
	K = x + 1
	L = J + -1
	if L != 0 {
		x = K
		y = y + 4
		J = L
		goto y
	}
	z = K
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = z
	f = b + 56 + z<<2
z:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if au == 0 {
		i = e
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if av != 0 {
		goto A
	}
	i = e + 1
	goto a
p:
	w = 0
	ar = m.G1
	as = Fn351(m, l3, D, b+64, w, b+56, l2, k, ar+54895, w)
	a = m.M
	if as < w {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	am = m.G1
	an = Fn351(m, l3, D, b+64, t, b+56, l2, k, am+54895, t)
	a = m.M
	if an < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	aw = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aw == 0 {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ax == 0 {
		goto t
	}
	N = e + 4
	if N != 2 {
		e = N
		f = f + 16
		goto z
	}
	goto e
f:
	aa = m.G1
	Fn225(m, aa+54882, 1237, aa+2828)
	a = m.M
	g = 0
	goto m
v:
	if 1073741823 < B {
		goto f
	}
	Z = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn1150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aq, b, ar, y, z, D, as, at, f, u, au, av, aw, v, E int32
	var c, ax, F, ay, G, az, w, aA, aB, aC, H, I, aD, g, l, J int32
	var K, L, aE, N, aF, O, aG, aH, h, A, P, Q, n, R, d, aI int32
	var aJ, S, aK, T, aL, aM, e, U, V, W, aN, aO, aP, aQ, aR, X int32
	var aS, aT, aU, Y, Z, aa, ab, ac, ad, ae, j, i, k, af, ag, o int32
	var p, ah, ai, q, x, aj, ak, al, B, am, r, s, an, ao, ap, t int32
	var aV int64
	_, _, _ = aw, aC, aR
	C = 0
	aq = m.G0
	b = aq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	ar = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	if l3 == C {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + 97188
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 104795
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, w+104387, b+16)
	a = m.M
a:
	ap = m.G1
	Fn886(m, ap+97170, 1581, ap+2447)
	a = m.M
	t = 0
b:
	m.G0 = b + 96
	return t
i:
	if g == 0 {
		goto c
	}
	l = Fn896(m, g, -2, 1)
	a = m.M
	if l != 0 {
		goto s
	}
	J = 0
	j = J
	i = g
	k = J
d:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if k == 0 {
		q = j
		goto e
	}
	o = j
	p = k
k:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		q = o
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		q = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = o
e:
	if q == 0 {
		goto c
	}
	x = q
t:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
c:
	al = m.G1
	Fn886(m, al+97170, 1582, al+2447)
	a = m.M
	B = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if am == B {
		t = B
		goto b
	}
	r = am
	s = B
l:
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		t = s
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		t = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	t = s
	goto b
u:
	aD = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	g = aD
	goto i
v:
	if f == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	ax = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[10])))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if G == 0 {
		goto u
	}
	az = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	g = az
	goto i
g:
	if l2 != 1 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	c = v
	goto f
h:
	as = m.G1
	at = Fn978(m, l3, l1+l2<<2, b+80, b+92, l2, y, as+97188)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if at < 0 {
		goto v
	}
	if l2 != 0 {
		c = f
		goto f
	}
	if f != 0 {
		c = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 97188
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 104795
	au = m.G13
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, u+104387, b+48)
	a = m.M
	goto a
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	goto h
s:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	aE = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[10])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if O == 0 {
		goto y
	}
	aG = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	h = aG
z:
	if h != 0 {
		goto A
	}
	o = 0
	p = l
	goto k
y:
	aH = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	h = aH
	goto z
A:
	A = Fn896(m, h, -1, 1)
	a = m.M
	if A == 0 {
		j = 0
		i = h
		k = l
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n == 0 {
		o = A
		p = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = l
	R = 0
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d == 0 {
		j = 0
		i = n
		k = R
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aI))) = n
	aJ = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[10])))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if T == 0 {
		goto B
	}
	aL = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	e = aL
C:
	if e == 0 {
		x = d
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+56))
	if V == 0 {
		goto D
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if W != 0 {
		goto E
	}
D:
	aN = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = m.G1
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, aO+5900, b)
	a = m.M
	j = d
	i = e
	k = R
	goto d
B:
	aM = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	e = aM
	goto C
E:
	X = 0
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[11])))
	aU = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, e, aT, d)
	a = m.M
	if aU < X {
		j = d
		i = e
		k = X
		goto d
	}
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
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		r = c
		s = ac
		goto l
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	r = c
	s = ae
	goto l
}
func Fn1171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, au, b, av, A, B, F, aw, ax, g, w, ay, az, aA, x, G int32
	var r, aB, H, aC, I, aD, y, aE, aF, aG, J, K, aH, d, L, aI int32
	var aJ, N, aK, O, aL, aM, aN, aO, c, e, aP, aQ, P, Q, f, aR int32
	var R, C, aS, aT, D, S, aU, aV, aW, aX, T, U, n, V, W, X int32
	var aY, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, o, h, i int32
	var p, q, ak, s, t, u, al, am, j, k, l, an, ao, ap, aq, z int32
	var ar, as, at, v int32
	var aZ int64
	_, _ = aA, aG
	E = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	av = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	if l3 == E {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 53733
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 104795
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, y+104387, b)
	a = m.M
a:
	at = m.G1
	Fn886(m, at+53715, 1728, at+2447)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
j:
	L = 0
	if d != 0 {
		goto s
	}
	ad = 1729
t:
	ae = 0
	af = ad
u:
	ag = ae
	ah = 0
	ai = af
v:
	aj = 0
	o = aj
	h = ag
	i = ah
	p = ai
	q = aj
b:
	Fn871(m, o)
	a = m.M
	Fn871(m, q)
	a = m.M
	ak = m.G1
	Fn886(m, ak+53715, p, ak+2447)
	a = m.M
	if d == 0 {
		j = h
		k = i
		l = L
		goto d
	}
	s = h
	t = i
	u = L
k:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		j = s
		k = t
		l = u
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		j = s
		k = t
		l = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = s
	k = t
	l = u
d:
	if j == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	if k == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		v = l
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		v = l
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = as
	if as != 0 {
		v = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	v = l
	goto c
w:
	aH = m.Env.PyObject_GetAttr(m, r, H)
	a = m.M
	d = aH
	goto j
x:
	if g == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
g:
	aB = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[10])))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if I == 0 {
		goto w
	}
	aD = m.T0[I].(func(*base.Module, int32, int32) int32)(m, r, H)
	a = m.M
	d = aD
	goto j
h:
	if l2 != 1 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	r = x
	goto g
i:
	aw = m.G1
	ax = Fn978(m, l3, l1+l2<<2, b+64, b+76, l2, A, aw+53733)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax < 0 {
		goto x
	}
	if l2 != 0 {
		r = g
		goto g
	}
	if g != 0 {
		r = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 53733
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 104795
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, w+104387, b+32)
	a = m.M
	goto a
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto i
s:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = m.G37
	if aI != aJ {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if N <= aK>>1 {
		goto B
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+O<<2)))
	c = aM
l:
	if c != 0 {
		goto C
	}
	ad = 1730
	goto t
A:
	aO = Fn1099(m, d)
	a = m.M
	c = aO
	goto l
B:
	aN = Fn1098(m, d)
	a = m.M
	c = aN
	goto l
C:
	e = Fn896(m, d, -1, 1)
	a = m.M
	if e == 0 {
		ae = c
		af = 1731
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G32
	if aP != aQ {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		f = c
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
	f = c
m:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aR)+64))
	if R == 0 {
		goto E
	}
	C = 1732
	aS = m.G1
	aT = m.Env.Py_EnterRecursiveCall(m, aS+8445)
	a = m.M
	if aT == 0 {
		goto F
	}
	o = f
	h = c
	i = e
	p = C
	q = 0
	goto b
D:
	Q = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if Q != 0 {
		f = Q
		goto m
	}
	ag = c
	ah = e
	ai = 1732
	goto v
n:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	X = 0
	aY = Fn1142(m, d, -1, n)
	a = m.M
	if X <= aY {
		goto G
	}
	o = X
	h = c
	i = e
	p = 1732
	q = n
	goto b
E:
	T = 0
	U = m.Env.PyObject_Call(m, e, f, T)
	a = m.M
	if U != 0 {
		n = U
		goto n
	}
	o = f
	h = c
	i = e
	p = 1732
	q = T
	goto b
F:
	D = 0
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, e, f, D)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		n = S
		goto n
	}
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU != 0 {
		o = f
		h = c
		i = e
		p = C
		q = D
		goto b
	}
	aV = m.G1
	aW = m.G18
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+40250)
	a = m.M
	o = f
	h = c
	i = e
	p = C
	q = D
	goto b
G:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		s = c
		t = e
		u = aa
		goto k
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	s = c
	t = e
	u = ac
	goto k
}
func Fn1183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, d, k, Y, Z, aa, l, w int32
	var c, ab, x, ac, y, ad, n, ae, af, ag, z, A, ah, e, ai, B int32
	var aj, C, ak, al, f, o, g, D, E, F, G, am, H, I, J, K int32
	var L, N, p, q, O, i, P, Q, h, r, R, S, T, j int32
	var an int64
	_, _ = aa, ag
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 46130
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104795
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, n+104387, b)
	a = m.M
a:
	T = m.G1
	Fn886(m, T+46112, 1798, T+2447)
	a = m.M
	j = 0
b:
	m.G0 = b + 80
	return j
h:
	if e == 0 {
		goto n
	}
	ai = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[10])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if C == 0 {
		goto o
	}
	ak = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	f = ak
p:
	o = 0
	if f == o {
		p = o
		q = o
		goto c
	}
	g = Fn896(m, f, -1, 1)
	a = m.M
	if g != 0 {
		goto q
	}
	p = 0
	q = f
c:
	Fn871(m, q)
	a = m.M
	Fn871(m, p)
	a = m.M
	O = m.G1
	Fn886(m, O+46112, 1800, O+2447)
	a = m.M
	i = o
i:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		h = i
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		h = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = i
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = h
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		j = h
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	if S != 0 {
		j = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = h
	goto b
r:
	ah = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	e = ah
	goto h
s:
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
e:
	ab = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[12])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if y == 0 {
		goto r
	}
	ad = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	e = ad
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
	c = l
	goto e
g:
	W = m.G1
	X = Fn978(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+46130)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto s
	}
	if l2 != 0 {
		c = d
		goto e
	}
	if d != 0 {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 46130
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104795
	Y = m.G13
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+104387, b+32)
	a = m.M
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
n:
	N = m.G1
	Fn886(m, N+46112, 1799, N+2447)
	a = m.M
	h = 0
	goto d
o:
	al = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	f = al
	goto p
q:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	F = m.Env.PyObject_Size(m, e)
	a = m.M
	if F == -1 {
		p = g
		q = 0
		goto c
	}
	G = 0
	am = Fn1142(m, e, F, g)
	a = m.M
	if am < G {
		p = g
		q = G
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		i = J
		goto i
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	i = L
	goto i
}
func Fn1191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ah, b, ai, r, s, y, aj, ak, e, l, al, am, an, n, z int32
	var h, ao, A, ap, B, aq, o, ar, as, at, C, D, au, c, av, aw int32
	var E, ax, F, ay, az, aA, aB, f, p, G, H, aC, t, aD, i, I int32
	var J, aE, aF, aG, K, d, aH, aI, u, v, L, N, O, P, g, j int32
	var Q, R, k, S, T, U, V, w, W, X, Y, Z, aa, ab, ac, ad int32
	var q, ae, af, ag int32
	var aJ int64
	_, _ = an, at
	x = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ai = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	if l3 == x {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 35159
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104795
	ar = m.G13
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, o+104387, b)
	a = m.M
a:
	ag = m.G1
	Fn886(m, ag+35141, 1884, ag+2447)
	a = m.M
c:
	m.G0 = b + 64
	return 0
i:
	if c == 0 {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G37
	if av != aw {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E <= ax>>1 {
		goto t
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(ay+F<<2)))
	f = az
j:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto u
	}
	if 1073741823 < p {
		goto k
	}
	G = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	H = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[13])))
	t = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aC, t, aD)
	a = m.M
	if i == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	d = i
l:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = m.G22
	if aH == aI {
		goto w
	}
	g = 0
	j = d
	Q = b + 60
	R = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	k = Fn895(m, j, Q, R)
	a = m.M
	if g == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if k == 0 {
		goto b
	}
	w = 0
	Fn934(m, k, w, w, w)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b:
	Y = m.G1
	Fn886(m, Y+35141, 1886, Y+2447)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
y:
	au = m.Env.PyObject_GetAttr(m, h, A)
	a = m.M
	c = au
	goto i
z:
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
f:
	ao = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[10])))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if B == 0 {
		goto y
	}
	aq = m.T0[B].(func(*base.Module, int32, int32) int32)(m, h, A)
	a = m.M
	c = aq
	goto i
g:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	h = n
	goto f
h:
	aj = m.G1
	ak = Fn978(m, l3, l1+l2<<2, b+56, b+52, l2, r, aj+35159)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ak < 0 {
		goto z
	}
	if l2 != 0 {
		h = e
		goto f
	}
	if e != 0 {
		h = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 35159
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104795
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b+32)
	a = m.M
	goto a
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto h
r:
	ad = m.G1
	Fn886(m, ad+35141, 1885, ad+2447)
	a = m.M
	goto d
s:
	aB = Fn1099(m, c)
	a = m.M
	f = aB
	goto j
t:
	aA = Fn1098(m, c)
	a = m.M
	f = aA
	goto j
u:
	if 1073741823 < p {
		goto n
	}
	ab = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ac = m.G1
	Fn886(m, ac+35141, 1885, ac+2447)
	a = m.M
	goto d
v:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto C
	}
	aE = m.G17
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, J, aF)
	a = m.M
	if aG == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	K = Fn899(m, t)
	a = m.M
	if K == 0 {
		goto b
	}
	d = K
	goto l
w:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
D:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
E:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	g = v
	j = u
	Q = b + 56
	R = 2
	goto x
}
func Fn1485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, az, b, aA, B, C, J, aB, aC, h, s, aD, aE, aF, t, K int32
	var l, aG, L, aH, N, aI, u, aJ, aK, aL, O, P, aM, c, D, E int32
	var aN, aO, Q, R, S, n, aP, T, aQ, U, f, F, G, V, aR, o int32
	var d, W, aS, X, aT, v, Y, Z, w, aa, ab, H, aU, x, p, y int32
	var e, j, ac, ad, ae, af, ag, aV, aW, aX, k, ah, ai, aj, aY, aZ int32
	var ak, a0, a1, q, al, am, an, ao, ap, z, aq, ar, as, at, au, g int32
	var av, i, A, aw, ax, ay, r int32
	var a2 int64
	_, _ = aF, aL
	I = 0
	az = m.G0
	b = az - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aA = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	if l3 == I {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 82687
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 104795
	aJ = m.G13
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, u+104387, b)
	a = m.M
b:
	ay = m.G1
	Fn1429(m, ay+82631, 26, ay+2519)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
j:
	D = 28
	if c == 0 {
		g = D
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G37
	if E == aN {
		goto v
	}
	aO = m.G32
	if E != aO {
		goto w
	}
v:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q <= 1073741823 {
		goto x
	}
	o = 0
	d = c
	W = E
y:
	aS = m.G37
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W != aS {
		goto z
	}
	if X <= o {
		k = d
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = *(*int32)(unsafe.Add(a, uint32(aT+o<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		e = v
		j = d
		goto e
	}
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	x = Z
	p = v
	y = d
k:
	if 1073741823 < x {
		e = p
		j = y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = x + 1
	e = p
	j = y
e:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		i = e
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		i = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = e
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A == 0 {
		r = i
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aw {
		r = i
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ax
	if ax != 0 {
		r = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = i
	goto c
A:
	aM = m.Env.PyObject_GetAttr(m, l, L)
	a = m.M
	c = aM
	goto j
B:
	if h == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
g:
	aG = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[16])))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if N == 0 {
		goto A
	}
	aI = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l, L)
	a = m.M
	c = aI
	goto j
h:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	l = t
	goto g
i:
	aB = m.G1
	aC = Fn1480(m, l3, l1+l2<<2, b+56, b+52, l2, B, aB+82687)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aC < 0 {
		goto B
	}
	if l2 != 0 {
		l = h
		goto g
	}
	if h != 0 {
		l = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 82687
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 104795
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+104387, b+32)
	a = m.M
	goto b
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto i
a:
	av = m.G1
	Fn1429(m, av+82631, g, av+2519)
	a = m.M
	i = 0
	goto f
m:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	g = au
	goto a
n:
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aq {
		g = D
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ar
	as = 28
	if ar != 0 {
		g = as
		goto a
	}
	at = z
	au = as
	goto m
o:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if n == 0 {
		g = D
		goto a
	}
	z = n
	goto n
d:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	ak = 30
	a0 = m.G6
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	q = Fn1422(m, a1, b+60, -2147483647)
	a = m.M
	if q == aj {
		g = ak
		goto a
	}
	Fn1487(m, q)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		g = ak
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	an = 30
	if am == 0 {
		at = q
		au = an
		goto m
	}
	g = an
	goto a
E:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		k = f
		goto d
	}
	aV = m.G27
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = Fn1486(m, ag, aW)
	a = m.M
	if aX == 0 {
		z = f
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	k = f
	goto d
F:
	H = m.T0[G].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if H == 0 {
		goto E
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	x = aU
	p = H
	y = f
	goto k
r:
	if 1073741823 < F {
		goto s
	}
	V = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if G != 0 {
		goto F
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = U
	d = f
	W = aR
	goto y
w:
	n = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if n == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aP)+112))
	if T == 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	U = -1
	f = n
	F = aQ
	G = T
	goto r
x:
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	S = 0
	U = S
	f = c
	F = R
	G = S
	goto r
z:
	if X <= o {
		k = d
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+o<<2+16)))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		e = w
		j = d
		goto e
	}
	ab = aa + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	x = ab
	p = w
	y = d
	goto k
}
func Fn2711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, l, A, r, B, s, C, aj, ak, t, D, u, E int32
	var n, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, g, L, av, y, aw, h, N, O, ax int32
	var ay, az, P, f, aA, aB, Q, R, S, T, U, V, W, X, i, Y int32
	var Z, aa, ab, j, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, k int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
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
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 95120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn2460(m, ag+95069, 471, ag+2690)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 95120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+104387, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[20])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if h == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		f = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	f = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483645), int32(0))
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
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if Q == 0 {
		goto f
	}
	i = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		k = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		k = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		j = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 56 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn2662(m, l3, A, b+64, b+56, l2, l, ao+95120)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aj = m.G1
	ak = Fn2662(m, l3, A, b+64, b+56, l2, l, aj+95120)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn2460(m, X+95069, 471, X+2690)
	a = m.M
	i = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G17
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn2463(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn2712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, l, A, r, B, s, C, aj, ak, t, D, u, E int32
	var n, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, g, L, av, y, aw, h, N, O, ax int32
	var ay, az, P, f, aA, aB, Q, R, S, T, U, V, W, X, i, Y int32
	var Z, aa, ab, j, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, k int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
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
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94244
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn2460(m, ag+94193, 472, ag+2690)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 94244
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+104387, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[20])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if h == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		f = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	f = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483645), int32(0))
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
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if Q == 0 {
		goto f
	}
	i = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		k = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		k = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		j = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 56 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn2662(m, l3, A, b+64, b+56, l2, l, ao+94244)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aj = m.G1
	ak = Fn2662(m, l3, A, b+64, b+56, l2, l, aj+94244)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn2460(m, X+94193, 472, X+2690)
	a = m.M
	i = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G17
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn2463(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn2713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, l, A, r, B, s, C, aj, ak, t, D, u, E int32
	var n, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, g, L, av, y, aw, h, N, O, ax int32
	var ay, az, P, f, aA, aB, Q, R, S, T, U, V, W, X, i, Y int32
	var Z, aa, ab, j, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, k int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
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
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 93656
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn2460(m, ag+93605, 473, ag+2690)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 93656
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+104387, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[20])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if h == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		f = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	f = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483645), int32(0))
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
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if Q == 0 {
		goto f
	}
	i = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		k = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		k = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		j = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 56 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn2662(m, l3, A, b+64, b+56, l2, l, ao+93656)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aj = m.G1
	ak = Fn2662(m, l3, A, b+64, b+56, l2, l, aj+93656)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn2460(m, X+93605, 473, X+2690)
	a = m.M
	i = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G17
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn2463(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn2714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, l, A, r, B, s, C, aj, ak, t, D, u, E int32
	var n, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, g, L, av, y, aw, h, N, O, ax int32
	var ay, az, P, f, aA, aB, Q, R, S, T, U, V, W, X, i, Y int32
	var Z, aa, ab, j, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, k int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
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
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 93113
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn2460(m, ag+93062, 474, ag+2690)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 93113
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+104387, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[20])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if h == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		f = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	f = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483645), int32(0))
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
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if Q == 0 {
		goto f
	}
	i = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		k = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		k = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		j = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 56 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn2662(m, l3, A, b+64, b+56, l2, l, ao+93113)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aj = m.G1
	ak = Fn2662(m, l3, A, b+64, b+56, l2, l, aj+93113)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn2460(m, X+93062, 474, X+2690)
	a = m.M
	i = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G17
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn2463(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn2715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, l, A, r, B, s, C, aj, ak, t, D, u, E int32
	var n, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, g, L, av, y, aw, h, N, O, ax int32
	var ay, az, P, f, aA, aB, Q, R, S, T, U, V, W, X, i, Y int32
	var Z, aa, ab, j, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, k int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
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
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 92423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn2460(m, ag+92372, 475, ag+2690)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 92423
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+104387, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[20])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if h == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		f = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	f = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483645), int32(0))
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
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if Q == 0 {
		goto f
	}
	i = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		k = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		k = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		j = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 56 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn2662(m, l3, A, b+64, b+56, l2, l, ao+92423)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aj = m.G1
	ak = Fn2662(m, l3, A, b+64, b+56, l2, l, aj+92423)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn2460(m, X+92372, 475, X+2690)
	a = m.M
	i = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G17
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn2463(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn2716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, l, A, r, B, s, C, aj, ak, t, D, u, E int32
	var n, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, g, L, av, y, aw, h, N, O, ax int32
	var ay, az, P, f, aA, aB, Q, R, S, T, U, V, W, X, i, Y int32
	var Z, aa, ab, j, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, k int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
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
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 99211
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn2460(m, ag+99160, 476, ag+2690)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 99211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+104387, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[20])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if h == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		f = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	f = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483645), int32(0))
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
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if Q == 0 {
		goto f
	}
	i = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		k = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		k = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		j = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 56 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn2662(m, l3, A, b+64, b+56, l2, l, ao+99211)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aj = m.G1
	ak = Fn2662(m, l3, A, b+64, b+56, l2, l, aj+99211)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn2460(m, X+99160, 476, X+2690)
	a = m.M
	i = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G17
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn2463(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn2778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, t, ap, k, F, u, G, v, H, w, I, x, J, aq, ar int32
	var y, K, z, L, A, N, B, O, l, as, at, au, av, aw, P, Q int32
	var C, R, D, ax, S, T, E, c, d, ay, az, aA, aB, U, V, e int32
	var f, g, h, n, W, X, Y, Z, aa, ab, ac, ad, i, o, aC, aD int32
	var aE, p, ae, af, q, ag, ah, r, ai, aj, s, ak, al, am, j int32
	var an, aF, aG int64
	_, _ = au, aE
	ao = m.G0
	b = ao - 112
	m.G0 = b
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	t = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	aF = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto l
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 66625
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	as = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+104387, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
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
	am = m.G1
	Fn2460(m, am+66574, 732, am+2690)
	a = m.M
	j = 0
e:
	m.G0 = b + 112
	return j
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 66625
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+104387, b+32)
	a = m.M
	goto c
t:
	i = d + 2
	goto a
u:
	i = d + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n = Fn2779(m, e, f, g, h)
	a = m.M
	if e == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if h == 0 {
		j = n
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		j = n
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		j = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = n
	goto e
p:
	P = 0
	Q = (P - l2) & 3
	if Q == P {
		E = l2
		goto v
	}
	C = b + 96 + l2<<2
	R = Q
	D = l2
w:
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if ax == 0 {
		i = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		C = C + 4
		R = T
		D = S
		goto w
	}
	E = S
v:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + E<<2
	d = E
x:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay == 0 {
		i = d
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if az != 0 {
		goto y
	}
	i = d + 1
	goto a
q:
	av = m.G1
	aw = Fn2662(m, l3, F, b+64, b+96, l2, k, av+66625)
	a = m.M
	if aw < 0 {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	aq = m.G1
	ar = Fn2662(m, l3, F, b+64, b+96, l2, k, aq+66625)
	a = m.M
	if ar < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto o
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aA == 0 {
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aB == 0 {
		goto u
	}
	U = 4
	V = d + U
	if V != U {
		c = c + 16
		d = V
		goto x
	}
	goto b
	goto b
}
func Fn2816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, t, ap, k, F, u, G, v, H, w, I, x, J, aq, ar int32
	var y, K, z, L, A, N, B, O, l, as, at, au, av, aw, P, Q int32
	var C, R, D, ax, S, T, E, c, d, ay, az, aA, aB, U, V, e int32
	var f, g, h, n, W, X, Y, Z, aa, ab, ac, ad, i, o, aC, aD int32
	var aE, p, ae, af, q, ag, ah, r, ai, aj, s, ak, al, am, j int32
	var an, aF, aG int64
	_, _ = au, aE
	ao = m.G0
	b = ao - 112
	m.G0 = b
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	t = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	aF = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto l
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 69625
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	as = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+104387, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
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
	am = m.G1
	Fn2460(m, am+69574, 1341, am+2690)
	a = m.M
	j = 0
e:
	m.G0 = b + 112
	return j
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 69625
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+104387, b+32)
	a = m.M
	goto c
t:
	i = d + 2
	goto a
u:
	i = d + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n = Fn2817(m, e, f, g, h)
	a = m.M
	if e == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if h == 0 {
		j = n
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		j = n
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		j = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = n
	goto e
p:
	P = 0
	Q = (P - l2) & 3
	if Q == P {
		E = l2
		goto v
	}
	C = b + 96 + l2<<2
	R = Q
	D = l2
w:
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if ax == 0 {
		i = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		C = C + 4
		R = T
		D = S
		goto w
	}
	E = S
v:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + E<<2
	d = E
x:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay == 0 {
		i = d
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if az != 0 {
		goto y
	}
	i = d + 1
	goto a
q:
	av = m.G1
	aw = Fn2662(m, l3, F, b+64, b+96, l2, k, av+69625)
	a = m.M
	if aw < 0 {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	aq = m.G1
	ar = Fn2662(m, l3, F, b+64, b+96, l2, k, aq+69625)
	a = m.M
	if ar < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto o
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aA == 0 {
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aB == 0 {
		goto u
	}
	U = 4
	V = d + U
	if V != U {
		c = c + 16
		d = V
		goto x
	}
	goto b
	goto b
}
func Fn2837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, c, b, aI, aJ, aK, aL, aM, f, N, aN, aO, aP, p, aQ, aR int32
	var O, P, q, aS, Q, r, A, R, S, aT, g, B, e, aU, T, aV int32
	var C, U, D, V, W, E, F, X, i, G, Y, Z, aW, aX, aY, j int32
	var aa, ab, ac, ad, ae, af, k, ag, ah, s, ai, aj, ak, aZ, H, a0 int32
	var n, al, am, a1, a2, a3, an, d, a4, a5, ao, a6, a7, a8, a9, ba int32
	var I, J, ap, aq, ar, as, at, o, l, au, bb, bc, bd, av, aw, ax int32
	var ay, az, t, aA, aB, u, v, w, x, y, aC, aD, h, aE, aF, K int32
	var be, aG, z, L int32
	_, _ = aP, a8
	aH = m.G0
	c = aH - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto u
	case 1:
		goto v
	default:
		L = 0
	}
k:
	m.G0 = c + 32
	return L
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2473(m, l0)
	a = m.M
	L = z
	goto k
a:
	K = 0
	be = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if be == K {
		z = K
		goto b
	}
	aG = m.G1
	Fn2807(m)
	a = m.M
	Fn2460(m, aG+29050, 1813, aG+2690)
	a = m.M
	z = K
	goto b
c:
	if h == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
l:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		h = y
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		h = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = y
	goto c
f:
	if v == 0 {
		h = w
		goto c
	}
	x = v
	y = w
	goto l
d:
	v = u
	w = 0
	goto f
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	if s == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ak = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[20])))
	H = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[29])))
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, H, a0)
	a = m.M
	if n == 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		d = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = al + 1
	d = n
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if a5 != 0 {
		goto x
	}
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao + 35441
	a6 = m.G14
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, ao+50000, c+16)
	a = m.M
	v = k
	w = d
	goto f
e:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		z = ac
		goto b
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	z = ae
	goto b
p:
	Y = m.T0[G].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Y != 0 {
		af = X
		k = i
		ag = Y
		ah = G
		goto m
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		j = i
		goto e
	}
	aW = m.G27
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = Fn2484(m, Z, aX)
	a = m.M
	if aY == 0 {
		u = i
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	j = i
	goto e
h:
	aU = m.G37
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B != aU {
		goto y
	}
	if T <= g {
		j = e
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(aV+g<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if U < 1073741824 {
		W = U
		E = C
		goto q
	}
	F = C
r:
	af = g + 1
	k = e
	ag = F
	ah = 0
	goto m
v:
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	if l2 == A {
		v = r
		w = A
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if S != 0 {
		X = R
		i = r
		G = S
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = R
	B = aT
	e = r
	goto h
u:
	aJ = m.G5
	if l2 == aJ {
		goto z
	}
	if l2 == 0 {
		goto a
	}
	aK = m.G1
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+29677)
	a = m.M
	goto a
z:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = N + 99464
		aN = m.G35
		aO = *(*int32)(unsafe.Add(a, uint32(aN)))
		aP = m.Env.PyErr_Format(m, aO, N+5851, c)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQ = m.G37
	if p == aQ {
		goto A
	}
	aR = m.G32
	if p != aR {
		goto B
	}
A:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		g = O
		B = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
	g = O
	B = p
	e = f
	goto h
B:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	if Q != 0 {
		X = -1
		i = q
		G = Q
		goto p
	}
	x = q
	y = 0
	goto l
q:
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
	F = E
	goto r
y:
	if T <= g {
		j = e
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		F = D
		goto r
	}
	W = V
	E = D
	goto q
w:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto C
	}
	a1 = m.G17
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, am, a2)
	a = m.M
	if a3 == 0 {
		u = k
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	an = Fn2463(m, H)
	a = m.M
	if an == 0 {
		u = k
		goto d
	}
	d = an
	goto n
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G22
	if a9 == ba {
		goto D
	}
	at = c + 24
	o = d
	l = 0
	au = -2147483646
E:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bd
	av = Fn2447(m, o, at, au)
	a = m.M
	if l == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if av == 0 {
		u = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	L = av
	goto k
D:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ap {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ap + 1
F:
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aq {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aq + 1
G:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	at = c + 20
	o = I
	l = J
	au = 3
	goto E
}
func Fn2852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, au, b, c, av, aw, ax, ay, az, d, D, aA, aB, aC, aD, E int32
	var aE, aF, aG, F, aH, aI, G, aJ, H, I, J, t, g, K, aK, aL int32
	var u, v, L, N, aM, i, j, k, w, x, O, P, aN, aO, aP, Q int32
	var R, S, e, y, z, aQ, l, aR, T, U, n, aS, V, W, X, aT int32
	var Y, f, Z, aU, aa, aV, ab, aW, aX, A, ac, ad, ae, aY, o, af int32
	var ag, ah, ai, aj, ak, al, am, aZ, a0, a1, a2, h, an, ao, p, ap int32
	var aq, q, ar, as, B, a3, at, r, C int32
	var a4 int64
	_, _, _ = aC, aG, a2
	s = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch av {
	case 0:
		goto q
	case 1:
		goto r
	default:
		C = s
	}
j:
	m.G0 = b + 80
	return C
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2473(m, l0)
	a = m.M
	C = r
	goto j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	B = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a3 == B {
		r = B
		goto c
	}
	at = m.G1
	Fn2807(m)
	a = m.M
	Fn2460(m, at+29050, 2047, at+2690)
	a = m.M
	r = B
	goto c
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
d:
	if h == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	aQ = Fn2677(m, e, z, b+76, b+72, b+68, y)
	a = m.M
	switch aQ + 1 {
	case 0:
		h = e
		goto d
	case 1:
		goto s
	default:
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aR
	if l == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aS
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	if n == V {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	aT = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if f != 0 {
		goto t
	}
	am = aT + 44986
u:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	aZ = m.G1
	a0 = m.G14
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, aZ+50000, b+32)
	a = m.M
	h = e
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	e = Q
	y = R
	z = S
	goto k
m:
	Q = g
	R = t
	S = 0
	goto l
r:
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	aN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	if l2 == P {
		h = O
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e = O
	y = aO
	z = aP
	goto k
q:
	aw = m.G5
	if l2 == aw {
		goto v
	}
	if l2 == 0 {
		goto a
	}
	ax = m.G1
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+29677)
	a = m.M
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		D = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = D + 99464
		aA = m.G35
		aB = *(*int32)(unsafe.Add(a, uint32(aA)))
		aC = m.Env.PyErr_Format(m, aB, D+5851, b)
		a = m.M
		goto a
	}
	aD = m.G5
	if d == aD {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E + 14935
		aE = m.G4
		aF = *(*int32)(unsafe.Add(a, uint32(aE)))
		aG = m.Env.PyErr_Format(m, aF, E+104551, b+16)
		a = m.M
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = m.G10
	aI = m.G1
	if F == aH {
		goto w
	}
	G = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[30])))
	aJ = m.G38
	if F != aJ {
		goto x
	}
w:
	H = m.Env.PyDict_Size(m, d)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		k = d
		w = 1
		x = H
		goto n
	}
	J = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = I + J
	k = d
	w = J
	x = H
n:
	if k == 0 {
		goto b
	}
	Q = k
	R = w
	S = x
	goto l
x:
	if G == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	t = 0
	g = m.Env.PyObject_VectorcallMethod(m, G, b+48, int32(-2147483647), t)
	a = m.M
	if g == t {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = m.G32
	if K == aK {
		goto m
	}
	aL = m.G37
	if K == aL {
		goto m
	}
	u = m.Env.PyObject_GetIter(m, g)
	a = m.M
	v = 0
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		i = u
		j = v
		goto h
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		i = u
		j = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = u
	j = v
h:
	k = i
	w = 0
	x = j
	goto n
y:
	aM = m.Env.PyObject_GetIter(m, d)
	a = m.M
	i = aM
	j = 0
	goto h
s:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		r = aj
		goto c
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	r = al
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		aa = Y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = aU
z:
	aV = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if ab == 0 {
		am = aV + 12157
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = a4
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	A = m.Env.PyObject_VectorcallMethod(m, aX, b+48, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	if A == ae {
		h = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	aY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aY
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	C = A
	goto j
}
func Fn2882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, s, ao, t, u, F, v, G, w, H, x, I, ap, aq, J int32
	var ar, K, as, L, d, at, y, au, z, av, g, N, A, B, O, C int32
	var P, D, Q, aw, R, ax, S, e, ay, T, U, az, aA, aB, c, aC int32
	var aD, aE, h, i, V, W, j, X, Y, k, Z, aa, l, ab, ac, E int32
	var n, aF, aG, aH, o, ad, ae, p, af, ag, q, ah, ai, r, aj, ak int32
	var al, f int32
	var am, aI, aJ int64
	_, _, _ = ay, aB, aH
	an = m.G0
	b = an - 112
	m.G0 = b
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	s = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	aI = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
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
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 38221
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 21106
	ay = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto t
	}
	T = e + 4536
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 3 {
		goto v
	}
	U = 4
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, e+104387, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	al = m.G1
	Fn2460(m, al+38170, 2406, al+2690)
	a = m.M
	f = 0
c:
	m.G0 = b + 112
	return f
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 38221
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	aF = m.G13
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, n+104387, b+32)
	a = m.M
	goto d
a:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = Fn2883(m, aC, aD, aE, c)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		f = h
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		f = h
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		f = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = h
	goto c
l:
	switch l2 + -3 {
	case 0:
		A = 0
		goto q
	case 1:
		goto x
	default:
		goto s
	}
m:
	ap = m.G1
	aq = Fn2662(m, l3, l1+l2<<2, b+64, b+96, l2, t, ap+38221)
	a = m.M
	if aq < 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J != 0 {
		d = J
		goto y
	}
	ar = m.G12
	K = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < K {
		goto z
	}
	as = m.G12
	*(*int32)(unsafe.Add(a, uint32(as))) = K + 1
z:
	L = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	d = L
y:
	if 2 < uint32(l2) {
		c = d
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if at != 0 {
		goto A
	}
	E = l2
	goto h
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	goto m
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto o
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto p
A:
	y = l2 + 1
	if y == 3 {
		c = d
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+96+y<<2)))
	if au == 0 {
		E = y
		goto h
	}
	z = l2 + 2
	if z == 3 {
		c = d
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+96+z<<2)))
	if av == 0 {
		E = z
		goto h
	}
	c = d
	goto a
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	if A != 0 {
		c = A
		goto a
	}
	aw = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < R {
		goto I
	}
	ax = m.G12
	*(*int32)(unsafe.Add(a, uint32(ax))) = R + 1
I:
	S = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	c = S
	goto a
x:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	A = g
	goto q
t:
	T = e + 5039
	goto u
v:
	U = 3
	goto w
}
func Fn3261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aq, b, ar, u, B, as, at, g, au, v, C, av, w, D, q int32
	var aw, ax, ay, E, F, G, x, H, r, I, j, az, d, J, aA, aB int32
	var aC, K, aD, aE, e, L, aF, aG, k, N, O, P, Q, R, S, T int32
	var aH, s, U, aI, aJ, aK, V, aL, c, aM, aN, W, aO, aP, aQ, l int32
	var n, X, Y, aR, aS, y, z, Z, aa, ab, ac, h, ad, ae, o, aT int32
	var aU, af, ag, ah, ai, aj, ak, al, am, i, an, f, t, ao, ap, p int32
	var aV int64
	_, _, _, _ = ay, aC, aK, aQ
	A = 0
	aq = m.G0
	b = aq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ar = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	if l3 == A {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u <= -1 {
		goto a
	}
	if u == 0 {
		goto f
	}
	if l2 != 0 {
		goto g
	}
	B = 0
	as = m.G1
	at = Fn3241(m, l3, l1+l2<<2, b+80, b+76, B, u, as+34474)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at < B {
		goto o
	}
	if g != 0 {
		I = g
		goto p
	}
	au = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[36])))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741824 <= C {
		r = v
		goto h
	}
	x = v
	H = C
q:
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
	r = x
h:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	I = r
p:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if d != 0 {
		goto r
	}
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 32897
	aA = m.G14
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, J+50000, b)
	a = m.M
	i = 135
b:
	an = m.G1
	Fn3157(m, an+34323, i, an+1858)
	a = m.M
	f = 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		p = f
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		p = f
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		p = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = f
c:
	m.G0 = b + 96
	return p
a:
	G = m.G1
	Fn3157(m, G+34323, 134, G+1858)
	a = m.M
	p = 0
	goto c
o:
	if g == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 34474
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 21106
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, q+104387, b+48)
	a = m.M
	goto a
f:
	if l2 != 0 {
		goto g
	}
	av = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[36])))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if D < 1073741824 {
		x = w
		H = D
		goto q
	}
	r = w
	goto h
r:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	aD = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	aE = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[37])))
	if e == 0 {
		R = d
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = L + 1
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[38])))
	k = m.Env.PyObject_VectorcallMethod(m, aG, b+80, int32(-2147483647), e)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if k != 0 {
		goto v
	}
	R = 0
t:
	l = 135
	n = R
w:
	if n == 0 {
		i = l
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		i = l
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		i = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = l
	goto b
k:
	i = 136
	goto b
x:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		f = ak
		goto d
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	f = am
	goto d
y:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = m.G22
	if aR == aS {
		goto z
	}
	h = 0
	ad = -2147483647
	ae = b + 84
	o = c
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	aT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	af = Fn3150(m, o, ae, ad)
	a = m.M
	if h == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto l
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if af == 0 {
		goto k
	}
	f = af
	goto d
v:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aH = m.G11
	if k == aH {
		goto x
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if s == 0 {
		U = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = U + 38987
		aI = m.G14
		aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
		aK = m.Env.PyErr_Format(m, aJ, U+50000, b+16)
		a = m.M
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < V {
		c = s
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = V + 1
	aL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = aL
B:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if aN != 0 {
		goto y
	}
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 32897
	aO = m.G14
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, W+50000, b+32)
	a = m.M
	l = 136
	n = c
	goto w
z:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Z + 1
C:
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aa + 1
D:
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
	h = z
	ad = 2
	ae = b + 80
	o = y
	goto A
}
func Fn3268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aq, b, ar, u, B, as, at, g, au, v, C, av, w, D, q int32
	var aw, ax, ay, E, F, G, x, H, r, I, j, az, d, J, aA, aB int32
	var aC, K, aD, aE, e, L, aF, aG, k, N, O, P, Q, R, S, T int32
	var aH, s, U, aI, aJ, aK, V, aL, c, aM, aN, W, aO, aP, aQ, l int32
	var n, X, Y, aR, aS, y, z, Z, aa, ab, ac, h, ad, ae, o, aT int32
	var aU, af, ag, ah, ai, aj, ak, al, am, i, an, f, t, ao, ap, p int32
	var aV int64
	_, _, _, _ = ay, aC, aK, aQ
	A = 0
	aq = m.G0
	b = aq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ar = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	if l3 == A {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u <= -1 {
		goto a
	}
	if u == 0 {
		goto f
	}
	if l2 != 0 {
		goto g
	}
	B = 0
	as = m.G1
	at = Fn3241(m, l3, l1+l2<<2, b+80, b+76, B, u, as+34474)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at < B {
		goto o
	}
	if g != 0 {
		I = g
		goto p
	}
	au = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[36])))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741824 <= C {
		r = v
		goto h
	}
	x = v
	H = C
q:
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
	r = x
h:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	I = r
p:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if d != 0 {
		goto r
	}
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 15851
	aA = m.G14
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, J+50000, b)
	a = m.M
	i = 176
b:
	an = m.G1
	Fn3157(m, an+34406, i, an+1858)
	a = m.M
	f = 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		p = f
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		p = f
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		p = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = f
c:
	m.G0 = b + 96
	return p
a:
	G = m.G1
	Fn3157(m, G+34406, 175, G+1858)
	a = m.M
	p = 0
	goto c
o:
	if g == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 34474
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 21106
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, q+104387, b+48)
	a = m.M
	goto a
f:
	if l2 != 0 {
		goto g
	}
	av = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[36])))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if D < 1073741824 {
		x = w
		H = D
		goto q
	}
	r = w
	goto h
r:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	aD = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	aE = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[37])))
	if e == 0 {
		R = d
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = L + 1
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[39])))
	k = m.Env.PyObject_VectorcallMethod(m, aG, b+80, int32(-2147483647), e)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if k != 0 {
		goto v
	}
	R = 0
t:
	l = 176
	n = R
w:
	if n == 0 {
		i = l
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		i = l
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		i = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = l
	goto b
k:
	i = 177
	goto b
x:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		f = ak
		goto d
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	f = am
	goto d
y:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = m.G22
	if aR == aS {
		goto z
	}
	h = 0
	ad = -2147483647
	ae = b + 84
	o = c
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	aT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	af = Fn3150(m, o, ae, ad)
	a = m.M
	if h == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto l
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if af == 0 {
		goto k
	}
	f = af
	goto d
v:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aH = m.G11
	if k == aH {
		goto x
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if s == 0 {
		U = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = U + 38987
		aI = m.G14
		aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
		aK = m.Env.PyErr_Format(m, aJ, U+50000, b+16)
		a = m.M
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < V {
		c = s
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = V + 1
	aL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = aL
B:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if aN != 0 {
		goto y
	}
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 15851
	aO = m.G14
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, W+50000, b+32)
	a = m.M
	l = 177
	n = c
	goto w
z:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Z + 1
C:
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aa + 1
D:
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
	h = z
	ad = 2
	ae = b + 80
	o = y
	goto A
}
func Fn3477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, ar, b, B, s, t, C, u, D, v, E, w, as, at, F, au int32
	var G, av, H, h, aw, x, ax, i, I, y, z, J, A, K, ay, L int32
	var az, N, f, aA, O, P, aB, aC, aD, c, aE, Q, R, d, aF, S int32
	var aG, aH, T, U, aI, V, aJ, W, aK, aL, X, Y, Z, aa, ab, ac int32
	var e, j, ad, ae, k, af, ag, l, ah, ai, aj, n, aM, aN, aO, o int32
	var ak, al, p, am, an, q, ao, ap, aq, g int32
	var aP, aQ int64
	_, _, _ = aA, aD, aO
	r = 0
	ar = m.G0
	b = ar - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == r {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 21106
	aA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto r
	}
	O = f + 4536
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if l2 < 2 {
		goto t
	}
	P = 3
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	aB = m.G13
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, f+104387, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	aq = m.G1
	Fn3304(m, aq+73072, 719, aq+2006)
	a = m.M
	g = 0
c:
	m.G0 = b + 96
	return g
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, n+104387, b+32)
	a = m.M
	goto d
a:
	aE = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[42])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aF)+76))
	if S == 0 {
		goto v
	}
	aG = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, d, Q, R)
	a = m.M
	T = aG
w:
	U = 0
	if U <= T {
		goto x
	}
	ab = 720
y:
	ac = m.G1
	Fn3304(m, ac+73072, ab, ac+2006)
	a = m.M
	e = U
n:
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		g = e
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		g = e
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		g = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = e
	goto c
i:
	switch l2 + -2 {
	case 0:
		y = r
		goto o
	case 1:
		goto z
	default:
		goto q
	}
j:
	w = 0
	as = m.G1
	at = Fn3405(m, l3, l1+l2<<2, b+64, w, b+80, l2, s, as+77019, w)
	a = m.M
	if at < w {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F != 0 {
		h = F
		goto A
	}
	au = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < G {
		goto B
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = G + 1
B:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	h = H
A:
	if 1 < uint32(l2) {
		c = h
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aw == 0 {
		aj = l2
		goto m
	}
	x = l2 + 1
	if x == 2 {
		c = h
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+80+x<<2)))
	if ax == 0 {
		aj = x
		goto m
	}
	c = h
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	goto j
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto k
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	goto l
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	if y != 0 {
		c = y
		goto a
	}
	ay = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < L {
		goto H
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = L + 1
H:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	c = N
	goto a
z:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	y = i
	goto o
r:
	O = f + 5039
	goto s
t:
	P = 2
	goto u
v:
	aH = m.Env.PyObject_SetAttr(m, d, Q, R)
	a = m.M
	T = aH
	goto w
x:
	aI = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[43])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aJ)+76))
	if W == 0 {
		goto J
	}
	aK = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, d, V, c)
	a = m.M
	X = aK
K:
	if 0 <= X {
		goto L
	}
	ab = 721
	goto y
J:
	aL = m.Env.PyObject_SetAttr(m, d, V, c)
	a = m.M
	X = aL
	goto K
L:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		e = Y
		goto n
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	e = aa
	goto n
}
func Fn3985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, t, ap, k, F, u, G, v, H, w, I, x, J, aq, ar int32
	var y, K, z, L, A, N, B, O, l, as, at, au, av, aw, P, Q int32
	var C, R, D, ax, S, T, E, c, d, ay, az, aA, aB, U, V, e int32
	var f, g, h, n, W, X, Y, Z, aa, ab, ac, ad, i, o, aC, aD int32
	var aE, p, ae, af, q, ag, ah, r, ai, aj, s, ak, al, am, j int32
	var an, aF, aG int64
	_, _ = au, aE
	ao = m.G0
	b = ao - 112
	m.G0 = b
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	t = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	aF = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto l
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 13414
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	as = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+104387, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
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
	am = m.G1
	Fn3936(m, am+13384, 87, am+2407)
	a = m.M
	j = 0
e:
	m.G0 = b + 112
	return j
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 13414
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+104387, b+32)
	a = m.M
	goto c
t:
	i = d + 2
	goto a
u:
	i = d + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n = Fn3986(m, e, f, g, h)
	a = m.M
	if e == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if h == 0 {
		j = n
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		j = n
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		j = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = n
	goto e
p:
	P = 0
	Q = (P - l2) & 3
	if Q == P {
		E = l2
		goto v
	}
	C = b + 96 + l2<<2
	R = Q
	D = l2
w:
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if ax == 0 {
		i = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		C = C + 4
		R = T
		D = S
		goto w
	}
	E = S
v:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + E<<2
	d = E
x:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay == 0 {
		i = d
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if az != 0 {
		goto y
	}
	i = d + 1
	goto a
q:
	av = m.G1
	aw = Fn3976(m, l3, F, b+64, b+96, l2, k, av+13414)
	a = m.M
	if aw < 0 {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	aq = m.G1
	ar = Fn3976(m, l3, F, b+64, b+96, l2, k, aq+13414)
	a = m.M
	if ar < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto o
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aA == 0 {
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aB == 0 {
		goto u
	}
	U = 4
	V = d + U
	if V != U {
		c = c + 16
		d = V
		goto x
	}
	goto b
	goto b
}
func Fn4470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, al, b, am, A, B, F, an, ao, g, v, ap, aq, ar, w, G int32
	var p, H, x, I, as, J, K, q, at, y, au, av, aw, L, N, ax int32
	var O, P, Q, R, S, T, c, U, C, ay, az, V, aA, l, aB, aC int32
	var h, W, X, Y, Z, aa, d, D, ab, aD, aE, aF, ac, aG, aH, aI int32
	var r, aJ, aK, aL, aM, e, s, t, n, o, ad, ae, i, j, af, f int32
	var k, ag, ah, z, ai, aj, u int32
	var aN, ak int64
	_, _, _ = ar, at, aw
	E = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	am = m.G1
	aN = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	if l3 == E {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 38411
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 104795
	au = m.G13
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, y+104387, b)
	a = m.M
b:
	T = m.G1
	Fn4425(m, T+38391, 252, T+2101)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
c:
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		u = f
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ai {
		u = f
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aj
	if aj != 0 {
		u = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = f
	goto d
a:
	af = m.G1
	Fn4425(m, af+38391, j, af+2101)
	a = m.M
	f = 0
	k = i
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = U + 1
q:
	C = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[51])))
	V = 1
	aA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[52])))
	l = Fn4422(m, az, b+64, V, aA, V)
	a = m.M
	if l != 0 {
		goto r
	}
	i = c
	j = 263
	goto a
l:
	ax = *(*int32)(unsafe.Add(a, uint32(x)+152))
	O = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if O != 0 {
		c = O
		goto k
	}
	P = 252
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		i = Q
		j = P
		goto a
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	i = S
	j = P
	goto a
s:
	if g == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
e:
	H = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[48])))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[49])))
	if I < 1 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if as != 16 {
		goto l
	}
	J = m.G1
	K = I + -1
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[49]))) = K
	q = *(*int32)(unsafe.Add(a, uint32(J+826596+K<<2)+1408))
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(q))) = ak
	at = m.Env.PyObject_Init(m, q, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	c = q
	goto k
h:
	if l2 != 1 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	p = w
	goto e
i:
	an = m.G1
	ao = Fn4471(m, l3, l1+l2<<2, b+64, b+76, l2, A, an+38411)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ao < 0 {
		goto s
	}
	if l2 != 0 {
		p = g
		goto e
	}
	if g != 0 {
		p = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 38411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 104795
	ap = m.G13
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, v+104387, b+32)
	a = m.M
	goto b
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < F {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = F + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto i
r:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[50])))
	h = Fn4423(m, l, aC)
	a = m.M
	if h != 0 {
		goto v
	}
	n = l
	o = 263
f:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		i = c
		j = o
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		i = c
		j = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = c
	j = o
	goto a
v:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		i = c
		j = 265
		goto a
	}
	D = 265
	ab = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[53])))
	aE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[54])))
	aF = m.Env.PyDict_SetItem(m, d, aD, aE)
	a = m.M
	if aF < 0 {
		n = d
		o = D
		goto f
	}
	ac = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[55])))
	aH = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[56])))
	aI = m.Env.PyDict_SetItem(m, d, aG, aH)
	a = m.M
	if aI < 0 {
		n = d
		o = D
		goto f
	}
	r = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57])))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[58])))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[60])))
	e = Fn4424(m, r+705432, aJ, c, aK, aL, aM)
	a = m.M
	if e == 0 {
		n = d
		o = D
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	if s == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= t {
		f = e
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	if t == 1073741823 {
		f = e
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		f = e
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	k = c
	goto c
}
func Fn5018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ai, b, y, j, z, r, A, s, B, aj, ak, t, al, am, an int32
	var ao, k, ap, aq, ar, as, at, C, u, v, D, au, E, F, w, d int32
	var e, av, aw, ax, ay, G, f, H, az, aA, aB, aC, aD, aE, I, g int32
	var c, aF, J, aG, aH, K, L, aI, N, aJ, O, aK, aL, P, Q, R int32
	var S, T, U, h, V, W, X, Y, Z, aa, i, l, aM, aN, aO, n int32
	var ab, ac, o, ad, ae, p, af, ag, ah, q int32
	var aP, aQ int64
	_, _, _, _ = ao, ar, aD, aO
	x = 0
	ai = m.G0
	b = ai - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	y = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	if l3 == x {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto i
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto j
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 21106
	ap = m.G13
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+104387, b+16)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if o == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if p == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	ah = m.G1
	Fn4974(m, ah+75568, 90, ah+960)
	a = m.M
	q = 0
f:
	m.G0 = b + 128
	return q
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if n == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l + 21106
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, l+104387, b+64)
	a = m.M
	goto a
q:
	i = d + 2
	goto b
r:
	i = d + 3
	goto b
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if f != 0 {
		goto s
	}
	H = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	aB = m.G13
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, H+91793, b+48)
	a = m.M
	goto a
k:
	C = (2 - l2) & 3
	if C == 0 {
		w = l2
		goto t
	}
	u = l2
	v = b + 112 + l2<<2
	D = C
u:
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if au == 0 {
		i = u
		goto b
	}
	E = u + 1
	F = D + -1
	if F != 0 {
		u = E
		v = v + 4
		D = F
		goto u
	}
	w = E
t:
	if uint32(l2+1) < 3 {
		goto g
	}
	d = w
	e = b + 112 + w<<2
v:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if av == 0 {
		i = d
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aw != 0 {
		goto w
	}
	i = d + 1
	goto b
n:
	as = m.G1
	at = Fn5019(m, l3, z, b+96, b+112, l2, j, as+77019)
	a = m.M
	if at < 0 {
		goto a
	}
	goto k
i:
	if l2 != 2 {
		goto p
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 77019
	al = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, t+91793, b)
	a = m.M
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	aj = m.G1
	ak = Fn5019(m, l3, z, b+96, b+112, l2, j, aj+77019)
	a = m.M
	if ak < 0 {
		goto a
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	goto j
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ax == 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ay == 0 {
		goto r
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto v
	}
	goto g
s:
	aE = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[64])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aF)+76))
	if J == 0 {
		goto z
	}
	aG = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, c, I, g)
	a = m.M
	K = aG
A:
	L = 0
	if L <= K {
		goto B
	}
	T = 91
C:
	U = m.G1
	Fn4974(m, U+75568, T, U+960)
	a = m.M
	h = L
l:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		q = h
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		q = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto f
z:
	aH = m.Env.PyObject_SetAttr(m, c, I, g)
	a = m.M
	K = aH
	goto A
B:
	aI = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[63])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aJ)+76))
	if O == 0 {
		goto D
	}
	aK = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, c, N, f)
	a = m.M
	P = aK
E:
	if 0 <= P {
		goto F
	}
	T = 92
	goto C
D:
	aL = m.Env.PyObject_SetAttr(m, c, N, f)
	a = m.M
	P = aL
	goto E
F:
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		h = Q
		goto l
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	h = S
	goto l
}
func Fn5067(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, c, cd, d, ce, cf int32
	var e, f, g int32
	b = m.Env.X_PyDict_NewPresized(m, int32(34))
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto a
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.Env.PyDict_SetItem(m, b, o, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[67])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = m.Env.PyDict_SetItem(m, b, t, v)
	a = m.M
	if w < 0 {
		goto a
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[68])))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = m.Env.PyDict_SetItem(m, b, y, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[69])))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	G = m.Env.PyDict_SetItem(m, b, D, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[70])))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int32)(unsafe.Add(a, uint32(J)+28))
	L = m.Env.PyDict_SetItem(m, b, I, K)
	a = m.M
	if L < 0 {
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[71])))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	R = m.Env.PyDict_SetItem(m, b, O, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[72])))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	V = *(*int32)(unsafe.Add(a, uint32(U)+36))
	W = m.Env.PyDict_SetItem(m, b, T, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[73])))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	ab = m.Env.PyDict_SetItem(m, b, Y, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[74])))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	ag = m.Env.PyDict_SetItem(m, b, ad, af)
	a = m.M
	if ag < 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[75])))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	al = m.Env.PyDict_SetItem(m, b, ai, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[76])))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = m.Env.PyDict_SetItem(m, b, an, ap)
	a = m.M
	if aq < 0 {
		goto a
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[77])))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = *(*int32)(unsafe.Add(a, uint32(at)+56))
	av = m.Env.PyDict_SetItem(m, b, as, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[78])))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+60))
	aA = m.Env.PyDict_SetItem(m, b, ax, az)
	a = m.M
	if aA < 0 {
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[79])))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+64))
	aF = m.Env.PyDict_SetItem(m, b, aC, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[80])))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+68))
	aK = m.Env.PyDict_SetItem(m, b, aH, aJ)
	a = m.M
	if aK < 0 {
		goto a
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[81])))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	aP = m.Env.PyDict_SetItem(m, b, aM, aO)
	a = m.M
	if aP < 0 {
		goto a
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[82])))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	aU = m.Env.PyDict_SetItem(m, b, aR, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[83])))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+80))
	aZ = m.Env.PyDict_SetItem(m, b, aW, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[84])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+84))
	a4 = m.Env.PyDict_SetItem(m, b, a1, a3)
	a = m.M
	if a4 < 0 {
		goto a
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[85])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	a9 = m.Env.PyDict_SetItem(m, b, a6, a8)
	a = m.M
	if a9 < 0 {
		goto a
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[86])))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	be = m.Env.PyDict_SetItem(m, b, bb, bd)
	a = m.M
	if be < 0 {
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[87])))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+96))
	bj = m.Env.PyDict_SetItem(m, b, bg, bi)
	a = m.M
	if bj < 0 {
		goto a
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[88])))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+100))
	bo = m.Env.PyDict_SetItem(m, b, bl, bn)
	a = m.M
	if bo < 0 {
		goto a
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[89])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+104))
	bt = m.Env.PyDict_SetItem(m, b, bq, bs)
	a = m.M
	if bt < 0 {
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[90])))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+108))
	by = m.Env.PyDict_SetItem(m, b, bv, bx)
	a = m.M
	if by < 0 {
		goto a
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[91])))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	bD = m.Env.PyDict_SetItem(m, b, bA, bC)
	a = m.M
	if bD < 0 {
		goto a
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[92])))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+116))
	bI = m.Env.PyDict_SetItem(m, b, bF, bH)
	a = m.M
	if bI < 0 {
		goto a
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[93])))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+120))
	bN = m.Env.PyDict_SetItem(m, b, bK, bM)
	a = m.M
	if bN < 0 {
		goto a
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[94])))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+124))
	bS = m.Env.PyDict_SetItem(m, b, bP, bR)
	a = m.M
	if bS < 0 {
		goto a
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[95])))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	bX = m.Env.PyDict_SetItem(m, b, bU, bW)
	a = m.M
	if bX < 0 {
		goto a
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[96])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+132))
	b2 = m.Env.PyDict_SetItem(m, b, bZ, b1)
	a = m.M
	if b2 < 0 {
		goto a
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[97])))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+136))
	b7 = m.Env.PyDict_SetItem(m, b, b4, b6)
	a = m.M
	if b7 < 0 {
		goto a
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[98])))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+140))
	cc = m.Env.PyDict_SetItem(m, b, b9, cb)
	a = m.M
	if cc < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	cd = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < d {
		goto c
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cf
	return c
b:
	g = m.G1
	Fn5078(m, g+77754, 1082, g+1639)
	a = m.M
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn5069(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, c, cc, d, cd, ce, e int32
	var f, g int32
	b = m.Env.X_PyDict_NewPresized(m, int32(34))
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto a
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.Env.PyDict_SetItem(m, b, o, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[67])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = m.Env.PyDict_SetItem(m, b, t, v)
	a = m.M
	if w < 0 {
		goto a
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[68])))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = m.Env.PyDict_SetItem(m, b, y, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[69])))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	G = m.Env.PyDict_SetItem(m, b, D, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[70])))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int32)(unsafe.Add(a, uint32(J)+28))
	L = m.Env.PyDict_SetItem(m, b, I, K)
	a = m.M
	if L < 0 {
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[71])))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	R = m.Env.PyDict_SetItem(m, b, O, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[72])))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	V = *(*int32)(unsafe.Add(a, uint32(U)+36))
	W = m.Env.PyDict_SetItem(m, b, T, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[73])))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	ab = m.Env.PyDict_SetItem(m, b, Y, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[74])))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	ag = m.Env.PyDict_SetItem(m, b, ad, af)
	a = m.M
	if ag < 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[75])))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	al = m.Env.PyDict_SetItem(m, b, ai, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[76])))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = m.Env.PyDict_SetItem(m, b, an, ap)
	a = m.M
	if aq < 0 {
		goto a
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[77])))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = *(*int32)(unsafe.Add(a, uint32(at)+56))
	av = m.Env.PyDict_SetItem(m, b, as, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[78])))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+60))
	aA = m.Env.PyDict_SetItem(m, b, ax, az)
	a = m.M
	if aA < 0 {
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[79])))
	aD = m.G49
	aE = m.Env.PyDict_SetItem(m, b, aC, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[80])))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+64))
	aJ = m.Env.PyDict_SetItem(m, b, aG, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[81])))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	aO = m.Env.PyDict_SetItem(m, b, aL, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[82])))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	aT = m.Env.PyDict_SetItem(m, b, aQ, aS)
	a = m.M
	if aT < 0 {
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[83])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	aY = m.Env.PyDict_SetItem(m, b, aV, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[84])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+80))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[85])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+84))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[86])))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+88))
	bd = m.Env.PyDict_SetItem(m, b, ba, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[87])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+92))
	bi = m.Env.PyDict_SetItem(m, b, bf, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[88])))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+96))
	bn = m.Env.PyDict_SetItem(m, b, bk, bm)
	a = m.M
	if bn < 0 {
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[89])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+100))
	bs = m.Env.PyDict_SetItem(m, b, bp, br)
	a = m.M
	if bs < 0 {
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[90])))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+104))
	bx = m.Env.PyDict_SetItem(m, b, bu, bw)
	a = m.M
	if bx < 0 {
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[91])))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+108))
	bC = m.Env.PyDict_SetItem(m, b, bz, bB)
	a = m.M
	if bC < 0 {
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[92])))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+112))
	bH = m.Env.PyDict_SetItem(m, b, bE, bG)
	a = m.M
	if bH < 0 {
		goto a
	}
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[93])))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+116))
	bM = m.Env.PyDict_SetItem(m, b, bJ, bL)
	a = m.M
	if bM < 0 {
		goto a
	}
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[94])))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+120))
	bR = m.Env.PyDict_SetItem(m, b, bO, bQ)
	a = m.M
	if bR < 0 {
		goto a
	}
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[95])))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+124))
	bW = m.Env.PyDict_SetItem(m, b, bT, bV)
	a = m.M
	if bW < 0 {
		goto a
	}
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[96])))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+128))
	b1 = m.Env.PyDict_SetItem(m, b, bY, b0)
	a = m.M
	if b1 < 0 {
		goto a
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[97])))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+132))
	b6 = m.Env.PyDict_SetItem(m, b, b3, b5)
	a = m.M
	if b6 < 0 {
		goto a
	}
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[98])))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+136))
	cb = m.Env.PyDict_SetItem(m, b, b8, ca)
	a = m.M
	if cb < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	cc = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < d {
		goto c
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ce
	return c
b:
	g = m.G1
	Fn5078(m, g+77754, 1162, g+1639)
	a = m.M
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn5071(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, c, cd, d, ce, cf int32
	var e, f, g int32
	b = m.Env.X_PyDict_NewPresized(m, int32(34))
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto a
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.Env.PyDict_SetItem(m, b, o, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[67])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = m.Env.PyDict_SetItem(m, b, t, v)
	a = m.M
	if w < 0 {
		goto a
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[68])))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = m.Env.PyDict_SetItem(m, b, y, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[69])))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	G = m.Env.PyDict_SetItem(m, b, D, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[70])))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int32)(unsafe.Add(a, uint32(J)+28))
	L = m.Env.PyDict_SetItem(m, b, I, K)
	a = m.M
	if L < 0 {
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[71])))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	R = m.Env.PyDict_SetItem(m, b, O, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[72])))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	V = *(*int32)(unsafe.Add(a, uint32(U)+36))
	W = m.Env.PyDict_SetItem(m, b, T, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[73])))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	ab = m.Env.PyDict_SetItem(m, b, Y, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[74])))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	ag = m.Env.PyDict_SetItem(m, b, ad, af)
	a = m.M
	if ag < 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[75])))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	al = m.Env.PyDict_SetItem(m, b, ai, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[76])))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = m.Env.PyDict_SetItem(m, b, an, ap)
	a = m.M
	if aq < 0 {
		goto a
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[77])))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = *(*int32)(unsafe.Add(a, uint32(at)+56))
	av = m.Env.PyDict_SetItem(m, b, as, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[78])))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+60))
	aA = m.Env.PyDict_SetItem(m, b, ax, az)
	a = m.M
	if aA < 0 {
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[79])))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+64))
	aF = m.Env.PyDict_SetItem(m, b, aC, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[80])))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+68))
	aK = m.Env.PyDict_SetItem(m, b, aH, aJ)
	a = m.M
	if aK < 0 {
		goto a
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[81])))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	aP = m.Env.PyDict_SetItem(m, b, aM, aO)
	a = m.M
	if aP < 0 {
		goto a
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[82])))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	aU = m.Env.PyDict_SetItem(m, b, aR, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[83])))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+80))
	aZ = m.Env.PyDict_SetItem(m, b, aW, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[84])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+84))
	a4 = m.Env.PyDict_SetItem(m, b, a1, a3)
	a = m.M
	if a4 < 0 {
		goto a
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[85])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	a9 = m.Env.PyDict_SetItem(m, b, a6, a8)
	a = m.M
	if a9 < 0 {
		goto a
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[86])))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	be = m.Env.PyDict_SetItem(m, b, bb, bd)
	a = m.M
	if be < 0 {
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[87])))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+96))
	bj = m.Env.PyDict_SetItem(m, b, bg, bi)
	a = m.M
	if bj < 0 {
		goto a
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[88])))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+100))
	bo = m.Env.PyDict_SetItem(m, b, bl, bn)
	a = m.M
	if bo < 0 {
		goto a
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[89])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+104))
	bt = m.Env.PyDict_SetItem(m, b, bq, bs)
	a = m.M
	if bt < 0 {
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[90])))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+108))
	by = m.Env.PyDict_SetItem(m, b, bv, bx)
	a = m.M
	if by < 0 {
		goto a
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[91])))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	bD = m.Env.PyDict_SetItem(m, b, bA, bC)
	a = m.M
	if bD < 0 {
		goto a
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[92])))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+116))
	bI = m.Env.PyDict_SetItem(m, b, bF, bH)
	a = m.M
	if bI < 0 {
		goto a
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[93])))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+120))
	bN = m.Env.PyDict_SetItem(m, b, bK, bM)
	a = m.M
	if bN < 0 {
		goto a
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[94])))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+124))
	bS = m.Env.PyDict_SetItem(m, b, bP, bR)
	a = m.M
	if bS < 0 {
		goto a
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[95])))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	bX = m.Env.PyDict_SetItem(m, b, bU, bW)
	a = m.M
	if bX < 0 {
		goto a
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[96])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+132))
	b2 = m.Env.PyDict_SetItem(m, b, bZ, b1)
	a = m.M
	if b2 < 0 {
		goto a
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[97])))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+136))
	b7 = m.Env.PyDict_SetItem(m, b, b4, b6)
	a = m.M
	if b7 < 0 {
		goto a
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[98])))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+140))
	cc = m.Env.PyDict_SetItem(m, b, b9, cb)
	a = m.M
	if cc < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	cd = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < d {
		goto c
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cf
	return c
b:
	g = m.G1
	Fn5078(m, g+77754, 1245, g+1639)
	a = m.M
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn5072(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, c, cd, d, ce, cf int32
	var e, f, g int32
	b = m.Env.X_PyDict_NewPresized(m, int32(34))
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto a
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.Env.PyDict_SetItem(m, b, o, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[67])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = m.Env.PyDict_SetItem(m, b, t, v)
	a = m.M
	if w < 0 {
		goto a
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[68])))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = m.Env.PyDict_SetItem(m, b, y, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[69])))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	G = m.Env.PyDict_SetItem(m, b, D, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[70])))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int32)(unsafe.Add(a, uint32(J)+28))
	L = m.Env.PyDict_SetItem(m, b, I, K)
	a = m.M
	if L < 0 {
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[71])))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	R = m.Env.PyDict_SetItem(m, b, O, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[72])))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	V = *(*int32)(unsafe.Add(a, uint32(U)+36))
	W = m.Env.PyDict_SetItem(m, b, T, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[73])))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	ab = m.Env.PyDict_SetItem(m, b, Y, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[74])))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	ag = m.Env.PyDict_SetItem(m, b, ad, af)
	a = m.M
	if ag < 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[75])))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	al = m.Env.PyDict_SetItem(m, b, ai, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[76])))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = m.Env.PyDict_SetItem(m, b, an, ap)
	a = m.M
	if aq < 0 {
		goto a
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[77])))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = *(*int32)(unsafe.Add(a, uint32(at)+56))
	av = m.Env.PyDict_SetItem(m, b, as, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[78])))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+60))
	aA = m.Env.PyDict_SetItem(m, b, ax, az)
	a = m.M
	if aA < 0 {
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[79])))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+64))
	aF = m.Env.PyDict_SetItem(m, b, aC, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[80])))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+68))
	aK = m.Env.PyDict_SetItem(m, b, aH, aJ)
	a = m.M
	if aK < 0 {
		goto a
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[81])))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	aP = m.Env.PyDict_SetItem(m, b, aM, aO)
	a = m.M
	if aP < 0 {
		goto a
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[82])))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	aU = m.Env.PyDict_SetItem(m, b, aR, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[83])))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+80))
	aZ = m.Env.PyDict_SetItem(m, b, aW, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[84])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+84))
	a4 = m.Env.PyDict_SetItem(m, b, a1, a3)
	a = m.M
	if a4 < 0 {
		goto a
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[85])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	a9 = m.Env.PyDict_SetItem(m, b, a6, a8)
	a = m.M
	if a9 < 0 {
		goto a
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[86])))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	be = m.Env.PyDict_SetItem(m, b, bb, bd)
	a = m.M
	if be < 0 {
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[87])))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+96))
	bj = m.Env.PyDict_SetItem(m, b, bg, bi)
	a = m.M
	if bj < 0 {
		goto a
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[88])))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+100))
	bo = m.Env.PyDict_SetItem(m, b, bl, bn)
	a = m.M
	if bo < 0 {
		goto a
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[89])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+104))
	bt = m.Env.PyDict_SetItem(m, b, bq, bs)
	a = m.M
	if bt < 0 {
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[90])))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+108))
	by = m.Env.PyDict_SetItem(m, b, bv, bx)
	a = m.M
	if by < 0 {
		goto a
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[91])))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	bD = m.Env.PyDict_SetItem(m, b, bA, bC)
	a = m.M
	if bD < 0 {
		goto a
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[92])))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+116))
	bI = m.Env.PyDict_SetItem(m, b, bF, bH)
	a = m.M
	if bI < 0 {
		goto a
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[93])))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+120))
	bN = m.Env.PyDict_SetItem(m, b, bK, bM)
	a = m.M
	if bN < 0 {
		goto a
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[94])))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+124))
	bS = m.Env.PyDict_SetItem(m, b, bP, bR)
	a = m.M
	if bS < 0 {
		goto a
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[95])))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	bX = m.Env.PyDict_SetItem(m, b, bU, bW)
	a = m.M
	if bX < 0 {
		goto a
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[96])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+132))
	b2 = m.Env.PyDict_SetItem(m, b, bZ, b1)
	a = m.M
	if b2 < 0 {
		goto a
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[97])))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+136))
	b7 = m.Env.PyDict_SetItem(m, b, b4, b6)
	a = m.M
	if b7 < 0 {
		goto a
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[98])))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+140))
	cc = m.Env.PyDict_SetItem(m, b, b9, cb)
	a = m.M
	if cc < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	cd = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < d {
		goto c
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cf
	return c
b:
	g = m.G1
	Fn5078(m, g+77754, 1288, g+1639)
	a = m.M
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn5768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, z, aj, i, A, r, B, s, C, ak, al, t, D, u, E int32
	var j, am, an, ao, ap, aq, F, v, w, G, ar, H, I, x, d, e int32
	var as, at, au, av, J, c, K, L, aw, y, ax, g, N, O, ay, az int32
	var aA, P, f, Q, aB, aC, R, S, T, U, V, W, X, Y, k, l int32
	var Z, aa, ab, ac, h, n, aD, aE, aF, o, ad, ae, p, af, ag, ah int32
	var q int32
	var aG int64
	_, _ = ao, aF
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	aG = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto i
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 46458
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, j+104387, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ah = m.G1
	Fn5516(m, ah+46418, 1377, ah+2659)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 46458
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+104387, b+32)
	a = m.M
	goto b
s:
	h = d + 2
	goto a
t:
	h = d + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[101])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[102])))
	ax = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aw, y, ax)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	Q = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	R = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483645), int32(0))
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if R == 0 {
		goto e
	}
	k = R
w:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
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
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		q = k
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		q = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = k
	goto g
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if ar == 0 {
		h = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = x
	e = b + 56 + x<<2
z:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as == 0 {
		h = d
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if at != 0 {
		goto A
	}
	h = d + 1
	goto a
p:
	ap = m.G1
	aq = Fn5653(m, l3, A, b+64, b+56, l2, i, ap+46458)
	a = m.M
	if aq < 0 {
		goto b
	}
	goto n
i:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	ak = m.G1
	al = Fn5653(m, l3, A, b+64, b+56, l2, i, ak+46458)
	a = m.M
	if al < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
	au = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if au == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if av == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto d
e:
	Y = m.G1
	Fn5516(m, Y+46418, 1390, Y+2659)
	a = m.M
	k = 0
	goto w
o:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ay = m.G17
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, O, az)
	a = m.M
	if aA == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5519(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto k
}
func Fn5876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ak, b, E, h, F, r, G, s, H, t, I, al, am, u, J int32
	var v, K, w, L, i, an, ao, ap, aq, ar, N, O, x, y, as, z int32
	var A, c, d, at, au, av, aw, P, Q, ax, B, ay, f, R, S, az int32
	var aA, aB, T, e, C, U, V, W, j, X, Y, k, Z, aa, l, ab int32
	var ac, g, n, aC, aD, aE, o, ad, ae, p, af, ag, q, ah, ai, aj int32
	var aF, aG int64
	_, _ = ap, aE
	D = 0
	ak = m.G0
	b = ak - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == D {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto b
	}
	if h == 0 {
		goto k
	}
	F = l1 + l2<<2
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 21106
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, i+104387, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	aj = m.G1
	Fn5516(m, aj+89158, 3230, aj+2659)
	a = m.M
d:
	m.G0 = b + 96
	return 0
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, n+104387, b+32)
	a = m.M
	goto b
s:
	g = d + 2
	goto a
t:
	g = d + 3
	goto a
u:
	g = l2 + y
	goto a
e:
	Q = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[101])))
	B = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[107])))
	ay = *(*int32)(unsafe.Add(a, uint32(B)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, ax, B, ay)
	a = m.M
	if f == 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		e = f
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
	e = f
n:
	C = 0
	Fn5551(m, e, C, C, C)
	a = m.M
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
	W = m.G1
	Fn5516(m, W+89158, 3233, W+2659)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
o:
	N = 3
	O = l2 & N
	if O == N {
		A = l2
		goto w
	}
	x = b + 80 + l2<<2
	y = 0
x:
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if as == 0 {
		goto u
	}
	z = y + 1
	if O^z != 3 {
		x = x + 4
		y = z
		goto x
	}
	A = l2 + z
w:
	if uint32(l2) < 3 {
		goto e
	}
	c = b + 80 + A<<2
	d = A
y:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at == 0 {
		g = d
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if au != 0 {
		goto z
	}
	g = d + 1
	goto a
p:
	aq = m.G1
	ar = Fn5653(m, l3, F, b+64, b+80, l2, h, aq+89259)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto o
k:
	if l2 != 3 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto e
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	al = m.G1
	am = Fn5653(m, l3, F, b+64, b+80, l2, h, al+89259)
	a = m.M
	if am < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto o
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto l
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto m
z:
	av = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aw == 0 {
		goto t
	}
	P = d + 4
	if P != 3 {
		c = c + 16
		d = P
		goto y
	}
	goto e
v:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto G
	}
	az = m.G17
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, S, aA)
	a = m.M
	if aB == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	T = Fn5519(m, B)
	a = m.M
	if T == 0 {
		goto f
	}
	e = T
	goto n
}
func Fn5887(m *base.Module) int32 {
	a := m.M
	var X, b, u, Y, v, d, Z, aa, ab, ac, ad, ae, af, ag, w, i int32
	var ah, ai, x, j, aj, ak, y, c, al, am, an, ao, ap, aq, ar, as int32
	var at, z, k, au, av, A, B, C, f, aw, ax, ay, D, l, az, aA int32
	var E, F, aB, G, n, aC, aD, H, o, aE, aF, I, J, aG, K, L int32
	var aH, N, p, aI, aJ, O, q, aK, aL, P, e, aM, aN, aO, aP, aQ int32
	var Q, r, aR, aS, R, g, aT, aU, aV, S, h, aW, aX, aY, T, s int32
	var aZ, a0, U, t, a1, a2, V, W int32
	var a3 int64
	X = m.G0
	b = X - 48
	m.G0 = b
	u = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[109]))) = v
	if v == 0 {
		goto a
	}
	d = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	w = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118]))) = w
	if w == 0 {
		goto a
	}
	i = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121]))) = x
	if x == 0 {
		goto a
	}
	j = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124]))) = y
	if y == 0 {
		goto a
	}
	c = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	z = m.Env.PyTuple_FromArray(m, b, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = z
	if z == 0 {
		goto a
	}
	k = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(a3, int64(32))
	C = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[131]))) = C
	if C == 0 {
		goto a
	}
	f = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	D = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134]))) = D
	if D == 0 {
		goto a
	}
	l = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[138]))) = G
	if G == 0 {
		goto a
	}
	n = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	H = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[141]))) = H
	if H == 0 {
		goto a
	}
	o = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[146]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	N = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[148]))) = N
	if N == 0 {
		goto a
	}
	p = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	O = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150]))) = O
	if O == 0 {
		goto a
	}
	q = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[152]))) = P
	if P == 0 {
		goto a
	}
	e = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	Q = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156]))) = Q
	if Q == 0 {
		goto a
	}
	r = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	R = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[157]))) = R
	if R == 0 {
		goto a
	}
	g = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	S = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158]))) = S
	if S == 0 {
		goto a
	}
	h = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	T = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159]))) = T
	if T == 0 {
		goto a
	}
	s = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	U = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[160]))) = U
	if U == 0 {
		goto a
	}
	t = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	V = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[163]))) = V
	if V != 0 {
		W = 0
		goto b
	}
a:
	W = -1
b:
	m.G0 = b + 48
	return W
}
func Fn6085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ay, b, az, v, F, aA, aB, g, w, aC, aD, aE, aF, G, h, H int32
	var aG, x, I, aH, aI, d, aJ, y, J, aK, aL, e, K, aM, z, aN int32
	var n, L, N, aO, aP, aQ, O, f, aR, P, aS, Q, aT, aU, c, s int32
	var R, t, aV, aW, aX, aY, S, T, u, aZ, a0, a1, A, B, C, U int32
	var o, a2, a3, D, E, V, W, X, Y, Z, i, p, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, j, k, l, ao, q, ap int32
	var r, aq, ar, as, at, au, av, aw, ax int32
	ay = m.G0
	b = ay - 80
	m.G0 = b
	az = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[164])))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		g = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[164])))
	g = aB
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	w = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = Fn5973(m, b+48, 5, aF<<1+12, G<<25>>31+int32(uint32(G)>>2)&7)
	a = m.M
	if h != 0 {
		goto o
	}
	H = 0
	j = H
	k = 1344
	l = H
a:
	ao = m.G1
	Fn5905(m, ao+4103, k, ao+1278)
	a = m.M
	q = j
	ap = 0
	r = l
p:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if h == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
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
c:
	if q == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	m.G0 = b + 80
	return ap
o:
	aG = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[168])))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		d = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[168])))
	d = aI
q:
	aJ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[169])))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		e = y
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[169])))
	e = aL
r:
	K = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[170])))
	z = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[171])))
	aN = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aM, z, aN)
	a = m.M
	if n == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		f = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
	f = n
h:
	aR = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[172])))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if Q == 0 {
		goto t
	}
	aT = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, P)
	a = m.M
	c = aT
u:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto v
	}
	if 1073741823 < s {
		goto i
	}
	R = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	t = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	u = 7
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = 25
	B = 31
	C = 2
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = Fn5973(m, b+16, u, aZ+a0+a1+15, T<<(uint(A)%32)>>(uint(B)%32)+int32(uint32(T)>>(uint(C)%32))&u|(S<<(uint(A)%32)>>(uint(B)%32)+int32(uint32(S)>>(uint(C)%32))&u)|(U<<(uint(A)%32)>>(uint(B)%32)+int32(uint32(U)>>(uint(C)%32))&u))
	a = m.M
	if o == 0 {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G22
	if a2 == a3 {
		goto x
	}
	Z = b + 12
	i = 0
	p = c
	aa = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	ab = Fn5898(m, p, Z, aa)
	a = m.M
	if i == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	if ab != 0 {
		q = e
		ap = ab
		r = d
		goto p
	}
f:
	j = e
	k = 1347
	l = d
	goto a
s:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto z
	}
	aO = m.G17
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, N, aP)
	a = m.M
	if aQ == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	O = Fn5908(m, z)
	a = m.M
	if O == 0 {
		goto f
	}
	f = O
	goto h
t:
	aU = m.Env.PyObject_GetAttr(m, f, P)
	a = m.M
	c = aU
	goto u
l:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto f
w:
	ak = 1347
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		j = e
		k = ak
		l = d
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		j = e
		k = ak
		l = d
		goto a
	}
	an = c
	goto l
v:
	ai = 1347
	if 1073741823 < s {
		j = e
		k = ai
		l = d
		goto a
	}
	aj = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj == 0 {
		an = f
		goto l
	}
	j = e
	k = ai
	l = d
	goto a
x:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
A:
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
B:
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
	Z = b + 8
	i = E
	p = D
	aa = 2
	goto y
}
func Fn7168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, B, ak, i, C, r, D, s, E, al, am, t, F, u, G int32
	var j, an, ao, ap, aq, ar, H, v, w, I, as, J, K, x, e, f int32
	var at, au, av, aw, L, c, y, N, z, A, ax, ay, d, O, az, aA int32
	var k, P, Q, R, S, T, U, V, W, X, Y, Z, g, l, aa, ab int32
	var ac, ad, h, n, aB, aC, aD, o, ae, af, p, ag, ah, ai, q int32
	var aE int64
	_, _ = ap, aD
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	B = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	aE = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto i
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 88334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, j+104387, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ai = m.G1
	Fn7028(m, ai+88107, 82, ai+1830)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 88334
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	aB = m.G13
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, n+104387, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		z = y
		goto u
	}
	N = y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	z = N
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	d = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[181])))
	if d == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
w:
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[182])))
	k = m.Env.PyObject_VectorcallMethod(m, aA, b+64, int32(-2147483647), d)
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
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto n
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		q = g
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	H = (2 - l2) & 3
	if H == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	I = H
y:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as == 0 {
		h = v
		goto a
	}
	J = v + 1
	K = I + -1
	if K != 0 {
		v = J
		w = w + 4
		I = K
		goto y
	}
	x = J
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = x
	f = b + 56 + x<<2
z:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		h = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	aq = m.G1
	ar = Fn7161(m, l3, C, b+64, b+56, l2, i, aq+88334)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	al = m.G1
	am = Fn7161(m, l3, C, b+64, b+56, l2, i, al+88334)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aw == 0 {
		goto t
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto z
	}
	goto d
e:
	Z = m.G1
	Fn7028(m, Z+88107, 84, Z+1830)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < z {
		goto e
	}
	Y = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn8101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ai, b, aj, w, x, A, ak, al, e, q, am, an, ao, r, B int32
	var g, C, ap, aq, D, ar, as, s, at, au, av, E, F, aw, d, i int32
	var G, t, H, ax, I, J, j, ay, az, K, L, N, O, f, P, aA int32
	var k, aB, aC, aD, aE, aF, c, Q, R, S, T, aG, aH, y, aI, aJ int32
	var aK, l, U, V, W, aL, aM, aN, h, X, Y, aO, aP, Z, aa, ab int32
	var n, o, ac, ad, u, v, ae, af, ag, p int32
	var aQ, ah int64
	_, _, _, _ = ao, av, ay, aM
	z = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	aj = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == z {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 57458
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, s+104387, b)
	a = m.M
a:
	ag = m.G1
	Fn7978(m, ag+57431, 86, ag+1015)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
i:
	i = 0
	if d == i {
		n = i
		o = i
		goto c
	}
	G = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[185])))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[186])))
	if H < 1 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if ax != 16 {
		goto j
	}
	I = m.G1
	J = H + -1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[186]))) = J
	j = *(*int32)(unsafe.Add(a, uint32(I+866500+J<<2)+1000))
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(j))) = ah
	ay = m.Env.PyObject_Init(m, j, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	f = j
q:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
r:
	aA = m.G2
	k = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[187])))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[188])))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189])))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190])))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[191])))
	c = Fn8098(m, aB, aA+4352, aC, f, aD, aE, aF)
	a = m.M
	if c == 0 {
		l = f
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aH)
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	if aG == y {
		goto s
	}
	aI = m.G1
	aJ = m.G26
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.Env.PyErr_SetString(m, aK, aI+43162)
	a = m.M
	n = c
	o = y
c:
	Fn7958(m, o)
	a = m.M
	Fn7958(m, n)
	a = m.M
	ac = m.G1
	Fn7978(m, ac+57431, 87, ac+1015)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		p = i
		goto b
	}
	u = ad
	v = i
t:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		p = v
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		p = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = v
	goto b
u:
	aw = m.Env.PyObject_GetItem(m, g, D)
	a = m.M
	d = aw
	goto i
v:
	if e == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = m.G10
	aq = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[184])))
	if C == ap {
		goto w
	}
	ar = m.G38
	if C != ar {
		goto u
	}
w:
	as = Fn8099(m, g, D)
	a = m.M
	d = as
	goto i
g:
	if l2 != 1 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	g = r
	goto e
h:
	ak = m.G1
	al = Fn8079(m, l3, l1+l2<<2, b+64, b+76, l2, w, ak+57458)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al < 0 {
		goto v
	}
	if l2 != 0 {
		g = e
		goto e
	}
	if e != 0 {
		g = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 57458
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104795
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, q+104387, b+32)
	a = m.M
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto h
f:
	n = 0
	o = d
	goto c
s:
	aL = m.G5
	aM = Fn7997(m, c, aL, b+64)
	a = m.M
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aN)
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if h != 0 {
		goto z
	}
	n = c
	o = 0
	goto c
d:
	U = m.G1
	Fn7978(m, U+27751, 87, U+1015)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto f
j:
	az = *(*int32)(unsafe.Add(a, uint32(t)+152))
	K = m.T0[az].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if K != 0 {
		f = K
		goto q
	}
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		l = L
		goto d
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	l = O
	goto d
z:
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
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[192])))
	Z = m.Env.PyUnicode_Join(m, aP, h)
	a = m.M
	if Z == 0 {
		n = 0
		o = h
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	u = g
	v = Z
	goto t
}
func Fn8216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, G, ap, n, H, v, I, w, J, x, aq, ar, y, K, z int32
	var L, o, as, at, au, A, av, aw, N, B, C, O, ax, P, Q, D int32
	var e, f, ay, az, aA, aB, R, aC, aD, p, g, aE, aF, aG, S, E int32
	var aH, T, c, aI, U, aJ, V, aK, aL, W, aM, aN, aO, X, q, Y int32
	var Z, aa, ab, ac, aP, h, ad, F, ae, i, j, af, ag, d, r, ah int32
	var ai, k, s, aQ, aR, aS, t, aj, ak, u, al, am, an, l int32
	var aT int64
	_, _ = au, aS
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	aT = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 16393
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	as = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+104387, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	an = m.G1
	Fn8134(m, an+16374, 108, an+986)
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
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 16393
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21106
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, s+104387, b+32)
	a = m.M
	goto c
r:
	k = e + 2
	goto a
s:
	k = e + 3
	goto a
f:
	aC = m.G1
	aD = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aE = m.G13
	if p != aD {
		goto t
	}
	aa = aE
	ab = aC + 49899
	ac = 0
u:
	aP = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.Env.PyErr_SetString(m, aP, ab)
	a = m.M
	h = ac
b:
	Fn8116(m, h)
	a = m.M
	ad = m.G1
	Fn8134(m, ad+16374, 116, ad+986)
	a = m.M
	F = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == F {
		d = F
		goto h
	}
	i = ae
	j = F
i:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		d = j
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		d = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = j
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = d
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		l = d
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		l = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = d
	goto e
l:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto v
	}
	B = l2
	C = b + 72 + l2<<2
	O = N
w:
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if ax == 0 {
		k = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto w
	}
	D = P
v:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = D
	f = b + 72 + D<<2
x:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if ay == 0 {
		k = e
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if az != 0 {
		goto y
	}
	k = e + 1
	goto a
o:
	A = 0
	av = m.G1
	aw = Fn8217(m, l3, H, b+56, A, b+72, l2, n, av+16393, A)
	a = m.M
	if aw < A {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	aq = m.G1
	ar = Fn8217(m, l3, H, b+56, x, b+72, l2, n, aq+16393, x)
	a = m.M
	if ar < x {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
y:
	aA = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aA == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aB == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto x
	}
	goto f
t:
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aG = m.G10
	if aF != aG {
		goto D
	}
	S = m.Env.PyDict_Copy(m, p)
	a = m.M
	if S != 0 {
		c = S
		goto m
	}
	h = 0
	goto b
m:
	aI = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[195])))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aJ)+64))
	if V == 0 {
		goto E
	}
	aK = m.G1
	aL = m.Env.Py_EnterRecursiveCall(m, aK+8445)
	a = m.M
	if aL == 0 {
		goto F
	}
	h = c
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	aH = m.G10
	T = Fn8142(m, aH, b+60, -2147483647)
	a = m.M
	if T == E {
		h = E
		goto b
	}
	c = T
	goto m
G:
	aa = aN
	ab = aM + 40250
	ac = c
	goto u
n:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		i = g
		j = q
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		i = g
		j = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = g
	j = q
	goto i
E:
	X = m.Env.PyObject_Call(m, g, U, c)
	a = m.M
	if X != 0 {
		q = X
		goto n
	}
	h = c
	goto b
F:
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, g, U, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if W != 0 {
		q = W
		goto n
	}
	aM = m.G1
	aN = m.G18
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto G
	}
	h = c
	goto b
}
func Fn8224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, am, b, an, v, w, z, x, ao, ap, k, p, aq, ar, as, q int32
	var A, j, at, B, au, C, av, r, aw, ax, ay, D, E, az, f, l int32
	var aA, F, aB, G, aC, aD, c, H, I, J, aE, K, aF, L, aG, aH int32
	var d, N, aI, O, aJ, aK, aL, aM, s, P, Q, aN, t, R, S, T int32
	var e, aO, U, aP, V, aQ, aR, W, aS, X, aT, aU, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, aV, g, h, i, ai, n, u, aj, ak, al int32
	var o int32
	var aW int64
	_, _ = as, ay
	y = 0
	am = m.G0
	b = am - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	an = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	if l3 == y {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 81238
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 104795
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, r+104387, b)
	a = m.M
b:
	al = m.G1
	Fn8134(m, al+80946, 126, al+986)
	a = m.M
	o = 0
d:
	m.G0 = b + 64
	return o
h:
	l = 0
	if f == l {
		g = l
		h = l
		i = l
		goto a
	}
	aA = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[198])))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if G == 0 {
		goto p
	}
	aC = m.T0[G].(func(*base.Module, int32, int32) int32)(m, f, F)
	a = m.M
	c = aC
q:
	if c != 0 {
		goto r
	}
	H = 0
	g = H
	h = f
	i = H
a:
	Fn8116(m, h)
	a = m.M
	Fn8116(m, g)
	a = m.M
	Fn8116(m, i)
	a = m.M
	ai = m.G1
	Fn8134(m, ai+80946, 127, ai+986)
	a = m.M
	n = l
s:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		o = n
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		o = n
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ak
	if ak != 0 {
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = n
	goto d
t:
	az = m.Env.PyObject_GetAttr(m, j, B)
	a = m.M
	f = az
	goto h
u:
	if k == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
e:
	at = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[197])))
	au = *(*int32)(unsafe.Add(a, uint32(j)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if C == 0 {
		goto t
	}
	av = m.T0[C].(func(*base.Module, int32, int32) int32)(m, j, B)
	a = m.M
	f = av
	goto h
f:
	if l2 != 1 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	j = q
	goto e
g:
	x = 0
	ao = m.G1
	ap = Fn8217(m, l3, l1+l2<<2, b+56, x, b+52, l2, v, ao+81238, x)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap < x {
		goto u
	}
	if l2 != 0 {
		j = k
		goto e
	}
	if k != 0 {
		j = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 81238
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104795
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, p+104387, b+32)
	a = m.M
	goto b
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto g
p:
	aD = m.Env.PyObject_GetAttr(m, f, F)
	a = m.M
	c = aD
	goto q
r:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	aE = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[199])))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if L == 0 {
		goto x
	}
	aG = m.T0[L].(func(*base.Module, int32, int32) int32)(m, j, K)
	a = m.M
	d = aG
y:
	if d != 0 {
		goto z
	}
	N = 0
	g = c
	h = N
	i = N
	goto a
x:
	aH = m.Env.PyObject_GetAttr(m, j, K)
	a = m.M
	d = aH
	goto y
z:
	aI = m.G1
	O = m.G5
	aJ = m.G13
	if d != O {
		goto A
	}
	ae = aJ
	af = aI + 49899
	ag = 0
	ah = O
B:
	aV = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, aV, af)
	a = m.M
	g = c
	h = ag
	i = ah
	goto a
A:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = m.G10
	if aK != aL {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if aM != 1 {
		goto D
	}
	e = d
c:
	aO = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[195])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aP)+64))
	if V == 0 {
		goto E
	}
	aQ = m.G1
	aR = m.Env.Py_EnterRecursiveCall(m, aQ+8445)
	a = m.M
	if aR == 0 {
		goto F
	}
	g = c
	h = e
	i = 0
	goto a
j:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = T
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aN = m.G10
	t = Fn8142(m, aN, b+60, -2147483647)
	a = m.M
	if t != 0 {
		goto G
	}
	g = c
	h = 0
	i = d
	goto a
D:
	s = m.Env.PyDict_Copy(m, d)
	a = m.M
	if s == 0 {
		g = c
		h = 0
		i = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		e = s
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q == 0 {
		T = s
		goto j
	}
	e = s
	goto c
G:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		e = t
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		e = t
		goto c
	}
	T = t
	goto j
k:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	n = Z
	goto s
E:
	Y = m.Env.PyObject_Call(m, c, U, e)
	a = m.M
	if Y != 0 {
		Z = Y
		goto k
	}
	g = c
	h = e
	i = 0
	goto a
F:
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, U, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if W != 0 {
		Z = W
		goto k
	}
	aS = m.G1
	X = 0
	aT = m.G18
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU != 0 {
		g = c
		h = e
		i = X
		goto a
	}
	ae = aT
	af = aS + 40250
	ag = e
	ah = X
	goto B
}
func Fn8450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, am, b, an, r, s, y, t, ao, ap, e, n, aq, ar, as, o int32
	var z, c, at, A, au, B, av, p, aw, ax, ay, C, D, az, f, E int32
	var F, aA, G, aB, u, aC, j, H, I, aD, aE, aF, J, d, aG, K int32
	var aH, L, aI, aJ, g, aK, aL, v, w, N, O, P, Q, k, R, h int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, aM, aN, ad, ae, af int32
	var ag, ah, ai, i, q, aj, ak, al, l int32
	var aO int64
	_, _ = as, ay
	x = 0
	am = m.G0
	b = am - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	an = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == x {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 6241
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104795
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, p+104387, b)
	a = m.M
b:
	al = m.G1
	Fn8287(m, al+6211, 436, al+1665)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
h:
	if f == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	aA = m.G5
	if f != aA {
		goto r
	}
	G = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[202])))
	u = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[203])))
	aC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aB, u, aC)
	a = m.M
	if j == 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		d = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
	d = j
j:
	aG = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[204])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if L == 0 {
		goto t
	}
	aI = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	g = aI
u:
	if g == 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = m.G22
	if aK == aL {
		goto w
	}
	k = d
	R = b + 60
	h = 0
	S = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	T = 0
	U = Fn8274(m, k, R, S, T)
	a = m.M
	if h == T {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if U == 0 {
		goto a
	}
	i = U
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		l = i
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		l = i
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = i
	goto c
y:
	az = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	f = az
	goto h
z:
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
e:
	at = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[201])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if B == 0 {
		goto y
	}
	av = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	f = av
	goto h
f:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto e
g:
	t = 0
	ao = m.G1
	ap = Fn8405(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ao+6241, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap < t {
		goto z
	}
	if l2 != 0 {
		c = e
		goto e
	}
	if e != 0 {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 6241
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104795
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+104387, b+32)
	a = m.M
	goto b
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto g
a:
	ai = m.G1
	Fn8287(m, ai+6211, 437, ai+1665)
	a = m.M
	i = 0
	goto m
v:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
r:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
C:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ad = m.Env.PyObject_VectorcallMethod(m, aN, b+56, int32(-2147483647), ac)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if ad == 0 {
		goto a
	}
	i = ad
	goto m
s:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto D
	}
	aD = m.G17
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, I, aE)
	a = m.M
	if aF == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	J = Fn8290(m, u)
	a = m.M
	if J == 0 {
		goto a
	}
	d = J
	goto j
t:
	aJ = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	g = aJ
	goto u
w:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
E:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
F:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto o
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	k = v
	R = b + 56
	h = w
	S = 2
	goto x
}
func Fn8486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, l, c, ay, az, aA, aB, aC, j, H, aD, aE, aF, I, aG, aH int32
	var J, K, n, aI, L, N, v, aJ, aK, w, b, k, f, aL, aM, O int32
	var aN, x, P, y, Q, R, z, A, S, T, aO, aP, aQ, U, V, W int32
	var X, Y, o, Z, p, aa, ab, aR, ac, B, aS, ad, aT, aU, d, q int32
	var aV, aW, aX, aY, ae, af, ag, ah, aZ, ai, C, a0, aj, a1, a2, e int32
	var a3, a4, a5, a6, ak, al, am, an, a7, ao, D, a8, ap, a9, ba, E int32
	var r, aq, ar, g, h, s, t, as, at, i, au, av, F, bb, aw, u int32
	var G int32
	_ = aF
	ax = m.G0
	l = ax - 16
	m.G0 = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ay {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = l + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8300(m, l0)
	a = m.M
	G = u
	goto i
a:
	F = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bb == F {
		u = F
		goto c
	}
	aw = m.G1
	Fn8432(m)
	a = m.M
	Fn8287(m, aw+29050, 841, aw+1665)
	a = m.M
	u = F
	goto c
d:
	if i == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		i = t
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		i = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = t
	goto d
b:
	if g == 0 {
		i = h
		goto d
	}
	s = g
	t = h
	goto j
f:
	f = w
k:
	if k != 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = m.G37
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL != aM {
		goto v
	}
	if O <= f {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aN+f<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if P < 1073741824 {
		R = P
		z = x
		goto l
	}
	A = x
m:
	o = f + 1
	Z = A
w:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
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
	aR = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[205])))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if ad == 0 {
		goto x
	}
	aT = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, B, ac)
	a = m.M
	d = aT
y:
	q = 0
	if d == q {
		g = b
		h = q
		goto b
	}
	aV = m.G12
	if d == aV {
		goto n
	}
	aW = m.G11
	if d == aW {
		goto n
	}
	aX = m.G5
	if d != aX {
		goto z
	}
n:
	aY = m.G12
	af = base.B2i32(d == aY)
A:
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
	if af != 0 {
		f = o
		goto k
	}
	aZ = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[206])))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if aj == 0 {
		goto B
	}
	a1 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, C, ai)
	a = m.M
	e = a1
C:
	if e == 0 {
		g = b
		h = q
		goto b
	}
	a3 = m.G12
	if e == a3 {
		goto p
	}
	a4 = m.G11
	if e == a4 {
		goto p
	}
	a5 = m.G5
	if e != a5 {
		goto D
	}
p:
	a6 = m.G12
	al = base.B2i32(e == a6)
E:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if al == 0 {
		f = o
		goto k
	}
	a7 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[207])))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ap == 0 {
		goto F
	}
	a9 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, D, ao)
	a = m.M
	E = a9
G:
	if E == 0 {
		g = b
		h = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = E
	goto i
t:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	if l2 == v {
		g = N
		h = v
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = aK
	b = N
	k = aJ
	goto f
s:
	az = m.G5
	if l2 == az {
		goto H
	}
	if l2 == 0 {
		goto a
	}
	aA = m.G1
	aB = m.G13
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+29677)
	a = m.M
	goto a
H:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(l))) = H + 99464
		aD = m.G35
		aE = *(*int32)(unsafe.Add(a, uint32(aD)))
		aF = m.Env.PyErr_Format(m, aE, H+5851, l)
		a = m.M
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aG = m.G37
	if I == aG {
		goto I
	}
	aH = m.G32
	if I != aH {
		goto J
	}
I:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		K = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
	K = 0
K:
	w = 0
	b = j
	k = K
	goto f
J:
	n = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if n == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aI)+112))
	if L != 0 {
		w = -1
		b = n
		k = L
		goto f
	}
	s = n
	t = 0
	goto j
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto r
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		u = W
		goto c
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	u = Y
	goto c
u:
	S = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if S != 0 {
		o = f
		Z = S
		goto w
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto e
	}
	aO = m.G27
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = Fn8311(m, T, aP)
	a = m.M
	if aQ != 0 {
		goto L
	}
	g = b
	h = 0
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
	A = z
	goto m
v:
	if O <= f {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		A = y
		goto m
	}
	R = Q
	z = y
	goto l
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
x:
	aU = m.Env.PyObject_GetAttr(m, B, ac)
	a = m.M
	d = aU
	goto y
z:
	ae = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ae {
		af = ae
		goto A
	}
	g = b
	h = d
	goto b
B:
	a2 = m.Env.PyObject_GetAttr(m, C, ai)
	a = m.M
	e = a2
	goto C
D:
	ak = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ak {
		al = ak
		goto E
	}
	g = b
	h = e
	goto b
F:
	ba = m.Env.PyObject_GetAttr(m, D, ao)
	a = m.M
	E = ba
	goto G
}
func Fn8489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, l, c, ay, az, aA, aB, aC, j, H, aD, aE, aF, I, aG, aH int32
	var J, K, n, aI, L, N, v, aJ, aK, w, b, k, f, aL, aM, O int32
	var aN, x, P, y, Q, R, z, A, S, T, aO, aP, aQ, U, V, W int32
	var X, Y, o, Z, p, aa, ab, aR, ac, B, aS, ad, aT, aU, d, q int32
	var aV, aW, aX, aY, ae, af, ag, ah, aZ, ai, C, a0, aj, a1, a2, e int32
	var a3, a4, a5, a6, ak, al, am, an, a7, ao, D, a8, ap, a9, ba, E int32
	var r, aq, ar, g, h, s, t, as, at, i, au, av, F, bb, aw, u int32
	var G int32
	_ = aF
	ax = m.G0
	l = ax - 16
	m.G0 = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ay {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = l + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8300(m, l0)
	a = m.M
	G = u
	goto i
a:
	F = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bb == F {
		u = F
		goto c
	}
	aw = m.G1
	Fn8432(m)
	a = m.M
	Fn8287(m, aw+29050, 842, aw+1665)
	a = m.M
	u = F
	goto c
d:
	if i == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		i = t
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		i = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = t
	goto d
b:
	if g == 0 {
		i = h
		goto d
	}
	s = g
	t = h
	goto j
f:
	f = w
k:
	if k != 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = m.G37
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL != aM {
		goto v
	}
	if O <= f {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aN+f<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if P < 1073741824 {
		R = P
		z = x
		goto l
	}
	A = x
m:
	o = f + 1
	Z = A
w:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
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
	aR = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[205])))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if ad == 0 {
		goto x
	}
	aT = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, B, ac)
	a = m.M
	d = aT
y:
	q = 0
	if d == q {
		g = b
		h = q
		goto b
	}
	aV = m.G12
	if d == aV {
		goto n
	}
	aW = m.G11
	if d == aW {
		goto n
	}
	aX = m.G5
	if d != aX {
		goto z
	}
n:
	aY = m.G12
	af = base.B2i32(d == aY)
A:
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
	if af != 0 {
		f = o
		goto k
	}
	aZ = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[206])))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if aj == 0 {
		goto B
	}
	a1 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, C, ai)
	a = m.M
	e = a1
C:
	if e == 0 {
		g = b
		h = q
		goto b
	}
	a3 = m.G12
	if e == a3 {
		goto p
	}
	a4 = m.G11
	if e == a4 {
		goto p
	}
	a5 = m.G5
	if e != a5 {
		goto D
	}
p:
	a6 = m.G12
	al = base.B2i32(e == a6)
E:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if al != 0 {
		f = o
		goto k
	}
	a7 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[207])))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ap == 0 {
		goto F
	}
	a9 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, D, ao)
	a = m.M
	E = a9
G:
	if E == 0 {
		g = b
		h = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = E
	goto i
t:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	if l2 == v {
		g = N
		h = v
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = aK
	b = N
	k = aJ
	goto f
s:
	az = m.G5
	if l2 == az {
		goto H
	}
	if l2 == 0 {
		goto a
	}
	aA = m.G1
	aB = m.G13
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+29677)
	a = m.M
	goto a
H:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(l))) = H + 99464
		aD = m.G35
		aE = *(*int32)(unsafe.Add(a, uint32(aD)))
		aF = m.Env.PyErr_Format(m, aE, H+5851, l)
		a = m.M
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aG = m.G37
	if I == aG {
		goto I
	}
	aH = m.G32
	if I != aH {
		goto J
	}
I:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		K = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
	K = 0
K:
	w = 0
	b = j
	k = K
	goto f
J:
	n = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if n == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aI)+112))
	if L != 0 {
		w = -1
		b = n
		k = L
		goto f
	}
	s = n
	t = 0
	goto j
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto r
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		u = W
		goto c
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	u = Y
	goto c
u:
	S = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if S != 0 {
		o = f
		Z = S
		goto w
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto e
	}
	aO = m.G27
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = Fn8311(m, T, aP)
	a = m.M
	if aQ != 0 {
		goto L
	}
	g = b
	h = 0
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
	A = z
	goto m
v:
	if O <= f {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		A = y
		goto m
	}
	R = Q
	z = y
	goto l
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
x:
	aU = m.Env.PyObject_GetAttr(m, B, ac)
	a = m.M
	d = aU
	goto y
z:
	ae = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ae {
		af = ae
		goto A
	}
	g = b
	h = d
	goto b
B:
	a2 = m.Env.PyObject_GetAttr(m, C, ai)
	a = m.M
	e = a2
	goto C
D:
	ak = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ak {
		al = ak
		goto E
	}
	g = b
	h = e
	goto b
F:
	ba = m.Env.PyObject_GetAttr(m, D, ao)
	a = m.M
	E = ba
	goto G
}
func Fn8508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, am, b, an, r, s, y, t, ao, ap, e, n, aq, ar, as, o int32
	var z, c, at, A, au, B, av, p, aw, ax, ay, C, D, az, f, E int32
	var F, aA, G, aB, u, aC, j, H, I, aD, aE, aF, J, d, aG, K int32
	var aH, L, aI, aJ, g, aK, aL, v, w, N, O, P, Q, k, R, h int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, aM, aN, ad, ae, af int32
	var ag, ah, ai, i, q, aj, ak, al, l int32
	var aO int64
	_, _ = as, ay
	x = 0
	am = m.G0
	b = am - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	an = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == x {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 6241
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104795
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, p+104387, b)
	a = m.M
b:
	al = m.G1
	Fn8287(m, al+6125, 1211, al+1665)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
h:
	if f == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	aA = m.G5
	if f != aA {
		goto r
	}
	G = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[202])))
	u = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[203])))
	aC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aB, u, aC)
	a = m.M
	if j == 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		d = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
	d = j
j:
	aG = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[204])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if L == 0 {
		goto t
	}
	aI = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	g = aI
u:
	if g == 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = m.G22
	if aK == aL {
		goto w
	}
	k = d
	R = b + 60
	h = 0
	S = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	T = 0
	U = Fn8274(m, k, R, S, T)
	a = m.M
	if h == T {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if U == 0 {
		goto a
	}
	i = U
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		l = i
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		l = i
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = i
	goto c
y:
	az = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	f = az
	goto h
z:
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
e:
	at = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[201])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if B == 0 {
		goto y
	}
	av = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	f = av
	goto h
f:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto e
g:
	t = 0
	ao = m.G1
	ap = Fn8405(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ao+6241, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap < t {
		goto z
	}
	if l2 != 0 {
		c = e
		goto e
	}
	if e != 0 {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 6241
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104795
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+104387, b+32)
	a = m.M
	goto b
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto g
a:
	ai = m.G1
	Fn8287(m, ai+6125, 1212, ai+1665)
	a = m.M
	i = 0
	goto m
v:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
r:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
C:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ad = m.Env.PyObject_VectorcallMethod(m, aN, b+56, int32(-2147483647), ac)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if ad == 0 {
		goto a
	}
	i = ad
	goto m
s:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto D
	}
	aD = m.G17
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, I, aE)
	a = m.M
	if aF == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	J = Fn8290(m, u)
	a = m.M
	if J == 0 {
		goto a
	}
	d = J
	goto j
t:
	aJ = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	g = aJ
	goto u
w:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
E:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
F:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto o
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	k = v
	R = b + 56
	h = w
	S = 2
	goto x
}
func Fn9103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, D, am, i, E, r, F, s, G, t, an, ao, u, H, v int32
	var I, j, ap, aq, ar, w, as, at, J, x, y, K, au, L, N, z int32
	var e, f, av, aw, ax, ay, O, c, A, P, B, C, az, aA, d, Q int32
	var aB, aC, k, R, S, T, U, V, W, X, Y, Z, aa, ab, g, l int32
	var ac, ad, ae, af, h, n, aD, aE, aF, o, ag, ah, p, ai, aj, ak int32
	var q int32
	var aG int64
	_, _ = ar, aF
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto i
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 88334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	ap = m.G13
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+104387, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ak = m.G1
	Fn8910(m, ak+88195, 611, ak+1306)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 88334
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+104387, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto u
	}
	P = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	B = P
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	d = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[212])))
	if d == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
w:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[213])))
	k = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483647), d)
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
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		g = X
		goto n
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	g = Z
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		q = g
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	J = (2 - l2) & 3
	if J == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 56 + l2<<2
	K = J
y:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		h = x
		goto a
	}
	L = x + 1
	N = K + -1
	if N != 0 {
		x = L
		y = y + 4
		K = N
		goto y
	}
	z = L
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = z
	f = b + 56 + z<<2
z:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		h = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	w = 0
	as = m.G1
	at = Fn9038(m, l3, E, b+64, w, b+56, l2, i, as+88334, w)
	a = m.M
	if at < w {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	an = m.G1
	ao = Fn9038(m, l3, E, b+64, t, b+56, l2, i, an+88334, t)
	a = m.M
	if ao < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	O = e + 4
	if O != 2 {
		e = O
		f = f + 16
		goto z
	}
	goto d
e:
	ab = m.G1
	Fn8910(m, ab+88195, 613, ab+1306)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < B {
		goto e
	}
	aa = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn9108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, D, am, i, E, r, F, s, G, t, an, ao, u, H, v int32
	var I, j, ap, aq, ar, w, as, at, J, x, y, K, au, L, N, z int32
	var e, f, av, aw, ax, ay, O, c, A, P, B, C, az, aA, d, Q int32
	var aB, aC, k, R, S, T, U, V, W, X, Y, Z, aa, ab, g, l int32
	var ac, ad, ae, af, h, n, aD, aE, aF, o, ag, ah, p, ai, aj, ak int32
	var q int32
	var aG int64
	_, _ = ar, aF
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto i
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 88334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	ap = m.G13
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+104387, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ak = m.G1
	Fn8910(m, ak+88006, 635, ak+1306)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 88334
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+104387, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto u
	}
	P = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	B = P
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	d = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[212])))
	if d == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
w:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[213])))
	k = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483647), d)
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
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		g = X
		goto n
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	g = Z
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		q = g
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	J = (2 - l2) & 3
	if J == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 56 + l2<<2
	K = J
y:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		h = x
		goto a
	}
	L = x + 1
	N = K + -1
	if N != 0 {
		x = L
		y = y + 4
		K = N
		goto y
	}
	z = L
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = z
	f = b + 56 + z<<2
z:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		h = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	w = 0
	as = m.G1
	at = Fn9038(m, l3, E, b+64, w, b+56, l2, i, as+88334, w)
	a = m.M
	if at < w {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	an = m.G1
	ao = Fn9038(m, l3, E, b+64, t, b+56, l2, i, an+88334, t)
	a = m.M
	if ao < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	O = e + 4
	if O != 2 {
		e = O
		f = f + 16
		goto z
	}
	goto d
e:
	ab = m.G1
	Fn8910(m, ab+88006, 637, ab+1306)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < B {
		goto e
	}
	aa = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn9112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, D, am, i, E, r, F, s, G, t, an, ao, u, H, v int32
	var I, j, ap, aq, ar, w, as, at, J, x, y, K, au, L, N, z int32
	var e, f, av, aw, ax, ay, O, c, A, P, B, C, az, aA, d, Q int32
	var aB, aC, k, R, S, T, U, V, W, X, Y, Z, aa, ab, g, l int32
	var ac, ad, ae, af, h, n, aD, aE, aF, o, ag, ah, p, ai, aj, ak int32
	var q int32
	var aG int64
	_, _ = ar, aF
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto i
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 88334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	ap = m.G13
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+104387, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ak = m.G1
	Fn8910(m, ak+88297, 659, ak+1306)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 88334
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+104387, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto u
	}
	P = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	B = P
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	d = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[212])))
	if d == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
w:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[213])))
	k = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483647), d)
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
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		g = X
		goto n
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	g = Z
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		q = g
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	J = (2 - l2) & 3
	if J == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 56 + l2<<2
	K = J
y:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		h = x
		goto a
	}
	L = x + 1
	N = K + -1
	if N != 0 {
		x = L
		y = y + 4
		K = N
		goto y
	}
	z = L
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = z
	f = b + 56 + z<<2
z:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		h = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	w = 0
	as = m.G1
	at = Fn9038(m, l3, E, b+64, w, b+56, l2, i, as+88334, w)
	a = m.M
	if at < w {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	an = m.G1
	ao = Fn9038(m, l3, E, b+64, t, b+56, l2, i, an+88334, t)
	a = m.M
	if ao < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	O = e + 4
	if O != 2 {
		e = O
		f = f + 16
		goto z
	}
	goto d
e:
	ab = m.G1
	Fn8910(m, ab+88297, 661, ab+1306)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < B {
		goto e
	}
	aa = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn9116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, D, am, i, E, r, F, s, G, t, an, ao, u, H, v int32
	var I, j, ap, aq, ar, w, as, at, J, x, y, K, au, L, N, z int32
	var e, f, av, aw, ax, ay, O, c, A, P, B, C, az, aA, d, Q int32
	var aB, aC, k, R, S, T, U, V, W, X, Y, Z, aa, ab, g, l int32
	var ac, ad, ae, af, h, n, aD, aE, aF, o, ag, ah, p, ai, aj, ak int32
	var q int32
	var aG int64
	_, _ = ar, aF
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto i
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 88334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	ap = m.G13
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+104387, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ak = m.G1
	Fn8910(m, ak+88244, 681, ak+1306)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 88334
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+104387, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto u
	}
	P = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	B = P
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	d = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[212])))
	if d == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
w:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[213])))
	k = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483647), d)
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
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		g = X
		goto n
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	g = Z
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		q = g
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	J = (2 - l2) & 3
	if J == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 56 + l2<<2
	K = J
y:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		h = x
		goto a
	}
	L = x + 1
	N = K + -1
	if N != 0 {
		x = L
		y = y + 4
		K = N
		goto y
	}
	z = L
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = z
	f = b + 56 + z<<2
z:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		h = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	w = 0
	as = m.G1
	at = Fn9038(m, l3, E, b+64, w, b+56, l2, i, as+88334, w)
	a = m.M
	if at < w {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	an = m.G1
	ao = Fn9038(m, l3, E, b+64, t, b+56, l2, i, an+88334, t)
	a = m.M
	if ao < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	O = e + 4
	if O != 2 {
		e = O
		f = f + 16
		goto z
	}
	goto d
e:
	ab = m.G1
	Fn8910(m, ab+88244, 683, ab+1306)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < B {
		goto e
	}
	aa = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn9430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, az, b, c, aA, aB, I, aC, aD, aE, J, e, K, aF, aG, aH int32
	var aI, L, aJ, aK, aL, N, aM, aN, O, aO, P, Q, R, S, j, w int32
	var T, aP, aQ, x, y, U, V, aR, o, p, l, z, A, W, X, B int32
	var aS, aT, aU, Y, Z, aa, d, C, D, q, aV, r, aW, ab, ac, ad int32
	var aX, E, aY, n, ae, af, aZ, a0, a1, ag, F, i, k, a2, a3, ah int32
	var ai, h, aj, ak, al, am, a4, a5, a6, a7, s, an, ao, ap, aq, a8 int32
	var t, ar, as, at, au, av, aw, ax, f, g, a9, u, ba, ay, v, G int32
	_, _ = aH, aL
	H = 0
	az = m.G0
	b = az - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aA {
	case 0:
		goto r
	case 1:
		goto s
	default:
		G = H
	}
f:
	m.G0 = b + 32
	return G
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9248(m, l0)
	a = m.M
	G = v
	goto f
a:
	Fn9202(m, g)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9202(m, a9)
	a = m.M
	Fn9202(m, f)
	a = m.M
	u = 0
	Fn9202(m, u)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ba == u {
		v = u
		goto b
	}
	ay = m.G1
	Fn9428(m)
	a = m.M
	Fn9234(m, ay+29050, 962, ay+2736)
	a = m.M
	v = u
	goto b
g:
	q = 0
	aV = Fn9392(m, d, D, b+24, q, b+20, C)
	a = m.M
	switch aV + 1 {
	case 0:
		f = q
		g = d
		goto a
	case 1:
		goto t
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW
	if r == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	ad = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[217])))
	E = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[218])))
	aY = *(*int32)(unsafe.Add(a, uint32(E)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aX, E, aY)
	a = m.M
	if n == 0 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	i = n
w:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = m.G32
	if a2 != a3 {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		h = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 1
	h = k
h:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+52))
	al = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	if al == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if am == 0 {
		goto i
	}
	a4 = m.T0[am].(func(*base.Module, int32, int32) int32)(m, i, h)
	a = m.M
	s = a4
j:
	if s != 0 {
		goto y
	}
	f = h
	g = d
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = Y
	C = Z
	D = aa
	goto g
l:
	Y = j
	Z = S
	aa = 0
	goto k
s:
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aS
	if l2 == B {
		f = B
		g = X
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = X
	C = aT
	D = aU
	goto g
r:
	aB = m.G5
	if l2 == aB {
		goto z
	}
	I = 0
	if l2 == I {
		goto A
	}
	aC = m.G1
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+29677)
	a = m.M
A:
	f = 0
	g = I
	goto a
z:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = K + 99464
		aF = m.G35
		aG = *(*int32)(unsafe.Add(a, uint32(aF)))
		aH = m.Env.PyErr_Format(m, aG, K+5851, b)
		a = m.M
		f = 0
		g = J
		goto a
	}
	aI = m.G5
	if e != aI {
		goto B
	}
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L + 17717
	aJ = m.G4
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, L+104551, b+16)
	a = m.M
C:
	W = 0
	f = W
	g = W
	goto a
B:
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = m.G10
	aN = m.G1
	if N == aM {
		goto D
	}
	O = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[219])))
	aO = m.G38
	if N != aO {
		goto E
	}
D:
	P = m.Env.PyDict_Size(m, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q <= 1073741823 {
		goto F
	}
	l = e
	z = 1
	A = P
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l != 0 {
		Y = l
		Z = z
		aa = A
		goto k
	}
	goto C
E:
	if O == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	S = 0
	j = m.Env.PyObject_VectorcallMethod(m, O, b+28, int32(-2147483647), S)
	a = m.M
	if j != 0 {
		goto H
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	f = w
	g = w
	goto a
F:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + R
	l = e
	z = R
	A = P
	goto m
c:
	l = o
	z = 0
	A = p
	goto m
G:
	aR = m.Env.PyObject_GetIter(m, e)
	a = m.M
	o = aR
	p = 0
	goto c
H:
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = m.G32
	if T == aP {
		goto l
	}
	aQ = m.G37
	if T == aQ {
		goto l
	}
	x = m.Env.PyObject_GetIter(m, j)
	a = m.M
	y = 0
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		o = x
		p = y
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		o = x
		p = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = x
	p = y
	goto c
t:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		v = av
		goto b
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	v = ax
	goto b
u:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto o
	}
	aZ = m.G17
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, af, a0)
	a = m.M
	if a1 != 0 {
		goto I
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	f = ag
	g = d
	goto a
o:
	F = Fn9237(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	if F == 0 {
		f = q
		g = d
		goto a
	}
	i = F
	goto w
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
x:
	ai = m.Env.PySequence_Tuple(m, k)
	a = m.M
	if ai == 0 {
		f = q
		g = d
		goto a
	}
	h = ai
	goto h
i:
	if ak == 0 {
		goto J
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if a5 != 0 {
		a6 = Fn9238(m, i, h)
		a = m.M
		s = a6
		goto j
	}
J:
	a7 = Fn9239(m, i, h)
	a = m.M
	s = a7
	goto j
y:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a8
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = s
	goto f
}
