//go:build !arm64 && !amd64

package p119

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p118"
	"unsafe"
)

func Fn984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ak, b, al, t, u, z, am, an, f, n, ao, ap, aq, o, A int32
	var i, B, ar, v, as, j, C, p, at, au, av, D, E, F, aw, ax int32
	var ay, G, c, az, H, aA, I, aB, aC, d, q, J, aD, aE, w, x int32
	var K, L, N, O, g, k, P, Q, R, e, S, T, U, V, aF, W int32
	var aG, X, aH, aI, Y, r, Z, aa, ab, ac, ad, ae, af, ag, h, s int32
	var ah, ai, aj, l int32
	var aJ int64
	_, _ = aq, av
	y = 0
	ak = m.G0
	b = ak - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	al = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	if l3 == y {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 43882
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+104387, b)
	a = m.M
b:
	aj = m.G1
	Fn886(m, aj+43867, 206, aj+2447)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 0 {
		l = h
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		l = h
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		l = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = h
	goto c
a:
	ag = m.G1
	Fn886(m, ag+43867, 207, ag+2447)
	a = m.M
	h = 0
	goto d
e:
	az = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[3])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if I == 0 {
		goto q
	}
	aB = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	d = aB
r:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto s
	}
	if 1073741823 < q {
		goto j
	}
	J = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = m.G22
	if aD == aE {
		goto t
	}
	g = 0
	k = d
	P = b + 60
	Q = -2147483648
u:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	e = Fn895(m, k, P, Q)
	a = m.M
	if g == R {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if e == 0 {
		goto a
	}
	aF = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[4])))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	if X == 0 {
		goto v
	}
	aH = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, i, W, e)
	a = m.M
	Y = aH
w:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y < 0 {
		goto x
	}
	if 1073741823 < r {
		goto l
	}
	Z = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto d
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto d
y:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto z
	}
	aw = m.G17
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_GivenExceptionMatches(m, F, ax)
	a = m.M
	if ay == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	G = Fn899(m, v)
	a = m.M
	if G == 0 {
		goto a
	}
	c = G
	goto e
A:
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	B = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[1])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	as = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ar, v, as)
	a = m.M
	if j == 0 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		c = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = C + 1
	c = j
	goto e
h:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	i = o
	goto g
i:
	am = m.G1
	an = Fn978(m, l3, l1+l2<<2, b+56, b+52, l2, t, am+43882)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if an < 0 {
		goto A
	}
	if l2 != 0 {
		i = f
		goto g
	}
	if f != 0 {
		i = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 43882
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104795
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+104387, b+32)
	a = m.M
	goto b
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto i
q:
	aC = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	d = aC
	goto r
m:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto a
s:
	if 1073741823 < q {
		goto a
	}
	ae = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto a
	}
	af = c
	goto m
t:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
D:
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
E:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto n
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	g = x
	k = w
	P = b + 56
	Q = 1
	goto u
v:
	aI = m.Env.PyObject_SetAttr(m, i, W, e)
	a = m.M
	Y = aI
	goto w
x:
	if 1073741823 < r {
		goto a
	}
	ad = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad == 0 {
		af = e
		goto m
	}
	goto a
	goto a
}
func Fn2689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, L, av, y, aw, g, N, O, ax, ay int32
	var az, P, f, aA, aB, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var n, aa, ab, i, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, j int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 96516
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn2460(m, ag+96382, 448, ag+2690)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 96516
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+104387, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[8])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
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
	h = Q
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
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
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn2662(m, l3, A, b+56, b+72, l2, k, ao+96516)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn2662(m, l3, A, b+56, b+72, l2, k, aj+96516)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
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
	Fn2460(m, X+96382, 448, X+2690)
	a = m.M
	h = 0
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
func Fn2690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, L, av, y, aw, g, N, O, ax, ay int32
	var az, P, f, aA, aB, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var n, aa, ab, i, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, j int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 95592
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn2460(m, ag+95458, 449, ag+2690)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 95592
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+104387, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[8])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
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
	h = Q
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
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
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn2662(m, l3, A, b+56, b+72, l2, k, ao+95592)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn2662(m, l3, A, b+56, b+72, l2, k, aj+95592)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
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
	Fn2460(m, X+95458, 449, X+2690)
	a = m.M
	h = 0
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
func Fn2691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, L, av, y, aw, g, N, O, ax, ay int32
	var az, P, f, aA, aB, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var n, aa, ab, i, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, j int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 94623
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn2460(m, ag+94493, 450, ag+2690)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 94623
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+104387, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[8])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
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
	h = Q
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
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
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn2662(m, l3, A, b+56, b+72, l2, k, ao+94623)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn2662(m, l3, A, b+56, b+72, l2, k, aj+94623)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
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
	Fn2460(m, X+94493, 450, X+2690)
	a = m.M
	h = 0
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
func Fn2692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, L, av, y, aw, g, N, O, ax, ay int32
	var az, P, f, aA, aB, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var n, aa, ab, i, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, j int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 93960
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn2460(m, ag+93909, 451, ag+2690)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 93960
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+104387, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[8])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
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
	h = Q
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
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
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn2662(m, l3, A, b+56, b+72, l2, k, ao+93960)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn2662(m, l3, A, b+56, b+72, l2, k, aj+93960)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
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
	Fn2460(m, X+93909, 451, X+2690)
	a = m.M
	h = 0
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
func Fn2693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, L, av, y, aw, g, N, O, ax, ay int32
	var az, P, f, aA, aB, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var n, aa, ab, i, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, j int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 93417
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn2460(m, ag+93366, 452, ag+2690)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 93417
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+104387, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[8])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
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
	h = Q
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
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
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn2662(m, l3, A, b+56, b+72, l2, k, ao+93417)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn2662(m, l3, A, b+56, b+72, l2, k, aj+93417)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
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
	Fn2460(m, X+93366, 452, X+2690)
	a = m.M
	h = 0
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
func Fn2694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, L, av, y, aw, g, N, O, ax, ay int32
	var az, P, f, aA, aB, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var n, aa, ab, i, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, j int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 92829
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn2460(m, ag+92778, 453, ag+2690)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 92829
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+104387, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[8])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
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
	h = Q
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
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
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn2662(m, l3, A, b+56, b+72, l2, k, ao+92829)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn2662(m, l3, A, b+56, b+72, l2, k, aj+92829)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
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
	Fn2460(m, X+92778, 453, X+2690)
	a = m.M
	h = 0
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
func Fn2695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, L, av, y, aw, g, N, O, ax, ay int32
	var az, P, f, aA, aB, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var n, aa, ab, i, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, j int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 92063
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn2460(m, ag+92012, 454, ag+2690)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 92063
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+104387, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[8])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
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
	h = Q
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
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
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn2662(m, l3, A, b+56, b+72, l2, k, ao+92063)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn2662(m, l3, A, b+56, b+72, l2, k, aj+92063)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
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
	Fn2460(m, X+92012, 454, X+2690)
	a = m.M
	h = 0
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
func Fn2696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, L, av, y, aw, g, N, O, ax, ay int32
	var az, P, f, aA, aB, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var n, aa, ab, i, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, j int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 99455
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn2460(m, ag+99404, 455, ag+2690)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 99455
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+104387, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[8])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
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
	h = Q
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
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
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn2662(m, l3, A, b+56, b+72, l2, k, ao+99455)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn2662(m, l3, A, b+56, b+72, l2, k, aj+99455)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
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
	Fn2460(m, X+99404, 455, X+2690)
	a = m.M
	h = 0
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
func Fn2703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, L, av, y, aw, g, N, O, ax, ay int32
	var az, P, f, aA, aB, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var n, aa, ab, i, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, j int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 93779
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn2460(m, ag+93728, 462, ag+2690)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 93779
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+104387, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[8])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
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
	h = Q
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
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
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn2662(m, l3, A, b+56, b+72, l2, k, ao+93779)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn2662(m, l3, A, b+56, b+72, l2, k, aj+93779)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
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
	Fn2460(m, X+93728, 462, X+2690)
	a = m.M
	h = 0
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
func Fn2717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 98745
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
	Fn2460(m, ag+98694, 477, ag+2690)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 98745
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
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[8])))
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
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[15])))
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
	ap = Fn2662(m, l3, A, b+64, b+56, l2, l, ao+98745)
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
	ak = Fn2662(m, l3, A, b+64, b+56, l2, l, aj+98745)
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
	Fn2460(m, X+98694, 477, X+2690)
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
func Fn2721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, y, ae, k, z, r, A, s, B, af, ag, t, C, u, D int32
	var l, ah, ai, aj, ak, al, E, v, w, F, am, G, H, x, d, e int32
	var an, ao, ap, aq, I, f, c, n, ar, as, g, J, K, at, au, L int32
	var N, O, P, Q, R, S, T, h, U, V, W, X, i, o, av, aw int32
	var ax, p, Y, Z, q, aa, ab, ac, j int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 95060
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn2460(m, ac+95009, 484, ac+2690)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 95060
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+104387, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if L == 0 {
		goto f
	}
	h = L
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f == 0 {
		j = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		j = h
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == 0 {
		i = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto x
	}
	x = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		i = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto z
	}
	i = d + 1
	goto a
p:
	ak = m.G1
	al = Fn2662(m, l3, z, b+56, b+72, l2, k, ak+95060)
	a = m.M
	if al < 0 {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	af = m.G1
	ag = Fn2662(m, l3, z, b+56, b+72, l2, k, af+95060)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto t
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
f:
	T = m.G1
	Fn2460(m, T+95009, 484, T+2690)
	a = m.M
	h = 0
	goto v
u:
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
func Fn2723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, y, ae, k, z, r, A, s, B, af, ag, t, C, u, D int32
	var l, ah, ai, aj, ak, al, E, v, w, F, am, G, H, x, d, e int32
	var an, ao, ap, aq, I, f, c, n, ar, as, g, J, K, at, au, L int32
	var N, O, P, Q, R, S, T, h, U, V, W, X, i, o, av, aw int32
	var ax, p, Y, Z, q, aa, ab, ac, j int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 93596
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn2460(m, ac+93545, 486, ac+2690)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 93596
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+104387, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if L == 0 {
		goto f
	}
	h = L
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f == 0 {
		j = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		j = h
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == 0 {
		i = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto x
	}
	x = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		i = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto z
	}
	i = d + 1
	goto a
p:
	ak = m.G1
	al = Fn2662(m, l3, z, b+56, b+72, l2, k, ak+93596)
	a = m.M
	if al < 0 {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	af = m.G1
	ag = Fn2662(m, l3, z, b+56, b+72, l2, k, af+93596)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto t
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
f:
	T = m.G1
	Fn2460(m, T+93545, 486, T+2690)
	a = m.M
	h = 0
	goto v
u:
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
func Fn2724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, y, ae, k, z, r, A, s, B, af, ag, t, C, u, D int32
	var l, ah, ai, aj, ak, al, E, v, w, F, am, G, H, x, d, e int32
	var an, ao, ap, aq, I, f, c, n, ar, as, g, J, K, at, au, L int32
	var N, O, P, Q, R, S, T, h, U, V, W, X, i, o, av, aw int32
	var ax, p, Y, Z, q, aa, ab, ac, j int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 93053
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn2460(m, ac+93002, 487, ac+2690)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 93053
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+104387, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if L == 0 {
		goto f
	}
	h = L
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f == 0 {
		j = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		j = h
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == 0 {
		i = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto x
	}
	x = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		i = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto z
	}
	i = d + 1
	goto a
p:
	ak = m.G1
	al = Fn2662(m, l3, z, b+56, b+72, l2, k, ak+93053)
	a = m.M
	if al < 0 {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	af = m.G1
	ag = Fn2662(m, l3, z, b+56, b+72, l2, k, af+93053)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto t
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
f:
	T = m.G1
	Fn2460(m, T+93002, 487, T+2690)
	a = m.M
	h = 0
	goto v
u:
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
func Fn2726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, y, ae, k, z, r, A, s, B, af, ag, t, C, u, D int32
	var l, ah, ai, aj, ak, al, E, v, w, F, am, G, H, x, d, e int32
	var an, ao, ap, aq, I, f, c, n, ar, as, g, J, K, at, au, L int32
	var N, O, P, Q, R, S, T, h, U, V, W, X, i, o, av, aw int32
	var ax, p, Y, Z, q, aa, ab, ac, j int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 99151
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn2460(m, ac+99100, 489, ac+2690)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 99151
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+104387, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if L == 0 {
		goto f
	}
	h = L
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f == 0 {
		j = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		j = h
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == 0 {
		i = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto x
	}
	x = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		i = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto z
	}
	i = d + 1
	goto a
p:
	ak = m.G1
	al = Fn2662(m, l3, z, b+56, b+72, l2, k, ak+99151)
	a = m.M
	if al < 0 {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	af = m.G1
	ag = Fn2662(m, l3, z, b+56, b+72, l2, k, af+99151)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto t
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
f:
	T = m.G1
	Fn2460(m, T+99100, 489, T+2690)
	a = m.M
	h = 0
	goto v
u:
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
func Fn2727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, y, ae, k, z, r, A, s, B, af, ag, t, C, u, D int32
	var l, ah, ai, aj, ak, al, E, v, w, F, am, G, H, x, d, e int32
	var an, ao, ap, aq, I, f, c, n, ar, as, g, J, K, at, au, L int32
	var N, O, P, Q, R, S, T, h, U, V, W, X, i, o, av, aw int32
	var ax, p, Y, Z, q, aa, ab, ac, j int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 98685
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn2460(m, ac+98634, 490, ac+2690)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 98685
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+104387, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if L == 0 {
		goto f
	}
	h = L
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f == 0 {
		j = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		j = h
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == 0 {
		i = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto x
	}
	x = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		i = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto z
	}
	i = d + 1
	goto a
p:
	ak = m.G1
	al = Fn2662(m, l3, z, b+56, b+72, l2, k, ak+98685)
	a = m.M
	if al < 0 {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	af = m.G1
	ag = Fn2662(m, l3, z, b+56, b+72, l2, k, af+98685)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto t
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
f:
	T = m.G1
	Fn2460(m, T+98634, 490, T+2690)
	a = m.M
	h = 0
	goto v
u:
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
func Fn2728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, y, ae, k, z, r, A, s, B, af, ag, t, C, u, D int32
	var l, ah, ai, aj, ak, al, E, v, w, F, am, G, H, x, d, e int32
	var an, ao, ap, aq, I, f, c, n, ar, as, g, J, K, at, au, L int32
	var N, O, P, Q, R, S, T, h, U, V, W, X, i, o, av, aw int32
	var ax, p, Y, Z, q, aa, ab, ac, j int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 97817
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn2460(m, ac+97766, 491, ac+2690)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 97817
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+104387, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if L == 0 {
		goto f
	}
	h = L
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f == 0 {
		j = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		j = h
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == 0 {
		i = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto x
	}
	x = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		i = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto z
	}
	i = d + 1
	goto a
p:
	ak = m.G1
	al = Fn2662(m, l3, z, b+56, b+72, l2, k, ak+97817)
	a = m.M
	if al < 0 {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	af = m.G1
	ag = Fn2662(m, l3, z, b+56, b+72, l2, k, af+97817)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto t
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
f:
	T = m.G1
	Fn2460(m, T+97766, 491, T+2690)
	a = m.M
	h = 0
	goto v
u:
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
func Fn2729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, y, ae, k, z, r, A, s, B, af, ag, t, C, u, D int32
	var l, ah, ai, aj, ak, al, E, v, w, F, am, G, H, x, d, e int32
	var an, ao, ap, aq, I, f, c, n, ar, as, g, J, K, at, au, L int32
	var N, O, P, Q, R, S, T, h, U, V, W, X, i, o, av, aw int32
	var ax, p, Y, Z, q, aa, ab, ac, j int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 96827
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn2460(m, ac+96776, 492, ac+2690)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 96827
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+104387, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if L == 0 {
		goto f
	}
	h = L
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f == 0 {
		j = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		j = h
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == 0 {
		i = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto x
	}
	x = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		i = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto z
	}
	i = d + 1
	goto a
p:
	ak = m.G1
	al = Fn2662(m, l3, z, b+56, b+72, l2, k, ak+96827)
	a = m.M
	if al < 0 {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	af = m.G1
	ag = Fn2662(m, l3, z, b+56, b+72, l2, k, af+96827)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto t
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
f:
	T = m.G1
	Fn2460(m, T+96776, 492, T+2690)
	a = m.M
	h = 0
	goto v
u:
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
func Fn2734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, y, ae, k, z, r, A, s, B, af, ag, t, C, u, D int32
	var l, ah, ai, aj, ak, al, E, v, w, F, am, G, H, x, d, e int32
	var an, ao, ap, aq, I, f, c, n, ar, as, g, J, K, at, au, L int32
	var N, O, P, Q, R, S, T, h, U, V, W, X, i, o, av, aw int32
	var ax, p, Y, Z, q, aa, ab, ac, j int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 92993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn2460(m, ac+92942, 503, ac+2690)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 92993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+104387, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if L == 0 {
		goto f
	}
	h = L
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f == 0 {
		j = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		j = h
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == 0 {
		i = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto x
	}
	x = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		i = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto z
	}
	i = d + 1
	goto a
p:
	ak = m.G1
	al = Fn2662(m, l3, z, b+56, b+72, l2, k, ak+92993)
	a = m.M
	if al < 0 {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	af = m.G1
	ag = Fn2662(m, l3, z, b+56, b+72, l2, k, af+92993)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto t
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
f:
	T = m.G1
	Fn2460(m, T+92942, 503, T+2690)
	a = m.M
	h = 0
	goto v
u:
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
func Fn2742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, y, ae, k, z, r, A, s, B, af, ag, t, C, u, D int32
	var l, ah, ai, aj, ak, al, E, v, w, F, am, G, H, x, d, e int32
	var an, ao, ap, aq, I, f, c, n, ar, as, g, J, K, at, au, L int32
	var N, O, P, Q, R, S, T, h, U, V, W, X, i, o, av, aw int32
	var ax, p, Y, Z, q, aa, ab, ac, j int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 94064
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn2460(m, ac+94013, 515, ac+2690)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 94064
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+104387, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if L == 0 {
		goto f
	}
	h = L
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f == 0 {
		j = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		j = h
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == 0 {
		i = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto x
	}
	x = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		i = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto z
	}
	i = d + 1
	goto a
p:
	ak = m.G1
	al = Fn2662(m, l3, z, b+56, b+72, l2, k, ak+94064)
	a = m.M
	if al < 0 {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	af = m.G1
	ag = Fn2662(m, l3, z, b+56, b+72, l2, k, af+94064)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto t
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
f:
	T = m.G1
	Fn2460(m, T+94013, 515, T+2690)
	a = m.M
	h = 0
	goto v
u:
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
func Fn2781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, E, ak, l, F, v, G, w, H, al, am, x, I, y, J int32
	var n, an, ao, ap, aq, ar, K, z, A, L, as, N, O, B, f, g int32
	var at, au, av, aw, P, c, Q, h, ax, ay, i, j, R, S, C, D int32
	var T, U, d, e, o, p, q, V, W, X, Y, Z, aa, ab, ac, ad int32
	var k, r, az, aA, aB, s, ae, af, t, ag, ah, ai, u int32
	var aC int64
	_, _ = ap, aB
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aC = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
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
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94821
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21106
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+104387, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	ai = m.G1
	Fn2460(m, ai+94754, 772, ai+2690)
	a = m.M
	u = 0
f:
	m.G0 = b + 80
	return u
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 94821
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21106
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+104387, b+32)
	a = m.M
	goto b
q:
	k = f + 2
	goto a
r:
	k = f + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
s:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G22
	if ax == ay {
		goto t
	}
	d = 0
	e = c
	o = b + 60
	p = -2147483647
g:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	q = Fn2447(m, e, o, p)
	a = m.M
	if d == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if q != 0 {
		goto u
	}
	Z = m.G1
	Fn2460(m, Z+94754, 772, Z+2690)
	a = m.M
u:
	if h == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		u = q
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		u = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = q
	goto f
m:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto v
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
w:
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if as == 0 {
		k = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto w
	}
	B = N
v:
	if uint32(l2+1) < 3 {
		goto d
	}
	f = B
	g = b + 72 + B<<2
x:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if at == 0 {
		k = f
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if au != 0 {
		goto y
	}
	k = f + 1
	goto a
n:
	aq = m.G1
	ar = Fn2662(m, l3, F, b+56, b+72, l2, l, aq+94821)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto d
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	al = m.G1
	am = Fn2662(m, l3, F, b+56, b+72, l2, l, al+94821)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
y:
	av = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if av == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aw == 0 {
		goto r
	}
	P = f + 4
	if P != 2 {
		f = P
		g = g + 16
		goto x
	}
	goto d
t:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
D:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
E:
	C = 2
	D = b + 56
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		d = j
		e = i
		o = D
		p = C
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		d = j
		e = i
		o = D
		p = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = j
	e = i
	o = D
	p = C
	goto g
}
func Fn3110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, ad, ae, b, r, c, af, s, ag, t, ah, ai, g, e, aj, ak int32
	var al, u, v, am, w, an, x, ao, ap, h, aq, ar, as, y, z, at int32
	var A, au, B, av, aw, i, ax, ay, az, C, D, aA, E, aB, F, aC int32
	var aD, j, aE, aF, aG, G, H, aH, I, aI, J, aJ, aK, k, aL, aM int32
	var aN, K, L, aO, N, aP, O, aQ, aR, l, aS, aT, aU, P, Q, aV int32
	var R, aW, S, aX, aY, n, aZ, a0, a1, T, U, V, o, d, f, W int32
	var X, Y, Z, aa, q, ab, ac int32
	p = 0
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[19])))
	b = Fn2993(m, ae, p, p, p, p)
	a = m.M
	if b == 0 {
		r = m.G1
		Fn3004(m, r+35338, 161, r+2604)
		a = m.M
		return 0
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto m
	}
	af = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[20])))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	if t == 0 {
		goto n
	}
	ah = m.T0[t].(func(*base.Module, int32, int32) int32)(m, b, s)
	a = m.M
	g = ah
o:
	e = 164
	if g == 0 {
		o = e
		goto b
	}
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[21])))
	al = m.Env.PyDict_SetItem(m, c, g, ak)
	a = m.M
	if al < 0 {
		d = g
		f = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	am = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[22])))
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if x == 0 {
		goto p
	}
	ao = m.T0[x].(func(*base.Module, int32, int32) int32)(m, b, w)
	a = m.M
	h = ao
q:
	if h != 0 {
		goto r
	}
	o = 165
b:
	d = 0
	f = o
a:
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
	if d == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	aa = m.G1
	Fn3004(m, aa+35338, f, aa+2604)
	a = m.M
s:
	q = 0
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
g:
	return q
m:
	V = m.G1
	Fn3004(m, V+35338, 164, V+2604)
	a = m.M
	goto s
n:
	ai = m.Env.PyObject_GetAttr(m, b, s)
	a = m.M
	g = ai
	goto o
p:
	ap = m.Env.PyObject_GetAttr(m, b, w)
	a = m.M
	h = ap
	goto q
r:
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[23])))
	as = m.Env.PyDict_SetItem(m, c, h, ar)
	a = m.M
	if as < 0 {
		d = h
		f = e
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		goto h
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	at = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[24])))
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if B == 0 {
		goto t
	}
	av = m.T0[B].(func(*base.Module, int32, int32) int32)(m, b, A)
	a = m.M
	i = av
u:
	if i != 0 {
		goto v
	}
	o = 166
	goto b
t:
	aw = m.Env.PyObject_GetAttr(m, b, A)
	a = m.M
	i = aw
	goto u
v:
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[25])))
	az = m.Env.PyDict_SetItem(m, c, i, ay)
	a = m.M
	if az < 0 {
		d = i
		f = e
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	aA = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[26])))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if F == 0 {
		goto w
	}
	aC = m.T0[F].(func(*base.Module, int32, int32) int32)(m, b, E)
	a = m.M
	j = aC
x:
	if j != 0 {
		goto y
	}
	o = 167
	goto b
w:
	aD = m.Env.PyObject_GetAttr(m, b, E)
	a = m.M
	j = aD
	goto x
y:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[27])))
	aG = m.Env.PyDict_SetItem(m, c, j, aF)
	a = m.M
	if aG < 0 {
		d = j
		f = e
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	aH = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[28])))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if J == 0 {
		goto z
	}
	aJ = m.T0[J].(func(*base.Module, int32, int32) int32)(m, b, I)
	a = m.M
	k = aJ
A:
	if k != 0 {
		goto B
	}
	o = 168
	goto b
z:
	aK = m.Env.PyObject_GetAttr(m, b, I)
	a = m.M
	k = aK
	goto A
B:
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[29])))
	aN = m.Env.PyDict_SetItem(m, c, k, aM)
	a = m.M
	if aN < 0 {
		d = k
		f = e
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aO = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[30])))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if O == 0 {
		goto C
	}
	aQ = m.T0[O].(func(*base.Module, int32, int32) int32)(m, b, N)
	a = m.M
	l = aQ
D:
	if l != 0 {
		goto E
	}
	o = 169
	goto b
C:
	aR = m.Env.PyObject_GetAttr(m, b, N)
	a = m.M
	l = aR
	goto D
E:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[31])))
	aU = m.Env.PyDict_SetItem(m, c, l, aT)
	a = m.M
	if aU < 0 {
		d = l
		f = e
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aV = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[32])))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if S == 0 {
		goto F
	}
	aX = m.T0[S].(func(*base.Module, int32, int32) int32)(m, b, R)
	a = m.M
	n = aX
G:
	if n != 0 {
		goto H
	}
	o = 170
	goto b
F:
	aY = m.Env.PyObject_GetAttr(m, b, R)
	a = m.M
	n = aY
	goto G
H:
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[33])))
	a1 = m.Env.PyDict_SetItem(m, c, n, a0)
	a = m.M
	if a1 < 0 {
		d = n
		f = e
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		q = c
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		q = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	q = c
	goto d
}
func Fn3437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, y, at, e, z, f, A, B, C, au, t, av, i, D, n int32
	var aw, ax, ay, E, F, az, aA, aB, G, c, aC, aD, u, v, H, I int32
	var J, K, g, j, L, N, O, o, P, Q, R, S, T, U, p, V int32
	var aE, aF, aG, W, aH, d, aI, aJ, w, x, X, Y, Z, aa, h, k int32
	var ab, ac, ad, q, ae, af, ag, ah, ai, aj, ak, al, am, r, an, l int32
	var ao, ap, aq, ar, s int32
	_, _ = ay, aG
	as = m.G0
	b = as - 48
	m.G0 = b
	if l3 == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto h
	}
	if y == 0 {
		goto g
	}
	at = m.G1
	Fn3438(m, at+7054, l3)
	a = m.M
h:
	E = m.G1
	Fn3304(m, E+6992, 226, E+2006)
	a = m.M
	s = 0
b:
	m.G0 = b + 48
	return s
c:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		s = l
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		s = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	s = l
	goto b
a:
	an = m.G1
	Fn3304(m, an+6992, r, an+2006)
	a = m.M
	l = 0
	goto c
d:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = m.G22
	if aC == aD {
		goto q
	}
	g = 0
	j = c
	L = b + 40
	N = -2147483646
r:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	O = 0
	o = Fn3295(m, j, L, N, O)
	a = m.M
	if g == O {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if o != 0 {
		goto s
	}
	r = 231
	goto a
t:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto k
	}
	az = m.G17
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, F, aA)
	a = m.M
	if aB != 0 {
		goto u
	}
	r = 231
	goto a
g:
	if l2 != 2 {
		goto v
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
w:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
x:
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	au = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[34])))
	t = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[35])))
	av = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, au, t, av)
	a = m.M
	if i == 0 {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = D + 1
	c = i
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 7054
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 21106
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+104387, b+16)
	a = m.M
	goto h
k:
	G = Fn3307(m, t)
	a = m.M
	if G != 0 {
		c = G
		goto d
	}
	r = 231
	goto a
u:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
q:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
y:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
z:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	g = v
	j = u
	L = b + 36
	N = 3
	goto r
s:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	p = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if p != 0 {
		goto A
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 6967
	aE = m.G14
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, V+50000, b)
	a = m.M
B:
	r = 232
	goto a
A:
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		d = p
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = W + 1
	aH = *(*int32)(unsafe.Add(a, uint32(C)+8))
	d = aH
C:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = m.G22
	if aI == aJ {
		goto D
	}
	h = 0
	k = d
	ab = b + 40
	ac = -2147483646
E:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	ad = 0
	q = Fn3295(m, k, ab, ac, ad)
	a = m.M
	if h == ad {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if q == 0 {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		l = ak
		goto c
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	l = am
	goto c
D:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
F:
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
G:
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
	h = x
	k = w
	ab = b + 36
	ac = 3
	goto E
}
func Fn3458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, s, ag, j, C, t, D, u, E, v, ah, ai, w, aj, ak int32
	var al, am, k, an, ao, ap, x, aq, ar, F, G, y, z, as, H, I int32
	var A, c, d, at, au, av, aw, J, e, f, l, ax, ay, az, g, h int32
	var i, B, K, L, N, O, P, Q, R, S, T, U, aA, aB, aC, aD int32
	var aE, n, V, W, o, X, Y, p, Z, aa, q, ab, ac, ad, r int32
	var ae, aF, aG int64
	_, _, _, _ = am, ap, az, aE
	af = m.G0
	b = af - 144
	m.G0 = b
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	s = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	aF = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	if l3 == 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto k
	}
	C = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 54491
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 21106
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+104387, b+16)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if o == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if p == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if q == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ad = m.G1
	Fn3304(m, ad+54452, 397, ad+2006)
	a = m.M
	r = 0
g:
	m.G0 = b + 144
	return r
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if n == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
m:
	U = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 54491
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, U+91793, b+48)
	a = m.M
	goto a
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if g != 0 {
		goto t
	}
	T = b + 96 | 12
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l + 54491
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l + 21106
	ax = m.G13
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+104387, b+64)
	a = m.M
	goto a
u:
	f = d + 3
	goto b
v:
	f = d + 2
	goto b
w:
	f = d + 1
	goto b
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if e != 0 {
		goto s
	}
	T = b + 96 | 8
	goto m
n:
	F = (2 - l2) & 3
	if F == 0 {
		A = l2
		goto x
	}
	G = F
	y = b + 128 + l2<<2
	z = l2
y:
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if as == 0 {
		f = z
		goto b
	}
	H = z + 1
	I = G + -1
	if I != 0 {
		G = I
		y = y + 4
		z = H
		goto y
	}
	A = H
x:
	if uint32(l2+1) < 3 {
		goto h
	}
	c = b + 128 + A<<2
	d = A
z:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at == 0 {
		f = d
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if au == 0 {
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if av == 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aw == 0 {
		goto u
	}
	J = d + 4
	if J != 2 {
		c = c + 16
		d = J
		goto z
	}
	goto h
p:
	x = 0
	aq = m.G1
	ar = Fn3405(m, l3, C, b+96, x, b+128, l2, j, aq+54491, x)
	a = m.M
	if ar < x {
		goto a
	}
	goto n
k:
	if l2 != 2 {
		goto r
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 54491
	aj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, w+91793, b)
	a = m.M
	goto a
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	v = 0
	ah = m.G1
	ai = Fn3405(m, l3, C, b+96, v, b+128, l2, j, ah+54491, v)
	a = m.M
	if ai < v {
		goto a
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto n
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	goto l
t:
	h = *(*int32)(unsafe.Add(a, uint32(b)+128))
	i = *(*int32)(unsafe.Add(a, uint32(b)+132))
	B = Fn3459(m, h, i, e, g)
	a = m.M
	if h == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if i == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto o
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		r = B
		goto g
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		r = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = B
	goto g
}
func Fn3478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ak, b, E, j, F, r, G, s, H, t, I, u, al, am, v int32
	var J, w, K, x, L, k, an, ao, ap, y, aq, ar, N, O, z, A int32
	var as, B, C, c, d, at, au, av, aw, P, ax, Q, e, f, ay, R int32
	var az, aA, S, T, U, V, W, g, X, Y, l, Z, aa, ab, ac, h int32
	var n, aB, aC, aD, o, ad, ae, p, af, ag, q, ah, ai, aj, i int32
	var aE, aF int64
	_, _ = ap, aD
	D = 0
	ak = m.G0
	b = ak - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == D {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 87577
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+104387, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn3304(m, aj+87511, 723, aj+2006)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 87577
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	aB = m.G13
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, n+104387, b+32)
	a = m.M
	goto b
r:
	h = d + 2
	goto a
s:
	h = d + 3
	goto a
t:
	h = l2 + A
	goto a
e:
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[42])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(ay)+76))
	if R == 0 {
		goto u
	}
	az = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, f, Q, e)
	a = m.M
	S = az
v:
	if -1 < S {
		goto w
	}
	T = m.G1
	Fn3304(m, T+87511, 724, T+2006)
	a = m.M
	g = 0
l:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	if e == 0 {
		i = g
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		i = g
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
n:
	N = 3
	O = l2 & N
	if O == N {
		C = l2
		goto x
	}
	z = b + 80 + l2<<2
	A = 0
y:
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if as == 0 {
		goto t
	}
	B = A + 1
	if O^B != 3 {
		z = z + 4
		A = B
		goto y
	}
	C = l2 + B
x:
	if uint32(l2) < 3 {
		goto e
	}
	c = b + 80 + C<<2
	d = C
z:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at == 0 {
		h = d
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if au != 0 {
		goto A
	}
	h = d + 1
	goto a
o:
	y = 0
	aq = m.G1
	ar = Fn3405(m, l3, F, b+64, y, b+80, l2, j, aq+87577, y)
	a = m.M
	if ar < y {
		goto b
	}
	goto n
i:
	if l2 != 3 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = 0
	al = m.G1
	am = Fn3405(m, l3, F, b+64, u, b+80, l2, j, al+87577, u)
	a = m.M
	if am < u {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto n
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto k
A:
	av = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if av == 0 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aw == 0 {
		goto s
	}
	P = d + 4
	if P != 3 {
		c = c + 16
		d = P
		goto z
	}
	goto e
u:
	aA = m.Env.PyObject_SetAttr(m, f, Q, e)
	a = m.M
	S = aA
	goto v
w:
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		g = U
		goto l
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	g = W
	goto l
}
func Fn3494(m *base.Module) int32 {
	a := m.M
	var J, b, s, c, h, K, L, N, O, P, Q, t, i, R, S, T int32
	var U, V, W, u, j, X, Y, Z, aa, ab, ac, v, f, ad, ae, af int32
	var ag, ah, ai, aj, ak, w, n, al, am, an, ao, ap, x, k, aq, ar int32
	var as, at, au, av, y, l, aw, ax, ay, az, aA, aB, z, o, aC, aD int32
	var aE, aF, aG, A, e, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, B int32
	var g, aR, aS, aT, aU, aV, aW, aX, C, d, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, D, E, F, q, G, r, H, I, p int32
	J = m.G0
	b = J - 80
	m.G0 = b
	s = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		p = s
		goto b
	}
	h = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	t = Fn3508(m, b+44, b+48, O, P, Q, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	W = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	u = Fn3508(m, b+40, b+48, U, V, W, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55]))) = u
	if u == 0 {
		goto a
	}
	j = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	v = Fn3508(m, b+36, b+48, aa, ab, ac, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60]))) = v
	if v == 0 {
		goto a
	}
	f = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	w = Fn3508(m, b+32, b+48, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67]))) = w
	if w == 0 {
		goto a
	}
	n = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	an = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69])))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70])))
	x = Fn3508(m, b+28, b+48, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[71]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[46])))
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	y = Fn3508(m, b+24, b+48, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76]))) = y
	if y == 0 {
		goto a
	}
	l = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[46])))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[78])))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79])))
	z = Fn3508(m, b+20, b+48, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80]))) = z
	if z == 0 {
		goto a
	}
	o = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[46])))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[82])))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83])))
	A = Fn3508(m, b+16, b+48, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[84]))) = A
	if A == 0 {
		goto a
	}
	e = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	B = Fn3508(m, b+12, b+48, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93]))) = B
	if B == 0 {
		goto a
	}
	g = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	C = Fn3508(m, b+8, b+48, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97]))) = C
	if C == 0 {
		goto a
	}
	d = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	D = Fn3508(m, b+4, b+48, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102]))) = D
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		p = 0
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	q = 0
	if F == q {
		I = q
		goto c
	}
	p = q
b:
	m.G0 = b + 80
	return p
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = I
	goto b
a:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		p = s
		goto b
	}
	r = -1
	H = G + r
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		p = r
		goto b
	}
	I = r
	goto c
}
func Fn3624(m *base.Module) int32 {
	a := m.M
	var O, b, t, c, k, P, Q, R, S, T, u, h, U, V, W, X int32
	var Y, Z, v, d, aa, ab, ac, ad, ae, af, ag, ah, ai, w, f, aj int32
	var ak, al, am, an, ao, ap, x, l, aq, ar, as, at, au, y, e, av int32
	var z, aw, ax, ay, az, aA, aB, A, n, aC, aD, aE, aF, aG, B, i int32
	var aH, aI, aJ, aK, aL, aM, C, g, aN, aO, D, aP, aQ, aR, aS, E int32
	var o, aT, aU, aV, aW, aX, F, p, aY, aZ, a0, a1, a2, G, j, a3 int32
	var a4, a5, a6, a7, a8, H, I, J, r, K, s, L, N, q int32
	var a9 int64
	O = m.G0
	b = O - 80
	m.G0 = b
	t = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		q = t
		goto b
	}
	k = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[105])))
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
	u = Fn3642(m, b+44, b+48, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108]))) = u
	if u == 0 {
		goto a
	}
	h = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	v = Fn3642(m, b+40, b+48, X, Y, Z, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113]))) = v
	if v == 0 {
		goto a
	}
	d = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	w = Fn3642(m, b+36, b+48, ag, ah, ai, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122]))) = w
	if w == 0 {
		goto a
	}
	f = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	x = Fn3642(m, b+32, b+48, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129])))
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130])))
	y = Fn3642(m, b+28, b+48, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131]))) = y
	if y == 0 {
		goto a
	}
	e = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	a9 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = base.I64_rotl(a9, int64(32))
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	A = Fn3642(m, b+24, b+48, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105])))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[138])))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[139])))
	B = Fn3642(m, b+20, b+48, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140]))) = B
	if B == 0 {
		goto a
	}
	i = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	C = Fn3642(m, b+16, b+48, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145]))) = C
	if C == 0 {
		goto a
	}
	g = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	E = Fn3642(m, b+12, b+48, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150]))) = E
	if E == 0 {
		goto a
	}
	o = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105])))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152])))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[153])))
	F = Fn3642(m, b+8, b+48, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[154]))) = F
	if F == 0 {
		goto a
	}
	p = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[105])))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[129])))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156])))
	G = Fn3642(m, b+4, b+48, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157]))) = G
	if G == 0 {
		goto a
	}
	j = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162])))
	H = Fn3642(m, b, b+48, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[163]))) = H
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		q = 0
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	r = 0
	if J == r {
		N = r
		goto c
	}
	q = r
b:
	m.G0 = b + 80
	return q
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = N
	goto b
a:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		q = t
		goto b
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		q = s
		goto b
	}
	N = s
	goto c
}
func Fn5068(m *base.Module, l0 int32) int32 {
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
	var b2, b3, b4, b5, b6, b7, c, b8, d, b9, ca, e, f, g int32
	b = m.Env.X_PyDict_NewPresized(m, int32(33))
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto a
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[165])))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.Env.PyDict_SetItem(m, b, o, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[166])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = m.Env.PyDict_SetItem(m, b, t, v)
	a = m.M
	if w < 0 {
		goto a
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[167])))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = m.Env.PyDict_SetItem(m, b, y, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[168])))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	G = m.Env.PyDict_SetItem(m, b, D, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[169])))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int32)(unsafe.Add(a, uint32(J)+28))
	L = m.Env.PyDict_SetItem(m, b, I, K)
	a = m.M
	if L < 0 {
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[170])))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	R = m.Env.PyDict_SetItem(m, b, O, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[171])))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	V = *(*int32)(unsafe.Add(a, uint32(U)+36))
	W = m.Env.PyDict_SetItem(m, b, T, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[172])))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	ab = m.Env.PyDict_SetItem(m, b, Y, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[173])))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	ag = m.Env.PyDict_SetItem(m, b, ad, af)
	a = m.M
	if ag < 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[174])))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	al = m.Env.PyDict_SetItem(m, b, ai, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[175])))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = m.Env.PyDict_SetItem(m, b, an, ap)
	a = m.M
	if aq < 0 {
		goto a
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[176])))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = *(*int32)(unsafe.Add(a, uint32(at)+56))
	av = m.Env.PyDict_SetItem(m, b, as, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[177])))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+60))
	aA = m.Env.PyDict_SetItem(m, b, ax, az)
	a = m.M
	if aA < 0 {
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[178])))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+64))
	aF = m.Env.PyDict_SetItem(m, b, aC, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[179])))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+68))
	aK = m.Env.PyDict_SetItem(m, b, aH, aJ)
	a = m.M
	if aK < 0 {
		goto a
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[180])))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	aP = m.Env.PyDict_SetItem(m, b, aM, aO)
	a = m.M
	if aP < 0 {
		goto a
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[181])))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	aU = m.Env.PyDict_SetItem(m, b, aR, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[182])))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+80))
	aZ = m.Env.PyDict_SetItem(m, b, aW, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[183])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+84))
	a4 = m.Env.PyDict_SetItem(m, b, a1, a3)
	a = m.M
	if a4 < 0 {
		goto a
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[184])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	a9 = m.Env.PyDict_SetItem(m, b, a6, a8)
	a = m.M
	if a9 < 0 {
		goto a
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[185])))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	be = m.Env.PyDict_SetItem(m, b, bb, bd)
	a = m.M
	if be < 0 {
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[186])))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+96))
	bj = m.Env.PyDict_SetItem(m, b, bg, bi)
	a = m.M
	if bj < 0 {
		goto a
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[187])))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+100))
	bo = m.Env.PyDict_SetItem(m, b, bl, bn)
	a = m.M
	if bo < 0 {
		goto a
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[188])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+104))
	bt = m.Env.PyDict_SetItem(m, b, bq, bs)
	a = m.M
	if bt < 0 {
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[189])))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+108))
	by = m.Env.PyDict_SetItem(m, b, bv, bx)
	a = m.M
	if by < 0 {
		goto a
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[190])))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	bD = m.Env.PyDict_SetItem(m, b, bA, bC)
	a = m.M
	if bD < 0 {
		goto a
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[191])))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+116))
	bI = m.Env.PyDict_SetItem(m, b, bF, bH)
	a = m.M
	if bI < 0 {
		goto a
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[192])))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+120))
	bN = m.Env.PyDict_SetItem(m, b, bK, bM)
	a = m.M
	if bN < 0 {
		goto a
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[193])))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+124))
	bS = m.Env.PyDict_SetItem(m, b, bP, bR)
	a = m.M
	if bS < 0 {
		goto a
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[194])))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	bX = m.Env.PyDict_SetItem(m, b, bU, bW)
	a = m.M
	if bX < 0 {
		goto a
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[195])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+132))
	b2 = m.Env.PyDict_SetItem(m, b, bZ, b1)
	a = m.M
	if b2 < 0 {
		goto a
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[196])))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+136))
	b7 = m.Env.PyDict_SetItem(m, b, b4, b6)
	a = m.M
	if b7 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	b8 = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < d {
		goto c
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ca
	return c
b:
	g = m.G1
	Fn5078(m, g+77754, 1122, g+1639)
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
func Fn5070(m *base.Module, l0 int32) int32 {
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
	var b2, b3, b4, b5, b6, b7, c, b8, d, b9, ca, e, f, g int32
	b = m.Env.X_PyDict_NewPresized(m, int32(33))
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto a
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[165])))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.Env.PyDict_SetItem(m, b, o, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[166])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = m.Env.PyDict_SetItem(m, b, t, v)
	a = m.M
	if w < 0 {
		goto a
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[167])))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = m.Env.PyDict_SetItem(m, b, y, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[168])))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	G = m.Env.PyDict_SetItem(m, b, D, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[169])))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int32)(unsafe.Add(a, uint32(J)+28))
	L = m.Env.PyDict_SetItem(m, b, I, K)
	a = m.M
	if L < 0 {
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[170])))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	R = m.Env.PyDict_SetItem(m, b, O, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[171])))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	V = *(*int32)(unsafe.Add(a, uint32(U)+36))
	W = m.Env.PyDict_SetItem(m, b, T, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[172])))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	ab = m.Env.PyDict_SetItem(m, b, Y, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[173])))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	ag = m.Env.PyDict_SetItem(m, b, ad, af)
	a = m.M
	if ag < 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[174])))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	al = m.Env.PyDict_SetItem(m, b, ai, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[175])))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = m.Env.PyDict_SetItem(m, b, an, ap)
	a = m.M
	if aq < 0 {
		goto a
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[176])))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = *(*int32)(unsafe.Add(a, uint32(at)+56))
	av = m.Env.PyDict_SetItem(m, b, as, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[177])))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+60))
	aA = m.Env.PyDict_SetItem(m, b, ax, az)
	a = m.M
	if aA < 0 {
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[178])))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+64))
	aF = m.Env.PyDict_SetItem(m, b, aC, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[179])))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+68))
	aK = m.Env.PyDict_SetItem(m, b, aH, aJ)
	a = m.M
	if aK < 0 {
		goto a
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[180])))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	aP = m.Env.PyDict_SetItem(m, b, aM, aO)
	a = m.M
	if aP < 0 {
		goto a
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[181])))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	aU = m.Env.PyDict_SetItem(m, b, aR, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[182])))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+80))
	aZ = m.Env.PyDict_SetItem(m, b, aW, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[183])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+84))
	a4 = m.Env.PyDict_SetItem(m, b, a1, a3)
	a = m.M
	if a4 < 0 {
		goto a
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[184])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	a9 = m.Env.PyDict_SetItem(m, b, a6, a8)
	a = m.M
	if a9 < 0 {
		goto a
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[185])))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	be = m.Env.PyDict_SetItem(m, b, bb, bd)
	a = m.M
	if be < 0 {
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[186])))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+96))
	bj = m.Env.PyDict_SetItem(m, b, bg, bi)
	a = m.M
	if bj < 0 {
		goto a
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[187])))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+100))
	bo = m.Env.PyDict_SetItem(m, b, bl, bn)
	a = m.M
	if bo < 0 {
		goto a
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[188])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+104))
	bt = m.Env.PyDict_SetItem(m, b, bq, bs)
	a = m.M
	if bt < 0 {
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[189])))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+108))
	by = m.Env.PyDict_SetItem(m, b, bv, bx)
	a = m.M
	if by < 0 {
		goto a
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[190])))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	bD = m.Env.PyDict_SetItem(m, b, bA, bC)
	a = m.M
	if bD < 0 {
		goto a
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[191])))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+116))
	bI = m.Env.PyDict_SetItem(m, b, bF, bH)
	a = m.M
	if bI < 0 {
		goto a
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[192])))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+120))
	bN = m.Env.PyDict_SetItem(m, b, bK, bM)
	a = m.M
	if bN < 0 {
		goto a
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[193])))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+124))
	bS = m.Env.PyDict_SetItem(m, b, bP, bR)
	a = m.M
	if bS < 0 {
		goto a
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[194])))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	bX = m.Env.PyDict_SetItem(m, b, bU, bW)
	a = m.M
	if bX < 0 {
		goto a
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[195])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+132))
	b2 = m.Env.PyDict_SetItem(m, b, bZ, b1)
	a = m.M
	if b2 < 0 {
		goto a
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[196])))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+136))
	b7 = m.Env.PyDict_SetItem(m, b, b4, b6)
	a = m.M
	if b7 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	b8 = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < d {
		goto c
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ca
	return c
b:
	g = m.G1
	Fn5078(m, g+77754, 1205, g+1639)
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
func Fn5439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, E, ak, l, F, v, G, w, H, al, am, x, I, y, J int32
	var n, an, ao, ap, aq, ar, K, z, A, L, as, N, O, B, f, g int32
	var at, au, av, aw, P, c, Q, h, ax, ay, i, j, R, S, C, D int32
	var T, U, d, e, o, p, q, V, W, X, Y, Z, aa, ab, ac, ad int32
	var k, r, az, aA, aB, s, ae, af, t, ag, ah, ai, u int32
	var aC int64
	_, _ = ap, aB
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aC = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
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
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 71131
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21106
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+104387, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	ai = m.G1
	Fn5325(m, ai+71056, 223, ai+878)
	a = m.M
	u = 0
f:
	m.G0 = b + 80
	return u
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 71131
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21106
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+104387, b+32)
	a = m.M
	goto b
q:
	k = f + 2
	goto a
r:
	k = f + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
s:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G22
	if ax == ay {
		goto t
	}
	d = 0
	e = c
	o = b + 60
	p = -2147483647
g:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	q = Fn5318(m, e, o, p)
	a = m.M
	if d == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if q != 0 {
		goto u
	}
	Z = m.G1
	Fn5325(m, Z+71056, 223, Z+878)
	a = m.M
u:
	if h == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		u = q
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		u = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = q
	goto f
m:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto v
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
w:
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if as == 0 {
		k = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto w
	}
	B = N
v:
	if uint32(l2+1) < 3 {
		goto d
	}
	f = B
	g = b + 72 + B<<2
x:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if at == 0 {
		k = f
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if au != 0 {
		goto y
	}
	k = f + 1
	goto a
n:
	aq = m.G1
	ar = Fn5429(m, l3, F, b+56, b+72, l2, l, aq+71131)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto d
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	al = m.G1
	am = Fn5429(m, l3, F, b+56, b+72, l2, l, al+71131)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
y:
	av = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if av == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aw == 0 {
		goto r
	}
	P = f + 4
	if P != 2 {
		f = P
		g = g + 16
		goto x
	}
	goto d
t:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
D:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
E:
	C = 2
	D = b + 56
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		d = j
		e = i
		o = D
		p = C
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		d = j
		e = i
		o = D
		p = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = j
	e = i
	o = D
	p = C
	goto g
}
func Fn5474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, E, ak, l, F, v, G, w, H, al, am, x, I, y, J int32
	var n, an, ao, ap, aq, ar, K, z, A, L, as, N, O, B, f, g int32
	var at, au, av, aw, P, c, Q, h, ax, ay, i, j, R, S, C, D int32
	var T, U, d, e, o, p, q, V, W, X, Y, Z, aa, ab, ac, ad int32
	var k, r, az, aA, aB, s, ae, af, t, ag, ah, ai, u int32
	var aC int64
	_, _ = ap, aB
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aC = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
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
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 97489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21106
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+104387, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	ai = m.G1
	Fn5325(m, ai+97418, 815, ai+878)
	a = m.M
	u = 0
f:
	m.G0 = b + 80
	return u
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 97489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21106
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+104387, b+32)
	a = m.M
	goto b
q:
	k = f + 2
	goto a
r:
	k = f + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
s:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G22
	if ax == ay {
		goto t
	}
	d = 0
	e = c
	o = b + 60
	p = -2147483647
g:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	q = Fn5318(m, e, o, p)
	a = m.M
	if d == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if q != 0 {
		goto u
	}
	Z = m.G1
	Fn5325(m, Z+97418, 815, Z+878)
	a = m.M
u:
	if h == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		u = q
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		u = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = q
	goto f
m:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto v
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
w:
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if as == 0 {
		k = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto w
	}
	B = N
v:
	if uint32(l2+1) < 3 {
		goto d
	}
	f = B
	g = b + 72 + B<<2
x:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if at == 0 {
		k = f
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if au != 0 {
		goto y
	}
	k = f + 1
	goto a
n:
	aq = m.G1
	ar = Fn5429(m, l3, F, b+56, b+72, l2, l, aq+97489)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto d
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	al = m.G1
	am = Fn5429(m, l3, F, b+56, b+72, l2, l, al+97489)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
y:
	av = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if av == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aw == 0 {
		goto r
	}
	P = f + 4
	if P != 2 {
		f = P
		g = g + 16
		goto x
	}
	goto d
t:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
D:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
E:
	C = 2
	D = b + 56
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		d = j
		e = i
		o = D
		p = C
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		d = j
		e = i
		o = D
		p = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = j
	e = i
	o = D
	p = C
	goto g
}
func Fn5478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, E, ak, l, F, v, G, w, H, al, am, x, I, y, J int32
	var n, an, ao, ap, aq, ar, K, z, A, L, as, N, O, B, f, g int32
	var at, au, av, aw, P, c, Q, h, ax, ay, i, j, R, S, C, D int32
	var T, U, d, e, o, p, q, V, W, X, Y, Z, aa, ab, ac, ad int32
	var k, r, az, aA, aB, s, ae, af, t, ag, ah, ai, u int32
	var aC int64
	_, _ = ap, aB
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aC = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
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
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 95592
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21106
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+104387, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	ai = m.G1
	Fn5325(m, ai+95517, 851, ai+878)
	a = m.M
	u = 0
f:
	m.G0 = b + 80
	return u
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 95592
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21106
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+104387, b+32)
	a = m.M
	goto b
q:
	k = f + 2
	goto a
r:
	k = f + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
s:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G22
	if ax == ay {
		goto t
	}
	d = 0
	e = c
	o = b + 60
	p = -2147483647
g:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	q = Fn5318(m, e, o, p)
	a = m.M
	if d == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if q != 0 {
		goto u
	}
	Z = m.G1
	Fn5325(m, Z+95517, 851, Z+878)
	a = m.M
u:
	if h == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		u = q
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		u = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = q
	goto f
m:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto v
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
w:
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if as == 0 {
		k = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto w
	}
	B = N
v:
	if uint32(l2+1) < 3 {
		goto d
	}
	f = B
	g = b + 72 + B<<2
x:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if at == 0 {
		k = f
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if au != 0 {
		goto y
	}
	k = f + 1
	goto a
n:
	aq = m.G1
	ar = Fn5429(m, l3, F, b+56, b+72, l2, l, aq+95592)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto d
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	al = m.G1
	am = Fn5429(m, l3, F, b+56, b+72, l2, l, al+95592)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
y:
	av = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if av == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aw == 0 {
		goto r
	}
	P = f + 4
	if P != 2 {
		f = P
		g = g + 16
		goto x
	}
	goto d
t:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
D:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
E:
	C = 2
	D = b + 56
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		d = j
		e = i
		o = D
		p = C
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		d = j
		e = i
		o = D
		p = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = j
	e = i
	o = D
	p = C
	goto g
}
func Fn5481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, E, ak, l, F, v, G, w, H, al, am, x, I, y, J int32
	var n, an, ao, ap, aq, ar, K, z, A, L, as, N, O, B, f, g int32
	var at, au, av, aw, P, c, Q, h, ax, ay, i, j, R, S, C, D int32
	var T, U, d, e, o, p, q, V, W, X, Y, Z, aa, ab, ac, ad int32
	var k, r, az, aA, aB, s, ae, af, t, ag, ah, ai, u int32
	var aC int64
	_, _ = ap, aB
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aC = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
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
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94623
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21106
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+104387, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	ai = m.G1
	Fn5325(m, ai+94552, 918, ai+878)
	a = m.M
	u = 0
f:
	m.G0 = b + 80
	return u
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 94623
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21106
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+104387, b+32)
	a = m.M
	goto b
q:
	k = f + 2
	goto a
r:
	k = f + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
s:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G22
	if ax == ay {
		goto t
	}
	d = 0
	e = c
	o = b + 60
	p = -2147483647
g:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	q = Fn5318(m, e, o, p)
	a = m.M
	if d == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if q != 0 {
		goto u
	}
	Z = m.G1
	Fn5325(m, Z+94552, 918, Z+878)
	a = m.M
u:
	if h == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		u = q
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		u = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = q
	goto f
m:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto v
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
w:
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if as == 0 {
		k = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto w
	}
	B = N
v:
	if uint32(l2+1) < 3 {
		goto d
	}
	f = B
	g = b + 72 + B<<2
x:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if at == 0 {
		k = f
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if au != 0 {
		goto y
	}
	k = f + 1
	goto a
n:
	aq = m.G1
	ar = Fn5429(m, l3, F, b+56, b+72, l2, l, aq+94623)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto d
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	al = m.G1
	am = Fn5429(m, l3, F, b+56, b+72, l2, l, al+94623)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
y:
	av = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if av == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aw == 0 {
		goto r
	}
	P = f + 4
	if P != 2 {
		f = P
		g = g + 16
		goto x
	}
	goto d
t:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
D:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
E:
	C = 2
	D = b + 56
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		d = j
		e = i
		o = D
		p = C
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		d = j
		e = i
		o = D
		p = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = j
	e = i
	o = D
	p = C
	goto g
}
func Fn5764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, i, y, q, z, r, A, af, ag, s, B, t, C int32
	var j, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, f, c, I, J, ar, as, K, at, au, av, g int32
	var aw, ax, L, N, O, P, Q, R, S, T, k, U, V, W, X, h int32
	var l, ay, az, aA, n, Y, Z, o, aa, ab, ac, p int32
	var aB int64
	_, _ = aj, aA
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 63142
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+104387, b)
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
	Fn5516(m, ac+63102, 1273, ac+2659)
	a = m.M
	p = 0
g:
	m.G0 = b + 80
	return p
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 63142
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+104387, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = m.G10
	as = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[201])))
	if J == ar {
		goto t
	}
	at = m.G38
	if J != at {
		goto u
	}
t:
	au = Fn5674(m, f, K)
	a = m.M
	g = au
v:
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, ax, b+56, int32(-2147483646), int32(0))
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
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if L == 0 {
		goto e
	}
	k = L
x:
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
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		p = k
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		p = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = k
	goto g
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto y
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
z:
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
		goto z
	}
	w = F
y:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = w
	e = b + 72 + w<<2
A:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto B
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn5653(m, l3, y, b+56, b+72, l2, i, ak+63142)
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
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn5653(m, l3, y, b+56, b+72, l2, i, af+63142)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
B:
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
		goto A
	}
	goto d
u:
	av = m.Env.PyObject_GetItem(m, f, K)
	a = m.M
	g = av
	goto v
e:
	T = m.G1
	Fn5516(m, T+63102, 1282, T+2659)
	a = m.M
	k = 0
	goto x
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn5782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, i, y, q, z, r, A, af, ag, s, B, t, C int32
	var j, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, f, c, I, J, ar, as, K, at, au, av, g int32
	var aw, ax, L, N, O, P, Q, R, S, T, k, U, V, W, X, h int32
	var l, ay, az, aA, n, Y, Z, o, aa, ab, ac, p int32
	var aB int64
	_, _ = aj, aA
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 65193
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+104387, b)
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
	Fn5516(m, ac+65153, 1589, ac+2659)
	a = m.M
	p = 0
g:
	m.G0 = b + 80
	return p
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 65193
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+104387, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = m.G10
	as = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[203])))
	if J == ar {
		goto t
	}
	at = m.G38
	if J != at {
		goto u
	}
t:
	au = Fn5674(m, f, K)
	a = m.M
	g = au
v:
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, ax, b+56, int32(-2147483646), int32(0))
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
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if L == 0 {
		goto e
	}
	k = L
x:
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
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		p = k
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		p = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = k
	goto g
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto y
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
z:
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
		goto z
	}
	w = F
y:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = w
	e = b + 72 + w<<2
A:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto B
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn5653(m, l3, y, b+56, b+72, l2, i, ak+65193)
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
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn5653(m, l3, y, b+56, b+72, l2, i, af+65193)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
B:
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
		goto A
	}
	goto d
u:
	av = m.Env.PyObject_GetItem(m, f, K)
	a = m.M
	g = av
	goto v
e:
	T = m.G1
	Fn5516(m, T+65153, 1602, T+2659)
	a = m.M
	k = 0
	goto x
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn5788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, i, y, q, z, r, A, af, ag, s, B, t, C int32
	var j, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, f, c, I, J, ar, as, K, at, au, av, g int32
	var aw, ax, L, N, O, P, Q, R, S, T, k, U, V, W, X, h int32
	var l, ay, az, aA, n, Y, Z, o, aa, ab, ac, p int32
	var aB int64
	_, _ = aj, aA
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 69409
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+104387, b)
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
	Fn5516(m, ac+69369, 1710, ac+2659)
	a = m.M
	p = 0
g:
	m.G0 = b + 80
	return p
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 69409
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+104387, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = m.G10
	as = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[201])))
	if J == ar {
		goto t
	}
	at = m.G38
	if J != at {
		goto u
	}
t:
	au = Fn5674(m, f, K)
	a = m.M
	g = au
v:
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, ax, b+56, int32(-2147483646), int32(0))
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
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if L == 0 {
		goto e
	}
	k = L
x:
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
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		p = k
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		p = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = k
	goto g
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto y
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
z:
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
		goto z
	}
	w = F
y:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = w
	e = b + 72 + w<<2
A:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto B
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn5653(m, l3, y, b+56, b+72, l2, i, ak+69409)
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
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn5653(m, l3, y, b+56, b+72, l2, i, af+69409)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
B:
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
		goto A
	}
	goto d
u:
	av = m.Env.PyObject_GetItem(m, f, K)
	a = m.M
	g = av
	goto v
e:
	T = m.G1
	Fn5516(m, T+69369, 1719, T+2659)
	a = m.M
	k = 0
	goto x
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn5789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, i, y, q, z, r, A, af, ag, s, B, t, C int32
	var j, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, f, c, I, J, ar, as, K, at, au, av, g int32
	var aw, ax, L, N, O, P, Q, R, S, T, k, U, V, W, X, h int32
	var l, ay, az, aA, n, Y, Z, o, aa, ab, ac, p int32
	var aB int64
	_, _ = aj, aA
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 69473
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+104387, b)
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
	Fn5516(m, ac+69433, 1721, ac+2659)
	a = m.M
	p = 0
g:
	m.G0 = b + 80
	return p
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 69473
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+104387, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = m.G10
	as = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[201])))
	if J == ar {
		goto t
	}
	at = m.G38
	if J != at {
		goto u
	}
t:
	au = Fn5674(m, f, K)
	a = m.M
	g = au
v:
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, ax, b+56, int32(-2147483646), int32(0))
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
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if L == 0 {
		goto e
	}
	k = L
x:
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
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		p = k
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		p = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = k
	goto g
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto y
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
z:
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
		goto z
	}
	w = F
y:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = w
	e = b + 72 + w<<2
A:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto B
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn5653(m, l3, y, b+56, b+72, l2, i, ak+69473)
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
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn5653(m, l3, y, b+56, b+72, l2, i, af+69473)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
B:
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
		goto A
	}
	goto d
u:
	av = m.Env.PyObject_GetItem(m, f, K)
	a = m.M
	g = av
	goto v
e:
	T = m.G1
	Fn5516(m, T+69433, 1730, T+2659)
	a = m.M
	k = 0
	goto x
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn5790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, i, y, q, z, r, A, af, ag, s, B, t, C int32
	var j, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, f, c, I, J, ar, as, K, at, au, av, g int32
	var aw, ax, L, N, O, P, Q, R, S, T, k, U, V, W, X, h int32
	var l, ay, az, aA, n, Y, Z, o, aa, ab, ac, p int32
	var aB int64
	_, _ = aj, aA
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 69686
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+104387, b)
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
	Fn5516(m, ac+69646, 1732, ac+2659)
	a = m.M
	p = 0
g:
	m.G0 = b + 80
	return p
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 69686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+104387, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = m.G10
	as = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[201])))
	if J == ar {
		goto t
	}
	at = m.G38
	if J != at {
		goto u
	}
t:
	au = Fn5674(m, f, K)
	a = m.M
	g = au
v:
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, ax, b+56, int32(-2147483646), int32(0))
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
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if L == 0 {
		goto e
	}
	k = L
x:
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
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		p = k
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		p = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = k
	goto g
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto y
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
z:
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
		goto z
	}
	w = F
y:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = w
	e = b + 72 + w<<2
A:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto B
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn5653(m, l3, y, b+56, b+72, l2, i, ak+69686)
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
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn5653(m, l3, y, b+56, b+72, l2, i, af+69686)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
B:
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
		goto A
	}
	goto d
u:
	av = m.Env.PyObject_GetItem(m, f, K)
	a = m.M
	g = av
	goto v
e:
	T = m.G1
	Fn5516(m, T+69646, 1741, T+2659)
	a = m.M
	k = 0
	goto x
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn5791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, i, y, q, z, r, A, af, ag, s, B, t, C int32
	var j, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, f, c, I, J, ar, as, K, at, au, av, g int32
	var aw, ax, L, N, O, P, Q, R, S, T, k, U, V, W, X, h int32
	var l, ay, az, aA, n, Y, Z, o, aa, ab, ac, p int32
	var aB int64
	_, _ = aj, aA
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 70123
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+104387, b)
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
	Fn5516(m, ac+70083, 1743, ac+2659)
	a = m.M
	p = 0
g:
	m.G0 = b + 80
	return p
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 70123
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+104387, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = m.G10
	as = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[204])))
	if J == ar {
		goto t
	}
	at = m.G38
	if J != at {
		goto u
	}
t:
	au = Fn5674(m, f, K)
	a = m.M
	g = au
v:
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, ax, b+56, int32(-2147483646), int32(0))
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
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if L == 0 {
		goto e
	}
	k = L
x:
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
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		p = k
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		p = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = k
	goto g
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto y
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
z:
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
		goto z
	}
	w = F
y:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = w
	e = b + 72 + w<<2
A:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto B
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn5653(m, l3, y, b+56, b+72, l2, i, ak+70123)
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
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn5653(m, l3, y, b+56, b+72, l2, i, af+70123)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
B:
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
		goto A
	}
	goto d
u:
	av = m.Env.PyObject_GetItem(m, f, K)
	a = m.M
	g = av
	goto v
e:
	T = m.G1
	Fn5516(m, T+70083, 1752, T+2659)
	a = m.M
	k = 0
	goto x
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn5800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, i, y, q, z, r, A, af, ag, s, B, t, C int32
	var j, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, f, c, I, J, ar, as, K, at, au, av, g int32
	var aw, ax, L, N, O, P, Q, R, S, T, k, U, V, W, X, h int32
	var l, ay, az, aA, n, Y, Z, o, aa, ab, ac, p int32
	var aB int64
	_, _ = aj, aA
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 69830
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+104387, b)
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
	Fn5516(m, ac+69790, 1993, ac+2659)
	a = m.M
	p = 0
g:
	m.G0 = b + 80
	return p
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 69830
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+104387, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = m.G10
	as = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[201])))
	if J == ar {
		goto t
	}
	at = m.G38
	if J != at {
		goto u
	}
t:
	au = Fn5674(m, f, K)
	a = m.M
	g = au
v:
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, ax, b+56, int32(-2147483646), int32(0))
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
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if L == 0 {
		goto e
	}
	k = L
x:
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
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		p = k
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		p = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = k
	goto g
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto y
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
z:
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
		goto z
	}
	w = F
y:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = w
	e = b + 72 + w<<2
A:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto B
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn5653(m, l3, y, b+56, b+72, l2, i, ak+69830)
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
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn5653(m, l3, y, b+56, b+72, l2, i, af+69830)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
B:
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
		goto A
	}
	goto d
u:
	av = m.Env.PyObject_GetItem(m, f, K)
	a = m.M
	g = av
	goto v
e:
	T = m.G1
	Fn5516(m, T+69790, 2002, T+2659)
	a = m.M
	k = 0
	goto x
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn5807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, i, y, q, z, r, A, af, ag, s, B, t, C int32
	var j, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, f, c, I, J, ar, as, K, at, au, av, g int32
	var aw, ax, L, N, O, P, Q, R, S, T, k, U, V, W, X, h int32
	var l, ay, az, aA, n, Y, Z, o, aa, ab, ac, p int32
	var aB int64
	_, _ = aj, aA
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 65849
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+104387, b)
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
	Fn5516(m, ac+65809, 2216, ac+2659)
	a = m.M
	p = 0
g:
	m.G0 = b + 80
	return p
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 65849
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+104387, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = m.G10
	as = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[205])))
	if J == ar {
		goto t
	}
	at = m.G38
	if J != at {
		goto u
	}
t:
	au = Fn5674(m, f, K)
	a = m.M
	g = au
v:
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, ax, b+56, int32(-2147483646), int32(0))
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
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if L == 0 {
		goto e
	}
	k = L
x:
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
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		p = k
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		p = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = k
	goto g
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto y
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
z:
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
		goto z
	}
	w = F
y:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = w
	e = b + 72 + w<<2
A:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto B
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn5653(m, l3, y, b+56, b+72, l2, i, ak+65849)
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
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn5653(m, l3, y, b+56, b+72, l2, i, af+65849)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
B:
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
		goto A
	}
	goto d
u:
	av = m.Env.PyObject_GetItem(m, f, K)
	a = m.M
	g = av
	goto v
e:
	T = m.G1
	Fn5516(m, T+65809, 2225, T+2659)
	a = m.M
	k = 0
	goto x
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn6948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, z, al, l, A, s, B, t, C, am, an, u, D, v, E int32
	var n, ao, ap, aq, ar, as, F, w, x, G, at, H, I, y, e, f int32
	var au, av, aw, ax, J, ay, K, g, d, az, L, aA, aB, N, O, o int32
	var P, c, aC, aD, aE, aF, Q, aG, R, aH, aI, S, T, U, V, W int32
	var X, Y, Z, i, aa, h, ab, ac, ad, ae, j, p, aJ, aK, aL, q int32
	var af, ag, r, ah, ai, aj, k int32
	var aM int64
	_, _ = aq, aL
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	aM = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21106
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+104387, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	aj = m.G1
	Fn6807(m, aj+75252, 162, aj+839)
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
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21106
	aJ = m.G13
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, p+104387, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	ay = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[208])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(az)+76))
	if L == 0 {
		goto t
	}
	aA = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, d, K, g)
	a = m.M
	N = aA
u:
	O = 0
	if O <= N {
		goto v
	}
	i = 163
f:
	aa = m.G1
	Fn6807(m, aa+75252, i, aa+839)
	a = m.M
	h = O
j:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if g == 0 {
		k = h
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		k = h
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		k = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = h
	goto d
l:
	F = (2 - l2) & 3
	if F == 0 {
		y = l2
		goto w
	}
	w = l2
	x = b + 72 + l2<<2
	G = F
x:
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if at == 0 {
		j = w
		goto a
	}
	H = w + 1
	I = G + -1
	if I != 0 {
		w = H
		x = x + 4
		G = I
		goto x
	}
	y = H
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
y:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if au == 0 {
		j = e
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if av != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	ar = m.G1
	as = Fn6927(m, l3, A, b+56, b+72, l2, l, ar+77019)
	a = m.M
	if as < 0 {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	am = m.G1
	an = Fn6927(m, l3, A, b+56, b+72, l2, l, am+77019)
	a = m.M
	if an < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto i
z:
	aw = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aw == 0 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ax == 0 {
		goto s
	}
	J = e + 4
	if J != 2 {
		e = J
		f = f + 16
		goto y
	}
	goto e
t:
	aB = m.Env.PyObject_SetAttr(m, d, K, g)
	a = m.M
	N = aB
	goto u
v:
	o = 164
	P = 0
	c = m.Env.PySet_New(m, P)
	a = m.M
	if c == P {
		i = o
		goto f
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[209])))
	aE = m.Env.PySet_Add(m, c, aD)
	a = m.M
	if aE < 0 {
		goto m
	}
	aF = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[210])))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	if R == 0 {
		goto E
	}
	aH = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, d, Q, c)
	a = m.M
	S = aH
F:
	if S < 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto j
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
	goto j
m:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		i = o
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		i = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = o
	goto f
E:
	aI = m.Env.PyObject_SetAttr(m, d, Q, c)
	a = m.M
	S = aI
	goto F
}
func Fn7919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ah, b, E, j, F, r, G, s, H, t, I, u, ai, aj, v int32
	var J, w, K, x, L, k, ak, al, am, y, an, ao, N, O, z, A int32
	var ap, B, C, d, e, aq, ar, as, at, P, f, c, Q, au, av, g int32
	var R, S, T, U, V, l, W, X, Y, Z, h, n, aw, ax, ay, o int32
	var aa, ab, p, ac, ad, q, ae, af, ag, i int32
	var az, aA int64
	_, _ = am, ay
	D = 0
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == D {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 35071
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+104387, b)
	a = m.M
d:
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
	Fn7795(m, ag+35039, 130, ag+1337)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 35071
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+104387, b+32)
	a = m.M
	goto c
r:
	h = e + 2
	goto a
s:
	h = e + 3
	goto a
t:
	h = l2 + A
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, av, b+64, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if g != 0 {
		goto v
	}
	T = m.G1
	Fn7795(m, T+35039, 132, T+1337)
	a = m.M
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if f == 0 {
		i = g
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		i = g
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
n:
	N = 3
	O = l2 & N
	if O == N {
		C = l2
		goto w
	}
	z = b + 80 + l2<<2
	A = 0
x:
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if ap == 0 {
		goto t
	}
	B = A + 1
	if O^B != 3 {
		z = z + 4
		A = B
		goto x
	}
	C = l2 + B
w:
	if uint32(l2) < 3 {
		goto b
	}
	d = b + 80 + C<<2
	e = C
y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq == 0 {
		h = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ar != 0 {
		goto z
	}
	h = e + 1
	goto a
o:
	y = 0
	an = m.G1
	ao = Fn7900(m, l3, F, b+64, y, b+80, l2, j, an+35071, y)
	a = m.M
	if ao < y {
		goto c
	}
	goto n
i:
	if l2 != 3 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto b
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = 0
	ai = m.G1
	aj = Fn7900(m, l3, F, b+64, u, b+80, l2, j, ai+35071, u)
	a = m.M
	if aj < u {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto n
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto k
z:
	as = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if at == 0 {
		goto s
	}
	P = e + 4
	if P != 3 {
		d = d + 16
		e = P
		goto y
	}
	goto b
	goto b
}
func Fn8490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ag, b, q, r, s, C, t, D, u, E, v, ah, ai, F, aj int32
	var G, ak, H, c, al, w, am, x, an, y, ao, ap, aq, ar, h, as int32
	var at, au, z, i, av, aw, ax, d, I, ay, az, aA, aB, aC, j, J int32
	var K, k, L, N, l, O, P, n, Q, R, o, S, T, U, e, f int32
	var g, A, V, W, X, Y, Z, aa, ab, ac, ad, ae, p int32
	var af, aD, aE, aF int64
	_, _, _, _ = ar, au, ax, aC
	B = 0
	ag = m.G0
	b = ag - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = B
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	q = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	if l3 == B {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + 48407
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 21106
	as = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, h+104387, b+16)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if k == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if l == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+140))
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
	o = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if o == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	U = m.G1
	Fn8287(m, U+48377, 850, U+1665)
	a = m.M
	p = 0
h:
	m.G0 = b + 160
	return p
t:
	e = *(*int32)(unsafe.Add(a, uint32(b)+128))
	f = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = *(*int32)(unsafe.Add(a, uint32(b)+136))
	A = Fn8491(m, e, f, g, d, c)
	a = m.M
	if e == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		p = A
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		p = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = A
	goto h
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d != 0 {
		goto t
	}
	I = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 48407
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, I+91793, b+48)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i + 48407
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i + 21106
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, i+104387, b+64)
	a = m.M
	goto a
m:
	if l2 != 3 {
		goto s
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 48407
	ao = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	ap = m.G13
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, y+91793, b)
	a = m.M
	goto a
n:
	v = 0
	ah = m.G1
	ai = Fn8405(m, l3, l1+l2<<2, b+96, v, b+128, l2, r, ah+48407, v)
	a = m.M
	if ai < v {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if F != 0 {
		c = F
		goto u
	}
	aj = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < G {
		goto v
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = G + 1
v:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H
	c = H
u:
	if 3 <= uint32(l2) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if al != 0 {
		goto w
	}
	z = l2
	goto l
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	goto n
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	goto o
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = s
	goto p
w:
	w = l2 + 1
	if w == 3 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+128+w<<2)))
	if am == 0 {
		z = w
		goto l
	}
	x = l2 + 2
	if x == 3 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+128+x<<2)))
	if an != 0 {
		goto c
	}
	z = x
	goto l
}
func Fn8832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, e, b, aL, aM, B, aN, aO, aP, g, U, aQ, aR, aS, n, aT int32
	var aU, V, W, C, o, D, aV, X, p, Y, Z, aa, aW, h, E, f int32
	var aX, ab, aY, F, ac, G, ad, ae, H, I, af, j, J, ag, ah, aZ int32
	var a0, a1, ai, aj, i, ak, q, al, am, a2, c, an, a3, a4, a5, ao int32
	var ap, a6, K, a7, l, aq, ar, a8, a9, ba, as, d, bb, bc, at, au int32
	var k, av, aw, ax, ay, az, L, aA, aB, aC, aD, r, aE, N, aF, bd int32
	var aG, s, aH, aI, t, u, O, P, Q, v, R, w, x, y, z, S int32
	var be, aJ, A, T int32
	_, _ = aS, a5
	aK = m.G0
	e = aK - 32
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aL {
	case 0:
		goto t
	case 1:
		goto u
	default:
		T = 0
	}
j:
	m.G0 = e + 32
	return T
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8648(m, l0)
	a = m.M
	T = A
	goto j
b:
	Fn8603(m, y)
	a = m.M
	Fn8603(m, x)
	a = m.M
	Fn8603(m, w)
	a = m.M
	Fn8603(m, z)
	a = m.M
	S = 0
	be = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if be == S {
		A = S
		goto a
	}
	aJ = m.G1
	Fn8808(m)
	a = m.M
	Fn8637(m, aJ+29050, 431, aJ+2181)
	a = m.M
	A = S
	goto a
c:
	R = 0
	w = R
	x = v
	y = R
	z = R
	goto b
f:
	w = O
	x = P
	y = Q
	z = 0
	goto b
d:
	O = 0
	P = t
	Q = u
	goto f
k:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	r = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if r != 0 {
		goto v
	}
	aE = 0
	w = aE
	x = aE
	y = i
	z = L
	goto b
e:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		A = ax
		goto a
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	A = az
	goto a
w:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = j
	goto e
o:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	if q == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if c != 0 {
		goto x
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = an + 44986
	a3 = m.G14
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, an+50000, e+16)
	a = m.M
	t = 0
	u = i
	goto d
p:
	ag = m.T0[J].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ag != 0 {
		ai = af
		aj = ag
		i = j
		ak = J
		goto o
	}
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		k = j
		goto e
	}
	aZ = m.G27
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = Fn8661(m, ah, a0)
	a = m.M
	if a1 != 0 {
		goto w
	}
	t = 0
	u = j
	goto d
h:
	aX = m.G37
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E != aX {
		goto y
	}
	if ab <= h {
		k = f
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = *(*int32)(unsafe.Add(a, uint32(aY+h<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if ac < 1073741824 {
		ae = ac
		H = F
		goto q
	}
	I = F
r:
	ai = h + 1
	aj = I
	i = f
	ak = 0
	goto o
u:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	if l2 != 0 {
		goto z
	}
	O = Y
	P = 0
	Q = p
	goto f
t:
	aM = m.G5
	if l2 == aM {
		goto A
	}
	B = 0
	if l2 == B {
		v = B
		goto c
	}
	aN = m.G1
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+29677)
	a = m.M
	v = B
	goto c
A:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		U = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = U + 99464
		aQ = m.G35
		aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
		aS = m.Env.PyErr_Format(m, aR, U+5851, e)
		a = m.M
		v = 0
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aT = m.G37
	if n == aT {
		goto B
	}
	aU = m.G32
	if n != aU {
		goto C
	}
B:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		h = V
		E = n
		f = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	h = V
	E = n
	f = g
	goto h
C:
	C = 0
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o == C {
		v = C
		goto c
	}
	D = 0
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aV)+112))
	if X == D {
		w = D
		x = C
		y = o
		z = D
		goto b
	}
	af = -1
	j = o
	J = X
	goto p
z:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aa != 0 {
		af = Z
		j = p
		J = aa
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = Z
	E = aW
	f = p
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
	I = H
	goto r
y:
	if ab <= h {
		k = f
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(f+h<<2+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		I = G
		goto r
	}
	ae = ad
	H = G
	goto q
x:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
D:
	ap = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[218])))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[219])))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a6, K, a7)
	a = m.M
	if l == 0 {
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		d = l
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aq + 1
	d = l
s:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bc = m.Env.PyObject_GetOptionalAttr(m, c, bb, e+28)
	a = m.M
	if bc != 0 {
		goto F
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
G:
	L = d
	goto k
E:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto H
	}
	a8 = m.G17
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, ar, a9)
	a = m.M
	if ba == 0 {
		t = c
		u = i
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	as = Fn8640(m, K)
	a = m.M
	if as == 0 {
		t = c
		u = i
		goto d
	}
	d = as
	goto s
F:
	au = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if au == 0 {
		O = d
		P = c
		Q = i
		goto f
	}
	L = au
	goto k
v:
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aF {
		aG = N
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aF + 1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aG = bd
I:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	T = r
	goto j
}
func Fn9086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ak, b, al, t, u, C, v, am, an, g, q, ao, ap, aq, r int32
	var D, e, f, E, ar, as, F, at, au, s, av, aw, ax, G, H, ay int32
	var c, I, az, n, aA, aB, w, aC, aD, aE, d, aF, aG, aH, aI, aJ int32
	var x, J, K, L, aK, o, N, O, P, y, Q, R, z, S, T, U int32
	var V, aL, h, W, aM, aN, aO, X, Y, i, j, Z, aa, ab, ac, ad int32
	var ae, af, A, ag, k, l, ah, ai, aj, p int32
	var aP int64
	_, _ = aq, ax
	B = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	al = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	if l3 == B {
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 9677
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104795
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, s+104387, b)
	a = m.M
a:
	aj = m.G1
	Fn8910(m, aj+9648, 411, aj+1306)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
d:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		p = l
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		p = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = l
	goto c
b:
	af = m.G1
	Fn8910(m, af+9648, 413, af+1306)
	a = m.M
	A = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == A {
		p = A
		goto c
	}
	k = ag
	l = A
	goto d
l:
	I = 0
	if c != 0 {
		goto t
	}
	i = I
	j = 0
g:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if i == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if j == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
u:
	ay = m.Env.PyObject_GetItem(m, e, F)
	a = m.M
	c = ay
	goto l
v:
	if g == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
i:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = m.G10
	as = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[221])))
	if E == ar {
		goto w
	}
	at = m.G38
	if E != at {
		goto u
	}
w:
	au = Fn9076(m, e, F)
	a = m.M
	c = au
	goto l
j:
	if l2 != 1 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	e = r
	goto i
k:
	v = 0
	am = m.G1
	an = Fn9038(m, l3, l1+l2<<2, b+64, v, b+76, l2, t, am+9677, v)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an < v {
		goto v
	}
	if l2 != 0 {
		e = g
		goto i
	}
	if g != 0 {
		e = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 9677
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104795
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, q+104387, b+32)
	a = m.M
	goto a
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
t:
	az = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[222])))
	aA = m.G5
	if n != aA {
		goto z
	}
	aB = m.G5
	if c != aB {
		goto e
	}
	o = 1
f:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto n
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if o == 0 {
		goto A
	}
	P = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[223])))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741824 <= Q {
		h = y
		goto o
	}
	T = y
	U = Q
	V = P + 876772
B:
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	h = aL
o:
	W = 0
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[224])))
	aO = m.Env.PyDict_SetItem(m, f, aN, h)
	a = m.M
	if aO < W {
		i = h
		j = W
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		k = e
		l = f
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		k = e
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = e
	l = f
	goto d
C:
	aK = m.Env.PyUnicode_Equal(m, c, n)
	a = m.M
	o = base.B2i32(aK != 0)
	goto f
e:
	d = m.Env.PyObject_RichCompare(m, c, n, int32(2))
	a = m.M
	if d == 0 {
		i = I
		j = c
		goto g
	}
	aF = m.G12
	if d == aF {
		goto p
	}
	aG = m.G11
	if d == aG {
		goto p
	}
	aH = m.G5
	if d != aH {
		goto D
	}
p:
	aI = m.G12
	x = base.B2i32(d == aI)
E:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto q
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	L = 0
	if x < L {
		i = L
		j = c
		goto g
	}
	o = x
	goto f
z:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G23
	if w == aC {
		goto e
	}
	aD = m.G24
	if w != aD {
		goto F
	}
	if c != n {
		goto e
	}
	o = 1
	goto f
F:
	aE = m.G25
	if w != aE {
		goto e
	}
	if c != n {
		goto C
	}
	o = 1
	goto f
D:
	aJ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	x = aJ
	goto E
A:
	R = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[225])))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		h = z
		goto o
	}
	T = z
	U = S
	V = R + 876764
	goto B
}
func Fn9139(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, d, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, c, D, e, E, F, f, g, h int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[226])))
	k = m.G5
	l = m.Env.PyDict_SetItem(m, b, j, k)
	a = m.M
	if l < 0 {
		goto a
	}
	d = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	p = m.Env.PyDict_SetItem(m, b, n, o)
	a = m.M
	if p < 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[229])))
	s = m.G5
	t = m.Env.PyDict_SetItem(m, b, r, s)
	a = m.M
	if t < 0 {
		goto a
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[230])))
	w = m.G11
	x = m.Env.PyDict_SetItem(m, b, v, w)
	a = m.M
	if x < 0 {
		goto a
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[231])))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	C = m.Env.PyDict_SetItem(m, b, z, B)
	a = m.M
	if C < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	D = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e {
		goto c
	}
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(E))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	return c
b:
	h = m.G1
	Fn9141(m, h+77845, 15, h+2379)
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
